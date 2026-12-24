package fejkdata

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
)

// textsDrawn is every text that draws of column print, without its "unique".
func textsDrawn(t *testing.T, f *Generator, column string) map[string]bool {
	t.Helper()
	template, _, err := f.NewTemplate(strings.Replace(column, `,"unique":true`, "", 1))
	if err != nil {
		t.Fatal(err)
	}
	texts := map[string]bool{}
	for range 5000 {
		text, err := template.Fake()
		if err != nil {
			t.Fatal(err)
		}
		texts[text] = true
	}
	return texts
}

func TestUniqueColumnOfOnePartIsCountedByTheTextsItPrints(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"street.json": `{"format":"{name}","rows":"street.tsv","key":"id"}`,
		"upper.json":  `{"format":"{uppercase(name)}","rows":"street.tsv","key":"id"}`,
		"either.json": `{"format":"{name|/spare}","rows":"street.tsv","key":"id"}`,
		"spare.json":  `["Main","Fir"]`,
		"street.tsv":  "id\tname\n1\tMain\n2\tMain\n3\tMain\n4\tOak\n5\tElm\n6\tAsh\n7\tAsh\n8\tMAIN\n",
	})
	for name, column := range map[string]string{
		"a table's column":                 `{"format":"{/street.name where length 3 to 4}","unique":true}`,
		"text around a table's column":     `{"format":"at {/street.name where length 3 to 4}!","unique":true}`,
		"a filter that leaves some out":    `{"format":"{/street.name where length 3}","unique":true}`,
		"a transform of listed values":     `{"format":"{uppercase(w)}","w":["a","A","b","B","c"],"unique":true}`,
		"a transform inside another":       `{"format":"{slugify(lowercase(w))}","w":["A b","a-b","c","C!","d"],"unique":true}`,
		"two items of a choice, one text":  `{"format":"{w where length 1}","w":["a","b",{"format":"{v}","v":["a","c"]}],"unique":true}`,
		"beside a part of one value":       `{"format":"{w}{v where length 1}-{w}","v":["a","a","b","cc"],"w":"x","unique":true}`,
		"a transform of such parts":        `{"format":"{uppercase(p)}","p":{"format":"{v}{w}","v":["a","A","b"],"w":"x"},"unique":true}`,
		"a name of one value, read twice":  `{"format":"{uppercase(p)}","p":{"format":"{v as k}{k}{w}{k}","v":["x"],"w":["a","A","b"]},"unique":true}`,
		"a part that is always null":       `{"format":"{uppercase(p)}","p":{"format":"{v}{w}","v":[null],"w":["a","A","b"]},"unique":true}`,
		"a table that transforms a column": `{"format":"{/upper}","unique":true}`,
		"a table of a column or a field":   `{"format":"{uppercase(/either)}","unique":true}`,
		"items alike once put together":    `{"format":"{uppercase(p)}","p":[{"format":"a{k}{v}b{k}","v":["1","2"],"k":"x"},"AX1BX","ax2","ax2bx"],"unique":true}`,
		"a null item and an empty one":     `{"format":"{v}","v":[{"format":"{n}","n":null},"","b"],"unique":true}`,
		"a filter with a fallback":         `{"format":"{w where length 1 else 'a'}","w":["a","b","cc"],"unique":true}`,
	} {
		t.Run(name, func(t *testing.T) {
			f := newGenerator(t, dir)
			want := len(textsDrawn(t, f, column))
			var out strings.Builder
			warnings, err := f.Write(&out, uniqueColumn(column, 100))
			wantRefusal(t, err, fmt.Sprintf("at most %d values", want), "100 rows")
			if out.Len() != 0 || len(warnings) != 0 {
				t.Errorf("wrote %q and warned %q, want neither", out.String(), warnings)
			}
		})
	}
}

func TestUniqueColumnBesideASeqInAChoiceIsNoPartOfOneText(t *testing.T) {
	column := `{"format":"{uppercase(p)}","p":{"format":"{s}{v}","s":["{seq()}","a"],"v":["a","A"]},"unique":true}`
	wantAllDifferent(t, rowsWritten(t, 1, uniqueColumn(column, 3)))
}

func TestUniqueColumnWeighsEachTextOfAFallback(t *testing.T) {
	for name, c := range map[string]struct{ w, fallback, want string }{
		"of several texts": {`["a1","a2","a3","a4","a5","a6","a7","a8"]`, `["none","nil","no","nay"]`, "at most 12 values, of which a run takes at most 9"},
		"of joined parts":  {`["a","b","c","d"]`, `{"format":"{x}{y}","x":["c","d"],"y":["e","f"]}`, "at most 8 values"},
	} {
		t.Run(name, func(t *testing.T) {
			column := `{"format":"{v as t}{f as e}{w where not containing t else e}","v":["a","b"],"w":` + c.w + `,"f":` + c.fallback + `,"unique":true}`
			_, err := emptyGenerator(1).Write(io.Discard, uniqueColumn(column, 100))
			wantRefusal(t, err, c.want, "100 rows")
		})
	}
}

