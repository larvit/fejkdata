package fejkdata

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/larvit/fejkdata/internal/engine"
	"github.com/larvit/fejkdata/internal/engine/load"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/mistakes"
)

func recordCat(t *testing.T) *Generator {
	t.Helper()
	dir := writeData(t, map[string]string{
		"users": `{
			"format": "{first} {last}",
			"first": ["Ada", "Bo"],
			"last": ["Lovelace", "Ek"]
		}`,
	})
	return newGenerator(t, dir, WithSeed(1))
}

func eachRecordDrawn(n int, draw func() *Record, check func(r *Record)) {
	for i := 0; i < n; i++ {
		check(draw())
	}
}

func someRecordDrawn(n int, draw func() *Record, found func(r *Record) bool) bool {
	for i := 0; i < n; i++ {
		if found(draw()) {
			return true
		}
	}
	return false
}

func recordDraw(t *testing.T, f *Generator, path string) func() *Record {
	t.Helper()
	return func() *Record {
		r, err := f.FakeRecord(path)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
}

func eachRecordOf(t *testing.T, f *Generator, path string, n int, check func(r *Record)) {
	t.Helper()
	eachRecordDrawn(n, recordDraw(t, f, path), check)
}

func someRecordOf(t *testing.T, f *Generator, path string, n int, found func(r *Record) bool) bool {
	t.Helper()
	return someRecordDrawn(n, recordDraw(t, f, path), found)
}

func someDrawWithin(n int, draw func() string, found func(got string) bool) bool {
	for i := 0; i < n; i++ {
		if found(draw()) {
			return true
		}
	}
	return false
}

func columnsByName(r *Record) map[string]Column {
	cols := map[string]Column{}
	for _, c := range r.Columns() {
		cols[c.Name] = c
	}
	return cols
}

func valuesByColumn(r *Record) map[string]string {
	m := map[string]string{}
	for _, c := range r.Columns() {
		m[c.Name] = c.Value
	}
	return m
}

func countNullColumns(nulls map[string]int, cols map[string]Column) {
	for name, c := range cols {
		if c.Null {
			nulls[name]++
		}
	}
}

func TestRecordProjectsFieldsAsColumns(t *testing.T) {
	f := recordCat(t)
	r, err := f.FakeRecord("users")
	if err != nil {
		t.Fatal(err)
	}
	got := r.Columns()
	if len(got) != 2 || got[0].Name != "first" || got[1].Name != "last" {
		t.Fatalf("Record.Columns() = %v, want columns first, last as the template lists them", got)
	}
	if (got[0].Value != "Ada" && got[0].Value != "Bo") || (got[1].Value != "Lovelace" && got[1].Value != "Ek") {
		t.Fatalf("columns = %v, want the field values", got)
	}
}

func TestRecordIsDeterministic(t *testing.T) {
	a, b := recordCat(t), recordCat(t)
	eachRecordOf(t, a, "users", 20, func(x *Record) {
		y, _ := b.FakeRecord("users")
		if x.JSON() != y.JSON() {
			t.Fatalf("same seed diverged: %s != %s", x.JSON(), y.JSON())
		}
	})
}

func TestRecordSkipsReferenceBindings(t *testing.T) {
	dir := writeData(t, map[string]string{
		"name": `{"format": "{first} {last}", "first": "Ada", "last": "Lovelace"}`,
		"user": `{"format": "they are {/name}", "id": "1"}`,
	})
	f := newGenerator(t, dir, WithSeed(1))
	r, err := f.FakeRecord("user")
	if err != nil {
		t.Fatal(err)
	}
	got := r.Columns()
	if len(got) != 1 || got[0].Name != "id" {
		t.Fatalf("Record.Columns() = %v, want only the id column (a {/path} is not a column)", got)
	}
}

func TestRecordErrors(t *testing.T) {
	dir := writeData(t, map[string]string{
		"bare":       `"hello"`,
		"pick":       `["a", "b"]`,
		"group/cat":  `"x"`,
		"onlyhidden": `{"format":"{a}","hidden":{"a":"x"}}`,
	})
	f := newGenerator(t, dir, WithSeed(1))
	for _, c := range []struct {
		path string
		want string
	}{
		{"bare", "has no fields, so no columns"},
		{"onlyhidden", `holds every field in "hidden", which writes no column; render it as a column of one: {"columns":{"onlyhidden":"{/onlyhidden}"}}`},
		{"pick", `names a choice, not a template; a record is a template whose fields are its columns; render it as a column of one: {"columns":{"pick":"{/pick}"}}`},
		{"group", "names a folder"},
		{"nope", "no entry"},
	} {
		t.Run(c.path, func(t *testing.T) {
			if _, err := f.FakeRecord(c.path); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("FakeRecord(%q) = %v, want an error containing %q", c.path, err, c.want)
			}
		})
	}
}

func TestRecordJSON(t *testing.T) {
	f := recordCat(t)
	r, err := f.FakeRecord("users")
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]string
	if err := json.Unmarshal([]byte(r.JSON()), &m); err != nil {
		t.Fatalf("Record.JSON() is not valid JSON: %v\n%s", err, r.JSON())
	}
	if len(m) != 2 || (m["first"] != "Ada" && m["first"] != "Bo") {
		t.Fatalf("Record.JSON() = %s, want two addressable columns", r.JSON())
	}
	for _, f := range r.Columns() {
		t.Run(f.Name, func(t *testing.T) {
			if m[f.Name] != f.Value {
				t.Fatalf("JSON column %q = %q, want %q", f.Name, m[f.Name], f.Value)
			}
		})
	}
}

func TestRecordCSV(t *testing.T) {
	dir := writeData(t, map[string]string{
		"note": `{"format": "{word}, {word}", "word": ["a", "b,c", "d\"e", "f\n"]}`,
	})
	f := newGenerator(t, dir, WithSeed(1))
	seen := map[string]bool{}
	someRecordOf(t, f, "note", 200, func(r *Record) bool {
		if got := r.CSVHeader(); got != "word" {
			t.Fatalf("CSVHeader() = %q, want word", got)
		}
		rec, err := csv.NewReader(strings.NewReader(r.CSVLine() + "\n")).Read()
		if err != nil {
			t.Fatalf("CSVLine() is not valid CSV: %v\n%q", err, r.CSVLine())
		}
		want := r.Columns()[0].Value
		if len(rec) != 1 || rec[0] != want {
			t.Fatalf("CSVLine() = %v, want the field value %q round-tripped", rec, want)
		}
		seen[want] = true
		return len(seen) == 4
	})
	if len(seen) != 4 {
		t.Fatalf("round-tripped %d of the 4 values; the comma, quote and newline shapes must each survive", len(seen))
	}
}

