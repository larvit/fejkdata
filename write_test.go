package fejkdata

import (
	"errors"
	"strings"
	"testing"

	"github.com/larvit/fejkdata/internal/engine"
)

func written(t *testing.T, f *Generator, template string) string {
	t.Helper()
	var out strings.Builder
	if err := f.Write(&out, template); err != nil {
		t.Fatalf("Write(%s): %v", template, err)
	}
	return out.String()
}

func writeGenerator(t *testing.T) *Generator {
	t.Helper()
	return newGenerator(t, writeData(t, map[string]string{"row": writerRow}))
}

func TestWriteWritesTextOnceByDefault(t *testing.T) {
	f := writeGenerator(t)
	for template, want := range map[string]string{
		"hi {int(1,1)}":                       "hi 1",
		`{"format":"a"}`:                      "a",
		`{"format":"a","output":"text"}`:      "a",
		`{"format":"a","output":{"text":{}}}`: "a",
	} {
		if got := written(t, f, template); got != want {
			t.Errorf("Write(%s) = %q, want %q", template, got, want)
		}
	}
}

func TestWriteHonoursATextTemplatesRepeatAndSeparator(t *testing.T) {
	const template = `{"format":"{seq()}{int(1,9)}","repeat":3,"separator":","}`
	composed, err := writeGenerator(t).FakeTemplate(template)
	if err != nil {
		t.Fatal(err)
	}
	got := written(t, writeGenerator(t), template)
	if got != composed || strings.Count(got, ",") != 2 {
		t.Errorf("Write = %q, want the three renders FakeTemplate composes, %q", got, composed)
	}
	if got := written(t, writeGenerator(t), `{"format":"a","repeat":0}`); got != "" {
		t.Errorf("repeat 0 wrote %q, want nothing", got)
	}
}

func TestWriteStreamsItsTopRepeatAboveMaxRepeat(t *testing.T) {
	f := writeGenerator(t)
	const template = `{"format":"a","repeat":1048577}`
	if got := written(t, f, template); len(got) != MaxRepeat+1 {
		t.Errorf("Write wrote %d bytes, want %d", len(got), MaxRepeat+1)
	}
	if _, err := f.NewTemplate(template); err == nil || !strings.Contains(err.Error(), "exceeds the maximum") {
		t.Errorf("NewTemplate = %v, want its repeat refused above the maximum", err)
	}
	var out strings.Builder
	err := f.Write(&out, `{"format":"{a}","a":{"format":"x","repeat":1048577}}`)
	if err == nil || !strings.Contains(err.Error(), "exceeds the maximum") {
		t.Errorf("a nested repeat above the maximum: %v, want it refused", err)
	}
}

func TestWriteWritesARecordsRepeatAsItsRows(t *testing.T) {
	f := writeGenerator(t)
	got := written(t, f, `{"columns":{"id":"{seq()}"},"repeat":3,"output":"csv"}`)
	if want := "id\n1\n2\n3\n"; got != want {
		t.Errorf("Write = %q, want %q", got, want)
	}
	got = written(t, f, `{"columns":{"id":"{seq(none)}"},"repeat":0,"output":"csv"}`)
	if want := "id\n"; got != want {
		t.Errorf("repeat 0 = %q, want the header alone, %q", got, want)
	}
}

func TestWriteFramesEachOutputAsItsRecordFormatDoes(t *testing.T) {
	for output, format := range map[string]RecordFormat{
		`"csv"`:                            CSV{},
		`{"csv":{"null-text":"NULL"}}`:     CSV{NullText: "NULL"},
		`"tsv"`:                            TSV{},
		`"json"`:                           JSON{},
		`"ndjson"`:                         NDJSON{},
		`{"sql":{"table":"app.users"}}`:    SQL{Table: "app.users"},
		`{"pgcopy":{"table":"app.users"}}`: PGCopy{Table: "app.users"},
		`"sql"`:                            SQL{Table: "records"},
		`"pgcopy"`:                         PGCopy{Table: "records"},
	} {
		template := `{"columns":{"age":{"format":"42","datatype":"integer"},"gone":null,"name":"Bo"},"repeat":2,"output":` + output + `}`
		want := writtenRecords(t, writerRow, format, 2)
		if got := written(t, writeGenerator(t), template); got != want {
			t.Errorf("output %s wrote %q, want %q", output, got, want)
		}
	}
}

func TestWriteReadsALoneReferenceAsTheRecordItNames(t *testing.T) {
	f := writeGenerator(t)
	got := written(t, f, `{"format":"{/row}","repeat":2,"output":"ndjson"}`)
	if want := writtenRecords(t, writerRow, NDJSON{}, 2); got != want {
		t.Errorf("Write = %q, want %q", got, want)
	}
	got = written(t, f, `{"format":"{/row}","output":"sql"}`)
	if want := writtenRecords(t, writerRow, SQL{Table: "row"}, 1); got != want {
		t.Errorf("Write = %q, want the path's last name as the table: %q", got, want)
	}
}

