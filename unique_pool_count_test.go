package fejkdata

import (
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// besideALargePool is a unique column that prints read before largePool's 90 000 values, so the
// load counts it without listing it and its refusal names the count.
func besideALargePool(read, fields string) string {
	return `{"format":"` + read + `{a}{b}","a":` + wordList("a", 300) + `,"b":` + wordList("b", 300) + fields + `,"unique":true}`
}

// poolTables is a data folder of the tables whose reads the pool count follows: with and without
// weights, with template cells, and with formats that read other categories, columns twice, or
// the table itself.
func poolTables(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range map[string]string{
		"letters.json":  `["a","b","c","d"]`,
		"plain.json":    `{"rows":"plain.tsv","format":"{name} {code}"}`,
		"plain.tsv":     "name\tcode\nAlfa\t1\nBeta\t2\nGamma\t3\n",
		"other.json":    `{"rows":"other.tsv","format":"{name}"}`,
		"other.tsv":     "name\nX\nY\n",
		"lettered.json": `{"rows":"plain.tsv","format":"{name} {/letters}"}`,
		"foreign.json":  `{"rows":"plain.tsv","format":"{name} {/other.name}"}`,
		"cells.json":    `{"rows":"cells.tsv","format":"{name} {code}"}`,
		"cells.tsv":     "name\tcode\nAlfa\t1\n{/letters}\t{/letters}\nGamma\t3\n",
		"unread.json":   `{"rows":"unread.tsv","format":"{name}"}`,
		"unread.tsv":    "name\tcode\nAlfa\t{int(1,9)}\nBeta\t2\nGamma\t3\n",
		"twice.json":    `{"rows":"twice.tsv","format":"{code}{code}"}`,
		"twice.tsv":     "name\tcode\nAlfa\t{/letters}\nBeta\tZ\n",
		"weighed.json":  `{"rows":"weighed.tsv","format":"{code}","weight":"w"}`,
		"weighed.tsv":   "name\tcode\tw\nAlfa\t1\t1\nBeta\t2\t1\nGamma\t{int(1,9)}\t0\n",
		"picked.json":   `{"rows":"picked.tsv","format":"{code}","key":"name","weight":"w"}`,
		"picked.tsv":    "name\tcode\tw\nAlfa\t1\t1\nBeta\t{/letters}\t0\n",
		"self.json":     `{"rows":"plain.tsv","format":"{name}-{/self.name}"}`,
		"either.json":   `{"rows":"plain.tsv","format":"{name|code}"}`,
		"idle.json":     `{"rows":"idle.tsv","format":"{code}","weight":"w"}`,
		"idle.tsv":      "code\tw\nP\t2\nQ\t1\nZ\t0\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestUniqueColumnCountsEachKindOfReadBesideALargePool(t *testing.T) {
	dir := poolTables(t)
	for name, c := range map[string]struct {
		read, fields string
		want         int
	}{
		"an item of weight 0 is left out":                                                 {`{w}`, `,"w":["x","y",{"format":"z","weight":0}]`, 2},
		"a length counts the values between its ends":                                     {`{w where length 2}`, `,"w":["a","b","cc","ddd"]`, 1},
		"a length that reads a name counts every value":                                   {`{n as k}{w where length 2 to k}`, `,"n":["3"],"w":["a","bb","ccc"]`, 3},
		"a fallback counts as one more":                                                   {`{v as t}{w where not t else 'none'}`, `,"v":["cat","dog"],"w":["cat","emu","bird"]`, 4},
		"a read of a name counts its values":                                              {`{v as t}{t}`, `,"v":["cat","dog"]`, 2},
		"a not clause drops a value":                                                      {`{w where not 'cat'}`, `,"w":["cat","emu","bird"]`, 2},
		"a table whose format reads its columns counts rows":                              {`{/plain}`, ``, 3},
		"a table whose format reads a category multiplies":                                {`{/lettered}`, ``, 12},
		"a table whose format reads another table multiplies":                             {`{/foreign}`, ``, 6},
		"a row's template cells multiply":                                                 {`{/cells}`, ``, 18},
		"a column counts its own template cells only":                                     {`{/cells.code}`, ``, 6},
		"a table counts only the columns its format reads":                                {`{/unread}`, ``, 3},
		"a template cell read twice draws twice":                                          {`{/twice}`, ``, 17},
		"a table's row of weight 0 is never drawn":                                        {`{/weighed}`, ``, 2},
		"a column's row of weight 0 is never drawn":                                       {`{/weighed.code}`, ``, 2},
		"a selector counts a row of weight 0 too":                                         {`{/picked[Beta].code}`, ``, 5},
		"a name bound to a plain draw leaves out a row of weight 0":                       {`{/weighed as k}{k}`, ``, 2},
		"a column read through a name bound to a plain draw leaves out a row of weight 0": {`{/weighed as k}{k.code}`, ``, 2},
		"a name bound to a selector counts a row of weight 0":                             {`{/picked[Beta] as k}{k.code}`, ``, 5},
		"a name bound to a selector counts a row of weight 0 when read bare":              {`{/picked[Beta] as k}{k}`, ``, 5},
		"a format's read of its own table draws another row":                              {`{/self}`, ``, 9},
		"a name bound to a unique draw prints a member":                                   {`{/letters unique 2 as k}{k[1]}`, ``, 4},
		"alternatives add up":                                                             {`{v|w}`, `,"v":["a","b"],"w":["x","y","z"]`, 5},
		"a row's alternative columns add up":                                              {`{/either}`, ``, 6},
	} {
		t.Run(name, func(t *testing.T) {
			pool, rows := c.want*90000, c.want*45000+1
			var out strings.Builder
			err := newGenerator(t, dir).Write(&out, uniqueColumn(besideALargePool(c.read, c.fields), rows))
			wantRefusal(t, err, `"n"`, " "+strconv.Itoa(pool)+" ", strconv.Itoa(rows))
			if out.Len() != 0 {
				t.Errorf("wrote %d bytes before the refusal, want nothing", out.Len())
			}
			if err := newGenerator(t, dir).Write(&out, uniqueColumn(besideALargePool(c.read, c.fields), 1)); err != nil {
				t.Errorf("one row: %v", err)
			}
		})
	}
}

func TestUniqueColumnDealsATablesRowsNotEveryPairOfItsCells(t *testing.T) {
	dir := t.TempDir()
	tsv, want := "name\tcode\n", map[string]bool{}
	for i := range 300 {
		tsv += "n" + strconv.Itoa(i) + "\tc" + strconv.Itoa(i) + "\n"
		want["n"+strconv.Itoa(i)+" c"+strconv.Itoa(i)] = true
	}
	for name, content := range map[string]string{"big.json": `{"rows":"big.tsv","format":"{name} {code}"}`, "big.tsv": tsv} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := written(t, newGenerator(t, dir), uniqueColumn(`{"format":"{/big}","unique":true}`, 300))
	rows := strings.Split(strings.TrimSuffix(out, "\n"), "\n")[1:]
	wantAllDifferent(t, rows)
	for _, row := range rows {
		if !want[row] {
			t.Fatalf("wrote %q, want a row of the table", row)
		}
	}
	if len(rows) != 300 {
		t.Errorf("wrote %d rows, want the table's 300", len(rows))
	}
}

func TestUniqueColumnDealsATablesRowsOfWeightAbove0(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"weighed.json": `{"rows":"weighed.tsv","format":"{code}","weight":"w"}`,
		"weighed.tsv":  "code\tw\n1\t1\n2\t1\n{int(1,9)}\t0\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, read := range []string{`{/weighed}`, `{/weighed.code}`} {
		var out strings.Builder
		if err := newGenerator(t, dir).Write(&out, uniqueColumn(`{"format":"`+read+`","unique":true}`, 2)); err != nil {
			t.Errorf("%s: %v", read, err)
			continue
		}
		rows := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")[1:]
		slices.Sort(rows)
		if !slices.Equal(rows, []string{"1", "2"}) {
			t.Errorf("%s wrote %q, want 1 and 2, the rows of weight above 0", read, rows)
		}
	}
}

func TestUniqueColumnPrintsOnlyTheRowsOfATableWhoseFormatReadsMore(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"mixed.json": `{"rows":"mixed.tsv","format":"{name}-{code}{/x}"}`,
		"mixed.tsv":  "name\tcode\nAlfa\t1\nBeta\t2\n",
		"x.json":     `["1"]`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for seed := range uint64(20) {
		var out strings.Builder
		if err := newGenerator(t, dir, WithSeed(seed)).Write(&out, uniqueColumn(`{"format":"{/mixed}","unique":true}`, 2)); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		rows := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")[1:]
		slices.Sort(rows)
		if !slices.Equal(rows, []string{"Alfa-11", "Beta-21"}) {
			t.Fatalf("seed %d wrote %q, want Alfa-11 and Beta-21, the two values the table prints", seed, rows)
		}
	}
	var out strings.Builder
	err := newGenerator(t, dir).Write(&out, uniqueColumn(`{"format":"{/mixed}","unique":true}`, 3))
	if !errors.Is(err, ErrTooManyRows) {
		t.Errorf("3 rows of a table that prints 2 values: %v, want ErrTooManyRows", err)
	}
}

func TestUniqueColumnCountsANameAsAtLeastTheValuesARunPrints(t *testing.T) {
	dir := writeData(t, map[string]string{"t": `{"rows":"t.tsv","format":"{name}"}`})
	if err := os.WriteFile(filepath.Join(dir, "t.tsv"), []byte("name\tcode\nAlfa\t1\nBeta\t2\nGamma\t3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, column := range map[string]string{
		"a where clause's fallback":      `{"format":"{v as t}{w where not t else 'none' as k}{k}","v":["a","b"],"w":["a"]}`,
		"a where clause's empty text":    `{"format":"{v as t}{w where not t as k}<{k}>","v":["a","b"],"w":["a"]}`,
		"a fallback that reads a name":   `{"format":"{v as t}{f as e}{w where not t else e}","v":["a","b"],"w":["a"],"f":["x","y","z"]}`,
		"a transform of a fallback":      `{"format":"{v as t}{w where not t else 'none' as k}{uppercase(k)}","v":["a","b"],"w":["a"]}`,
		"a unique member's fallback":     `{"format":"{v as t}{w where not t else 'none' unique 1 as k}{k[1]}","v":["a","b"],"w":["a"]}`,
		"a where clause":                 `{"format":"{w where length 2 as k}{k}","w":["a","bb","cc","ddd"]}`,
		"a unique draw's members":        `{"format":"{w unique 2 as k}{k[1]}-{k[2]}","w":["a","b","c"]}`,
		"a transform of a unique member": `{"format":"{w unique 2 as k}{uppercase(k[2])}","w":["a","b","c"]}`,
		"a table row's columns":          `{"format":"{/t as r}{r.name}-{r.code}"}`,
		"a table row read whole":         `{"format":"{/t as r}{r}"}`,
		"a name read twice":              `{"format":"{w as k}{k}{k}","w":["a","b"]}`,
		"a name bound to a filtered row": `{"format":"{/t where length 4 as r}{r}"}`,
	} {
		t.Run(name, func(t *testing.T) {
			if how := checkPool(t, dir, column); how != "counted" && how != "listed" {
				t.Errorf("the load %s the column, want it counted or listed", how)
			}
		})
	}
}

func TestUniqueColumnDealsATableWhoseFormatReadsItsRowOnceBesideAnotherRead(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"letters.json":  `["a","b","c","d"]`,
		"lettered.json": `{"rows":"lettered.tsv","format":"{name} {/letters}"}`,
		"lettered.tsv":  "name\nAlfa\nBeta\nGamma\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var out strings.Builder
	if err := newGenerator(t, dir).Write(&out, uniqueColumn(`{"format":"{/lettered}","unique":true}`, 12)); err != nil {
		t.Fatalf("12 rows of 12 values: %v, want every value dealt", err)
	}
	rows := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")[1:]
	wantAllDifferent(t, rows)
	if len(rows) != 12 {
		t.Errorf("wrote %d rows, want 12", len(rows))
	}
}

func TestUniqueColumnDealsATablesRowsByTheirShareOfItsWeight(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"pair.json": `{"rows":"pair.tsv","format":"{code}","weight":"w"}`,
		"pair.tsv":  "code\tw\n1\t10\n2\t10\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	template := uniqueColumn(`{"format":"{w}","w":["solo","{/pair}"],"unique":true}`, 3)
	first := 0
	for seed := uint64(1); seed <= 100; seed++ {
		var out strings.Builder
		if err := newGenerator(t, dir, WithSeed(seed)).Write(&out, template); err != nil {
			t.Fatal(err)
		}
		if strings.Split(out.String(), "\n")[1] == "solo" {
			first++
		}
	}
	if first < 35 {
		t.Errorf("solo came first %d times of 100, want about 50: the table's two rows share the other item's weight", first)
	}
}

// poolGrammar writes columns from a small grammar of reads over poolTables, each from rng's
// draws: lists, weights, repeats, where clauses, names and tables.
type poolGrammar struct {
	rng   *rand.Rand
	names int // the reads written so far: each read numbers its fields and its name by it
}

// fieldReads read the field $f, and some the field $g or the name $k.
var fieldReads = []string{
	`{$f}`,
	`{$f|$g}`,
	`{$f where length 1}`,
	`{$f where length 1 to 2}`,
	`{$f where not 'a'}`,
	`{$f where not 'a' else 'z'}`,
	`{$f where not containing 'a'}`,
	`{$f as $k}{$k}`,
	`{$f as $k}{$k}{$k}`,
	`{$f as $k}{$g where not $k else 'z'}`,
	`{$f where length 1 as $k}{$k}`,
}

// tableReads read a category of poolTables, and some bind the name $k.
var tableReads = []string{
	`{/letters}`,
	`{/letters unique 2 as $k}{$k[1]}{$k[2]}`,
	`{/plain}`,
	`{/plain.code}`,
	`{/plain where length 6}`,
	`{/plain as $k}{$k.name}{$k.code}`,
	`{/lettered}`,
	`{/foreign}`,
	`{/cells}`,
	`{/cells.code}`,
	`{/cells as $k}{$k}{$k.code}`,
	`{/unread}`,
	`{/twice}`,
	`{/weighed}`,
	`{/weighed.code}`,
	`{/weighed as $k}{$k}`,
	`{/idle}`,
	`{/idle.code}`,
	`{/idle as $k}{$k}`,
	`{/picked[Beta].code}`,
	`{/self}`,
	`{/either}`,
}

func (g *poolGrammar) pick(of ...string) string { return of[g.rng.IntN(len(of))] }

// read is the tokens of one read, and the fields it reads, each spelled as `,"name":value`.
func (g *poolGrammar) read(depth int) (tokens, fields string) {
	g.names++
	n := strconv.Itoa(g.names)
	shape := g.pick(tableReads...)
	if g.rng.IntN(2) == 0 {
		shape = g.pick(fieldReads...)
	}
	for _, field := range []string{"f", "g"} {
		if strings.Contains(shape, "$"+field) {
			fields += `,"` + field + n + `":` + g.list(depth)
		}
	}
	return strings.NewReplacer("$f", "f"+n, "$g", "g"+n, "$k", "k"+n).Replace(shape), fields
}

// list is a list of one to five items, the first of them unweighted, so that one can be drawn.
func (g *poolGrammar) list(depth int) string {
	items := []string{g.value(depth)}
	for range g.rng.IntN(3) {
		items = append(items, `{"format":`+g.text()+`,"weight":`+g.pick("0", "1", "3")+`}`, g.value(depth))
	}
	return "[" + strings.Join(items[:1+g.rng.IntN(len(items))], ",") + "]"
}

// value is a list's item: a text, one of tableReads, or above depth 0 a template.
func (g *poolGrammar) value(depth int) string {
	switch n := g.rng.IntN(6); {
	case n == 0 && depth > 0:
		return g.template(depth - 1)
	case n == 1:
		g.names++
		return `"` + strings.ReplaceAll(g.pick(tableReads...), "$k", "k"+strconv.Itoa(g.names)) + `"`
	}
	return g.text()
}

// text is one of a few short texts, so that two paths often print one text.
func (g *poolGrammar) text() string { return g.pick(`"a"`, `"b"`, `"ab"`, `"ba"`, `"c"`) }

// template is a template of one or two reads. One template in three carries a repeat.
func (g *poolGrammar) template(depth int) string {
	format, fields := g.read(depth)
	if g.rng.IntN(2) == 0 {
		tokens, more := g.read(depth)
		format, fields = format+g.pick("", "-")+tokens, fields+more
	}
	repeat := g.pick("", "", "", "", "", "", `,"repeat":0`, `,"repeat":1`, `,"repeat":2,"separator":"+"`)
	return `{"format":"` + format + `"` + fields + repeat + `}`
}

// csvRows is the lines of a csv run after its header.
func csvRows(out string) []string {
	lines := strings.Split(out, "\n")
	return lines[1 : len(lines)-1]
}

// rowSet is the different lines of a csv run after its header.
func rowSet(out string) map[string]bool {
	set := map[string]bool{}
	for _, row := range csvRows(out) {
		set[row] = true
	}
	return set
}

// poolCounted is the refusal of a unique run of too many rows, with the count it names.
var poolCounted = regexp.MustCompile(`prints (at most )?(\d+) values`)

// checkPool compares column's pool as a unique column with what 5000 seeded draws of it print
// without "unique". It fails where the count is below the values printed. Where the load lists
// the pool, it also fails where a draw prints a value the listing lacks, or the listing holds a
// value no draw printed. It returns how the load took the column: "listed", "counted", "refused"
// where the load cannot count it, or "unloaded" where the grammar wrote a where clause no load
// takes: one over values not fixed at load, or one that no value passes.
func checkPool(t *testing.T, dir, column string) string {
	t.Helper()
	var draws strings.Builder
	if err := newGenerator(t, dir, WithSeed(7)).Write(&draws, uniqueColumn(column, 5000)); err != nil {
		if !strings.Contains(err.Error(), "where clause") {
			t.Errorf("%s: %v, want it to load, or a where clause refused", column, err)
		}
		return "unloaded"
	}
	printed := rowSet(draws.String())
	unique := strings.TrimSuffix(column, "}") + `,"unique":true}`
	err := newGenerator(t, dir).Write(io.Discard, uniqueColumn(unique, 1<<22))
	m := poolCounted.FindStringSubmatch(fmt.Sprint(err))
	if m == nil {
		if !strings.Contains(fmt.Sprint(err), "the load cannot count") {
			t.Errorf("%s: a unique run of %d rows: %v, want a refusal that names the count or says the load cannot count", column, 1<<22, err)
		}
		return "refused"
	}
	count, _ := strconv.Atoi(m[2])
	if count < len(printed) {
		t.Errorf("%s: counts %d values, and seeded draws print %d", column, count, len(printed))
	}
	if m[1] != "" {
		return "counted"
	}
	wantListed(t, column, rowSet(written(t, newGenerator(t, dir), uniqueColumn(unique, count))), printed)
	return "listed"
}

// wantListed wants listed, every value a unique column deals, to be the values printed.
func wantListed(t *testing.T, column string, listed, printed map[string]bool) {
	t.Helper()
	for row := range listed {
		if !printed[row] {
			t.Errorf("%s: lists %q, which no seeded draw prints", column, row)
		}
	}
	for row := range printed {
		if !listed[row] {
			t.Errorf("%s: a seeded draw prints %q, which the listing lacks", column, row)
		}
	}
}

func TestUniqueColumnCountsAndListsWhatSeededDrawsPrint(t *testing.T) {
	dir := poolTables(t)
	g := &poolGrammar{rng: rand.New(rand.NewPCG(1, 2))}
	took := map[string]int{}
	for range 300 {
		took[checkPool(t, dir, g.template(2))]++
	}
	t.Logf("of 300 columns: %v", took)
	for _, how := range []string{"listed", "counted"} {
		if took[how] < 50 {
			t.Errorf("%d of 300 columns were %s, want at least 50: the grammar no longer reaches that side of the pool", took[how], how)
		}
	}
}