func TestRecordCSVQuotesWhereEncodingCSVQuotes(t *testing.T) {
	for _, c := range []struct{ name, value, want string }{
		{"a backslash and a dot", `\.`, `"\."`},
		{"a leading space", " x", `" x"`},
		{"a leading no-break space", " x", "\" x\""},
		{"a carriage return", "a\rb", "\"a\rb\""},
		{"a leading quote", `"a"b`, `"""a""b"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			value, want := c.value, c.want
			body, _ := json.Marshal(map[string]any{"columns": map[string]string{"v": value}})
			r, err := newGenerator(t, writeData(t, map[string]string{"q": string(body)})).FakeRecord("q")
			if err != nil {
				t.Fatal(err)
			}
			if got := r.CSVLine(); got != want {
				t.Errorf("CSVLine() of %q = %q, want %q, quoted where encoding/csv quotes", value, got, want)
			}
		})
	}
}

func TestRecordCSVEmptyValueStaysARow(t *testing.T) {
	dir := writeData(t, map[string]string{"blank": `{"columns": {"note": ""}}`})
	f := newGenerator(t, dir, WithSeed(1))
	r, err := f.FakeRecord("blank")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(r.CSVHeader() + "\n" + r.CSVLine() + "\n")).ReadAll()
	if err != nil {
		t.Fatalf("csv: %v", err)
	}
	if len(rows) != 2 || len(rows[1]) != 1 || rows[1][0] != "" {
		t.Fatalf("one empty column parsed to %v, want a header and one row of one empty field", rows)
	}
}

func TestRecordTSV(t *testing.T) {
	dir := writeData(t, map[string]string{
		"row": `{"columns":{"age":{"format":"42","datatype":"integer"},"gone":null,"id":"{{x}}","name":"a\tb\r\nc","nick":""}}`,
		"odd": `{"columns":{"x\ny":"1","z\tw":"2"}}`,
	})
	r, err := newGenerator(t, dir, WithSeed(1)).FakeRecord("row")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := r.TSVHeader(), "age\tgone\tid\tname\tnick"; got != want {
		t.Errorf("TSVHeader() = %q, want %q", got, want)
	}
	if got, want := r.TSVLine(), "42\t\t{{x}}\ta b  c\t"; got != want {
		t.Errorf("TSVLine() = %q, want %q: a null column and an empty one an empty cell, braces doubled, a tab, CR or LF a space", got, want)
	}
	odd, err := newGenerator(t, dir, WithSeed(1)).FakeRecord("odd")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := odd.TSVHeader(), "x y\tz w"; got != want {
		t.Errorf("TSVHeader() of names holding a line break and a tab = %q, want %q, one line of two cells", got, want)
	}
}

func TestRecordWritesTypedAndNullColumns(t *testing.T) {
	dir := writeData(t, map[string]string{
		"row": `{"columns":{"age":{"format":"42","datatype":"integer"},"gone":null,"name":"O'Brien","nick":"","paid":{"format":"true","datatype":"boolean"},"price":{"format":"19.99","datatype":"number"}}}`,
	})
	r, err := newGenerator(t, dir, WithSeed(1)).FakeRecord("row")
	if err != nil {
		t.Fatal(err)
	}
	want := []Column{
		{Name: "age", DataType: DataTypeInteger, Value: "42"},
		{Name: "gone", Null: true},
		{Name: "name", Value: "O'Brien"},
		{Name: "nick"},
		{Name: "paid", DataType: DataTypeBoolean, Value: "true"},
		{Name: "price", DataType: DataTypeNumber, Value: "19.99"},
	}
	if got := r.Columns(); !reflect.DeepEqual(got, want) {
		t.Errorf("Columns() = %+v, want %+v", got, want)
	}
	if got, want := r.JSON(), `{"age":42,"gone":null,"name":"O'Brien","nick":"","paid":true,"price":19.99}`; got != want {
		t.Errorf("JSON() = %s, want %s", got, want)
	}
	if got, want := r.SQLInsert("t"), `INSERT INTO "t" ("age", "gone", "name", "nick", "paid", "price") VALUES (42, NULL, 'O''Brien', '', true, 19.99);`; got != want {
		t.Errorf("SQLInsert() = %s, want %s", got, want)
	}
	if got, want := r.CSVLine(), `42,,O'Brien,"",true,19.99`; got != want {
		t.Errorf("CSVLine() = %s, want %s: null an unquoted empty field, an empty string quoted", got, want)
	}
	if got := DataTypeNumber.String(); got != "number" {
		t.Errorf("DataTypeNumber.String() = %q, want the data's spelling", got)
	}
	lone, err := newGenerator(t, writeData(t, map[string]string{"gone": `{"columns":{"note":null}}`})).FakeRecord("gone")
	if err != nil {
		t.Fatal(err)
	}
	if got := lone.CSVLine(); got != "" {
		t.Errorf("a lone null column wrote CSVLine() = %q, want the blank line PostgreSQL's COPY reads as null", got)
	}
}

func TestRecordColumnsReadingOneReferenceLoad(t *testing.T) {
	cat := `{"format":"{a}","a":[{"format":"A={b}","b":"1"},{"format":"A={b}","b":"2"}]}`
	mid := `"{/cat.a}"`
	for _, row := range []string{
		`{"columns":{"whole":"{/cat.a}","inner":{"format":"{/cat.a.b}","repeat":2,"separator":"-"}}}`,
		`{"columns":{"whole":"{/cat.a}","inner":"{/cat.a.b}"}}`,
		`{"columns":{"whole":"{/cat.a}","inner":{"format":"{/cat.a.b} {x}","x":"1"}}}`,
		`{"columns":{"whole":"{/cat.a}","inner":[{"format":"{/cat.a.b} {x}","x":"1"},{"format":"{/cat.a.b}! {x}","x":"2"}]}}`,
		`{"columns":{"whole":"{uppercase(/cat.a)}","inner":"{/cat.a.b}"}}`,
		`{"columns":{"whole":"{/cat}","inner":"{/cat.a.b}"}}`,
		`{"columns":{"whole":"{/mid}","inner":"{/cat.a.b}"}}`,
	} {
		t.Run(row, func(t *testing.T) {
			f := newGenerator(t, writeData(t, map[string]string{"cat": cat, "mid": mid, "row": row}), WithSeed(1))
			if _, err := f.FakeRecord("row"); err != nil {
				t.Errorf("%s: FakeRecord = %v, want it accepted", row, err)
			}
		})
	}
}

func TestRecordColumnReadingItsOwnRecordIsAFreshDraw(t *testing.T) {
	person := `{"format":"{first} {last}","first":["Ada","Bo"],"last":["Lovelace","Ek"],"other":"{/person.first}"}`
	f := newGenerator(t, writeData(t, map[string]string{"person": person}), WithSeed(1))
	apart := someRecordOf(t, f, "person", 50, func(r *Record) bool {
		c := r.Columns()
		return c[0].Value != c[2].Value
	})
	if !apart {
		t.Error("other matched first in 50 records, want a draw of its own")
	}
}

func TestRecordBareReferenceStaysIndependentAsAnOperand(t *testing.T) {
	dir := writeData(t, map[string]string{
		"cur": `[{"format":"{code}","code":"aud"},{"format":"{code}","code":"eur","symbol":"€"}]`,
		"row": `{"columns":{"up":"{uppercase(/cur)}","low":"{lowercase(/cur)}"}}`,
	})
	f := newGenerator(t, dir, WithSeed(1))
	t.Run("record columns", func(t *testing.T) {
		sawMismatch := someRecordOf(t, f, "row", 200, func(r *Record) bool {
			m := valuesByColumn(r)
			return !strings.EqualFold(m["up"], m["low"])
		})
		if !sawMismatch {
			t.Error("two bare-reference operand columns never disagreed; a bare reference draws on its own, as the plain spelling does")
		}
	})
	t.Run("template tokens", func(t *testing.T) {
		sawMismatch := someDrawWithin(200, func() string {
			v, _, err := f.FakeTemplate("{/cur}|{uppercase(/cur)}")
			if err != nil {
				t.Fatal(err)
			}
			return v
		}, func(v string) bool {
			parts := strings.Split(v, "|")
			return !strings.EqualFold(parts[0], parts[1])
		})
		if !sawMismatch {
			t.Error("{/cur}|{uppercase(/cur)} never disagreed in 200 renders; each reference draws on its own")
		}
	})
}

func TestRecordSQLInsert(t *testing.T) {
	dir := writeData(t, map[string]string{
		"person": `{"format": "{last}", "last": "O'Brien"}`,
	})
	f := newGenerator(t, dir, WithSeed(1))
	r, err := f.FakeRecord("person")
	if err != nil {
		t.Fatal(err)
	}
	got := r.SQLInsert("people")
	if got != `INSERT INTO "people" ("last") VALUES ('O''Brien');` {
		t.Fatalf("SQLInsert() = %q, want quoted identifiers and the single quote doubled", got)
	}
}

func TestRecordRejectsFieldDescent(t *testing.T) {
	dir := writeData(t, map[string]string{
		"cat": `{"format":"{sub}","sub":{"format":"{x}","x":"1"}}`,
		"row": `[{"format":"{x}","x":"1"},{"format":"{x}","x":"2","y":"b"}]`,
	})
	f := newGenerator(t, dir, WithSeed(1))
	for _, path := range []string{"cat.sub", "row.x"} {
		t.Run(path, func(t *testing.T) {
			if _, err := f.FakeRecord(path); err == nil || !strings.Contains(err.Error(), "field") {
				t.Errorf("FakeRecord(%q) = %v, want a 'descends into a field' error", path, err)
			}
		})
	}
}

func TestRecordColumnsReadOneName(t *testing.T) {
	dir := writeData(t, map[string]string{
		"currency": `[{"format":"{code}","code":"AUD","symbol":"$"},{"format":"{code}","code":"EUR","symbol":"€","name":"Euro"}]`,
		"price":    `{"format":"{code} {symbol}","code":"{/currency as c}{c.code}","symbol":"{c.symbol}"}`,
	})
	f := newGenerator(t, dir, WithSeed(1))
	symbols := map[string]string{"AUD": "$", "EUR": "€"}
	eachRecordOf(t, f, "price", 100, func(r *Record) {
		m := valuesByColumn(r)
		if symbol, known := symbols[m["code"]]; !known || m["symbol"] != symbol {
			t.Fatalf("record %s, want one currency draw across columns", r.JSON())
		}
		v := fejktest.Fake(t, f, "price")
		if code, symbol, _ := strings.Cut(v, " "); symbol == "" || symbols[code] != symbol {
			t.Fatalf("Fake(price) = %q, want its fields one currency draw, as the record's columns are", v)
		}
	})
}

func notePartyNamesThatDiffer(t *testing.T, differed map[[2]int]bool, view string, names []string) {
	t.Helper()
	if len(names) != 4 {
		t.Fatalf("%s rendered %q, want a host and three guests", view, names)
	}
	for i, name := range names {
		if !onePerson(name) {
			t.Fatalf("%s rendered %q, want each name one person", view, names)
		}
		for j := range names[:i] {
			differed[[2]int{j, i}] = differed[[2]int{j, i}] || names[j] != name
		}
	}
}

func TestRepeatIterationsPickNamesAnew(t *testing.T) {
	dir := writeData(t, map[string]string{
		"party":  `{"format":"{host}: {guests}","guests":{"format":"{/person as p}{p.first} {p.last}","repeat":3,"separator":", "},"host":"{/person as h}{h.first} {h.last}"}`,
		"person": drawPeople,
	})
	f := newGenerator(t, dir, WithSeed(1))
	differed := map[[2]int]bool{}
	eachRecordOf(t, f, "party", 100, func(r *Record) {
		guests, host := r.Columns()[0].Value, r.Columns()[1].Value
		notePartyNamesThatDiffer(t, differed, "FakeRecord", append([]string{host}, strings.Split(guests, ", ")...))
		host, guests, _ = strings.Cut(fejktest.Fake(t, f, "party"), ": ")
		notePartyNamesThatDiffer(t, differed, "Fake", append([]string{host}, strings.Split(guests, ", ")...))
	})
	for pair, ok := range differed {
		t.Run(fmt.Sprint(pair), func(t *testing.T) {
			if !ok {
				t.Errorf("names %v never differed in 200 renders; the host and each repeat iteration are a draw of their own, so four people", pair)
			}
		})
	}
}

func noteNamesDrawnApart(t *testing.T, apart map[string]bool, view, from, to string) {
	t.Helper()
	if !onePerson(from) || !onePerson(to) {
		t.Fatalf("%s drew %q and %q, want each name one person", view, from, to)
	}
	apart[view] = apart[view] || from != to
}

func TestRecordNamesDrawApart(t *testing.T) {
	dir := writeData(t, map[string]string{
		"person":   drawPeople,
		"transfer": `{"format":"{from_first} {from_last} to {to_first} {to_last}","from_first":"{/person as from}{from.first}","from_last":"{from.last}","to_first":"{/person as to}{to.first}","to_last":"{to.last}"}`,
	})
	f := newGenerator(t, dir, WithSeed(1))
	apart := map[string]bool{}
	eachRecordOf(t, f, "transfer", 100, func(r *Record) {
		m := valuesByColumn(r)
		from, to, _ := strings.Cut(fejktest.Fake(t, f, "transfer"), " to ")
		noteNamesDrawnApart(t, apart, "FakeRecord", m["from_first"]+" "+m["from_last"], m["to_first"]+" "+m["to_last"])
		noteNamesDrawnApart(t, apart, "Fake", from, to)
	})
	for _, view := range []string{"FakeRecord", "Fake"} {
		t.Run(view, func(t *testing.T) {
			if !apart[view] {
				t.Errorf("%s: names from and to drew one person in 100 renders, want a pick each", view)
			}
		})
	}
}

func eachRowAndInlineRecordOfOneReference(t *testing.T, check func(r, inline *Record, cols map[string]Column)) {
	t.Helper()
	dir := writeData(t, map[string]string{
		"mid": `{"columns":{"score":"{/src.score}"}}`,
		"row": `{"columns":{"chain":"{/mid.score}","code":{"format":"{/src.code}","datatype":"integer"},"dot":"{.src.score}","label":"n={/src.score}","mixed":[{"format":"{text}","text":"{/src.score}"},"n/a"],"pick":["{/src.score}",{"format":"7","datatype":"integer"}],"same":"{/src.score}","score":"{/src.score}","text":"{/src.code}"}}`,
		"src": `{"columns":{"code":[null,"200","404"],"score":[null,{"format":"{int(1,9)}","datatype":"integer"}]}}`,
	})
	f := newGenerator(t, dir, WithSeed(1))
	inline, _, err := f.NewRecordTemplate(`{"columns":{"score":"{/src.score}"}}`)
	if err != nil {
		t.Fatal(err)
	}
	eachRecordOf(t, f, "row", 200, func(r *Record) { check(r, fejktest.Once(t, inline.Fake), columnsByName(r)) })
}

func isOneDigit(c Column) bool { return len(c.Value) == 1 && c.Value >= "1" && c.Value <= "9" }

func isNullOrOneDigit(c Column) bool { return c.Null != isOneDigit(c) }

func TestRecordColumnOfOneReferenceHasTheDatatypeOfTheColumnItReads(t *testing.T) {
	eachRowAndInlineRecordOfOneReference(t, func(r, _ *Record, cols map[string]Column) {
		if cols["score"].DataType != DataTypeInteger || cols["chain"].DataType != DataTypeInteger || cols["code"].DataType != DataTypeInteger || cols["pick"].DataType != DataTypeInteger || cols["label"].DataType != DataTypeString || cols["mixed"].DataType != DataTypeString || cols["text"].DataType != DataTypeString {
			t.Fatalf("%s: want score, chain, code and pick integer columns, label, mixed and text string ones", r.JSON())
		}
	})
}

func TestRecordColumnOfOneReferenceIsNullOrAValueOfTheColumnItReads(t *testing.T) {
	eachRowAndInlineRecordOfOneReference(t, func(r, _ *Record, cols map[string]Column) {
		if !isNullOrOneDigit(cols["score"]) || !isNullOrOneDigit(cols["same"]) || !isNullOrOneDigit(cols["chain"]) || !isNullOrOneDigit(cols["dot"]) {
			t.Fatalf("%s: want score, same, chain and dot each null or a digit from src.score", r.JSON())
		}
		if code := cols["code"]; code.Null == (code.Value == "200" || code.Value == "404") {
			t.Fatalf("code = %+v, want null or a code from src.code", code)
		}
	})
}

func TestRecordColumnOfSeveralItemsIsALiteralItemOrTheColumnAnItemReads(t *testing.T) {
	eachRowAndInlineRecordOfOneReference(t, func(_, _ *Record, cols map[string]Column) {
		if cols["pick"].Value != "7" && !isNullOrOneDigit(cols["pick"]) || cols["mixed"].Null || cols["mixed"].Value != "n/a" && cols["mixed"].Value != "" && !isOneDigit(cols["mixed"]) {
			t.Fatalf("pick = %+v, mixed = %+v: want pick 7 or a score, mixed n/a or a score's text", cols["pick"], cols["mixed"])
		}
	})
}

func TestRecordColumnOfAReferenceBesideTextIsTheTextOfTheRead(t *testing.T) {
	eachRowAndInlineRecordOfOneReference(t, func(_, _ *Record, cols map[string]Column) {
		if cols["label"].Null || !strings.HasPrefix(cols["label"].Value, "n=") {
			t.Fatalf("label = %+v, want the text of the read, a null as \"\"", cols["label"])
		}
	})
}

func TestRecordColumnOfOneReferenceWritesItsNullAsJSONNull(t *testing.T) {
	eachRowAndInlineRecordOfOneReference(t, func(r, _ *Record, cols map[string]Column) {
		if strings.Contains(r.JSON(), `"score":null`) != cols["score"].Null {
			t.Fatalf("JSON() = %s, want a null score written null", r.JSON())
		}
	})
}

func TestInlineRecordColumnOfOneReferenceIsTheColumnItReads(t *testing.T) {
	eachRowAndInlineRecordOfOneReference(t, func(_, ir *Record, _ map[string]Column) {
		ic, sqlValue := ir.Columns()[0], ir.Columns()[0].Value
		if ic.Null {
			sqlValue = "NULL"
		}
		if ic.DataType != DataTypeInteger || ic.Null == (len(ic.Value) == 1) || ir.SQLInsert("t") != `INSERT INTO "t" ("score") VALUES (`+sqlValue+`);` || ir.CSVLine() != ic.Value {
			t.Fatalf("inline score = %+v written %s and %q, want an integer column, NULL and an empty field or a bare digit", ic, ir.SQLInsert("t"), ir.CSVLine())
		}
	})
}

func TestRecordColumnOfOneReferenceDrawsBothNullAndAValue(t *testing.T) {
	nulls := map[string]int{}
	eachRowAndInlineRecordOfOneReference(t, func(_, ir *Record, cols map[string]Column) {
		countNullColumns(nulls, map[string]Column{"code": cols["code"], "inline": ir.Columns()[0], "score": cols["score"]})
	})
	for _, name := range []string{"code", "inline", "score"} {
		t.Run(name, func(t *testing.T) {
			if n := nulls[name]; n == 0 || n == 200 {
				t.Errorf("%s drew null %d times in 200 records, want both outcomes", name, n)
			}
		})
	}
}

func TestRecordSQLQuotesIdentifiers(t *testing.T) {
	dir := writeData(t, map[string]string{
		"row": `{"columns": {"postal-code": "1", "street-number": "2"}}`,
	})
	f := newGenerator(t, dir, WithSeed(1))
	r, err := f.FakeRecord("row")
	if err != nil {
		t.Fatal(err)
	}
	got := r.SQLInsert("my-table")
	if got != `INSERT INTO "my-table" ("postal-code", "street-number") VALUES ('1', '2');` {
		t.Fatalf("SQLInsert() = %q, want hyphenated identifiers and table quoted", got)
	}
}

const twoColumnRecord = `{"format":"{x} {y}","x":["1","2"],"y":["3","4"]}`

func TestFakeRecordTemplateRendersARecord(t *testing.T) {
	want, _, err := recordCat(t).FakeRecordTemplate(twoColumnRecord)
	if err != nil {
		t.Fatalf("FakeRecordTemplate: %v", err)
	}
	if len(want.Columns()) != 2 {
		t.Fatalf("FakeRecordTemplate columns = %v, want two columns", want.Columns())
	}
}

func TestNewRecordTemplateIsReusable(t *testing.T) {
	reusable, _, err := recordCat(t).NewRecordTemplate(twoColumnRecord)
	if err != nil {
		t.Fatalf("NewRecordTemplate: %v", err)
	}
	eachRecordDrawn(20, fejktest.Drawn(t, reusable.Fake), func(got *Record) {
		if len(got.Columns()) != 2 {
			t.Fatalf("RecordTemplate.Fake() = %v, want two columns", got.Columns())
		}
	})
}

func TestInlineRecordErrors(t *testing.T) {
	f := recordCat(t)
	for _, c := range []struct {
		input string
		want  string
	}{
		{`"hello"`, "has no fields, so no columns"},
		{`["a","b"]`, "a record is a template whose fields are its columns"},
		{`{"format":"{a}-","repeat":3,"separator":"|","a":["x","y"]}`, "carries repeat 3"},
	} {
		t.Run(c.input, func(t *testing.T) {
			if _, _, err := f.FakeRecordTemplate(c.input); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("FakeRecordTemplate(%q) = %v, want an error naming %q", c.input, err, c.want)
			}
		})
	}
}

