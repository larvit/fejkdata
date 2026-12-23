package misc_test

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/fejktest"
)

const edgeStringRecord = `{"format":"{v}","v":"{/misc.edge-string}"}`

// edgeStringCells is each string of edge-string.tsv, with the braces a cell doubles read back.
func edgeStringCells(t *testing.T) []string {
	t.Helper()
	tsv, err := os.ReadFile("edge-string.tsv")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(tsv), "\n"), "\n")
	column := slices.Index(strings.Split(lines[0], "\t"), "string")
	var cells []string
	for _, line := range lines[1:] {
		cells = append(cells, strings.NewReplacer("{{", "{", "}}", "}").Replace(strings.Split(line, "\t")[column]))
	}
	return cells
}

// edgeStringsOfKind is every string a kind draws over many draws.
func edgeStringsOfKind(t *testing.T, f *fejkdata.Generator, kind string) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	fejktest.EachDraw(4000, func() string {
		return fejktest.FakeTemplate(t, f, "{/misc.edge-string-kind["+kind+"].edge-string}")
	}, func(got string) { out[got] = true })
	return out
}

func TestMiscEdgeStringsAreSelectedByKind(t *testing.T) {
	f := module.Generator(t)
	for kind, want := range map[string][]string{
		"reserved":      {"null", "undefined"},
		"numeric":       {"1/2", "0x0"},
		"unicode":       {"e\u0301", "a\u200bb", "\u202eabc", "\U0001d54f", "\u0130", "\u0131", "\u00df", "\u0430pple", "a\u00a0b", "a\u3000b"},
		"emoji":         {"\U0001f44d\U0001f3fd", "\U0001f1f8\U0001f1ea", "\U0001f468\u200d\U0001f469\u200d\U0001f467", "1\ufe0f\u20e3"},
		"lookalike":     {"null", "true", "=1+1", "1/2", "MARCH1"},
		"sql-injection": {"1;DROP TABLE users"},
	} {
		t.Run(kind, func(t *testing.T) {
			got := edgeStringsOfKind(t, f, kind)
			for _, w := range want {
				if !got[w] {
					t.Errorf("misc.edge-string-kind[%s] drew %d strings and not %q", kind, len(got), w)
				}
			}
		})
	}
}

// Every string of the table, drawn as a record and read back from each format that can carry it.
func TestMiscEdgeStringsReadBackFromEveryFormat(t *testing.T) {
	cells := edgeStringCells(t)
	if len(cells) < 500 {
		t.Fatalf("edge-string.tsv holds %d strings, want the Big List of Naughty Strings and more", len(cells))
	}
	f := module.Generator(t, fejkdata.WithSeed(2))
	records := map[string]*fejkdata.Record{}
	for range 60000 {
		r, _, err := f.FakeRecordTemplate(edgeStringRecord)
		if err != nil {
			t.Fatal(err)
		}
		records[r.Columns()[0].Value] = r
	}
	for _, cell := range cells {
		r := records[cell]
		if r == nil {
			t.Fatalf("60000 draws of misc.edge-string never drew %q", cell)
		}
		for format, got := range map[string]string{"json": readJSONRecord(t, r), "csv": readCSVRecord(t, r), "sql": readSQLRecord(t, r), "pgcopy": readPGCopyRecord(t, r)} {
			if got != cell {
				t.Errorf("%s reads %q back as %q", format, cell, got)
			}
		}
		if got, want := readTSVRecord(r), strings.NewReplacer("\t", " ", "\r", " ", "\n", " ").Replace(cell); got != want {
			t.Errorf("tsv reads %q back as %q, want %q", cell, got, want)
		}
	}
}

func readJSONRecord(t *testing.T, r *fejkdata.Record) string {
	t.Helper()
	var row map[string]string
	if err := json.Unmarshal([]byte(r.JSON()), &row); err != nil {
		t.Fatalf("%q: %v", r.JSON(), err)
	}
	return row["v"]
}

func readCSVRecord(t *testing.T, r *fejkdata.Record) string {
	t.Helper()
	row, err := csv.NewReader(strings.NewReader(r.CSVLine() + "\n")).Read()
	if err != nil {
		t.Fatalf("%q: %v", r.CSVLine(), err)
	}
	return row[0]
}

func readSQLRecord(t *testing.T, r *fejkdata.Record) string {
	t.Helper()
	line := r.SQLValues()
	quoted, ok := strings.CutPrefix(line, "('")
	if quoted, ok = strings.CutSuffix(quoted, "')"); !ok {
		t.Fatalf("%q is not a row of one string", line)
	}
	return strings.ReplaceAll(quoted, "''", "'")
}

func readPGCopyRecord(t *testing.T, r *fejkdata.Record) string {
	t.Helper()
	var b strings.Builder
	line := r.PGCopyLine()
	for i := 0; i < len(line); i++ {
		if line[i] != '\\' {
			b.WriteByte(line[i])
			continue
		}
		i++
		switch line[i] {
		case 't':
			b.WriteByte('\t')
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case '\\':
			b.WriteByte('\\')
		default:
			n, err := strconv.ParseUint(line[i:i+3], 8, 8)
			if err != nil {
				t.Fatalf("%q: %v", line, err)
			}
			b.WriteByte(byte(n))
			i += 2
		}
	}
	return b.String()
}

func readTSVRecord(r *fejkdata.Record) string {
	return strings.NewReplacer("{{", "{", "}}", "}").Replace(r.TSVLine())
}

// A tab, a line break and a NUL are what a TSV cell can't hold, so a JSON category draws them.
func TestMiscEdgeStringControlReadsBackFromEveryFormat(t *testing.T) {
	f := module.Generator(t, fejkdata.WithSeed(3))
	records := map[string]*fejkdata.Record{}
	for range 400 {
		r, _, err := f.FakeRecordTemplate(`{"format":"{v}","v":"{/misc.edge-string-control}"}`)
		if err != nil {
			t.Fatal(err)
		}
		records[r.Columns()[0].Value] = r
	}
	for _, control := range []string{"\t", "\n", "\r\n", "\x00"} {
		if !anyKey(records, func(v string) bool { return strings.Contains(v, control) }) {
			t.Errorf("misc.edge-string-control drew %d strings, none holding %q", len(records), control)
		}
	}
	for v, r := range records {
		for format, got := range map[string]string{"json": readJSONRecord(t, r), "pgcopy": readPGCopyRecord(t, r), "sql": readSQLRecord(t, r)} {
			if got != v {
				t.Errorf("%s reads %q back as %q", format, v, got)
			}
		}
		if got, want := readCSVRecord(t, r), strings.ReplaceAll(v, "\r\n", "\n"); got != want {
			t.Errorf("csv reads %q back as %q, want %q", v, got, want)
		}
		if got, want := readTSVRecord(r), strings.NewReplacer("\t", " ", "\r", " ", "\n", " ").Replace(v); got != want {
			t.Errorf("tsv reads %q back as %q, want %q", v, got, want)
		}
	}
}

func anyKey(records map[string]*fejkdata.Record, holds func(string) bool) bool {
	for v := range records {
		if holds(v) {
			return true
		}
	}
	return false
}
