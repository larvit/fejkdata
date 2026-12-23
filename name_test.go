package fejkdata

import (
	"slices"
	"strings"
	"testing"

	"github.com/larvit/fejkdata/internal/engine/render"
	"github.com/larvit/fejkdata/internal/fejktest"
)

// nameTables is a region table linked to by a municipality table.
func nameTables() map[string]string {
	return map[string]string{
		"region.json":       `{"format":"{name}","rows":"region.tsv","key":"code"}`,
		"region.tsv":        "code\tname\n01\tStockholms län\n12\tSkåne län\n",
		"municipality.json": `{"format":"{name}","rows":"municipality.tsv","key":"code","parent":"region"}`,
		"municipality.tsv":  "code\tname\tregion\n0180\tStockholm\t01\n0184\tSolna\t01\n1280\tMalmö\t12\n1281\tLund\t12\n",
	}
}

var municipalityCode = map[string]string{"Stockholm": "0180", "Solna": "0184", "Malmö": "1280", "Lund": "1281"}

var municipalityRegion = map[string]string{"Stockholm": "Stockholms län", "Solna": "Stockholms län", "Malmö": "Skåne län", "Lund": "Skåne län"}

func TestANameIsOnePickOfEverythingUnderIt(t *testing.T) {
	files := nameTables()
	files["card.json"] = `"{/region as r}{r.name}|{r.municipality.name}|{r.municipality.code}|{r}"`
	f := newGenerator(t, writeFiles(t, files), WithSeed(3))
	fejktest.EachDraw(200, func() string { return fejktest.Fake(t, f, "card") }, func(card string) {
		got := strings.Split(card, "|")
		region, municipality, code, whole := got[0], got[1], got[2], got[3]
		if municipalityCode[municipality] != code || municipalityRegion[municipality] != region || whole != region {
			t.Fatalf("card = %q, want one region, and one municipality inside it", got)
		}
	})
}

func TestANameReadWholeAgreesWithItsPaths(t *testing.T) {
	dir := writeData(t, map[string]string{
		"person": `{"format":"{first} {last}","first":["Ada","Bo","Cy"],"last":["Byron","Ek","Lind"]}`,
		"card":   `"{/person as p}{p}|{p.last}|{p.first}"`,
	})
	f := newGenerator(t, dir, WithSeed(5))
	fejktest.EachDraw(200, func() string { return fejktest.Fake(t, f, "card") }, func(card string) {
		got := strings.Split(card, "|")
		if got[0] != got[2]+" "+got[1] {
			t.Fatalf("card = %q, want the whole person to match its parts", got)
		}
	})
}

func TestANameKeepsWhatItsPathsAddress(t *testing.T) {
	dir := writeData(t, map[string]string{
		"word": `{"format":"{w}-{w}","w":["a","b","c","d","e","f","g","h"]}`,
		"card": `"{/word as n}{n}|{n}"`,
	})
	f := newGenerator(t, dir, WithSeed(7))
	differ := false
	fejktest.EachDraw(100, func() string { return fejktest.Fake(t, f, "card") }, func(card string) {
		got := strings.Split(card, "|")
		if got[0] != got[1] {
			t.Fatalf("card = %q, want one pick of n", got)
		}
		differ = differ || got[0][0] != got[0][2]
	})
	if !differ {
		t.Fatal("{w}-{w} under a name drew w once in 100 renders, want each {w} a draw of its own")
	}
}

func TestABindingPrintsNothing(t *testing.T) {
	dir := writeData(t, map[string]string{
		"word": `["a","b"]`,
		"card": `"<{/word as w}>{w}{w}"`,
	})
	f := newGenerator(t, dir, WithSeed(1))
	if got := fejktest.Fake(t, f, "card"); got != "<>aa" && got != "<>bb" {
		t.Fatalf("card = %q, want the binding to print nothing", got)
	}
}

func TestSiblingFieldsAndColumnsReadOneName(t *testing.T) {
	dir := writeData(t, map[string]string{
		"person": `{"format":"{first} {last}","first":["Ada","Bo","Cy"],"last":["Byron","Ek","Lind"]}`,
		"row":    `{"format":"{first} {last}","first":"{/person as p}{p.first}","last":"{p.last}","whole":"{p}"}`,
	})
	f := newGenerator(t, dir, WithSeed(9))
	eachRecordOf(t, f, "row", 100, func(r *Record) {
		c := r.Columns()
		if c[2].Value != c[0].Value+" "+c[1].Value {
			t.Fatalf("columns = %v, want one person across them", c)
		}
		if got := strings.Fields(fejktest.Fake(t, f, "row")); len(got) != 2 {
			t.Fatalf("row = %q, want a first and a last name", got)
		}
	})
}