func TestRecordRejectsATopLevelRepeat(t *testing.T) {
	dir := writeData(t, map[string]string{
		"rep": `{"format":"{a}-","repeat":3,"separator":"|","a":["x","y"]}`,
	})
	f := newGenerator(t, dir, WithSeed(1))
	if _, err := f.FakeRecord("rep"); err == nil || !strings.Contains(err.Error(), "carries repeat 3") {
		t.Errorf("FakeRecord on a repeating template = %v, want an error naming the repeat", err)
	}
	if v, err := f.Fake("rep"); err != nil || v != "x-|x-|x-" {
		t.Errorf("Fake(rep) = %q, %v, want the repeat still composed for the string view", v, err)
	}
}

func TestRecordTemplateRejectsATopLevelRepeat(t *testing.T) {
	f := recordCat(t)
	in := `{"format":"{a}-","repeat":3,"separator":"|","a":["x","y"]}`
	if _, _, err := f.NewRecordTemplate(in); err == nil || !strings.Contains(err.Error(), "carries repeat 3") {
		t.Errorf("NewRecordTemplate on a repeating template = %v, want an error naming the repeat", err)
	}
	if _, _, err := f.NewTemplate(in); err != nil {
		t.Errorf("NewTemplate on the same input = %v, want the string view to still compile", err)
	}
}

