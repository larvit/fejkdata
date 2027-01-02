package fejkdata

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// TestUniqueColumnWeighsATableFormatOfManyMixedAlternativesOncePerRead doubles the reads of a
// format whose every read prints a column or one of two categories. Counting the reads after an
// alternative again for each alternative would double the work at each read.
func TestUniqueColumnWeighsATableFormatOfManyMixedAlternativesOncePerRead(t *testing.T) {
	load := func(reads int) float64 {
		dir := t.TempDir()
		for name, content := range map[string]string{
			"a.json":     `["a"]`,
			"b.json":     `["b"]`,
			"mixed.json": `{"rows":"mixed.tsv","format":"` + strings.Repeat("{name|/a|/b}", reads) + `"}`,
			"mixed.tsv":  "name\nx\n",
		} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		g := newGenerator(t, dir, WithSeed(7))
		return testing.AllocsPerRun(1, func() {
			if _, err := g.Write(io.Discard, uniqueColumn(`{"format":"{/mixed}","unique":true}`, 1)); err != nil {
				t.Fatal(err)
			}
		})
	}
	if few, many := load(8), load(16); many > 8*few {
		t.Errorf("a format of 16 reads allocates %.0f times, and one of 8 reads %.0f times, want at most 8 times as many", many, few)
	}
}

// TestUniqueColumnWeighsATableFormatOfManyNameReadingAlternativesOncePerRead doubles the reads of a
// table's format. Each read prints a column of the row, a field that reads a name through another
// category, or /b, and no two of those fields read the same name. So the load counts the later reads
// once for all the alternatives, and twice as many reads may not make more than 8 times as many
// allocations.
func TestUniqueColumnWeighsATableFormatOfManyNameReadingAlternativesOncePerRead(t *testing.T) {
	load := func(reads int) float64 {
		var binds, fields, format strings.Builder
		for i := range reads {
			fmt.Fprintf(&binds, "{/a as k%d}", i)
			fmt.Fprintf(&fields, `,"x%d":"{k%d}"`, i, i)
			fmt.Fprintf(&format, "{name|/names.x%d|/b}", i)
		}
		g := newGenerator(t, writeFiles(t, map[string]string{
			"a.json":     `["a"]`,
			"b.json":     `["b"]`,
			"names.json": `{"format":"` + binds.String() + `"` + fields.String() + `}`,
			"mixed.json": `{"rows":"mixed.tsv","format":"` + format.String() + `"}`,
			"mixed.tsv":  "name\nx\n",
			"two.json":   `["0","1","2","3","4","5","6","7"]`,
		}), WithSeed(7))
		return testing.AllocsPerRun(1, func() {
			if _, err := g.Write(io.Discard, uniqueColumn(`{"format":"{/mixed}{/two}","unique":true}`, 2)); err != nil {
				t.Fatal(err)
			}
		})
	}
	if few, many := load(6), load(12); many > 8*few {
		t.Errorf("a format of 12 reads allocates %.0f times, and one of 6 reads %.0f times, want at most 8 times as many", many, few)
	}
}