func TestUniqueColumnWeighsATextByEachWayToDrawIt(t *testing.T) {
	column := `{"format":"{uppercase(w)}","w":["a","A","a","A","b","c","d"],"unique":true}`
	wantAllDifferent(t, rowsWritten(t, 1, uniqueColumn(column, 3)))
	var out strings.Builder
	wantRefusal(t, onlyError(emptyGenerator(1).Write(&out, uniqueColumn(column, 4))), "at most 4 values", "takes at most 3", "4 rows")
}

// joined is a column of two drawn parts, which its where clause keeps from being dealt.
const joined = `{"format":"{v where length 1 to 2}{w}","v":["a","aa","b"],"w":["a","aa","b"],"unique":true}`

func TestARunWarnsAboutEachUniqueColumnThatJoinsDrawnParts(t *testing.T) {
	for name, c := range map[string]struct {
		column string
		warns  bool
	}{
		"two parts":                       {joined, true},
		"a transform of two parts":        {`{"format":"{uppercase(p)}","p":{"format":"{v}{w}","v":["a","aa"],"w":["a","aa"]},"unique":true}`, true},
		"an item that joins two parts":    {`{"format":"{uppercase(p)}","p":["x",{"format":"{v}{w}","v":["a","aa"],"w":["a","aa"]}],"unique":true}`, true},
		"parts dealt":                     {`{"format":"{v}{w}","v":["a","aa"],"w":["a","aa"],"unique":true}`, false},
		"parts beside a seq":              {`{"format":"{v}{w}{seq()}","v":["a","aa"],"w":["a","aa"],"unique":true}`, false},
		"a part that holds a seq":         {`{"format":"{p}{w}","p":{"format":"{v}{seq()}","v":["a","aa"]},"w":["a","aa"],"unique":true}`, false},
		"one part in text":                {`{"format":"<{v where length 1}>","v":["a","b"],"unique":true}`, false},
		"one part and a part of one text": {`{"format":"{v where length 1}{w}","v":["a","b"],"w":"x","unique":true}`, false},
		"parts without unique":            {strings.Replace(joined, `,"unique":true`, "", 1), false},
	} {
		t.Run(name, func(t *testing.T) {
			warnings, err := emptyGenerator(1).Write(io.Discard, uniqueColumn(c.column, 1))
			if err != nil {
				t.Fatal(err)
			}
			if !c.warns {
				if len(warnings) != 0 {
					t.Errorf("warned %q, want no warning", warnings)
				}
				return
			}
			wantWarnings(t, warnings, `fejkdata: column "n" is unique`)
		})
	}
}

// wantWarnings checks that warnings opens one with each of starts, in order, and holds no more.
func wantWarnings(t *testing.T, warnings []string, starts ...string) {
	t.Helper()
	if !slices.EqualFunc(warnings, starts, strings.HasPrefix) {
		t.Errorf("warned %q, want a warning opening with each of %q", warnings, starts)
	}
}

func TestARunWarnsAboutAColumnThatJoinsTwoReadsOfOneName(t *testing.T) {
	column := `{"format":"{p as k}{k.a}{k.b}","p":[{"format":"{a}","a":["a","aa","aaa"],"b":["a","aa","aaa"]},{"format":"{b}","a":["b","c"],"b":["d","e"]}],"unique":true}`
	warnings, err := emptyGenerator(1).Write(io.Discard, uniqueColumn(column, 2))
	if err != nil {
		t.Fatal(err)
	}
	wantWarnings(t, warnings, `fejkdata: column "n" is unique and joins several drawn parts`)
}

func TestARunWarnsAboutAColumnThatJoinsTheParentsCellWithADrawnPart(t *testing.T) {
	item := `{"format":"{/dataset.p.id}-{v}","v":["b","c","d","e","f"]}`
	warnings, err := emptyGenerator(1).WriteEach(`{"output":"csv","dataset":{"p":{"columns":{"id":{"format":"{v}","v":["P","Q"],"unique":true}},"repeat":2},"c":{"columns":{"n":{"format":"{w}","w":[`+item+`,`+item+`],"unique":true}},"per":"p","repeat":2}}}`, func(string) (io.Writer, error) { return io.Discard, nil })
	if err != nil {
		t.Fatal(err)
	}
	wantWarnings(t, warnings, `fejkdata: c: column "n" is unique and joins several drawn parts`)
}