// TestRecordOfAChoiceNamesTheWrapper pins the way out of the first command a fixture
// author types: a choice has no columns, and the error names the record that gives it one.
func TestRecordOfAChoiceNamesTheWrapper(t *testing.T) {
	f := shippedGenerator(t, WithSeed(1))
	want := `{"columns":{"personnummer-12":"{/sv_SE.personnummer-12}"}}`
	_, err := f.FakeRecord("sv_SE.personnummer-12")
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("FakeRecord(sv_SE.personnummer-12) = %v, want it to name %s", err, want)
	}
	if !errors.Is(err, ErrNoColumns) {
		t.Errorf("FakeRecord(sv_SE.personnummer-12) = %v, want it to match ErrNoColumns", err)
	}
	if _, _, err := f.FakeRecordTemplate(`{"columns":{"personnummer-12":"{/sv_SE.personnummer-12}"}}`); err != nil {
		t.Fatalf("the named wrapper does not render: %v", err)
	}
}

func checkEachColumnHoldsItsField(t *testing.T, label string, tm *tree.Template) {
	t.Helper()
	for _, c := range tm.Columns() {
		if c.Field() != tm.Fields()[c.Name()] || c.DataType() != load.ColumnDatatype(c.Field(), (*tree.Template).ReadsColumn) {
			t.Errorf("%s: column %q holds field %v of datatype %s, want field %q's", label, c.Name(), c.Field(), c.DataType(), c.Name())
		}
	}
}

