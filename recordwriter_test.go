package fejkdata

import (
	"errors"
	"strings"
	"testing"
)

const writerRow = `{"format":"","age":{"format":"42","datatype":"integer"},"gone":null,"name":"Bo"}`

func writtenRecords(t *testing.T, category string, format RecordFormat, n int) string {
	t.Helper()
	f := newGenerator(t, writeData(t, map[string]string{"row": category}), WithSeed(1))
	var out strings.Builder
	w := NewRecordWriter(&out, format)
	for i := 0; i < n; i++ {
		r, err := f.FakeRecord("row")
		if err != nil {
			t.Fatal(err)
		}
		if err := w.Write(r); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestRecordWriterFramesEachFormatAsTheCLIDoes(t *testing.T) {
	object := `{"age":42,"gone":null,"name":"Bo"}`
	for _, c := range []struct {
		name   string
		format RecordFormat
		want   string
		empty  string
	}{
		{"csv", CSV{}, "age,gone,name\n42,,Bo\n42,,Bo\n", ""},
		{"csv with a null text", CSV{NullText: "NULL"}, "age,gone,name\n42,NULL,Bo\n42,NULL,Bo\n", ""},
		{"tsv", TSV{}, "age\tgone\tname\n42\t\tBo\n42\t\tBo\n", ""},
		{"json", JSON{}, "[\n" + object + ",\n" + object + "\n]\n", "[]\n"},
		{"ndjson", NDJSON{}, object + "\n" + object + "\n", ""},
		{"sql", SQL{Table: "t"}, `INSERT INTO "t" ("age", "gone", "name") VALUES (42, NULL, 'Bo'),(42, NULL, 'Bo');` + "\n", ""},
		{"pgcopy", PGCopy{Table: "t"}, `COPY "t" ("age", "gone", "name") FROM STDIN;` + "\n42\t\\N\tBo\n42\t\\N\tBo\n\\.\n", ""},
	} {
		if got := writtenRecords(t, writerRow, c.format, 2); got != c.want {
			t.Errorf("%s wrote two records as %q, want %q", c.name, got, c.want)
		}
		if got := writtenRecords(t, writerRow, c.format, 0); got != c.empty {
			t.Errorf("%s wrote no record as %q, want %q", c.name, got, c.empty)
		}
	}
}

func TestRecordWriterStartsASQLStatementEvery1000Rows(t *testing.T) {
	got := writtenRecords(t, writerRow, SQL{Table: "t"}, 2001)
	lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("2001 records wrote %d statements, want 3", len(lines))
	}
	for i, rows := range []int{1000, 1000, 1} {
		if n := strings.Count(lines[i], "(42, NULL, 'Bo')"); n != rows || !strings.HasPrefix(lines[i], `INSERT INTO "t" `) || !strings.HasSuffix(lines[i], ";") {
			t.Errorf("statement %d holds %d rows, want %d in one INSERT ending in ;", i+1, n, rows)
		}
	}
}

func TestRecordWriterCSVSpellsANullAndQuotesAValueEqualToIt(t *testing.T) {
	category := `{"format":"","age":{"format":"42","datatype":"integer"},"gone":null,"name":"NULL","nick":"","note":"x, y","zero":{"format":"0","datatype":"integer"}}`
	for _, c := range []struct{ null, want string }{
		{"", `42,,NULL,"","x, y",0`},
		{"NULL", `42,NULL,"NULL","","x, y",0`},
		{`\N`, `42,\N,NULL,"","x, y",0`},
		{"0", `42,0,NULL,"","x, y","0"`},
		{"a,b", `42,"a,b",NULL,"","x, y",0`},
	} {
		want := "age,gone,name,nick,note,zero\n" + c.want + "\n"
		if got := writtenRecords(t, category, CSV{NullText: c.null}, 1); got != want {
			t.Errorf("CSV{NullText: %q} wrote %q, want %q", c.null, got, want)
		}
	}
}

func TestRecordWriterWriteHeaderWritesTheHeaderOnce(t *testing.T) {
	object := `{"age":42,"gone":null,"name":"Bo"}`
	for _, c := range []struct {
		name       string
		format     RecordFormat
		alone, row string
	}{
		{"csv", CSV{}, "age,gone,name\n", "age,gone,name\n42,,Bo\n"},
		{"tsv", TSV{}, "age\tgone\tname\n", "age\tgone\tname\n42\t\tBo\n"},
		{"json", JSON{}, "[]\n", "[\n" + object + "\n]\n"},
		{"ndjson", NDJSON{}, "", object + "\n"},
		{"sql", SQL{Table: "t"}, "", `INSERT INTO "t" ("age", "gone", "name") VALUES (42, NULL, 'Bo');` + "\n"},
		{"pgcopy", PGCopy{Table: "t"}, "", `COPY "t" ("age", "gone", "name") FROM STDIN;` + "\n42\t\\N\tBo\n\\.\n"},
	} {
		r, err := newGenerator(t, writeData(t, map[string]string{"row": writerRow}), WithSeed(1)).FakeRecord("row")
		if err != nil {
			t.Fatal(err)
		}
		var alone, row strings.Builder
		w := NewRecordWriter(&alone, c.format)
		if err := errors.Join(w.WriteHeader(r), w.WriteHeader(r), w.Close()); err != nil {
			t.Fatal(err)
		}
		if alone.String() != c.alone {
			t.Errorf("%s: WriteHeader and Close wrote %q, want %q", c.name, alone.String(), c.alone)
		}
		w = NewRecordWriter(&row, c.format)
		if err := errors.Join(w.WriteHeader(r), w.Write(r), w.WriteHeader(r), w.Close()); err != nil {
			t.Fatal(err)
		}
		if row.String() != c.row {
			t.Errorf("%s: WriteHeader, Write and Close wrote %q, want %q", c.name, row.String(), c.row)
		}
	}
}

type refusingWriter struct{}

var errRefused = errors.New("refused")

func (refusingWriter) Write([]byte) (int, error) { return 0, errRefused }

func TestRecordWriterCloseReportsWhatTheWriterRefused(t *testing.T) {
	r, err := newGenerator(t, writeData(t, map[string]string{"row": writerRow}), WithSeed(1)).FakeRecord("row")
	if err != nil {
		t.Fatal(err)
	}
	w := NewRecordWriter(refusingWriter{}, CSV{})
	if err := errors.Join(w.Write(r), w.Close()); !errors.Is(err, errRefused) {
		t.Errorf("Write and Close on a writer that refuses = %v, want its error", err)
	}
}

func TestRecordWriterEndsItsOutputOnceAndRefusesAWriteAfterClose(t *testing.T) {
	r, err := newGenerator(t, writeData(t, map[string]string{"row": writerRow}), WithSeed(1)).FakeRecord("row")
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	w := NewRecordWriter(&out, JSON{})
	if err := errors.Join(w.Write(r), w.Close(), w.Close()); err != nil {
		t.Fatal(err)
	}
	want := "[\n" + `{"age":42,"gone":null,"name":"Bo"}` + "\n]\n"
	if out.String() != want {
		t.Errorf("Write and two Closes wrote %q, want %q", out.String(), want)
	}
	if err := w.Write(r); err == nil || !strings.Contains(err.Error(), "closed") {
		t.Errorf("Write after Close = %v, want an error naming the closed writer", err)
	}
	if err := w.WriteHeader(r); err == nil {
		t.Error("WriteHeader after Close = nil, want an error")
	}
	if err := w.Close(); err != nil || out.String() != want {
		t.Errorf("after a refused Write, Close = %v and the output is %q, want it unchanged", err, out.String())
	}
}
