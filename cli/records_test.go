package cli

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestRunSQLUnknownCategoryFails(t *testing.T) {
	code, _, errb := runOut("{/nope}", "--data-path", svSE, "--format", "sql")
	if code != 1 {
		t.Fatalf("run = %d, want 1", code)
	}
	if !strings.Contains(errb, "nope") {
		t.Errorf("stderr %q should name the unknown category", errb)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestRunSQLWriteFailureFails(t *testing.T) {
	var errb bytes.Buffer
	code := run("fejkdata", shipped, []string{"--seed", "1", "--format", "sql", "--data-path", recordDir(t)}, machine(1, testDay), strings.NewReader("{/users}"), failingWriter{}, &errb)
	if code != 1 {
		t.Fatalf("run = %d, want 1", code)
	}
	if !strings.Contains(errb.String(), "disk full") {
		t.Errorf("stderr %q should name the write error", errb.String())
	}
}

func TestRunFormatSQLNamesASelectedRowsTableWithoutItsSelector(t *testing.T) {
	dir := regionDir(t)
	if code, out, _ := runOut("{/region[12]}", "--no-shipped-data", "-d", dir, "--format", "sql"); code != 0 || out != `INSERT INTO "region" ("code", "name") VALUES ('12', 'Skåne län');`+"\n" {
		t.Fatalf("--format sql {/region[12]} = %d, %q, want the table named without its selector", code, out)
	}
}

func TestRunRepeatOfZeroWritesNoRecord(t *testing.T) {
	dir := recordDir(t)
	for _, c := range []struct {
		args []string
		want string
	}{
		{nil, ""},
		{[]string{"--format", "json"}, "[]\n"},
		{[]string{"--format", "ndjson"}, ""},
		{[]string{"--format", "csv"}, "first,last\n"},
		{[]string{"--format", "pgcopy"}, ""},
		{[]string{"--format", "sql"}, ""},
		{[]string{"--format", "tsv"}, "first\tlast\n"},
	} {
		t.Run(argsName(c.args), func(t *testing.T) {
			if code, out, errb := runOut("{/users}", append(c.args, "-n", "0", "-d", dir)...); code != 0 || out != c.want {
				t.Errorf("run(-n 0 %v) = %d, %q, %q, want %q", c.args, code, out, errb, c.want)
			}
		})
	}
}

func recordDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	content := `{"format":"{first} {last}","first":["Ada","Bo"],"last":["Lovelace","Ek"]}`
	if err := os.WriteFile(filepath.Join(dir, "users.json"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func eachNDJSONRecord(t *testing.T, out string, check func(record map[string]string)) {
	t.Helper()
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		var record map[string]string
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatalf("ndjson line %q is not one object: %v", line, err)
		}
		check(record)
	}
}

func TestRunRecordJSON(t *testing.T) {
	code, out, errb := runOut("{/users}", "--seed", "1", "--format", "json", "--repeat", "2", "--data-path", recordDir(t))
	if code != 0 {
		t.Fatalf("run = %d, stderr=%q", code, errb)
	}
	var arr []map[string]string
	if err := json.Unmarshal([]byte(out), &arr); err != nil {
		t.Fatalf("json output is not one JSON array: %v\n%q", err, out)
	}
	if len(arr) != 2 || len(arr[0]) != 2 || arr[0]["first"] == "" || arr[0]["last"] == "" {
		t.Fatalf("json output = %q, want an array of two records with first and last columns", out)
	}
}

func TestRunRecordNDJSON(t *testing.T) {
	code, out, errb := runOut("{/users}", "--seed", "1", "--format", "ndjson", "--repeat", "2", "--data-path", recordDir(t))
	if code != 0 {
		t.Fatalf("run = %d, stderr=%q", code, errb)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("ndjson output = %d lines %q, want one object per line", len(lines), out)
	}
	eachNDJSONRecord(t, out, func(record map[string]string) {
		if len(record) != 2 {
			t.Fatalf("ndjson record %v does not hold two columns", record)
		}
	})
}

func TestRunRecordTSVFeedsALaterRun(t *testing.T) {
	writeFile := func(dir, name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	first := t.TempDir()
	writeFile(first, "series.json", `{"columns":{"id":"{seq()}","customer":["Ada","{{x}}"]}}`)
	code, tsv, errb := runOut("{/series}", "--seed", "1", "--format", "tsv", "-n", "30", "-d", first)
	if code != 0 {
		t.Fatalf("tsv run = %d, stderr=%q", code, errb)
	}
	if !strings.HasPrefix(tsv, "id\tcustomer\n") || strings.Count(tsv, "\n") != 31 {
		t.Fatalf("tsv output = %q, want a header and 30 rows", tsv)
	}
	_, truth, _ := runOut("{/series}", "--seed", "1", "--format", "ndjson", "-n", "30", "-d", first)
	valid := map[string]bool{}
	eachNDJSONRecord(t, truth, func(m map[string]string) { valid[m["id"]+" "+m["customer"]] = true })

	second := t.TempDir()
	writeFile(second, "series.tsv", tsv)
	writeFile(second, "series.json", `{"format":"{id}","rows":"series.tsv"}`)
	writeFile(second, "orders.json", `{"columns":{"series_id":"{/series as s}{s.id}","customer":"{s.customer}"}}`)
	code, out, errb := runOut("{/orders}", "--seed", "2", "--format", "ndjson", "-n", "100", "-d", second)
	if code != 0 {
		t.Fatalf("second run = %d, stderr=%q", code, errb)
	}
	seen := map[string]bool{}
	eachNDJSONRecord(t, out, func(m map[string]string) {
		key := m["series_id"] + " " + m["customer"]
		if !valid[key] {
			t.Fatalf("order %q names no series the first run wrote", key)
		}
		seen[m["customer"]] = true
	})
	if !seen["{x}"] || !seen["Ada"] {
		t.Fatalf("customers drawn = %v, want both Ada and the literal {x} the first run wrote as {{x}}", seen)
	}
}

func TestRunRecordCSVRoundTrips(t *testing.T) {
	code, out, errb := runOut("{/users}\r\n", "--seed", "1", "--format", "csv", "--repeat", "3", "--data-path", recordDir(t))
	if code != 0 {
		t.Fatalf("run = %d, stderr=%q", code, errb)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 4 {
		t.Fatalf("csv output = %d lines %q, want a header and 3 rows", len(lines), out)
	}
	if lines[0] != "first,last" {
		t.Fatalf("csv header = %q, want first,last", lines[0])
	}
	r, err := csv.NewReader(strings.NewReader(out)).ReadAll()
	if err != nil {
		t.Fatalf("csv output is not valid CSV: %v", err)
	}
	if len(r) != 4 || len(r[0]) != 2 {
		t.Fatalf("csv parsed to %v, want 4 records of 2 fields", r)
	}
}

func TestRunRecordSQL(t *testing.T) {
	code, out, errb := runOut("{/users}", "--seed", "1", "--format", "sql", "--repeat", "2", "--table", "people", "--data-path", recordDir(t))
	if code != 0 {
		t.Fatalf("run = %d, stderr=%q", code, errb)
	}
	if !regexp.MustCompile(`^INSERT INTO "people" \("first", "last"\) VALUES \('[^']*', '[^']*'\),\('[^']*', '[^']*'\);\n$`).MatchString(out) {
		t.Fatalf("sql output = %q, want one INSERT INTO people of two rows", out)
	}
}

func TestRunRecordSQLStartsANewStatementEveryThousandRows(t *testing.T) {
	code, out, errb := runOut("{/users}", "--seed", "1", "--format", "sql", "--repeat", "2001", "--data-path", recordDir(t))
	if code != 0 {
		t.Fatalf("run = %d, stderr=%q", code, errb)
	}
	statements := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(statements) != 3 {
		t.Fatalf("%d statements, want 3", len(statements))
	}
	for i, want := range []int{1000, 1000, 1} {
		t.Run(fmt.Sprintf("statement %d", i), func(t *testing.T) {
			if !strings.HasPrefix(statements[i], `INSERT INTO "users" ("first", "last") VALUES (`) || !strings.HasSuffix(statements[i], ");") {
				t.Errorf("statement %d = %q, want a whole INSERT", i, statements[i])
			}
			if got := strings.Count(statements[i], "),(") + 1; got != want {
				t.Errorf("statement %d holds %d rows, want %d", i, got, want)
			}
		})
	}
}

func TestRunRecordPGCopyIsOneCopyBlockFedFromStdin(t *testing.T) {
	code, out, errb := runOut("{/users}", "--seed", "1", "--format", "pgcopy", "--repeat", "2", "--table", "people", "--data-path", recordDir(t))
	if code != 0 {
		t.Fatalf("run = %d, stderr=%q", code, errb)
	}
	if !regexp.MustCompile(`^COPY "people" \("first", "last"\) FROM STDIN;\n[^\t\n]+\t[^\t\n]+\n[^\t\n]+\t[^\t\n]+\n\\\.\n$`).MatchString(out) {
		t.Fatalf("pgcopy output = %q, want a COPY line, two tab-separated rows and the \\. terminator", out)
	}
}

func TestRunRecordPGCopyDefaultsItsTableToTheReferencesLastSegment(t *testing.T) {
	code, out, errb := runOut("{/users}", "--seed", "1", "--format", "pgcopy", "--data-path", recordDir(t))
	if code != 0 || !strings.HasPrefix(out, `COPY "users" (`) {
		t.Fatalf("default table = %d, %q, want the reference's last segment; stderr %q", code, out, errb)
	}
}

func TestRunRecordTableNamesASchema(t *testing.T) {
	for format, want := range map[string]string{"sql": `INSERT INTO "auth"."users" (`, "pgcopy": `COPY "auth"."users" (`} {
		code, out, errb := runOut("{/users}", "--seed", "1", "--format", format, "--table", "auth.users", "--data-path", recordDir(t))
		if code != 0 || !strings.HasPrefix(out, want) {
			t.Errorf("--format %s --table auth.users = %d, %q, %q; want %s", format, code, out, errb, want)
		}
	}
}

func TestRunRecordDefaultTable(t *testing.T) {
	code, out, errb := runOut("{/users}", "--seed", "1", "--format", "sql", "--data-path", recordDir(t))
	if code != 0 || !strings.HasPrefix(out, `INSERT INTO "users" (`) {
		t.Fatalf("default table = %d, %q, want the reference's last segment; stderr %q", code, out, errb)
	}
}

func TestRunRecordOfAQuotedLoneReference(t *testing.T) {
	code, out, errb := runOut(`"{/users}"`, "--seed", "1", "--format", "sql", "--data-path", recordDir(t))
	if code != 0 || !strings.HasPrefix(out, `INSERT INTO "users" (`) {
		t.Fatalf("a JSON string holding {/users} = %d, %q, %q; want the record users", code, out, errb)
	}
}

func TestRunRecordRefusesWhitespaceAroundALoneReference(t *testing.T) {
	code, out, errb := runOut("{/users} ", "--format", "csv", "--data-path", recordDir(t))
	if code != 2 || out != "" || !strings.Contains(errb, "whitespace around {/users}") {
		t.Errorf("{/users} and a space = %d, %q, %q; want misuse naming the whitespace", code, out, errb)
	}
}

func TestRunRecordInlineTemplate(t *testing.T) {
	code, out, errb := runOut(`{"format":"{x}","x":["a","b"]}`, "--seed", "1", "--format", "json")
	if code != 0 {
		t.Fatalf("inline record = %d, stderr=%q", code, errb)
	}
	var arr []map[string]string
	if err := json.Unmarshal([]byte(out), &arr); err != nil || len(arr) != 1 || (arr[0]["x"] != "a" && arr[0]["x"] != "b") {
		t.Fatalf("inline record json = %q, want one record with a column x (err %v)", out, err)
	}
}

func TestRunRecordMisuse(t *testing.T) {
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"--format", "yaml"}, "--format takes csv, json, ndjson, pgcopy, sql, text or tsv"},
		{[]string{"--format", "sql", "--table", ""}, "--table names the INSERT target"},
		{[]string{"--format", "pgcopy", "--table", ""}, "--table names the COPY target"},
		{[]string{"--format", "sql", "--table", "auth."}, "--table auth. leaves a name beside a dot empty"},
		{[]string{"--format", "pgcopy", "--table", ".users"}, "--table .users leaves a name beside a dot empty"},
		{[]string{"--format", "sql", "--table", "auth..users"}, "--table auth..users leaves a name beside a dot empty"},
		{[]string{"--format", "pgcopy", "--separator", ","}, "--separator joins text renders; --format pgcopy always separates fields with a tab"},
		{[]string{"--format", "csv", "--separator", ";"}, `--separator joins text renders; --format csv always separates fields with ","`},
		{[]string{"--format", "tsv", "--separator", ","}, "--separator joins text renders; --format tsv always separates fields with a tab"},
		{[]string{"--format", "json", "--separator", ","}, "--separator joins text renders"},
		{[]string{"--format", "ndjson", "--separator", ","}, "--separator joins text renders"},
		{[]string{"--format", "sql", "--separator", ","}, "--separator joins text renders"},
	} {
		t.Run(argsName(c.args), func(t *testing.T) {
			code, out, errb := runOut("{/users}", c.args...)
			if code != 2 || out != "" || !strings.Contains(errb, c.want) {
				t.Errorf("run(%v) = %d, %q, %q; want misuse naming %q", c.args, code, out, errb, c.want)
			}
		})
	}
}

func nullDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	content := `{"columns":{"first":"Ada","gone":null,"word":"NULL"}}`
	if err := os.WriteFile(filepath.Join(dir, "users.json"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestRunRecordCSVNullTextSpellsANullAndQuotesAValueEqualToIt(t *testing.T) {
	for _, c := range []struct {
		args []string
		want string
	}{
		{nil, "first,gone,word\nAda,,NULL\n"},
		{[]string{"--null-text", "NULL"}, "first,gone,word\nAda,NULL,\"NULL\"\n"},
		{[]string{"--null-text=\\N"}, "first,gone,word\nAda,\\N,NULL\n"},
		{[]string{"--null-text", "NULL", "-n", "0"}, "first,gone,word\n"},
	} {
		t.Run(argsName(c.args), func(t *testing.T) {
			code, out, errb := runOut("{/users}", append([]string{"--format", "csv", "-d", nullDir(t)}, c.args...)...)
			if code != 0 || out != c.want {
				t.Errorf("run(%v) = %d, %q, %q, want %q", c.args, code, out, errb, c.want)
			}
		})
	}
}

func TestRunNullTextIsRefusedOutsideCSVAndWhereCSVWouldQuoteIt(t *testing.T) {
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"--null-text", "NULL"}, "--null-text spells a null in --format csv; --format text writes no record"},
		{[]string{"--null-text", "NULL", "--format", "json"}, "--null-text spells a null in --format csv; --format json writes null"},
		{[]string{"--null-text", "NULL", "--format", "ndjson"}, "--null-text spells a null in --format csv; --format ndjson writes null"},
		{[]string{"--null-text", "NULL", "--format", "tsv"}, "--null-text spells a null in --format csv; --format tsv writes a null as an empty cell"},
		{[]string{"--null-text", "NULL", "--format", "pgcopy"}, `--null-text spells a null in --format csv; --format pgcopy writes \N`},
		{[]string{"--null-text", "NULL", "--format", "sql"}, "--null-text spells a null in --format csv; --format sql writes NULL"},
		{[]string{"--format", "csv", "--null-text", "a,b"}, `--null-text "a,b" would be quoted in csv, and a quoted field loads as text; use one with no comma, quote, line break or leading space, and not \.`},
		{[]string{"--format", "csv", "--null-text", " x"}, `--null-text " x" would be quoted in csv`},
	} {
		t.Run(argsName(c.args), func(t *testing.T) {
			code, out, errb := runOut("{/users}", append(c.args, "-d", nullDir(t))...)
			if code != 2 || out != "" || !strings.Contains(errb, c.want) {
				t.Errorf("run(%v) = %d, %q, %q; want misuse naming %q", c.args, code, out, errb, c.want)
			}
		})
	}
}