func TestEveryRecordCarriesItsShapeOnceLoaded(t *testing.T) {
	t.Parallel()
	f := newShippedWhole(t, WithSeed(1), onTestDay)
	records := 0
	if err := load.EachNode(&f.root, mistakes.Place{}, func(at mistakes.Place, n tree.Node) error {
		tm, isTemplate := n.(*tree.Template)
		if !isTemplate || !tm.IsRecord() || len(tm.Fields()) == 0 {
			return nil
		}
		records++
		if want := len(tm.Fields()) - len(tm.Hiddens()); len(tm.Columns()) != want {
			t.Errorf("%s: %d record columns, want one per field outside hidden, %d", at, len(tm.Columns()), want)
		}
		checkEachColumnHoldsItsField(t, at.String(), tm)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if records == 0 {
		t.Fatal("no shipped record walked")
	}
}

func TestRecordPGCopyEscapesWhatCOPYTextReadsSpecially(t *testing.T) {
	t.Parallel()
	dir := writeData(t, map[string]string{"row": `{"columns":{"age":{"format":"42","datatype":"integer"},"gone":null,"na":"\\N","name":"a\tb\r\nc\\d","nick":""}}`})
	f, err := New(WithDataPath(dir), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	r, err := f.FakeRecord("row")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := r.PGCopyHeader("my table"), `COPY "my table" ("age", "gone", "na", "name", "nick") FROM STDIN;`; got != want {
		t.Errorf("PGCopyHeader = %q, want %q", got, want)
	}
	if got, want := r.PGCopyLine(), `42`+"\t"+`\N`+"\t"+`\\N`+"\t"+`a\tb\r\nc\\d`+"\t"; got != want {
		t.Errorf("PGCopyLine = %q, want %q: a null column \\N, a backslash, tab, CR and LF escaped, an empty string an empty field", got, want)
	}
}

func TestRecordSQLHeaderAndValuesJoinIntoAMultiRowInsert(t *testing.T) {
	t.Parallel()
	dir := writeData(t, map[string]string{"t": `{"columns":{"age":{"format":"42","datatype":"integer"},"name":"O'Brien"}}`})
	f, err := New(WithDataPath(dir), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	r, err := f.FakeRecord("t")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := r.SQLInsertHeader("my table"), `INSERT INTO "my table" ("age", "name") VALUES`; got != want {
		t.Errorf("SQLInsertHeader = %q, want %q", got, want)
	}
	if got, want := r.SQLValues(), `(42, 'O''Brien')`; got != want {
		t.Errorf("SQLValues = %q, want %q", got, want)
	}
}

func TestRecordTargetSplitsAtEachDot(t *testing.T) {
	t.Parallel()
	dir := writeData(t, map[string]string{"t": `{"columns":{"age":{"format":"42","datatype":"integer"}}}`})
	f, err := New(WithDataPath(dir), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	r, err := f.FakeRecord("t")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ got, want string }{
		{r.SQLInsert("auth.users"), `INSERT INTO "auth"."users" ("age") VALUES (42);`},
		{r.SQLInsertHeader("auth.users"), `INSERT INTO "auth"."users" ("age") VALUES`},
		{r.PGCopyHeader("auth.users"), `COPY "auth"."users" ("age") FROM STDIN;`},
		{r.SQLInsertHeader(`my "db".auth.users`), `INSERT INTO "my ""db"""."auth"."users" ("age") VALUES`},
	} {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
}

func recordsWithHiddenFields(t *testing.T) *Generator {
	t.Helper()
	dir := writeData(t, map[string]string{
		"sched": `{"format":"{weekday as d}","hidden":{"weekday":["MO","TU"],"helper":"x"},"day":"{d}","rrule":"BYDAY={d}"}`,
		"copy":  `{"columns":{"rrule":"{/sched.rrule}","weekday":"{/sched.weekday}"}}`,
	})
	return newGenerator(t, dir, WithSeed(1))
}

func TestRecordHiddenFieldsWriteNoColumn(t *testing.T) {
	t.Parallel()
	f := recordsWithHiddenFields(t)
	inline, _, err := f.NewRecordTemplate(`{"format":"{weekday as d}","hidden":{"weekday":["MO","TU"]},"day":"{d}"}`)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	eachRecordOf(t, f, "sched", 50, func(r *Record) {
		cols := r.Columns()
		if len(cols) != 2 || cols[0].Name != "day" || cols[1].Name != "rrule" || cols[1].Value != "BYDAY="+cols[0].Value || cols[0].Value != "MO" && cols[0].Value != "TU" {
			t.Fatalf("Columns = %+v, want day and rrule only, rrule reading the day's pick", cols)
		}
		if got := r.CSVHeader(); got != "day,rrule" {
			t.Fatalf("CSVHeader = %q, want day,rrule", got)
		}
		seen[cols[0].Value] = true
		if c := fejktest.Once(t, inline.Fake).Columns(); len(c) != 1 || c[0].Name != "day" {
			t.Fatalf("inline Columns = %+v, want day only", c)
		}
	})
	if len(seen) != 2 {
		t.Errorf("drew days %v in 50 records, want both", seen)
	}
}

func TestRecordHiddenFieldIsReadableFromAnotherCategory(t *testing.T) {
	t.Parallel()
	cp, err := recordsWithHiddenFields(t).FakeRecord("copy")
	if err != nil {
		t.Fatal(err)
	}
	if got := cp.Columns()[1].Name; got != "weekday" || cp.Columns()[1].Value == "" {
		t.Errorf("copy's columns = %+v, want a hidden field still readable from another category as weekday", cp.Columns())
	}
}

func generatorOfOneLiteral(t *testing.T) *Generator {
	t.Helper()
	return newGenerator(t, writeData(t, map[string]string{"x": `"x"`}), WithSeed(1))
}

func TestRecordHiddenErrors(t *testing.T) {
	t.Parallel()
	f := generatorOfOneLiteral(t)
	for _, c := range []struct{ input, want string }{
		{`{"columns":{"b":"y"},"hidden":"a"}`, "hidden is an option and takes an object of fields, not a string"},
		{`{"columns":{"a":"y"},"hidden":{"a":"x"}}`, `field "a" is in hidden and outside it`},
		{`{"columns":{"c":"y"},"hidden":{"a.b":"x"}}`, "field"},
		{`{"columns":{"b":"y"},"hidden":{"weight":"w"}}`, `"weight" is an option`},
		{`{"columns":{"b":"y"},"hidden":{"let":"w"}}`, `"let" was the option now named hidden`},
		{`{"columns":{"b":"y"},"let":{"a":"x"}}`, `the option let is now named hidden`},
	} {
		t.Run(c.input, func(t *testing.T) {
			if _, _, err := f.NewRecordTemplate(c.input); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("NewRecordTemplate(%s) = %v, want an error containing %q", c.input, err, c.want)
			}
		})
	}
}

func TestRecordOfOnlyHiddenFieldsHasNoColumns(t *testing.T) {
	t.Parallel()
	_, _, err := generatorOfOneLiteral(t).NewRecordTemplate(`{"format":"","hidden":{"a":"x"}}`)
	if !errors.Is(err, ErrNoColumns) || !strings.Contains(err.Error(), `move one out of "hidden"`) {
		t.Errorf("NewRecordTemplate(only hidden fields) = %v, want ErrNoColumns naming hidden", err)
	}
}

func TestHiddenIsAnOptionNeverAField(t *testing.T) {
	t.Parallel()
	if _, _, err := generatorOfOneLiteral(t).NewTemplate(`{"format":"{hidden}"}`); err == nil || !strings.Contains(err.Error(), "option") {
		t.Errorf("NewTemplate reading hidden = %v, want hidden refused as an option, never a field", err)
	}
}

func eachRecordReadingAFieldThroughAName(t *testing.T, check func(r *Record, l, s Column, kind string)) {
	t.Helper()
	dir := writeData(t, map[string]string{
		"sched": `{"format":"{pattern as p}{shape as s}","pattern":[{"format":"daily","len":null},{"format":"weekly","len":{"format":"{int(1,9)}","datatype":"integer"}}],"shape":{"format":"s","size":[null,{"format":"{int(1,9)}","datatype":"integer"}]},"len":"{p.len}","size":"{s.size}","kind":"{p}"}`,
	})
	eachRecordOf(t, newGenerator(t, dir, WithSeed(1)), "sched", 200, func(r *Record) {
		cols := columnsByName(r)
		check(r, cols["len"], cols["size"], cols["kind"].Value)
	})
}

func isOneDigitNotNull(c Column) bool { return !c.Null && isOneDigit(c) }

func TestRecordColumnReadingAFieldThroughANameKeepsItsDatatype(t *testing.T) {
	t.Parallel()
	eachRecordReadingAFieldThroughAName(t, func(r *Record, l, s Column, _ string) {
		if l.DataType != DataTypeInteger || s.DataType != DataTypeInteger {
			t.Fatalf("%s: want len and size integer columns", r.JSON())
		}
	})
}

func TestRecordColumnReadingAFieldThroughANameReadsTheItemTheNamePicked(t *testing.T) {
	t.Parallel()
	eachRecordReadingAFieldThroughAName(t, func(r *Record, l, _ Column, kind string) {
		if kind == "daily" && !l.Null || kind == "weekly" && !isOneDigitNotNull(l) || kind != "daily" && kind != "weekly" {
			t.Fatalf("%s: want len null for daily and a digit for weekly", r.JSON())
		}
	})
}

func TestRecordColumnReadingANullableFieldThroughANameIsNullOrAValue(t *testing.T) {
	t.Parallel()
	eachRecordReadingAFieldThroughAName(t, func(_ *Record, _, s Column, _ string) {
		if s.Null == isOneDigitNotNull(s) {
			t.Fatalf("size = %+v, want null or a digit", s)
		}
	})
}

func TestRecordColumnReadingAFieldThroughANameWritesANullAsJSONNullAndADigitBare(t *testing.T) {
	t.Parallel()
	eachRecordReadingAFieldThroughAName(t, func(r *Record, l, _ Column, _ string) {
		if strings.Contains(r.JSON(), `"len":null`) != l.Null || strings.Contains(r.JSON(), `"len":"`) || strings.Contains(r.JSON(), `"size":"`) {
			t.Fatalf("JSON() = %s, want a null written null and a digit written bare", r.JSON())
		}
	})
}

func TestRecordColumnReadingANullableFieldThroughANameDrawsBothNullAndAValue(t *testing.T) {
	t.Parallel()
	nulls := map[string]int{}
	eachRecordReadingAFieldThroughAName(t, func(_ *Record, l, s Column, _ string) {
		countNullColumns(nulls, map[string]Column{"len": l, "size": s})
	})
	for _, name := range []string{"len", "size"} {
		t.Run(name, func(t *testing.T) {
			if n := nulls[name]; n == 0 || n == 200 {
				t.Errorf("%s drew null %d times in 200 records, want both outcomes", name, n)
			}
		})
	}
}

func TestRecordColumnReadingThroughItemsOfDifferentDatatypesIsRefused(t *testing.T) {
	t.Parallel()
	dir := writeData(t, map[string]string{
		"c": `{"format":"{pattern as p}","pattern":[{"format":"a","len":{"format":"1","datatype":"integer"}},{"format":"b","len":"x"}],"length":"{p.len}"}`,
	})
	if _, err := New(WithDataPath(dir), WithSeed(1), onTestDay); err == nil || !strings.Contains(err.Error(), `c: field "length"`) || !strings.Contains(err.Error(), "integer") {
		t.Errorf("New = %v, want a column whose items hold integer and text refused", err)
	}
}

func TestRecordColumnReadingTwoFieldsDeepKeepsItsDatatypeAndNull(t *testing.T) {
	t.Parallel()
	dir := writeData(t, map[string]string{
		"deep": `{"format":"{shape as p}","shape":{"format":"s","d":{"format":"x","e":[null,{"format":"{int(1,9)}","datatype":"integer"}]}},"e":"{p.d.e}"}`,
	})
	f := newGenerator(t, dir, WithSeed(1))
	seen := map[bool]bool{}
	eachRecordOf(t, f, "deep", 100, func(r *Record) {
		c := columnsByName(r)["e"]
		if c.DataType != DataTypeInteger || c.Null != (c.Value == "") {
			t.Fatalf("column = %+v, want an integer column, null or a digit", c)
		}
		seen[c.Null] = true
	})
	if !seen[true] || !seen[false] {
		t.Errorf("100 records drew null and digit as %v, want both", seen)
	}
}

func TestColumnIsTheEngineColumn(t *testing.T) {
	if reflect.TypeOf(Column{}) != reflect.TypeOf(engine.Column{}) {
		t.Errorf("fejkdata.Column is %T, want the engine's %T, as DataType is", Column{}, engine.Column{})
	}
}

func TestRecordNULIsEscapedByJSONAndPGCopyAndRawInCSVTSVAndSQL(t *testing.T) {
	t.Parallel()
	dir := writeData(t, map[string]string{"row": `{"columns":{"v":"a\u0000b"}}`})
	f, err := New(WithDataPath(dir), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	r, err := f.FakeRecord("row")
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct{ got, want string }{
		"JSON":       {r.JSON(), `{"v":"a\u0000b"}`},
		"PGCopyLine": {r.PGCopyLine(), `a\000b`},
		"CSVLine":    {r.CSVLine(), "a\x00b"},
		"TSVLine":    {r.TSVLine(), "a\x00b"},
		"SQLValues":  {r.SQLValues(), "('a\x00b')"},
	} {
		if c.got != c.want {
			t.Errorf("%s = %q, want %q: COPY reads \\000 as a NUL and refuses it, where psql cuts a raw one off", name, c.got, c.want)
		}
	}
}

// The CLI refuses a --null-text that encoding/csv would quote, so csvField must quote exactly
// what encoding/csv does, save the empty field.
func TestCSVFieldQuotesWhatEncodingCSVQuotes(t *testing.T) {
	for _, s := range []string{"NULL", `\N`, `\.`, "a,b", `a"b`, "a\nb", "a\rb", " x", "\tx", " x", "x ", "a b", "é", "a;b", "#x", "-"} {
		var b strings.Builder
		w := csv.NewWriter(&b)
		if err := w.Write([]string{s}); err != nil {
			t.Fatal(err)
		}
		w.Flush()
		if got, want := csvField(s)+"\n", b.String(); got != want {
			t.Errorf("csvField(%q) = %q, and encoding/csv writes %q", s, got, want)
		}
	}
}

func TestRecordColumnBoundWholeKeepsTheReadsItsNameAddresses(t *testing.T) {
	dir := writeData(t, map[string]string{
		"trip": `{"format":"{home as h}","home":{"format":"{city}","city":["A","B","C","D","E","F","G","H"]},"city":"{h.city}"}`,
	})
	f := newGenerator(t, dir, WithSeed(1))
	eachRecordOf(t, f, "trip", 100, func(r *Record) {
		if m := valuesByColumn(r); m["home"] != m["city"] {
			t.Fatalf("record %s, want home to print the city its name's pick drew", r.JSON())
		}
	})
}

func TestRecordDeclaresItsColumns(t *testing.T) {
	t.Parallel()
	f := newGenerator(t, writeData(t, map[string]string{
		"users": `{"hidden":{"day":["Mon"]},"columns":{"zip":"1","at":"{/users.day}","id":{"format":"7","datatype":"integer"}}}`,
	}), WithSeed(1))
	r, err := f.FakeRecord("users")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := r.JSON(), `{"zip":"1","at":"Mon","id":7}`; got != want {
		t.Errorf("JSON() = %s, want %s", got, want)
	}
	if got, err := f.Fake("users"); err != nil || got != "" {
		t.Errorf(`Fake("users") = %q, %v, want "", as a record has no text`, got, err)
	}
	if got, err := f.Fake("users.zip"); err != nil || got != "1" {
		t.Errorf(`Fake("users.zip") = %q, %v, want the column "1"`, got, err)
	}
}

func TestTheFixNamedByAColumnReadingAFieldBesideItWritesTheColumn(t *testing.T) {
	t.Parallel()
	f := newGenerator(t, writeData(t, map[string]string{
		"a": `{"format":"{b as n}","a":"x{n}","hidden":{"b":"y"}}`,
	}), WithSeed(1))
	r, err := f.FakeRecord("a")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := r.JSON(), `{"a":"xy"}`; got != want {
		t.Errorf("JSON() = %s, want %s", got, want)
	}
}

func TestNewRefusesAMisdeclaredRecord(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ template, want string }{
		"the old form, rewritten with its options kept": {
			`{"format":"","id":"{seq()}","repeat":2,"hidden":{"h":"x"},"name":["Ada","Bo"]}`,
			`{"columns":{"id":"{seq()}","name":["Ada","Bo"]},"repeat":2,"hidden":{"h":"x"}}`,
		},
		"the old form in a column": {
			`{"columns":{"a":{"format":"","b":"<x> & y"}}}`,
			`{"columns":{"b":"<x> & y"}}`,
		},
		"the old form inside the old form, in a field and in a choice": {
			`{"format":"","a":{"format":"","b":"1"},"c":[{"format":"","d":"2"}]}`,
			`{"columns":{"a":{"columns":{"b":"1"}},"c":[{"columns":{"d":"2"}}]}}`,
		},
		"format beside columns": {
			`{"format":"x","columns":{"a":"1"}}`,
			`a template holds "format" or "columns", not both`,
		},
		"a field named columns beside a format": {
			`{"format":"{columns}","columns":["a","b"]}`,
			`or rename the field where "columns" is a field, since "columns" is an option`,
		},
		"a field beside columns": {
			`{"columns":{"a":"1"},"b":"2"}`,
			`field "b" is beside columns`,
		},
		"columns that is no object": {
			`{"columns":"x"}`,
			`columns is an option and takes an object of columns, not a string`,
		},
		"a column named as an option": {
			`{"columns":{"repeat":"1"}}`,
			`columns holds a record's columns, and "repeat" is an option; name the column otherwise`,
		},
		"a column in hidden too": {
			`{"columns":{"a":"1"},"hidden":{"a":"2"}}`,
			`field "a" is in hidden and outside it`,
		},
		"neither format nor columns": {
			`{"hidden":{"a":"1"}}`,
			`"columns"`,
		},
		"columns read as a field": {
			`"{columns}"`,
			`"columns" is an option and can never be a field`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := New(WithSeed(1), onTestDay, WithDataPath(writeData(t, map[string]string{"a": c.template})))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("New(%s) = %v, want an error containing %s", c.template, err, c.want)
			}
		})
	}
}

func TestEmptyFormatWithoutFieldsStillLoads(t *testing.T) {
	t.Parallel()
	f := newGenerator(t, writeData(t, map[string]string{
		"a": `{"format":"{n}{h}","n":[{"format":"","weight":1}],"hidden":{"h":{"format":"","hidden":{"x":"1"}}}}`,
		"b": `{"columns":{}}`,
	}), WithSeed(1))
	if got, err := f.Fake("a"); err != nil || got != "" {
		t.Errorf(`Fake("a") = %q, %v, want ""`, got, err)
	}
	if _, err := f.FakeRecord("b"); !errors.Is(err, ErrNoColumns) {
		t.Errorf(`FakeRecord("b") = %v, want ErrNoColumns for a record of no columns`, err)
	}
}