func TestAFieldReadsTheNameItsCategoryBinds(t *testing.T) {
	dir := writeData(t, map[string]string{
		"person": `{"format":"{first} {last}","first":"Ada","last":"Byron"}`,
		"row":    `{"format":"{first}","first":"{/person as p}{p.first}","last":"{p.last}"}`,
	})
	f := newGenerator(t, dir, WithSeed(1))
	if got := fejktest.Fake(t, f, "row.last"); got != "Byron" {
		t.Fatalf("row.last = %q, want Byron", got)
	}
}

func eachWordOf(s string, check func(w string)) {
	for _, w := range strings.Fields(s) {
		check(w)
	}
}

func TestANameInsideARepeatPicksEachIteration(t *testing.T) {
	dir := writeData(t, map[string]string{
		"word": `["a","b","c","d","e","f","g","h"]`,
		"line": `{"format":"{each}","each":{"format":"{/word as w}{w}{w}","repeat":40,"separator":" "}}`,
	})
	f := newGenerator(t, dir, WithSeed(11))
	seen := map[string]bool{}
	eachWordOf(fejktest.Fake(t, f, "line"), func(pair string) {
		if pair[0] != pair[1] {
			t.Fatalf("pair %q, want one pick per iteration", pair)
		}
		seen[pair] = true
	})
	if len(seen) < 2 {
		t.Fatalf("pairs %v, want each iteration to pick anew", seen)
	}
}

func TestANameOutsideARepeatKeepsItsPick(t *testing.T) {
	dir := writeData(t, map[string]string{
		"word": `["a","b","c","d","e","f","g","h"]`,
		"line": `{"format":"{/word as w}{each}","each":{"format":"{w}","repeat":40,"separator":" "}}`,
	})
	f := newGenerator(t, dir, WithSeed(13))
	line := fejktest.Fake(t, f, "line")
	got := strings.Fields(line)
	eachWordOf(line, func(w string) {
		if w != got[0] {
			t.Fatalf("line = %q, want one pick on every line", got)
		}
	})
}

func TestTwoRendersPickTwice(t *testing.T) {
	dir := writeData(t, map[string]string{
		"word": `["a","b","c","d","e","f","g","h"]`,
		"one":  `"{/word as w}{w}{w}"`,
		"two":  `"{/one}{/one}{/one}{/one}{/one}{/one}"`,
	})
	f := newGenerator(t, dir, WithSeed(17))
	got := fejktest.Fake(t, f, "two")
	if strings.Count(got, got[:1]) == len(got) || got[0] != got[1] {
		t.Fatalf("two = %q, want each bare reference to its own pick", got)
	}
}

func TestANameInAnInlineTemplate(t *testing.T) {
	dir := writeData(t, map[string]string{
		"person": `{"format":"{first} {last}","first":["Ada","Bo","Cy"],"last":["Byron","Ek","Lind"]}`,
	})
	f := newGenerator(t, dir, WithSeed(19))
	fejktest.EachDraw(50, func() string { return fejktest.FakeTemplate(t, f, "{/person as p}{p}|{p.first} {p.last}") }, func(card string) {
		got := strings.Split(card, "|")
		if got[0] != got[1] {
			t.Fatalf("template = %q, want one person", got)
		}
	})
}

func TestAChoiceItemKeepsTheNamesItBinds(t *testing.T) {
	f, n, apart := emptyGenerator(1), compiled(t, `{"format":"{x}|{x}","x":[{"format":"{v as w}{w}{w}","v":["a","b"]},"c"]}`), false
	fejktest.EachDraw(100, func() string { return render.Once(f.drawState, n) }, func(got string) {
		halves := strings.Split(got, "|")
		if i := slices.IndexFunc(halves, func(h string) bool { return h != "aa" && h != "bb" && h != "c" }); i >= 0 {
			t.Fatalf("render %q holds %q, want each draw of the item to read one pick twice", got, halves[i])
		}
		apart = apart || halves[0] != "c" && halves[1] != "c" && halves[0] != halves[1]
	})
	if !apart {
		t.Error("100 renders of {x}|{x} never drew two different halves, want a pick per draw of the item")
	}
}