func TestUniqueColumnCountsTheEqualItemsOfAChoiceOnceBesideAJoinedOne(t *testing.T) {
	column := `{"format":"{w}{e where length 0}","e":"","w":["a","a",{"format":"{x}{y}","x":["b","bb"],"y":["b","bb"]}],"unique":true}`
	_, err := emptyGenerator(1).Write(io.Discard, uniqueColumn(column, 50))
	wantRefusal(t, err, "at most 5 values", "50 rows")
}

func TestARunDoesNotWarnAboutTheParentsCellBesideAPartOfOneText(t *testing.T) {
	warnings, err := emptyGenerator(1).WriteEach(`{"output":"csv","dataset":{"p":{"columns":{"id":{"format":"{v}","v":["P","Q"],"unique":true}},"repeat":2},"c":{"columns":{"n":{"format":"{/dataset.p.id}{w}","w":["x","x"],"unique":true}},"per":"p","repeat":1}}}`, func(string) (io.Writer, error) { return io.Discard, nil })
	if err != nil {
		t.Fatal(err)
	}
	wantWarnings(t, warnings)
}

func TestARunThatStopsAsAChildLoadsStillWarns(t *testing.T) {
	parent := `{"format":"{w where length 1 to 2}{v}","w":["a","aa","aaa"],"v":["a","aa"],"unique":true}`
	dataset := `{"output":"csv","dataset":{"p":{"columns":{"n":` + parent + `},"repeat":4},"c":{"columns":{"m":"{/dataset.p.n}"}}}}`
	for name, run := range map[string]func() ([]string, error){
		"WriteEach": func() ([]string, error) {
			return emptyGenerator(1).WriteEach(dataset, func(string) (io.Writer, error) { return io.Discard, nil })
		},
		"FakeRun": func() ([]string, error) {
			files := map[string]string{"p.json": `{"columns":{"n":` + parent + `}}`, "c.json": `{"columns":{"m":"{/dataset.p.n}"}}`}
			return FakeRun([]Emit{{Template: "p", Count: 4}, {Template: "c", Count: 1}}, func(Emit, func() (*Record, error)) error { return nil }, WithDataPath(writeFiles(t, files)), WithSeed(1), onTestDay)
		},
	} {
		t.Run(name, func(t *testing.T) {
			warnings, err := run()
			wantRefusal(t, err, "row 4")
			wantWarnings(t, warnings, `fejkdata: p: column "n" is unique`)
		})
	}
}

// Joining the fixed texts of twice the reads one by one would copy four times the bytes.
func TestUniqueColumnJoinsTheFixedTextsBesideAPartOnce(t *testing.T) {
	load := func(reads int) float64 {
		return weighedBytes(t, `{"format":"`+strings.Repeat("{w}", reads)+`{v where length 2 to 3}","w":"`+strings.Repeat("x", 4096)+`","v":`+wordList("a", 100)+`,"unique":true}`)
	}
	if few, many := load(256), load(512); many > 2.5*few {
		t.Errorf("weighing beside 512 fixed reads allocated %.0f bytes, and beside 256 %.0f; want at most 2.5 times as many", many, few)
	}
}

func TestARunWarnsAboutNoColumnWhosePartsButOneWeighAsOneText(t *testing.T) {
	column := `{"format":"{v where length 1}{w}","v":["a","b","c","d","e"],"w":["x","x"],"unique":true}`
	warnings, err := emptyGenerator(1).Write(io.Discard, uniqueColumn(column, 2))
	if err != nil {
		t.Fatal(err)
	}
	wantWarnings(t, warnings)
}

func TestUniqueColumnWeighsTheListedItemsOfAChoiceByTextBesideOneItCannotList(t *testing.T) {
	equal := strings.Repeat(`"a",`, 400)
	for name, c := range map[string]string{
		"a read of the parent row": `"{/dataset.p.id}"`,
		"a draw beside a seq":      `{"format":"{v}-{seq()}","v":["x","y"]}`,
	} {
		t.Run(name, func(t *testing.T) {
			column := `{"format":"{w}","w":[` + equal + c + `],"unique":true}`
			_, _, err := writeEach(t, nil, `{"output":"csv","dataset":{"p":{"columns":{"id":"{seq()}"},"repeat":2},"c":{"columns":{"k":"{/dataset.p.id}","n":`+column+`},"per":"p","repeat":20}}}`)
			wantRefusal(t, err, "at most 1", "likeliest value")
		})
	}
}

func TestARunWarnsAboutEveryJoinedColumnAtOnce(t *testing.T) {
	warnings, err := emptyGenerator(1).Write(io.Discard, `{"columns":{"z":`+joined+`,"a":`+joined+`},"output":"csv"}`)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(warnings)
	wantWarnings(t, warnings, `fejkdata: column "a"`, `fejkdata: column "z"`)
}

