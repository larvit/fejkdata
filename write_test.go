package fejkdata

import (
	"errors"
	"io"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/larvit/fejkdata/internal/engine"
)

func onlyError(_ []string, err error) error { return err }

func written(t *testing.T, f *Generator, template string) string {
	t.Helper()
	var out strings.Builder
	if _, err := f.Write(&out, template); err != nil {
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
	got := written(t, writeGenerator(t), `{"format":"{seq()}{int(1,9)}","repeat":3,"separator":","}`)
	if !regexp.MustCompile(`^1[1-9],2[1-9],3[1-9]$`).MatchString(got) {
		t.Errorf("Write = %q, want three renders with a comma between two", got)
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
	if _, _, err := f.NewTemplate(template); err == nil || !strings.Contains(err.Error(), "exceeds the maximum") {
		t.Errorf("NewTemplate = %v, want its repeat refused above the maximum", err)
	}
	var out strings.Builder
	_, err := f.Write(&out, `{"format":"{a}","a":{"format":"x","repeat":1048577}}`)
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
		_, err := f.Write(&out, template)
		if err == nil || !strings.Contains(err.Error(), want) || !strings.HasPrefix(err.Error(), "fejkdata: ") {
			t.Errorf("Write(%s) = %v, want a fejkdata error naming %s", template, err, want)
		}
		if out.Len() > 0 {
			t.Errorf("Write(%s) wrote %q before failing", template, out.String())
		}
	}
	var out strings.Builder
	if _, err := f.Write(&out, `{"format":"a","output":"csv"}`); !errors.Is(err, ErrNoColumns) {
		t.Errorf("a text template under csv: %v, want ErrNoColumns", err)
	}
}

func TestWriteReturnsTheWritersError(t *testing.T) {
	for _, template := range []string{"a", `{"columns":{"id":"1"},"output":"csv"}`} {
		if _, err := writeGenerator(t).Write(refusingWriter{}, template); !errors.Is(err, errRefused) {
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
		_, _, err := f.NewTemplate(template)
		switch {
		case want == "" && err != nil:
			t.Errorf("NewTemplate(%s) = %v, want it to load: an output below the top does nothing", template, err)
		case want != "" && (err == nil || !strings.Contains(err.Error(), want)):
			t.Errorf("NewTemplate(%s) = %v, want an error naming %s", template, err, want)
		}
	}
}

func TestARecordsRepeatIsRefusedWhereNoRunWritesIt(t *testing.T) {
	_, _, err := writeGenerator(t).NewRecordTemplate(`{"columns":{"id":"1"},"repeat":3}`)
	if err == nil || !strings.Contains(err.Error(), "repeat 3") || !strings.HasSuffix(err.Error(), "a repeat counts rows only at the top of the template being run") {
		t.Errorf("NewRecordTemplate = %v, want the repeat refused, saying where a repeat counts rows", err)
	}
}

func TestWriteIgnoresASeparatorUnderARecordOutput(t *testing.T) {
	var out strings.Builder
	_, err := writeGenerator(t).Write(&out, `{"columns":{"id":"{seq()}"},"repeat":2,"separator":"|","output":"csv"}`)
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

// writtenOn is what a fresh generator writes for template with cpus CPUs to render on.
func writtenOn(t *testing.T, cpus int, template string) string {
	t.Helper()
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(cpus))
	return written(t, writeGenerator(t), template)
}

func TestWriteWritesTheSameBytesOnAnyNumberOfCPUs(t *testing.T) {
	for _, template := range []string{
		`{"format":"{int(1,1000000)} {upper(6)}","repeat":2500,"separator":"\n"}`,
		`{"columns":{"a":"{int(1,1000000)}","b":"{upper(6)}"},"repeat":2500,"output":"csv"}`,
		`{"columns":{"a":"{int(1,1000000)}","b":"{upper(6)}"},"repeat":2500,"output":"sql"}`,
		`{"columns":{"a":"{int(1,1000000)}","b":"{upper(6)}"},"repeat":2500,"output":"json"}`,
		`{"columns":{"id":"{seq()}","a":"{int(1,1000000)}"},"repeat":2500,"output":"csv"}`,
		`{"format":"{/row}","repeat":2500,"output":"csv"}`,
		`{"columns":{"a":"{int(1,9)}"},"repeat":0,"output":"csv"}`,
	} {
		one := writtenOn(t, 1, template)
		for _, cpus := range []int{2, 8} {
			if got := writtenOn(t, cpus, template); got != one {
				t.Errorf("Write(%s) on %d CPUs wrote other bytes than on 1", template, cpus)
			}
		}
	}
}

func TestWriteCountsASeqInRowOrderOnAnyNumberOfCPUs(t *testing.T) {
	want := make([]string, 3000)
	for i := range want {
		want[i] = strconv.Itoa(i + 1)
	}
	for _, cpus := range []int{1, 8} {
		if got := writtenOn(t, cpus, `{"format":"{seq()}","repeat":3000,"separator":","}`); got != strings.Join(want, ",") {
			t.Errorf("on %d CPUs {seq()} didn't count 1 to 3000 in row order", cpus)
		}
		rare := writtenOn(t, cpus, `{"format":"{a}","a":["x","x","x","x","x","x","x","{seq()},"],"repeat":3000,"separator":""}`)
		counted := strings.Split(strings.TrimSuffix(strings.ReplaceAll(rare, "x", ""), ","), ",")
		if len(counted) < 100 || !slices.Equal(counted, want[:len(counted)]) {
			t.Errorf("on %d CPUs a {seq()} that few rows reach counted %.60q, want 1, 2, 3 on in row order", cpus, strings.Join(counted, ","))
		}
	}
}

func TestWriteDrawsARowTheSameWhateverTheRowsBeforeItDrew(t *testing.T) {
	first := func(last string) []string {
		out := written(t, writeGenerator(t), `{"columns":{"a":"{int(1,1000000)}","z":"`+last+`"},"repeat":50,"output":"csv"}`)
		var cells []string
		for _, line := range strings.Split(strings.TrimSpace(out), "\n")[1:] {
			cell, _, _ := strings.Cut(line, ",")
			cells = append(cells, cell)
		}
		return cells
	}
	plain := first("x")
	if len(plain) != 50 || plain[0] == plain[1] && plain[1] == plain[2] {
		t.Fatalf("column a = %v, want 50 drawn values", plain)
	}
	for _, last := range []string{"{seq()}", "{int(1,9)}", "{upper(3)}{upper(3)}"} {
		if got := first(last); !slices.Equal(got, plain) {
			t.Errorf("beside a column %s, column a = %v, want it as beside a constant, %v", last, got, plain)
		}
	}
}

func TestWriteDrawsOtherRowsOnASecondCall(t *testing.T) {
	f := writeGenerator(t)
	const template = `{"format":"{int(1,1000000000)}","repeat":5,"separator":","}`
	if a, b := written(t, f, template), written(t, f, template); a == b {
		t.Errorf("two Writes of one generator both wrote %s, want the second to draw on", a)
	}
}

func TestWriteLeavesTheGeneratorsNextDrawTheSameOnAnyNumberOfCPUs(t *testing.T) {
	next := func(cpus int, template string) string {
		defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(cpus))
		f := writeGenerator(t)
		written(t, f, template)
		v, _, err := f.FakeTemplate("{int(1,1000000000)} {seq()}")
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	for _, template := range []string{
		`{"format":"{int(1,9)}","repeat":2500}`,
		`{"format":"{seq()}{int(1,9)}","repeat":2500}`,
	} {
		if one, eight := next(1, template), next(8, template); one != eight {
			t.Errorf("after Write(%s), the next draw is %q on 1 CPU and %q on 8", template, one, eight)
		}
	}
}

func TestFakeRowsRendersTheRecordsWriteWrites(t *testing.T) {
	for _, template := range []string{
		`{"columns":{"id":"{seq()}","a":"{int(1,1000000)}"},"repeat":5,"output":"ndjson"}`,
		`{"format":"{/row}","repeat":5,"output":"ndjson"}`,
	} {
		lines := strings.Split(strings.TrimSpace(written(t, writeGenerator(t), template)), "\n")
		fake, _, err := writeGenerator(t).FakeRows(template)
		if err != nil {
			t.Fatalf("FakeRows(%s): %v", template, err)
		}
		for i, line := range lines {
			if r, err := fake(); err != nil || r.JSON() != line {
				t.Fatalf("FakeRows(%s): record %d = %v, %v; want Write's row, %s", template, i+1, r, err, line)
			}
		}
	}
	if _, _, err := writeGenerator(t).FakeRows(`{"format":"no columns"}`); !errors.Is(err, ErrNoColumns) {
		t.Errorf("FakeRows of a template with no columns = %v, want ErrNoColumns", err)
	}
}

func TestWriteReturnsItsWarningsBesideARefusedOutput(t *testing.T) {
	column := `{"format":"{p as k}{k.a}{k.b}","p":[{"format":"{a}","a":["a","aa","aaa"],"b":["a","aa","aaa"]},{"format":"{b}","a":["b","c"],"b":["d","e"]}],"unique":true}`
	template := strings.Replace(uniqueColumn(column, 2), `"output":"csv"`, `"output":{"csv":{"null-text":"a,b"}}`, 1)
	warnings, err := emptyGenerator(1).Write(io.Discard, template)
	if err == nil || !strings.Contains(err.Error(), "null-text") {
		t.Errorf("Write(%s) = %v, want the null-text refused", template, err)
	}
	wantWarnings(t, warnings, `fejkdata: column "n" is unique and joins several drawn parts`)
}
