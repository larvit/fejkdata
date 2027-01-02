package fejkdata

import (
	"errors"
	"io"
	"os"
	"path/filepath"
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
		"a length that reads a name counts the values past its other end":                 {`{n as k}{w where length 2 to k}`, `,"n":["3"],"w":["a","bb","ccc"]`, 2},
		"a fallback counts as one more":                                                   {`{v as t}{w where not t else 'none'}`, `,"v":["cat","dog"],"w":["cat","emu","bird"]`, 4},
		"a clause that leaves out more names than its span holds":                         {`{v as t}{v as u}{w where length 3 and not t and not u else 'none'}`, `,"v":["cat","dog"],"w":["a","bb","cat"]`, 2},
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
			pool, rows := c.want*90000, 1<<22
			var out strings.Builder
			_, err := newGenerator(t, dir).Write(&out, uniqueColumn(besideALargePool(c.read, c.fields), rows))
			wantRefusal(t, err, `"n"`, " "+strconv.Itoa(pool)+" ", strconv.Itoa(rows))
			if out.Len() != 0 {
				t.Errorf("wrote %d bytes before the refusal, want nothing", out.Len())
			}
			if _, err := newGenerator(t, dir).Write(&out, uniqueColumn(besideALargePool(c.read, c.fields), 1)); err != nil {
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
		if _, err := newGenerator(t, dir).Write(&out, uniqueColumn(`{"format":"`+read+`","unique":true}`, 2)); err != nil {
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
		if _, err := newGenerator(t, dir, WithSeed(seed)).Write(&out, uniqueColumn(`{"format":"{/mixed}","unique":true}`, 2)); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		rows := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")[1:]
		slices.Sort(rows)
		if !slices.Equal(rows, []string{"Alfa-11", "Beta-21"}) {
			t.Fatalf("seed %d wrote %q, want Alfa-11 and Beta-21, the two values the table prints", seed, rows)
		}
	}
	var out strings.Builder
	_, err := newGenerator(t, dir).Write(&out, uniqueColumn(`{"format":"{/mixed}","unique":true}`, 3))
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

// TestUniqueColumnRefusesATableFormatThatCallsBesideItsRow reads tables whose format holds, beside a
// column of its row, a call that is no transform of it: one that draws from a range, and one that
// rewords the column. The load can't count either.
func TestUniqueColumnRefusesATableFormatThatCallsBesideItsRow(t *testing.T) {
	dir := writeData(t, map[string]string{
		"called":   `{"rows":"t.tsv","format":"{name}{int(1,9)}"}`,
		"reworded": `{"rows":"t.tsv","format":"{reword(name,/letters)}"}`,
		"letters":  `["x","y"]`,
	})
	if err := os.WriteFile(filepath.Join(dir, "t.tsv"), []byte("name\tcode\nAlfa\t1\nBeta\t2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, column := range []string{`{"format":"{/called}"}`, `{"format":"{/reworded}"}`} {
		if how := checkPool(t, dir, column); how != "refused" {
			t.Errorf("%s: the load %s the column, want it refused", column, how)
		}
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
	if _, err := newGenerator(t, dir).Write(&out, uniqueColumn(`{"format":"{/lettered}","unique":true}`, 12)); err != nil {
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
		if _, err := newGenerator(t, dir, WithSeed(seed)).Write(&out, template); err != nil {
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

// TestUniqueColumnDealsFiveRowsOfAWhereClauseThatReadsAName reads eight texts, which a name's read
// never leaves out, so each draw prints one of them and never the fallback. In the case over
// weighted texts, one text has eight times the others' weight, and any four texts still hold less
// than three quarters of the draws.
func TestUniqueColumnDealsFiveRowsOfAWhereClauseThatReadsAName(t *testing.T) {
	letters := `["a","b","c","d","e","f","g","h"]`
	for name, column := range map[string]string{
		"a name left out":           `{"format":"{v as k}{w where not k}","v":["x","y"],"w":` + letters + `,"unique":true}`,
		"a name's part left out":    `{"format":"{v as k}{w where not containing k}","v":["x","y"],"w":` + letters + `,"unique":true}`,
		"a length read from a name": `{"format":"{v as k}{w where length 1 to k}","v":["8","9"],"w":["a","bb","ccc","dddd","eeeee","ffffff","ggggggg","hhhhhhhh"],"unique":true}`,
		"a length's lower end read from a name, over weighted texts": `{"format":"{v as k}{w where length k to 8}","v":["1"],"w":[{"format":"a","weight":8},"bb","ccc","dddd","eeeee","ffffff","ggggggg","hhhhhhhh"],"unique":true}`,
	} {
		t.Run(name, func(t *testing.T) {
			rows := rowsWritten(t, 1, uniqueColumn(column, 5))
			if len(rows) != 5 {
				t.Fatalf("wrote %d rows, want 5", len(rows))
			}
			wantAllDifferent(t, rows)
		})
	}
}

// TestUniqueColumnWeighsAFallbackByWhetherTheNamesCanLeaveOutEveryText reads a where clause that
// leaves out a name's text, with a fallback. One name can't leave out three texts, so the fallback
// never prints, and a run of two rows is dealt. It can leave out a text the clause holds three
// copies of, so the fallback may print in every draw, and a run of three rows is refused before
// its first row: the column prints that text or the fallback.
func TestUniqueColumnWeighsAFallbackByWhetherTheNamesCanLeaveOutEveryText(t *testing.T) {
	rows := rowsWritten(t, 1, uniqueColumn(`{"format":"{v as k}{w where not k else 'none'}","v":["x","y"],"w":["a","b","c"],"unique":true}`, 2))
	if len(rows) != 2 {
		t.Fatalf("wrote %d rows, want 2", len(rows))
	}
	wantAllDifferent(t, rows)
	var out strings.Builder
	_, err := emptyGenerator(1).Write(&out, uniqueColumn(`{"format":"{v as k}{w where not k else 'none'}","v":["a","b"],"w":["a","a","a"],"unique":true}`, 3))
	wantRefusal(t, err, `"n"`, "3 rows")
	if out.Len() != 0 {
		t.Errorf("wrote %q before the refusal, want nothing", out.String())
	}
}

// TestUniqueColumnRefusesTwoRowsOfTheOnlyRowUnderASelectedRow reads the one area under zone Y, and
// the one spot under area A3. Each read prints one value, so a run of two rows is refused before
// its first row.
func TestUniqueColumnRefusesTwoRowsOfTheOnlyRowUnderASelectedRow(t *testing.T) {
	dir := oddsTables(t)
	for _, read := range []string{`{/zone[Y].area}`, `{/zone.area[A3].spot}`} {
		t.Run(read, func(t *testing.T) {
			var out strings.Builder
			_, err := newGenerator(t, dir).Write(&out, uniqueColumn(`{"format":"`+read+`","unique":true}`, 2))
			wantRefusal(t, err, `"n"`, "a run takes at most 1,", "2 rows")
			if out.Len() != 0 {
				t.Errorf("wrote %q before the refusal, want nothing", out.String())
			}
		})
	}
}

// TestUniqueColumnDealsTwoRowsOfADrawnRowsParentRowsParentRow steps up twice from two farms, each
// in a shire and a land of its own, so a draw prints either land half the time.
func TestUniqueColumnDealsTwoRowsOfADrawnRowsParentRowsParentRow(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"land.json":  `{"rows":"land.tsv","format":"{code}","key":"code"}`,
		"land.tsv":   "code\nY\nZ\n",
		"shire.json": `{"rows":"shire.tsv","format":"{code}","key":"code","parent":"land"}`,
		"shire.tsv":  "code\tland\nA\tY\nB\tZ\n",
		"farm.json":  `{"rows":"farm.tsv","format":"{name}","parent":"shire"}`,
		"farm.tsv":   "name\tshire\nS\tA\nT\tB\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var out strings.Builder
	if _, err := newGenerator(t, dir, WithSeed(7)).Write(&out, uniqueColumn(`{"format":"{/farm..shire..land.code}","unique":true}`, 2)); err != nil {
		t.Fatal(err)
	}
	if got := rowSet(out.String()); !got["Y"] || !got["Z"] {
		t.Errorf("printed %q, want Y and Z once each", out.String())
	}
}

// TestUniqueColumnWeighsTheReadsAfterAnAlternativeBesideTheNameItReads reads, after an
// alternative reading a name, fields whose where clause reads that name too. The load counts them
// after the name's read, as a bound, and not as they count beside the alternatives reading none.
func TestUniqueColumnWeighsTheReadsAfterAnAlternativeBesideTheNameItReads(t *testing.T) {
	g := newGenerator(t, writeFiles(t, map[string]string{
		"names.json": `{"format":"{/pair as k}","whole":"{k}","other":"{/word where not containing k}"}`,
		"pair.json":  `{"format":"{a}","a":["0","1","2","3","4","5","6","7","8","9"]}`,
		"word.json":  `["a0","b1","c2","d3","e4","f5","g6","h7","i8","j9"]`,
		"mixed.json": `{"rows":"mixed.tsv","format":"{name|/names.whole}{name|/names.other}{name|/names.other}"}`,
		"mixed.tsv":  "name\nx\n",
	}), WithSeed(7))
	_, err := g.Write(io.Discard, uniqueColumn(`{"format":"{/mixed}","unique":true}`, 1<<20))
	if want := "of which a run takes at most 43,"; !errors.Is(err, ErrTooManyRows) || !strings.Contains(err.Error(), want) {
		t.Errorf("got %v, want a refusal %q", err, want)
	}
}