func TestWriteIgnoresTheOutputOfACategoryReadByReference(t *testing.T) {
	dir := writeData(t, map[string]string{"greeting": `{"format":"hi","output":"csv","repeat":2}`})
	if got := written(t, newGenerator(t, dir), "{/greeting}"); got != "hihi" {
		t.Errorf("Write = %q, want the category's text, hihi", got)
	}
}

func TestWriteRefusesWhatItCannotWriteBeforeWritingAnything(t *testing.T) {
	f := writeGenerator(t)
	for template, want := range map[string]string{
		`{"format":"a","output":"csv"}`:                                "no columns",
		`{"format":"a","output":"xml"}`:                                `"xml"`,
		`{"format":"{/nothing}"}`:                                      "nothing",
		`{"format":"{output}","output":"some text"}`:                   `"some text"`,
		`{"columns":{"id":null},"output":{"csv":{"null-text":"a,b"}}}`: `output's "null-text" is "a,b", which csv would quote, and a quoted field loads as text; use one with no comma, quote, line break or leading space, and not \.`,
	} {
		var out strings.Builder
		err := f.Write(&out, template)
		if err == nil || !strings.Contains(err.Error(), want) || !strings.HasPrefix(err.Error(), "fejkdata: ") {
			t.Errorf("Write(%s) = %v, want a fejkdata error naming %s", template, err, want)
		}
		if out.Len() > 0 {
			t.Errorf("Write(%s) wrote %q before failing", template, out.String())
		}
	}
	var out strings.Builder
	if err := f.Write(&out, `{"format":"a","output":"csv"}`); !errors.Is(err, ErrNoColumns) {
		t.Errorf("a text template under csv: %v, want ErrNoColumns", err)
	}
}

func TestWriteReturnsTheWritersError(t *testing.T) {
	for _, template := range []string{"a", `{"columns":{"id":"1"},"output":"csv"}`} {
		if err := writeGenerator(t).Write(refusingWriter{}, template); !errors.Is(err, errRefused) {
			t.Errorf("Write(%s) = %v, want the writer's error", template, err)
		}
	}
}

func TestOutputIsAReservedFieldNameInEveryTemplate(t *testing.T) {
	f := writeGenerator(t)
	for template, want := range map[string]string{
		`{"format":"{output}","output":"{int(1,9)}"}`:        "output takes",
		`{"format":"","hidden":{"output":"x"}}`:              `"output" is an option`,
		`{"columns":{"output":"x"}}`:                         `"output" is an option`,
		`{"format":"{a}","a":{"format":"x","output":7}}`:     "formatter",
		`{"format":"{a}","a":{"format":"x","output":"csv"}}`: "",
	} {
		_, err := f.NewTemplate(template)
		switch {
		case want == "" && err != nil:
			t.Errorf("NewTemplate(%s) = %v, want it to load: an output below the top does nothing", template, err)
		case want != "" && (err == nil || !strings.Contains(err.Error(), want)):
			t.Errorf("NewTemplate(%s) = %v, want an error naming %s", template, err, want)
		}
	}
}

func TestARecordsRepeatIsRefusedWhereNoRunWritesIt(t *testing.T) {
	_, err := writeGenerator(t).NewRecordTemplate(`{"columns":{"id":"1"},"repeat":3}`)
	if err == nil || !strings.Contains(err.Error(), "repeat 3") || !strings.HasSuffix(err.Error(), "a repeat counts rows only at the top of the template being run") {
		t.Errorf("NewRecordTemplate = %v, want the repeat refused, saying where a repeat counts rows", err)
	}
}

func TestWriteIgnoresASeparatorUnderARecordOutput(t *testing.T) {
	var out strings.Builder
	err := writeGenerator(t).Write(&out, `{"columns":{"id":"{seq()}"},"repeat":2,"separator":"|","output":"csv"}`)
	if want := "id\n1\n2\n"; err != nil || out.String() != want {
		t.Errorf("Write = %q, %v; want %q", out.String(), err, want)
	}
}

func TestRecordFormatOfRefusesANameThatWritesNoRecord(t *testing.T) {
	for _, name := range []string{"xml", "text", ""} {
		if format, err := recordFormatOf(engine.Output{Formatter: name}, ""); err == nil {
			t.Errorf("recordFormatOf(%q) = %#v, want an error", name, format)
		}
	}
	format, err := recordFormatOf(engine.Output{Formatter: "pgcopy"}, "")
	if want := (PGCopy{Table: "records"}); err != nil || format != want {
		t.Errorf("recordFormatOf(pgcopy) = %#v, %v; want %#v", format, err, want)
	}
}