func TestEveryCallTakingATemplateReturnsItsWarnings(t *testing.T) {
	record := `{"columns":{"n":` + joined + `},"output":"csv"}`
	dataset := `{"dataset":{"a.b":{"columns":{"n":` + joined + `}}},"output":"csv"}`
	for name, c := range map[string]struct {
		call func(*Generator) ([]string, error)
		want string
	}{
		"NewTemplate":        {func(f *Generator) ([]string, error) { _, w, err := f.NewTemplate(record); return w, err }, `fejkdata: column "n"`},
		"FakeTemplate":       {func(f *Generator) ([]string, error) { _, w, err := f.FakeTemplate(record); return w, err }, `fejkdata: column "n"`},
		"FakeRecordTemplate": {func(f *Generator) ([]string, error) { _, w, err := f.FakeRecordTemplate(record); return w, err }, `fejkdata: column "n"`},
		"Write":              {func(f *Generator) ([]string, error) { return f.Write(io.Discard, record) }, `fejkdata: column "n"`},
		"FakeRows":           {func(f *Generator) ([]string, error) { _, w, err := f.FakeRows(record); return w, err }, `fejkdata: column "n"`},
		"WriteEach": {func(f *Generator) ([]string, error) {
			return f.WriteEach(dataset, func(string) (io.Writer, error) { return io.Discard, nil })
		}, `fejkdata: a.b: column "n"`},
		"FakeRowsEach": {func(f *Generator) ([]string, error) {
			return f.FakeRowsEach(dataset, func(string, int, func() (*Record, error)) error { return nil })
		}, `fejkdata: a.b: column "n"`},
	} {
		t.Run(name, func(t *testing.T) {
			warnings, err := c.call(emptyGenerator(1))
			if err != nil {
				t.Fatal(err)
			}
			wantWarnings(t, warnings, c.want)
		})
	}
}

func TestFakeRunWarnsOfEachTemplatesColumnsInItsOrder(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"parent.json": `{"columns":{"n":` + joined + `}}`,
		"child.json":  `{"columns":{"of":"{/dataset.parent.n}","n":` + joined + `}}`,
		"none.json":   `{"columns":{"n":` + joined + `}}`,
	})
	emits := []Emit{{Template: "child", Count: 1, Per: "parent"}, {Template: "parent", Count: 2}, {Template: "none", Count: 0}}
	warnings, err := FakeRun(emits, func(Emit, func() (*Record, error)) error { return nil }, WithDataPath(dir), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	wantWarnings(t, warnings, `fejkdata: parent: column "n"`, `fejkdata: child: column "n"`, `fejkdata: none: column "n"`)
}

func TestARunThatStopsMidwayReturnsItsWarningsBesideTheError(t *testing.T) {
	column := `{"format":"{v where length 1 to 2}{w}","v":["a","aa","bbb"],"w":["a","aa"],"unique":true}`
	warnings, err := emptyGenerator(1).Write(io.Discard, uniqueColumn(column, 4))
	if !errors.Is(err, ErrTooManyRows) {
		t.Errorf("Write = %v, want the run stopped at its fourth row", err)
	}
	wantWarnings(t, warnings, `fejkdata: column "n"`)
}

// A choice of many items that each read one large category could list its texts once for each item.
func TestUniqueColumnOfMoreTextThanTheLoadListsWarnsAndCostsNoMoreForMoreReads(t *testing.T) {
	var words []string
	for i := range 400 {
		words = append(words, fmt.Sprintf(`"%d%s"`, i, strings.Repeat("x", 5000)))
	}
	g := newGenerator(t, writeFiles(t, map[string]string{"long.json": "[" + strings.Join(words, ",") + "]"}))
	column := func(reads int) string {
		return `{"format":"{uppercase(v)}","v":["{/long}"` + strings.Repeat(`,"{/long}"`, reads-1) + `],"unique":true}`
	}
	warnings, err := g.Write(io.Discard, uniqueColumn(column(100), 2))
	if err != nil {
		t.Fatal(err)
	}
	wantWarnings(t, warnings, `fejkdata: column "n" is unique and prints more text than the load compares`)
	if few, many := weighedBytesOn(t, g, column(100)), weighedBytesOn(t, g, column(200)); many > 1.5*few {
		t.Errorf("200 reads allocate %.0f bytes, and 100 reads %.0f, want at most 1.5 times as many", many, few)
	}
}

func TestUniqueColumnListsTheTextsOfATransformOnce(t *testing.T) {
	load := func(items int) float64 {
		return weighedBytes(t, `{"format":"{uppercase(v)}","v":`+wordList("name", items)+`,"unique":true}`)
	}
	if few, many := load(4000), load(8000); many > 2.5*few {
		t.Errorf("a transform of 8000 texts allocates %.0f bytes, and one of 4000 texts %.0f, want at most 2.5 times as many", many, few)
	}
}