func TestRunListIgnoresNullText(t *testing.T) {
	if code, _, errb := runOut("", "--list", "--null-text", "NULL", "-d", nullDir(t)); code != 0 {
		t.Errorf("run(--list --null-text NULL) = %d, %q, want it ignored, as --format is", code, errb)
	}
}

func TestRunRecordOnABareValueIsRuntimeError(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "word.json"), []byte(`["a","b"]`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errb := runOut("{/word}", "--format", "json", "--data-path", dir)
	if code != 1 {
		t.Fatalf("record on a choice = %d, want exit 1 (runtime error), stderr %q", code, errb)
	}
}

func TestRunRecordRejectsARepeatOnACategoryReadByReference(t *testing.T) {
	dir := t.TempDir()
	content := `{"format":"{a}-","repeat":3,"separator":"|","a":["x","y"]}`
	if err := os.WriteFile(filepath.Join(dir, "rep.json"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errb := runOut("{/rep}", "--format", "json", "--data-path", dir)
	if code != 1 || !strings.Contains(errb, "carries repeat 3") {
		t.Errorf("record on a repeating path = %d, %q; want exit 1 naming the repeat", code, errb)
	}
	code, out, errb := runOut(strings.Replace(content, `"separator":"|",`, "", 1), "--format", "ndjson", "--seed", "1")
	if code != 0 || strings.Count(out, "\n") != 3 || !strings.HasPrefix(out, `{"a":"`) {
		t.Errorf("a repeating template on stdin = %d, %q, stderr %q; want its repeat as 3 records", code, out, errb)
	}
	if code, out, _ := runOut("{/rep}", "--seed", "1", "--data-path", dir); code != 0 || strings.TrimSpace(out) != "x-|x-|x-" {
		t.Errorf("text view = %d, %q; want the repeat still composed", code, out)
	}
}

// TestRunRecordOfAPathWithNoColumns pins the way out of asking a choice or a bare format
// for columns: the record to write, and the quoting a shell needs to take it. The
// template is well-formed and only the data cannot serve it, so the code is 1.
func TestRunRecordOfAPathWithNoColumns(t *testing.T) {
	for category, wrapper := range map[string]string{
		"sv_SE.personnummer-12": `{"columns":{"personnummer-12":"{/sv_SE.personnummer-12}"}}`,
		"sv_SE.time":            `{"columns":{"time":"{/sv_SE.time}"}}`,
	} {
		t.Run(category, func(t *testing.T) {
			code, out, errb := runOut("{/"+category+"}", "--format", "csv")
			if code != 1 {
				t.Fatalf("run(--format csv) of {/%s} = %d, want 1", category, code)
			}
			if !strings.Contains(errb, wrapper) {
				t.Errorf("{/%s}: stderr = %q, want it to name %s", category, errb, wrapper)
			}
			if !strings.Contains(errb, "single quotes") {
				t.Errorf("{/%s}: stderr = %q, want it to name %s", category, errb, "single quotes")
			}
			if out != "" {
				t.Errorf("{/%s}: stdout = %q, want nothing", category, out)
			}
		})
	}
}

func TestRunRecordWritesColumnsInTheOrderTheTemplateListsItsFields(t *testing.T) {
	const template = `{"columns":{"zip":"1","city":"2","age":"3"}}`
	for format, want := range map[string]string{
		"csv":    "zip,city,age\n1,2,3\n",
		"tsv":    "zip\tcity\tage\n1\t2\t3\n",
		"ndjson": `{"zip":"1","city":"2","age":"3"}` + "\n",
		"sql":    `INSERT INTO "t" ("zip", "city", "age") VALUES ('1', '2', '3');` + "\n",
	} {
		code, out, errb := runOut(template, "--seed", "1", "--format", format, "--table", "t")
		if code != 0 || out != want {
			t.Errorf("--format %s = %d, %q, want %q (stderr %q)", format, code, out, want, errb)
		}
	}
}

func TestRunListIgnoresTable(t *testing.T) {
	if code, _, errb := runOut("", "--list", "--format", "sql", "--table", "auth.", "-d", recordDir(t)); code != 0 {
		t.Errorf("run(--list --format sql --table auth.) = %d, %q, want it ignored, as --format is", code, errb)
	}
}