func withJSONOnBareNames(files map[string]string) map[string]string {
	out := map[string]string{}
	for name, body := range files {
		if !strings.Contains(name, ".") {
			name += ".json"
		}
		out[name] = body
	}
	return out
}

func TestNameErrors(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"bound twice", map[string]string{"word": `["a","b"]`, "card": `{"format":"{x}{y}","x":"{/word as w}{w}","y":"{/word as w}"}`},
			`name "w" is bound twice outside any repeat`},
		{"bound inside a repeat written first", map[string]string{"word": `["a","b"]`, "card": `{"format":"{a}{z}","a":{"format":"{/word as w}{w}","repeat":2},"z":"{/word as w}{w}"}`},
			`name "w" is bound outside this repeat too`},
		{"bound twice in one repeat", map[string]string{"word": `["a","b"]`, "card": `{"format":"{x}","x":{"format":"{/word as n}{/word as n}{n}","repeat":2}}`},
			`name "n" is bound twice in one repeat`},
		{"bound in a choice's item", map[string]string{"word": `["a","b"]`, "card": `{"format":"{x}{w}","x":["{/word as w}","b"]}`},
			`name "w" is bound at field "x", inside an item of a choice, which a read outside that item cannot see`},
		{"bound outside the repeat too", map[string]string{"word": `["a","b"]`, "card": `{"format":"{/word as w}{x}","x":{"format":"{/word as w}{w}","repeat":2}}`},
			`name "w" is bound outside this repeat too`},
		{"a field too", map[string]string{"word": `["a","b"]`, "card": `{"format":"{/word as w}{w}","w":"x"}`},
			`name "w" is a field of the root template too`},
		{"an option", map[string]string{"word": `["a","b"]`, "card": `"{/word as format}{format}"`},
			`"format" is an option and can never be a name`},
		{"the old option name", map[string]string{"word": `["a","b"]`, "card": `"{/word as let}{let}"`},
			`"let" was the option now named hidden and can never be a name`},
		{"no reference or field", map[string]string{"card": `{"format":"{word as w}{w}{w}","words":["a","b"]}`},
			`no field "word"; a binding names a field, or a reference`},
		{"read once through a path that does not resolve", map[string]string{"word": `{"format":"{w}","w":["a","b"]}`, "card": `"{/word as a}{a.zz}"`},
			`no field "zz"`},
		{"read once through a field path that does not resolve", map[string]string{"card": `{"format":"{place as p}{p.zz}","place":{"format":"{x}","x":["a","b"]}}`},
			`no field "zz"`},
		{"a field and a path into it in one alternation, the path read from the pick and the field drawing it afresh", map[string]string{"cat": `{"format":"{w|w.x}","w":{"format":"{x}","x":["a","b"]}}`, "card": `"{/cat as n}{n} {n.w}"`},
			"{w.x}"},
		{"one field read in two alternations", map[string]string{"cat": `{"format":"{w|v}{w|v}","w":["a","b"],"v":["c","d"]}`, "card": `"{/cat as n}{n} {n.w}"`},
			`renders field "w" twice`},
		{"a misspelt name", map[string]string{"word": `["a","b"]`, "card": `"{/word as p}{p}{p}{pp}"`},
			`no field or name "pp"; the names bound here are "p"`},
		{"a misspelt name among names bound out of order", map[string]string{"word": `["a","b"]`, "card": `"{/word as z}{/word as p}{z}{p}{pp}"`},
			`no field or name "pp"; the names bound here are "p", "z"`},
		{"read outside a repeat in the root choice", map[string]string{"word": `["a","b"]`, "card": `[{"format":"{/word as p}{p}{p}","repeat":2},"{p}"]`},
			`name "p" is bound at an item of the root choice, inside a repeat`},
		{"an empty name", map[string]string{"word": `["a","b"]`, "card": `"{/word as }"`},
			"a binding names nothing"},
		{"rendered twice where a path reads it", map[string]string{"word": `{"format":"{w}-{w}","w":["a","b"]}`, "card": `"{/word as n}{n}|{n.w}"`},
			`{n} renders field "w" twice`},
		{"rendered twice below where a path reads it", map[string]string{"word": `{"format":"{w}","w":{"format":"{a}-{a}","a":["x","y"]}}`, "card": `"{/word as n}{n}|{n.w.a}"`},
			`{n} renders field "a" twice, so {n.w.a}`},
		{"a binding in a cell", map[string]string{"word": `["a","b"]`, "t.json": `{"format":"{k}","rows":"t.tsv","key":"k"}`, "t.tsv": "k\tc\nx\t{/word as w}{w}{w}\ny\tz\n"},
			"a table binds no name"},
		{"in a category's name", map[string]string{"a as b": `"x"`},
			`contains " as "`},
		{"in a folder's name", map[string]string{"a as b/c": `"x"`},
			`contains " as "`},
		{"in a column's name", map[string]string{"t.json": `{"format":"{k}","rows":"t.tsv","key":"k"}`, "t.tsv": "k\ta as b\nx\t1\ny\t2\n"},
			`contains " as "`},
		{"read outside the repeat binding it", map[string]string{"word": `["a","b"]`, "card": `{"format":"{x}{w}","x":{"format":"{/word as w}{w}","repeat":2}}`},
			`no field "w"; name "w" is bound at field "x", inside a repeat`},
		{"padded", map[string]string{"word": `["a","b"]`, "card": `"{/word as  w}{w}"`},
			`write {/word as w}`},
		{"selector after a name", map[string]string{"region.json": nameTables()["region.json"], "region.tsv": nameTables()["region.tsv"], "municipality.json": nameTables()["municipality.json"], "municipality.tsv": nameTables()["municipality.tsv"], "card": `"{/region as r}{r.name} {r.municipality[0180].name}"`},
			`read the row without the name, {/region.municipality[0180].name}`},
		{"in a table's format", map[string]string{"word": `["a","b"]`, "t.json": `{"format":"{/word as w}{w}","rows":"t.tsv","key":"k"}`, "t.tsv": "k\nx\ny\n"},
			"a table binds no name"},
		{"in a field's name", map[string]string{"card": `{"format":"{a as b}","a as b":"x"}`},
			`contains " as "`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := New(WithSeed(1), onTestDay, WithDataPath(writeFiles(t, withJSONOnBareNames(c.files))))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("New() = %v, want an error holding %q", err, c.want)
			}
		})
	}
}

