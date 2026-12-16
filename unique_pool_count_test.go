package fejkdata

import (
	"errors"
	"fmt"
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

func TestUniqueColumnCountsEachKindOfReadBesideALargePool(t *testing.T) {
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
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for name, c := range map[string]struct {
		read, fields string
		want         int
	}{
		"an item of weight 0 is left out":                     {`{w}`, `,"w":["x","y",{"format":"z","weight":0}]`, 2},
		"a length counts the values between its ends":         {`{w where length 2}`, `,"w":["a","b","cc","ddd"]`, 1},
		"a length that reads a name counts every value":       {`{n as k}{w where length 2 to k}`, `,"n":["3"],"w":["a","bb","ccc"]`, 3},
		"a fallback counts as one more":                       {`{v as t}{w where not t else 'none'}`, `,"v":["cat","dog"],"w":["cat","emu","bird"]`, 4},
		"a read of a name counts its values":                  {`{v as t}{t}`, `,"v":["cat","dog"]`, 2},
		"a not clause drops a value":                          {`{w where not 'cat'}`, `,"w":["cat","emu","bird"]`, 2},
		"a table whose format reads its columns counts rows":  {`{/plain}`, ``, 3},
		"a table whose format reads a category multiplies":    {`{/lettered}`, ``, 12},
		"a table whose format reads another table multiplies": {`{/foreign}`, ``, 6},
		"a row's template cells multiply":                     {`{/cells}`, ``, 18},
		"a column counts its own template cells only":         {`{/cells.code}`, ``, 6},
		"a table counts only the columns its format reads":    {`{/unread}`, ``, 3},
		"a template cell read twice draws twice":              {`{/twice}`, ``, 17},
		"a table's row of weight 0 is never drawn":            {`{/weighed}`, ``, 2},
		"a column's row of weight 0 is never drawn":           {`{/weighed.code}`, ``, 2},
		"a selector counts a row of weight 0 too":             {`{/picked[Beta].code}`, ``, 5},
		"a format's read of its own table draws another row":  {`{/self}`, ``, 9},
		"a name bound to a unique draw prints a member":       {`{/letters unique 2 as k}{k[1]}`, ``, 4},
		"alternatives add up":                                 {`{v|w}`, `,"v":["a","b"],"w":["x","y","z"]`, 5},
		"a row's alternative columns add up":                  {`{/either}`, ``, 6},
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
	counted := regexp.MustCompile(`prints (?:at most )?(\d+) values`)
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
			rows := strings.Split(strings.TrimSuffix(written(t, newGenerator(t, dir, WithSeed(7)), uniqueColumn(column, 2000)), "\n"), "\n")[1:]
			slices.Sort(rows)
			printed := slices.Compact(rows)
			var out strings.Builder
			err := newGenerator(t, dir).Write(&out, uniqueColumn(strings.TrimSuffix(column, "}")+`,"unique":true}`, 1<<20))
			m := counted.FindStringSubmatch(fmt.Sprint(err))
			if m == nil {
				t.Fatalf("a unique run of %d rows: %v, want a refusal naming the count", 1<<20, err)
			}
			if count, _ := strconv.Atoi(m[1]); count < len(printed) {
				t.Errorf("counts %d values, and a run prints %d: %q", count, len(printed), printed)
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