// wideTables writes, for each name in names, a table <name> of as many rows as names gives it,
// and a table <name>leaf that holds two rows under each of them.
func wideTables(t *testing.T, names map[string]int) string {
	t.Helper()
	dir := t.TempDir()
	for name, rows := range names {
		var wide, leaf strings.Builder
		wide.WriteString("code\n")
		leaf.WriteString("name\t" + name + "\n")
		for i := range rows {
			fmt.Fprintf(&wide, "W%d\n", i)
			fmt.Fprintf(&leaf, "a%d\tW%d\nb%d\tW%d\n", i, i, i, i)
		}
		for file, content := range map[string]string{
			name + ".json":     `{"rows":"` + name + `.tsv","format":"{code}","key":"code"}`,
			name + ".tsv":      wide.String(),
			name + "leaf.json": `{"rows":"` + name + `leaf.tsv","format":"{name}","parent":"` + name + `"}`,
			name + "leaf.tsv":  leaf.String(),
		} {
			if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	return dir
}

func TestUniqueColumnTakesTheWorstCaseWhereItsNamesTogetherHoldTooManyPicks(t *testing.T) {
	t.Parallel()
	dir := wideTables(t, map[string]int{"small": 100, "wide": 40000})
	pair := `,"v":[{"format":"-","first":["a"],"last":["x"]},{"format":"-","first":["b"],"last":["y"]}]`
	for name, c := range map[string]struct {
		format, fields string
		// want is how many of the column's values, each as likely as the next, hold three
		// quarters of the draws, before the 30 words of a.
		want float64
	}{
		"a name of 2 picks beside a name of 100 rows weighs both as drawn": {
			`{v as p}{p.first}{p.last}{/small as r}{r.code}{r.smallleaf}{a}`, ``, 0.75 * 2 * 200},
		"a name of 2 picks beside a name of 40 000 rows takes the rows' worst case": {
			`{v as p}{p.first}{p.last}{/wide as r}{r.code}{r.wideleaf}{a}`, ``, 0.75 * 2 * 40000},
	} {
		t.Run(name, func(t *testing.T) {
			column := `{"format":"` + c.format + `","a":` + wordList("a", 30) + pair + c.fields + `,"unique":true}`
			_, err := newGenerator(t, dir).Write(io.Discard, uniqueColumn(column, 1<<23))
			m := runTaken.FindStringSubmatch(fmt.Sprint(err))
			if m == nil {
				t.Fatalf("a unique run of %d rows: %v, want a refusal that names the rows a run takes", 1<<23, err)
			}
			rows, _ := strconv.Atoi(m[1])
			if got := float64(rows-1) / 30; got < 0.9*c.want || got > 1.1*c.want {
				t.Errorf("the load weighs %.0f values as holding three quarters of the draws, want %.0f", got, c.want)
			}
		})
	}
}

// TestUniqueColumnWeighsManyReadsOfANamesFieldsOncePerPick doubles the reads of two fields of a
// name whose category holds two variants. The load counts the reads once for each variant the name
// can hold, so twice as many reads may not take more than a fixed factor more.
func TestUniqueColumnWeighsManyReadsOfANamesFieldsOncePerPick(t *testing.T) {
	people := `[{"format":"{first}","first":["a"],"last":["x"]},{"format":"{first}","first":["b","c"],"last":["y","z"]}]`
	load := func(reads int) float64 {
		g := emptyGenerator(7)
		column := `{"format":"{v as p}` + strings.Repeat("{p.first}{p.last}", reads) + `","v":` + people + `,"unique":true}`
		return testing.AllocsPerRun(1, func() {
			if _, err := g.Write(io.Discard, uniqueColumn(column, 1)); err != nil {
				t.Fatal(err)
			}
		})
	}
	if few, many := load(8), load(16); many > 4*few {
		t.Errorf("a format of 16 pairs of reads allocates %.0f times, and one of 8 pairs %.0f times, want at most 4 times as many", many, few)
	}
}

// weighedBytes is the bytes allocated by a run of 50 records of the column's template, whose load
// weighs the column where it is unique.
func weighedBytes(t *testing.T, column string) float64 {
	t.Helper()
	return weighedBytesOn(t, emptyGenerator(7), column)
}

// weighedBytesOn is weighedBytes for a column that reads the data of g.
func weighedBytesOn(t *testing.T, g *Generator, column string) float64 {
	t.Helper()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	if _, err := g.Write(io.Discard, uniqueColumn(column, 50)); err != nil {
		t.Fatal(err)
	}
	runtime.ReadMemStats(&after)
	return float64(after.TotalAlloc - before.TotalAlloc)
}

// TestUniqueColumnCountsWhatNoPickChangesOnce gives a name more texts to pick from, beside a choice that
// reads no name. The load counts the column again under each pick, and counting the choice each time
// too would make the allocations grow with the picks.
func TestUniqueColumnCountsWhatNoPickChangesOnce(t *testing.T) {
	same := `[` + strings.TrimSuffix(strings.Repeat(`{"format":"{z}","z":["y"]},`, 5000), ",") + `]`
	load := func(picks int) float64 {
		var people []string
		for i := range picks {
			people = append(people, fmt.Sprintf(`{"format":"{first}","first":["a%d","b%d"],"last":["x%d","y%d"]}`, i, i, i, i))
		}
		return weighedBytes(t, `{"format":"{v as p}{x}{u}","v":[`+strings.Join(people, ",")+`],"u":`+wordList("c", 100)+`,"x":{"format":"{p.first}{p.last}{w}","w":`+same+`},"unique":true}`)
	}
	if few, many := load(2), load(16); many > 1.5*few {
		t.Errorf("a name of 16 picks allocates %.0f bytes, and one of 2 picks %.0f, want at most 1.5 times as many", many, few)
	}
}

// TestUniqueColumnOfOneRowIsNotWeighed gives a column a where clause that is costly to weigh. A run
// of one row can't repeat a value, so it doesn't weigh any column.
func TestUniqueColumnOfOneRowIsNotWeighed(t *testing.T) {
	column := `{"format":"{v as k}{w where not containing k}","v":` + wordList("a", 4000) + `,"w":` + wordList("b", 4000) + `,"unique":true}`
	write := func(rows int) float64 {
		g := emptyGenerator(7)
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		if _, err := g.Write(io.Discard, uniqueColumn(column, rows)); err != nil {
			t.Fatal(err)
		}
		runtime.ReadMemStats(&after)
		return float64(after.TotalAlloc - before.TotalAlloc)
	}
	one, two := write(1), write(2)
	if two < 1.1*one {
		t.Errorf("a run of one row allocates %.0f bytes, and one of two rows %.0f, want the second at least 1.1 times as many", one, two)
	}
}

// TestUniqueColumnWeighsANamesReadsJointlyOnce nests the fields that read a name. The load counts
// the column again under each pick from the node it started at, and doing so at each level too would
// make each level multiply the allocations.
func TestUniqueColumnWeighsANamesReadsJointlyOnce(t *testing.T) {
	load := func(depth int) float64 {
		x := `"z"`
		for range depth {
			x = `{"format":"{k}{w where not containing k}{x}","w":` + wordList("c", 100) + `,"x":` + x + `}`
		}
		return weighedBytes(t, `{"format":"{v as k}{x}","v":`+wordList("c", 2)+`,"x":`+x+`,"unique":true}`)
	}
	if few, many := load(4), load(8); many > 3*few {
		t.Errorf("a depth of 8 allocates %.0f bytes, and one of 4 %.0f, want at most 3 times as many", many, few)
	}
}

// TestUniqueColumnSortsTheLeavesOfANamesReadsOnce doubles the variants a name's category holds. The
// load counts the name's reads once for each variant, and going through every variant's leaves each
// time would make four times the work of twice the variants.
func TestUniqueColumnSortsTheLeavesOfANamesReadsOnce(t *testing.T) {
	load := func(variants int) float64 {
		var people []string
		for i := range variants {
			people = append(people, fmt.Sprintf(`{"format":"{first}","first":["a%d","b%d"],"last":["x%d","y%d"]}`, i, i, i, i))
		}
		return weighedBytes(t, `{"format":"{v as p}{p.first}{p.last}","v":[`+strings.Join(people, ",")+`],"unique":true}`)
	}
	if few, many := load(500), load(1000); many > 2.5*few {
		t.Errorf("a name of 1000 variants allocates %.0f bytes, and one of 500 variants %.0f, want at most 2.5 times as many", many, few)
	}
}

// TestUniqueColumnWeighsAClauseOfANameOfManyTextsAtOnce doubles both the texts a name can print and
// those its clause draws from. Weighing the clause once for each of the name's texts would make four
// times the work.
func TestUniqueColumnWeighsAClauseOfANameOfManyTextsAtOnce(t *testing.T) {
	load := func(texts int) float64 {
		return weighedBytes(t, `{"format":"{v as k}{w where not containing k}","v":`+wordList("a", texts)+`,"w":`+wordList("b", texts)+`,"unique":true}`)
	}
	if few, many := load(4000), load(8000); many > 2.5*few {
		t.Errorf("a clause of 8000 texts and 8000 strings allocates %.0f bytes, and one of 4000 of each %.0f, want at most 2.5 times as many", many, few)
	}
}

// TestUniqueColumnWeighsAClauseOfTwoNamesOfManyTextsAtOnce gives a clause two names of 200 texts,
// whose 40,000 combinations would each take a pass over the texts the clause filters.
func TestUniqueColumnWeighsAClauseOfTwoNamesOfManyTextsAtOnce(t *testing.T) {
	load := func(texts int) float64 {
		return weighedBytes(t, `{"format":"{v as k}{u as l}{w where not containing k and not containing l}","v":`+wordList("a", texts)+`,"u":`+wordList("c", texts)+`,"w":`+wordList("b", 100)+`,"unique":true}`)
	}
	if few, many := load(1), load(200); many > 20*few {
		t.Errorf("a clause that leaves out two names of 200 texts allocates %.0f bytes, and one of two names of one text %.0f, want at most 20 times as many", many, few)
	}
}

// TestUniqueColumnWeighsManyClausesAtOnce gives a column 20 clauses that each weigh 100 cases of
// 5000 texts, which the load weighs case by case only until its budget is spent.
func TestUniqueColumnWeighsManyClausesAtOnce(t *testing.T) {
	load := func(clauses int) float64 {
		var reads, fields strings.Builder
		for i := range clauses {
			fmt.Fprintf(&reads, "{v%d as k%d}{w where not containing k%d}", i, i, i)
			fmt.Fprintf(&fields, `"v%d":%s,`, i, wordList("a", 100))
		}
		return weighedBytes(t, `{"format":"`+reads.String()+`",`+fields.String()+`"w":`+wordList("b", 5000)+`,"unique":true}`)
	}
	if few, many := load(4), load(20); many > 2.5*few {
		t.Errorf("20 clauses of 100 cases allocate %.0f bytes, and 4 of them %.0f, want at most 2.5 times as many", many, few)
	}
}

// TestUniqueColumnWeighsAPrintedNameBesideTwoLargeClausesAtOnce reads a name of 1000 texts in two
// clauses of 1200 texts, which together are too many to weigh again for each text of the name.
func TestUniqueColumnWeighsAPrintedNameBesideTwoLargeClausesAtOnce(t *testing.T) {
	run := func(unique bool) float64 {
		return weighedBytes(t, fmt.Sprintf(`{"format":"{v as k}{k}{w where not containing k}{w where not containing k}","v":%s,"w":%s,"unique":%t}`, wordList("a", 1000), wordList("b", 1200), unique))
	}
	if plain, unique := run(false), run(true); unique > 4*plain {
		t.Errorf("a unique column of two large clauses allocates %.0f bytes, and a plain one %.0f, want at most 4 times as many", unique, plain)
	}
}

// TestUniqueColumnWeighsManyClausesOfARepeatAtOnce repeats a printed name of 600 texts beside clauses
// that read it. Two of them can be weighed again for each text of the name, and six are too much.
func TestUniqueColumnWeighsManyClausesOfARepeatAtOnce(t *testing.T) {
	load := func(clauses int) float64 {
		return weighedBytes(t, `{"format":"{v as k}{k}{seq()}`+strings.Repeat("{w where not containing k}", clauses)+`","repeat":2,"v":`+wordList("a", 600)+`,"w":`+wordList("b", 1500)+`,"unique":true}`)
	}
	if two, six := load(2), load(6); six > two {
		t.Errorf("a repeat of 6 clauses allocates %.0f bytes, and one of 2 clauses %.0f, want no more", six, two)
	}
}

// TestUniqueColumnTakesTheWorstCaseOfANameReadManyWays gives a name 2^40 ways to its two texts, since each
// of its 40 categories reads the next one in two items.
func TestUniqueColumnTakesTheWorstCaseOfANameReadManyWays(t *testing.T) {
	files := map[string]string{"word": wordList("b", 50), "way40": `["a","c"]`}
	for i := range 40 {
		files[fmt.Sprintf("way%d", i)] = fmt.Sprintf(`["{/way%d}","{/way%d}"]`, i+1, i+1)
	}
	g, err := loadFence(t, files)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := g.Write(io.Discard, uniqueColumn(`{"format":"{/way0 as k}{/word where not containing k}","unique":true}`, 5)); !errors.Is(err, ErrTooManyRows) {
		t.Errorf("got %v, want the run refused", err)
	}
}

// TestUniqueColumnAdmitsAClauseThatNeverFallsBack gives a clause ten texts of each length its name
// can print, so no draw prints the fallback, though the load can't list the name's texts.
func TestUniqueColumnAdmitsAClauseThatNeverFallsBack(t *testing.T) {
	words := strings.TrimSuffix(wordList("", 10), "]") + "," + strings.TrimPrefix(wordList("a", 10), "[")
	column := `{"format":"{v as k}{u as m}{w where length k and not containing m else 'z'}","v":["{int(1,2)}"],"u":"q","w":` + words + `,"unique":true}`
	if _, err := emptyGenerator(7).Write(io.Discard, uniqueColumn(column, 5)); err != nil {
		t.Error(err)
	}
}

func TestUniqueColumnRefusesAClauseOfANameThatReadsTooManyRows(t *testing.T) {
	rows := "code\n"
	for i := range 1000 {
		rows += fmt.Sprintf("a%d\n", i)
	}
	g, err := New(WithSeed(1), onTestDay, WithDataPath(writeFiles(t, map[string]string{
		"big.json":  `{"format":"{code}","rows":"big.tsv"}`,
		"big.tsv":   rows,
		"word.json": wordList("b", 50),
		"many.json": "[" + strings.Repeat(`"{/big.code}",`, 139) + `"{/big.code}"]`,
	})))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := g.Write(io.Discard, uniqueColumn(`{"format":"{/many as k}{/word where not containing k}","unique":true}`, 5)); !errors.Is(err, ErrTooManyRows) {
		t.Errorf("got %v, want the run refused", err)
	}
}

// TestUniqueColumnListsNoNameOfTooMuchText gives a clause a name whose 2000 texts each repeat one long
// text, which together take a hundred times the memory of the template.
func TestUniqueColumnListsNoNameOfTooMuchText(t *testing.T) {
	rows := "one\ttwo\n"
	for i := range 2000 {
		rows += fmt.Sprintf("a%d\tb\n", i)
	}
	for name, load := range map[string]func(shared string) float64{
		"a draw beside the text": func(shared string) float64 {
			return weighedBytes(t, longTextColumn(`{"format":"`+shared+`{a}","a":`+wordList("a", 2000)+`}`))
		},
		"a draw before the text": func(shared string) float64 {
			return weighedBytes(t, longTextColumn(`{"format":"{a}`+shared+`","a":`+wordList("a", 2000)+`}`))
		},
		"a draw beside the text or a short one": func(shared string) float64 {
			return weighedBytes(t, longTextColumn(`{"format":"{x}{a}","x":["`+shared+`","y"],"a":`+wordList("a", 2000)+`}`))
		},
		"a table's rows beside the text": func(shared string) float64 {
			g := newGenerator(t, writeFiles(t, map[string]string{
				"wide.json": `{"rows":"wide.tsv","format":"` + shared + `{one}{two}"}`,
				"wide.tsv":  rows,
			}))
			return weighedBytesOn(t, g, longTextColumn(`"{/wide}"`))
		},
	} {
		if short, long := load("x"), load(strings.Repeat("x", 50000)); long > short+20e6 {
			t.Errorf("%s: a clause of a name whose texts share 50 000 characters allocates %.0f bytes, and one whose texts share one %.0f, want at most 20 MB more", name, long, short)
		}
	}
}

// TestUniqueColumnBoundsTheWorkOfListingANamesTexts doubles two sizes that multiply the work of listing
// what a name prints. Each name prints few texts that differ, however much work it takes to find them.
func TestUniqueColumnBoundsTheWorkOfListingANamesTexts(t *testing.T) {
	load := func(rows int, column string) float64 {
		g := newGenerator(t, writeFiles(t, map[string]string{
			"wide.json":  `{"rows":"wide.tsv","format":"{same}"}`,
			"wide.tsv":   "same\n" + strings.Repeat("x\n", rows),
			"blank.json": `{"rows":"blank.tsv","format":"{same}` + strings.Repeat("{none}", 100) + `"}`,
			"blank.tsv":  "none\tsame\n" + strings.Repeat("\tx\n", rows),
		}))
		return weighedBytesOn(t, g, column)
	}
	underPicks := func(value string) func(size int) float64 {
		return func(size int) float64 {
			items := make([]string, 100*size)
			for i := range items {
				items[i] = fmt.Sprintf(`{"format":%q,"id":"i%d"}`, value, i)
			}
			return load(5000*size, `{"format":"{v as k}{k.id}{w where not containing k}{i}","v":[`+strings.Join(items, ",")+`],"w":["b","c"],"i":`+wordList("c", 1000)+`,"unique":true}`)
		}
	}
	for name, sized := range map[string]func(size int) float64{
		"a listing for each pick of the name":               underPicks("{/wide}"),
		"a listing for each pick that fails after its rows": underPicks("{/wide}{int(1,9)}"),
		"many blank texts joined to many more": func(size int) float64 {
			blanks := func(n int) string { return `[""` + strings.Repeat(`,""`, n-1) + `]` }
			return load(1, `{"format":"{v as k}{w where not containing k}{i}","v":{"format":"{a}{b}`+strings.Repeat("{z}", 100*size)+`","a":`+blanks(150*size)+`,"b":`+blanks(100)+`,"z":""},"w":["b","c"],"i":`+wordList("c", 1000)+`,"unique":true}`)
		},
		"a listing for each of many clauses": func(size int) float64 {
			return load(10000*size, `{"format":"{/wide as k}`+strings.Repeat("{w where not containing k}", 200*size)+`{i}","w":["b"],"i":`+wordList("c", 1000)+`,"unique":true}`)
		},
	} {
		if few, many := sized(1), sized(2); many > 2.5*few {
			t.Errorf("%s: twice both sizes allocates %.0f bytes, and once %.0f, want at most 2.5 times as many", name, many, few)
		}
	}
	if one, many := underPicks("{/wide}")(1), underPicks("{/blank}")(1); many > 2.5*one {
		t.Errorf("a row of many blank cells allocates %.0f bytes, and one of a single cell %.0f, want at most 2.5 times as many", many, one)
	}
}

// TestUniqueColumnListsANameOfManyRows gives a clause a name that prints a table of many rows. No text
// of the clause contains one, so each is as likely as the rest.
func TestUniqueColumnListsANameOfManyRows(t *testing.T) {
	for name, c := range map[string]struct {
		rows   int
		format string
	}{
		"two columns":                     {3000, "{one}{two}"},
		"a format that reads 65 536 rows": {1 << 16, "{one}"},
	} {
		var rows strings.Builder
		rows.WriteString("one\ttwo\n")
		for i := range c.rows {
			fmt.Fprintf(&rows, "a%d\tlonger\n", i)
		}
		g := newGenerator(t, writeFiles(t, map[string]string{"pair.json": `{"rows":"pair.tsv","format":"` + c.format + `"}`, "pair.tsv": rows.String()}))
		if _, err := g.Write(io.Discard, uniqueColumn(`{"format":"{v as k}{w where not containing k}","v":"{/pair}","w":`+wordList("b", 50)+`,"unique":true}`, 5)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// TestUniqueColumnWeighsAClauseAfterManyNamesTheLoadCantList puts clauses of names that print a call
// before one whose name can be listed. The first ones take little work, so the last is still weighed
// for each text of its name, which leaves every text as likely as the rest.
func TestUniqueColumnWeighsAClauseAfterManyNamesTheLoadCantList(t *testing.T) {
	words := make([]string, 200)
	for i := range words {
		words[i] = fmt.Sprintf(`"w%d-%d"`, i%2, i)
	}
	unlisted := `{"format":"{v as k}{w where not containing k}","v":"{int(1,9)}","w":["b","c"],"weight":0.0001},`
	last := `{"format":"{v as k}{w where not containing k}","v":["w0","w1"],"w":[` + strings.Join(words, ",") + `]}`
	column := `{"format":"{x}","x":[` + strings.Repeat(unlisted, 20) + last + `],"unique":true}`
	if _, err := emptyGenerator(7).Write(io.Discard, uniqueColumn(column, 100)); err != nil {
		t.Error(err)
	}
}

// longTextColumn is a unique column whose clause leaves out the texts containing a name of value.
func longTextColumn(value string) string {
	return `{"format":"{v as k}{w where not containing k}{i}","v":` + value + `,"w":` + wordList("b", 50) + `,"i":` + wordList("c", 1000) + `,"unique":true}`
}

// TestUniqueColumnAdmitsAnEvenDrawBesideALikelyText leaves a name out of texts of which one is far
// likelier than the rest, so the name can take little beside that one.
func TestUniqueColumnAdmitsAnEvenDrawBesideALikelyText(t *testing.T) {
	column := `{"format":"{v as k}{w where not k}","v":["a","b0"],"w":[{"format":"a","weight":50},` + strings.TrimPrefix(wordList("b", 50), "[") + `,"unique":true}`
	if _, err := emptyGenerator(7).Write(io.Discard, uniqueColumn(column, 3)); err != nil {
		t.Error(err)
	}
}

// TestUniqueColumnRefusesAClauseTooLargeToWeighForEachText gives columns whose clause has more cases
// than the load goes through, where weighing it as if it had few would admit the run.
func TestUniqueColumnRefusesAClauseTooLargeToWeighForEachText(t *testing.T) {
	t.Parallel()
	weighted := func(text string, weight int, others string) string {
		return fmt.Sprintf(`[{"format":%q,"weight":%d},%s`, text, weight, strings.TrimPrefix(others, "["))
	}
	var sizes, long []string
	for i := range 1000 {
		sizes = append(sizes, strconv.Quote(strings.Repeat("a", i+1)))
	}
	for i := range 2200 {
		long = append(long, strconv.Quote(strings.Repeat("b", 150)+strconv.Itoa(i)))
	}
	for name, c := range map[string]struct {
		format, v, w string
		rows         int
	}{
		"texts with too many parts to compare with the name's": {
			"{v as k}{w where not containing k}", "[" + strings.Join(sizes, ",") + "]", "[" + strings.Join(long, ",") + "]", 5,
		},
		"texts too long to look through for each of the name's": {
			"{v as k}{w where not containing k else 'z'}", weighted("b", 2000, wordList("a", 1000)), "[" + strings.Join(long[:1000], ",") + "]", 2,
		},
		"a likely text that leaves every value out": {
			"{v as k}{w where not containing k else 'z'}", weighted("b", 4000, wordList("a", 1000)), wordList("b", 2200), 2,
		},
		"a printed name beside two clauses, one of whose texts leaves out all values but one": {
			"{v as k}{k}{w where not containing k}{w where not containing k}",
			weighted("a", 100000, weighted("b", 100000, wordList("z", 1000))), weighted("q", 160, wordList("a", 1500)), 3,
		},
		"a printed name beside three clauses, one of whose texts leaves out all values but one": {
			"{v as k}{k}{w where not containing k}{w where not containing k}{w where not containing k}",
			weighted("a", 100000, weighted("b", 100000, wordList("z", 600))), weighted("q", 160, wordList("a", 1500)), 3,
		},
		"likely texts of two names that together leave every value out": {
			`{v as k}{u as l}{w where not containing k and not containing l else 'z'}","u":` + weighted("c", 10000, wordList("d", 1000)) + `,"x":"`,
			weighted("b", 10000, wordList("a", 1000)), strings.TrimSuffix(wordList("b", 1100), "]") + "," + strings.TrimPrefix(wordList("c", 1100), "["), 2,
		},
		"two printed names, each beside a clause one of whose texts leaves out all values but one": {
			"{v as k}{k}{w where not containing k}{v as l}{l}{w where not containing l}",
			weighted("a", 100000, weighted("b", 100000, wordList("z", 1000))), weighted("q", 160, wordList("a", 1500)), 5,
		},
	} {
		t.Run(name, func(t *testing.T) {
			column := fmt.Sprintf(`{"format":"%s","v":%s,"w":%s,"unique":true}`, c.format, c.v, c.w)
			if _, err := emptyGenerator(7).Write(io.Discard, uniqueColumn(column, c.rows)); !errors.Is(err, ErrTooManyRows) {
				t.Errorf("got %v, want the run refused", err)
			}
		})
	}
}

// TestUniqueColumnKeepsNoListOfEachTwoReadsOfAName reads 500 fields of one name. The load compares
// each two of the reads, and a list of the pairs would outweigh all else the run allocates.
func TestUniqueColumnKeepsNoListOfEachTwoReadsOfAName(t *testing.T) {
	run := func(unique bool) float64 {
		var fields, reads strings.Builder
		for i := range 500 {
			fmt.Fprintf(&fields, `,"f%d":["a%d","b"]`, i, i)
			fmt.Fprintf(&reads, "{p.f%d}", i)
		}
		return weighedBytes(t, fmt.Sprintf(`{"format":"{v as p}%s","v":{"format":"x"%s},"unique":%t}`, reads.String(), fields.String(), unique))
	}
	if plain, unique := run(false), run(true); unique > 1.5*plain {
		t.Errorf("a unique column of 500 reads of a name allocates %.0f bytes, and a plain one %.0f, want at most 1.5 times as many", unique, plain)
	}
}

// TestUniqueColumnWeighsTheReadsBesideANamesReadsOnce reads a name of many rows beside reads of a
// weighted table that no read of the name reads. The load weighs those reads once, not once for
// each row the name can hold, so a name of twice the rows adds no more allocations beside them
// than alone.
func TestUniqueColumnWeighsTheReadsBesideANamesReadsOnce(t *testing.T) {
	var other strings.Builder
	other.WriteString("code\tw\n")
	for i := range 3000 {
		fmt.Fprintf(&other, "O%d\t%d\n", i, i+1)
	}
	load := func(rows int, beside string) float64 {
		dir := wideTables(t, map[string]int{"wide": rows})
		for name, content := range map[string]string{
			"other.json": `{"rows":"other.tsv","format":"{code}","weight":"w"}`,
			"other.tsv":  other.String(),
		} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		g := newGenerator(t, dir, WithSeed(7))
		column := `{"format":"{/wide as r}{r.code}{r.wideleaf}` + beside + `","w":["x{/other}","y{/other}"],"unique":true}`
		return testing.AllocsPerRun(1, func() {
			if _, err := g.Write(io.Discard, uniqueColumn(column, 2)); err != nil {
				t.Fatal(err)
			}
		})
	}
	alone := load(500, ``) - load(250, ``)
	if beside := load(500, `{/other}{w}`) - load(250, `{/other}{w}`); beside > 1.1*alone {
		t.Errorf("250 more rows of the name allocate %.0f more times beside the table's reads, and %.0f more times alone, want at most 1.1 times as many", beside, alone)
	}
}

// TestUniqueColumnWeighsAClauseOfTwoNamesInMemoryThatFollowsTheirTexts doubles the texts of both
// names, which makes four times the pairs of them.
func TestUniqueColumnWeighsAClauseOfTwoNamesInMemoryThatFollowsTheirTexts(t *testing.T) {
	load := func(texts int) float64 {
		return weighedBytes(t, `{"format":"{v as j}{u as k}{x}{w where not containing j and not containing k}","v":`+wordList("a", texts)+
			`,"u":`+wordList("b", texts)+`,"w":["c"],"x":`+wordList("d", 100)+`,"unique":true}`)
	}
	if few, many := load(700), load(1400); many > 3*few {
		t.Errorf("a clause of two names of 1400 texts allocates %.0f bytes, and one of 700 %.0f, want at most 3 times as many", many, few)
	}
}

// TestUniqueColumnWeighsANameBesideAClauseThatReadsAnother asks for more than half of the values
// that the picks of r may give. No clause reads r, so the texts of w don't bound those picks. One
// text of w holds nearly all its draws, so r's leaves are nearly all the column's values.
func TestUniqueColumnWeighsANameBesideAClauseThatReadsAnother(t *testing.T) {
	g := newGenerator(t, wideTables(t, map[string]int{"wide": 1000}), WithSeed(7))
	column := `{"format":"{/wide as r}{r.code}{r.wideleaf}{v as k}{w where not containing k}","v":["x","y"],"w":[{"format":"q","weight":100000000},` +
		strings.TrimPrefix(wordList("a", 3000), "[") + `,"unique":true}`
	if _, err := g.Write(io.Discard, uniqueColumn(column, 1200)); err != nil {
		t.Error(err)
	}
}