func TestAPathThroughAChoiceOfReferencesNamesTheReferenceAndTheFix(t *testing.T) {
	dir := writeData(t, map[string]string{
		"who/de": `{ "format": "{name}", "name": "Hans", "country": "DE" }`,
		"who/se": `{ "format": "{name}", "name": "Sven", "country": "SE" }`,
		"card":   `{ "format": "{w as l}{l.country}", "w": ["{/who.de}", "{/who.se}"] }`,
	})
	_, err := New(WithSeed(1), onTestDay, WithDataPath(dir))
	if err == nil {
		t.Fatal("New loaded a path through a choice of references")
	}
	for _, want := range []string{"{/who.de}", "is a reference", `a field "country"`, `a table with a column "country"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v, want it to hold %q", err, want)
		}
	}
	if strings.Contains(err.Error(), "no variant") {
		t.Errorf("err = %v, want no claim that no category carries the field", err)
	}
}

func TestAPathOfTwoStepsThroughAChoiceOfReferencesNamesNoField(t *testing.T) {
	dir := writeData(t, map[string]string{
		"who/de": `{ "format": "{name}", "name": "Hans", "home": { "format": "{city}", "city": "Bonn" } }`,
		"who/se": `{ "format": "{name}", "name": "Sven", "home": { "format": "{city}", "city": "Umea" } }`,
		"card":   `{ "format": "{w as l}{l.home.city}", "w": ["{/who.de}", "{/who.se}"] }`,
	})
	_, err := New(WithSeed(1), onTestDay, WithDataPath(dir))
	if err == nil {
		t.Fatal("New loaded a path of two steps through a choice of references")
	}
	for _, want := range []string{"{/who.de}", "is a reference", "a field that holds the value", "a table with a column that holds it"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v, want it to hold %q", err, want)
		}
	}
	if strings.Contains(err.Error(), `"home"`) {
		t.Errorf("err = %v, want no field or column named home, which a reference or a cell there would not let the path step through", err)
	}
}

func TestANameReadTwiceInOneAlternationOrInARepeatLoads(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
	}{
		{"one arm read twice in an alternation", map[string]string{"cat": `{"format":"{w|w}","w":["a","b"]}`, "card": `"{/cat as n}{n} {n.w}"`}},
		{"read in a repeat", map[string]string{"nm.json": `{"format":"{first}","rows":"nm.tsv"}`, "nm.tsv": "first\tlast\nAda\tByron\nBo\tEk\n", "person": `{"format":"{first} {last}","first":"{/nm.first}","last":"{/nm.last}"}`, "card": `{"format":"{/person as p}{each}","each":{"format":"{p.first}","repeat":2}}`}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := New(WithSeed(1), onTestDay, WithDataPath(writeFiles(t, withJSONOnBareNames(c.files)))); err != nil {
				t.Fatalf("New() = %v, want it to load", err)
			}
		})
	}
}

func TestANameBindsAReferenceFromItsFolder(t *testing.T) {
	dir := writeData(t, map[string]string{
		"sv/word": `["a","b","c","d","e","f","g","h"]`,
		"sv/card": `"{.word as w}{w}{w}"`,
	})
	f := newGenerator(t, dir, WithSeed(23))
	fejktest.EachDraw(50, func() string { return fejktest.Fake(t, f, "sv.card") }, func(got string) {
		if got[0] != got[1] {
			t.Fatalf("sv.card = %q, want one pick", got)
		}
	})
}

func TestANameBindsAReferencePath(t *testing.T) {
	dir := writeData(t, map[string]string{
		"person": `{"format":"{first}","first":["Ada","Bo","Cy","Di"]}`,
		"card":   `"{/person.first as f}{f}|{f}"`,
	})
	f := newGenerator(t, dir, WithSeed(29))
	fejktest.EachDraw(50, func() string { return fejktest.Fake(t, f, "card") }, func(card string) {
		got := strings.Split(card, "|")
		if got[0] != got[1] {
			t.Fatalf("card = %q, want one pick", got)
		}
	})
}

type namedPerson struct {
	First string `fake:"{/person as p}{p.first}"`
	Whole string `fake:"{p}"`
}

func eachNamedPerson(t *testing.T, f *Generator, n int, check func(p namedPerson)) {
	t.Helper()
	for i := 0; i < n; i++ {
		var p namedPerson
		if err := f.FakeStruct(&p); err != nil {
			t.Fatal(err)
		}
		check(p)
	}
}

func TestStructTagsReadOneName(t *testing.T) {
	dir := writeData(t, map[string]string{
		"person": `{"format":"{first} {last}","first":["Ada","Bo","Cy"],"last":["Byron","Ek","Lind"]}`,
	})
	f := newGenerator(t, dir, WithSeed(31))
	eachNamedPerson(t, f, 50, func(p namedPerson) {
		if !strings.HasPrefix(p.Whole, p.First+" ") {
			t.Fatalf("struct = %+v, want one person", p)
		}
	})
}

func TestANameEnteredPastItsCategoryAgreesWithItsWhole(t *testing.T) {
	dir := writeData(t, map[string]string{
		"given":  `["Ada","Bo","Cy","Di","Ed","Flo"]`,
		"person": `{"format":"{/given as g}{g}","first":"{g}"}`,
		"card":   `"{/person as p}{p}|{p.first}"`,
	})
	f := newGenerator(t, dir, WithSeed(37))
	fejktest.EachDraw(100, func() string { return fejktest.Fake(t, f, "card") }, func(card string) {
		got := strings.Split(card, "|")
		if got[0] != got[1] {
			t.Fatalf("card = %q, want {p} and {p.first} to read one pick of g", got)
		}
	})
}

func TestANameKeepsItsPickInARepeatReachedByPath(t *testing.T) {
	dir := writeData(t, map[string]string{
		"word": `["a","b","c","d","e","f","g","h"]`,
		"line": `{"format":"{/word as w}{each}","each":{"format":"{w}","repeat":40,"separator":" "}}`,
		"far":  `"{/line.each}"`,
	})
	f := newGenerator(t, dir, WithSeed(41))
	for _, path := range []string{"line.each", "far"} {
		t.Run(path, func(t *testing.T) {
			line := fejktest.Fake(t, f, path)
			got := strings.Fields(line)
			eachWordOf(line, func(w string) {
				if w != got[0] {
					t.Fatalf("%s = %q, want one pick on every line", path, got)
				}
			})
		})
	}
}

func TestAHeldPathReadsTheNameItsFieldReads(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"person.json": `{"format":"{first} {last}","rows":"person.tsv"}`,
		"person.tsv":  "first\tlast\nAda\tByron\nBo\tEk\nCy\tLind\n",
		"cat.json":    `{"format":"{/person as n}{field}","field":{"format":"{n.first} {x.y}","x":{"format":"{y}","y":"{n.last}"}}}`,
	})
	f := newGenerator(t, dir, WithSeed(43))
	people := map[string]bool{"Ada Byron": true, "Bo Ek": true, "Cy Lind": true}
	fejktest.EachDraw(100, func() string { return fejktest.Fake(t, f, "cat.field") }, func(got string) {
		if !people[got] {
			t.Fatalf("cat.field = %q, want one person read through n", got)
		}
	})
}

func TestANameIsATransformOperand(t *testing.T) {
	dir := writeData(t, map[string]string{
		"person": `{"format":"{first}","first":["Åsa","Bo","Cy"]}`,
		"card":   `"{/person as p}{p.first} <{lowercase(ascii(p.first))}>"`,
	})
	f := newGenerator(t, dir, WithSeed(47))
	want := map[string]bool{"Åsa <asa>": true, "Bo <bo>": true, "Cy <cy>": true}
	fejktest.EachDraw(50, func() string { return fejktest.Fake(t, f, "card") }, func(got string) {
		if !want[got] {
			t.Fatalf("card = %q, want the operand to read the pick", got)
		}
	})
}

func TestOneRenderReadsOneNameAcrossNestedTemplates(t *testing.T) {
	dir := writeData(t, map[string]string{
		"word":  `["a","b","c","d","e","f","g","h"]`,
		"other": `{"format":"{x}","x":["1","2"]}`,
		"cat":   `{"format":"{/word as w}{a}","a":{"format":"{w}|{b}","b":"{w}{/other.x}"}}`,
	})
	f := newGenerator(t, dir, WithSeed(59))
	fejktest.EachDraw(50, func() string { return fejktest.Fake(t, f, "cat.a") }, func(got string) {
		if got[0] != got[2] {
			t.Fatalf("cat.a = %q, want one pick of w in both templates", got)
		}
	})
}

func TestAFieldBindingReadInsideItsFieldIsRefused(t *testing.T) {
	f := newGenerator(t, writeData(t, map[string]string{"r": `"R"`}))
	for src, want := range map[string]string{
		`{"format":"{x as n}{n}{n}","x":"{n}"}`:                          `name "n" is read inside "x", the field bound to it`,
		`{"format":"{/r as k}{k}{x as n}{n}{n}","x":"{n}"}`:              `name "n" is read inside "x", the field bound to it`,
		`{"format":"{x as n}{n.a}{n.a}","x":{"format":"{a}","a":"{n}"}}`: `name "n" is read inside "x", the field bound to it`,
		`{"format":"{x as n}{y as m}{n}{n}{m}{m}","x":"{m}","y":"{n}"}`:  "cycle",
	} {
		t.Run(src, func(t *testing.T) {
			if _, _, err := f.NewTemplate(src); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("NewTemplate(%s) = %v, want it refused naming %s", src, err, want)
			}
		})
	}
}

// companyLike binds its choice to a name of its own, as sv_SE.company does, so that legal reads the
// wording's word from the pick the format prints.
const companyLike = `{"format":"{registered as r}{r}","legal":"{r.legal}","registered":[{"format":"A","legal":"a"},{"format":"B","legal":"b"},{"format":"C","legal":"c"},{"format":"D","legal":"d"}]}`

func TestAReadOfAFieldItsCategoryReadsThroughANameIsRefused(t *testing.T) {
	for label, c := range map[string]struct {
		files map[string]string
		want  []string
	}{
		"beside the name read whole": {map[string]string{"co": companyLike, "card": `"{/co as c}{c} / {c.registered}"`},
			[]string{"{c}", `"registered"`, `"r"`, "{c.registered}", "{/co.registered}"}},
		"written before the name read whole": {map[string]string{"co": companyLike, "card": `"{/co as c}{c.registered} / {c}"`},
			[]string{"{c}", "{c.registered}", "{/co.registered}"}},
		"beside another field reading that name": {map[string]string{"co": companyLike, "card": `"{/co as c}{c.registered} ({c.legal})"`},
			[]string{"{c.legal}", "{c.registered}", "{/co.registered}"}},
		"a path below the field": {map[string]string{"co": companyLike, "card": `"{/co as c}{c} ({c.registered.legal})"`},
			[]string{"{c}", "{c.registered.legal}", "{/co.registered.legal}"}},
		"as a transform's operand": {map[string]string{"co": companyLike, "card": `"{/co as c}{c} {uppercase(c.registered)}"`},
			[]string{"{c}", "{c.registered}"}},
		"across a record's columns": {map[string]string{"co": companyLike, "card": `{"columns":{"a":"{/co as c}{c}","b":"{c.registered}"}}`},
			[]string{"{c}", "{c.registered}"}},
		"the name read in a field the format reads": {map[string]string{"co": `{"format":"{registered as r}{x}","x":"{r}","registered":["A","B"]}`, "card": `"{/co as c}{c} {c.registered}"`},
			[]string{"{c}", "{c.registered}"}},
		"a binding of a path into the field": {map[string]string{"co": `{"format":"{a.b as r}{r}","a":{"format":"{b}","b":["x","y"]}}`, "card": `"{/co as c}{c} {c.a}"`},
			[]string{"{c}", `"a.b"`, "{c.a}", "{/co.a}"}},
		"a field further down": {map[string]string{"co": `{"format":"{sub}","sub":{"format":"{x as q}{q}","x":["a","b"]}}`, "card": `"{/co as c}{c} {c.sub.x}"`},
			[]string{"{c}", `"x"`, "{c.sub.x}", "{/co.sub.x}"}},
		"a field of a choice's item": {map[string]string{"co": `{"format":"{v}","v":[{"format":"{x as q}{q}","x":["a","b"]},{"format":"z","x":"y"}]}`, "card": `"{/co as c}{c.v} {c.v.x}"`},
			[]string{"{c.v}", "{c.v.x}", "{/co.v.x}"}},
		"through a name bound to a field": {map[string]string{"card": `{"format":"{place as p}{p}|{p.x}","place":{"format":"{x as q}{q}","x":["a","b"]}}`},
			[]string{"{p}", `"x"`, "{p.x}", "{place.x}"}},
	} {
		t.Run(label, func(t *testing.T) {
			_, err := New(WithSeed(1), onTestDay, WithDataPath(writeData(t, c.files)))
			refusedNamingEach(t, err, c.want)
		})
	}
}

func TestReadsOfACategoryReadingAFieldThroughANameThatAgreeLoad(t *testing.T) {
	const draws = 100
	word := map[string]string{"A": "a", "B": "b", "C": "c", "D": "d"}
	for label, read := range map[string]string{
		"the name read whole and another field": `"{/co as c}{c}|{c.legal}"`,
		"the field and a path below it":         `"{/co as c}{c.registered}|{c.registered.legal}"`,
	} {
		t.Run(label, func(t *testing.T) {
			f := newGenerator(t, writeData(t, map[string]string{"co": companyLike, "card": read}), WithSeed(7))
			fejktest.EachDraw(draws, func() string { return fejktest.Fake(t, f, "card") }, func(card string) {
				got := strings.Split(card, "|")
				if word[got[0]] != got[1] {
					t.Fatalf("card = %q, want both reads from one pick", got)
				}
			})
		})
	}
}

func TestReadsOfACategoryReadingAFieldThroughANameThatShareNoPickLoad(t *testing.T) {
	const draws = 100
	for label, c := range map[string]struct{ co, card, wantHolds string }{
		"the field read alone":             {companyLike, `"{/co as c}{c.registered}"`, "ABCD"},
		"the field read twice":             {companyLike, `"{/co as c}{c.registered}{c.registered}"`, "ABCD"},
		"the field read with no name":      {companyLike, `"{/co.registered}"`, "ABCD"},
		"no name beside the name":          {companyLike, `"{/co as c}{/co.registered}{c}"`, "ABCD"},
		"a whole read that skips the name": {`{"format":"x{registered as r}","legal":"{r.legal}","registered":[{"format":"A","legal":"a"},{"format":"B","legal":"b"}]}`, `"{/co as c}{c}{c.registered}"`, "xAB"},
	} {
		t.Run(label, func(t *testing.T) {
			f := newGenerator(t, writeData(t, map[string]string{"co": c.co, "card": c.card}), WithSeed(7))
			fejktest.EachDraw(draws, func() string { return fejktest.Fake(t, f, "card") }, func(got string) {
				if rest := []rune(strings.TrimLeft(got, c.wantHolds)); len(rest) > 0 {
					t.Fatalf("card holds %q, want only letters of %q", rest[0], c.wantHolds)
				}
			})
		})
	}
}

func nameReadAloneData(t *testing.T) *Generator {
	t.Helper()
	dir := writeData(t, map[string]string{
		"src": `{"columns":{"score":[null,{"format":"{int(1,9)}","datatype":"integer"}],"code":["1","2"]}}`,
		"row": `{"columns":{"a":"{/src.score as s}{s}","b":"{s}","c":"{/src as r}{r.score}","d":"{r.code}"}}`,
	})
	return newGenerator(t, dir, WithSeed(3))
}

func TestANameReadAloneIsTheRecordColumnItReads(t *testing.T) {
	f := nameReadAloneData(t)
	nulls := 0
	eachRecordOf(t, f, "row", 100, func(r *Record) {
		c := r.Columns()
		if c[0].DataType != DataTypeInteger || c[2].DataType != DataTypeInteger || c[0].Value != c[1].Value || c[0].Null != c[1].Null {
			t.Fatalf("%s: want a, b and c integer columns of src.score, a and b one pick", r.JSON())
		}
		if c[0].Null {
			nulls++
		}
	})
	if nulls == 0 || nulls == 100 {
		t.Errorf("a was null %d times in 100 records, want both outcomes", nulls)
	}
}

func TestANameReadAloneIsAcceptedAsAnInlineRecordColumn(t *testing.T) {
	f := nameReadAloneData(t)
	if _, _, err := f.NewRecordTemplate(`{"columns":{"a":"{/src.score as s}{s}","b":"{s}"}}`); err != nil {
		t.Errorf("NewRecordTemplate = %v, want a name-read column accepted inline", err)
	}
}

func TestAFieldBindingReadOutsideWhatItBindsLoads(t *testing.T) {
	if _, _, err := emptyGenerator(1).NewTemplate(`{"format":"{x.y as n}{n}{n}{x}","x":{"format":"{z}","y":["a","b"],"z":"{n}"}}`); err != nil {
		t.Errorf("NewTemplate = %v, want a read of n from x.z, outside x.y, accepted", err)
	}
}

func TestANameReadBeforeItsBinderKeepsOnePick(t *testing.T) {
	dir := writeData(t, map[string]string{
		"person": `{"format":"{first} {last}","first":["Ada","Bo","Cy"],"last":["Byron","Ek","Lind"]}`,
		"row":    `{"format":"{a}|{b}","a":"{p}","b":"{/person as p}{p.first} {p.last}"}`,
	})
	f := newGenerator(t, dir, WithSeed(2))
	fejktest.EachDraw(100, func() string { return fejktest.Fake(t, f, "row") }, func(got string) {
		if a, b, _ := strings.Cut(got, "|"); a != b {
			t.Fatalf("a = %q, b = %q, want one pick of p", a, b)
		}
	})
}

func TestARowThroughANameHintsAPathThatLoads(t *testing.T) {
	f := newGenerator(t, writeFiles(t, nameTables()), WithSeed(1))
	for tmpl, hint := range map[string]string{"{/region as r}{r[01]}": "{/region[01]}", "{/region as r}{r[01].municipality}": "{/region[01].municipality}"} {
		t.Run(tmpl, func(t *testing.T) {
			if _, _, err := f.NewTemplate(tmpl); err == nil || !strings.Contains(err.Error(), "read the row without the name, "+hint+",") {
				t.Errorf("NewTemplate(%s) = %v, want the hint %s", tmpl, err, hint)
			}
			if _, _, err := f.NewTemplate(hint); err != nil {
				t.Errorf("NewTemplate(%s), the hint, = %v", hint, err)
			}
		})
	}
}

func TestAFieldBoundNameSelectingARowIsRefused(t *testing.T) {
	files := nameTables()
	files["card.json"] = `{"format":"{x as r}{r[01]}","x":"{/region}"}`
	want := `a path through name "r" may not select a row; bind the row to a name of its own`
	if _, err := New(WithSeed(1), onTestDay, WithDataPath(writeFiles(t, files))); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("New(a field-bound name selecting a row) = %v, want %s", err, want)
	}
}

// Each template prints two reads of one pick either side of a "|", and a read the pick doesn't keep
// would draw its half afresh.
func TestANamesPickKeepsTheReadsOfWhatItRenders(t *testing.T) {
	for name, src := range map[string]string{
		"a read two templates under the name":          `{"format":"{home as h}{h.addr.no}|{h}","home":{"format":"{addr}","addr":{"format":"{no}","no":["1","2","3","4","5","6","7","8"]}}}`,
		"a read in a template the name's choice holds": `{"format":"{v as n}{n}|{n.a}","v":[{"format":"{a}","a":["p","q","r","s"]},{"format":"{a}","a":["P","Q","R","S"]}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			f := newGenerator(t, writeData(t, map[string]string{"x": src}), WithSeed(1))
			for i := 0; i < 100; i++ {
				v := fejktest.Fake(t, f, "x")
				if left, right, _ := strings.Cut(v, "|"); left == "" || left != right {
					t.Fatalf("Fake(x) = %q, want both halves one draw", v)
				}
			}
		})
	}
}
