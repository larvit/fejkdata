package cli

import (
	"strings"
	"testing"
)

func TestRunWritesATemplatesOwnRepeatAndOutput(t *testing.T) {
	for _, c := range []struct {
		name, stdin string
		args        []string
		want        string
	}{
		{"a text template's repeat", `{"format":"{seq()}","repeat":3,"separator":","}`, nil, "1,2,3"},
		{"-n replaces it, and does not nest", `{"format":"{seq()}","repeat":3,"separator":","}`, []string{"-n", "2"}, "1,2"},
		{"--separator replaces the template's", `{"format":"{seq()}","repeat":3,"separator":","}`, []string{"--separator", "-"}, "1-2-3"},
		{"-n sets a repeat the template leaves out", `{"format":"{seq()}","separator":","}`, []string{"-n", "2"}, "1,2"},
		{"a record's repeat is its rows", `{"columns":{"id":"{seq()}"},"repeat":3}`, []string{"--format", "csv"}, "id\n1\n2\n3\n"},
		{"-n replaces a record's repeat", `{"columns":{"id":"{seq()}"},"repeat":3}`, []string{"--format", "csv", "-n", "2"}, "id\n1\n2\n"},
		{"-n 0 keeps the header", `{"columns":{"id":"{seq()}"},"repeat":3}`, []string{"--format", "csv", "-n", "0"}, "id\n"},
		{"the template's output", `{"columns":{"id":"{seq()}"},"repeat":2,"output":"csv"}`, nil, "id\n1\n2\n"},
		{"--format replaces it", `{"columns":{"id":"{seq()}"},"repeat":2,"output":"csv"}`, []string{"--format", "ndjson"}, "{\"id\":\"1\"}\n{\"id\":\"2\"}\n"},
		{"--format sql names records", `{"columns":{"id":"7"}}`, []string{"--format", "sql"}, "INSERT INTO \"records\" (\"id\") VALUES ('7');\n"},
		{"--table names the target", `{"columns":{"id":"7"},"output":"csv"}`, []string{"--format", "sql", "--table", "app.users"}, "INSERT INTO \"app\".\"users\" (\"id\") VALUES ('7');\n"},
		{"--null-text spells a null", `{"columns":{"id":null}}`, []string{"--format", "csv", "--null-text", "NULL"}, "id\nNULL\n"},
		{"whitespace around the object", " {\"format\":\"{seq()}\",\"repeat\":2}\n", nil, "12"},
		{"a top repeat above the nested cap", `{"format":"","repeat":1048577}`, nil, ""},
	} {
		code, out, errb := runOut(c.stdin, c.args...)
		if code != 0 || out != c.want {
			t.Errorf("%s: %s with %v = %d, %q, stderr %q; want %q", c.name, c.stdin, c.args, code, out, errb, c.want)
		}
	}
}

func TestRunReadsALoneReferenceInAnObjectAsItsRecord(t *testing.T) {
	dir := writeDataFiles(t, map[string]string{"users.json": `{"columns":{"id":"{seq()}"}}`})
	code, out, errb := runOut(`{"format":"{/users}","repeat":2}`, "--format", "sql", "-d", dir, "--no-shipped-data")
	if want := "INSERT INTO \"users\" (\"id\") VALUES ('1'),('2');\n"; code != 0 || out != want {
		t.Errorf("run = %d, %q, stderr %q; want %q", code, out, errb, want)
	}
}

func TestRunRefusesATemplateItCannotWriteAsMisuse(t *testing.T) {
	for stdin, want := range map[string]string{
		`{"format":"a","output":"xml"}`:  `"xml"`,
		`{"format":"a","repeat":-1}`:     "repeat",
		`{"format":"a","output":"csv"}`:  "no columns",
		`{"format":"{/nothing.at.all}"}`: "nothing",
	} {
		code, out, errb := runOut(stdin, "--no-shipped-data")
		if code != 2 || out != "" || !strings.Contains(errb, want) {
			t.Errorf("%s = %d, %q, stderr %q; want exit 2 naming %s", stdin, code, out, errb, want)
		}
	}
}

func TestRunSetsTableAndNullTextOnAnObjectsOwnOutput(t *testing.T) {
	for _, c := range []struct {
		name, stdin string
		args        []string
		want        string
	}{
		{"--table names the target of the object's sql", `{"columns":{"id":"{seq()}"},"repeat":2,"output":"sql"}`, []string{"--table", "app.users"}, "INSERT INTO \"app\".\"users\" (\"id\") VALUES ('1'),('2');\n"},
		{"--table replaces the object's table", `{"columns":{"id":"7"},"output":{"sql":{"table":"t"}}}`, []string{"--table", "u"}, "INSERT INTO \"u\" (\"id\") VALUES ('7');\n"},
		{"--table names the target of the object's pgcopy", `{"columns":{"id":"7"},"output":"pgcopy"}`, []string{"--table", "u"}, "COPY \"u\" (\"id\") FROM STDIN;\n7\n\\.\n"},
		{"--table is ignored under the object's csv", `{"columns":{"id":"7"},"output":"csv"}`, []string{"--table", "u"}, "id\n7\n"},
		{"--table is ignored under an object with no output", `{"format":"a"}`, []string{"--table", "u"}, "a"},
		{"--null-text spells a null in the object's csv", `{"columns":{"id":null},"output":"csv"}`, []string{"--null-text", "NULL"}, "id\nNULL\n"},
		{"--null-text replaces the object's", `{"columns":{"id":null},"output":{"csv":{"null-text":"X"}}}`, []string{"--null-text", "NULL"}, "id\nNULL\n"},
		{"-n keeps the object's settings", `{"columns":{"id":"7"},"output":{"sql":{"table":"t"}}}`, []string{"-n", "2"}, "INSERT INTO \"t\" (\"id\") VALUES ('7'),('7');\n"},
		{"--format drops the object's settings", `{"columns":{"id":"7"},"output":{"sql":{"table":"t"}}}`, []string{"--format", "pgcopy"}, "COPY \"records\" (\"id\") FROM STDIN;\n7\n\\.\n"},
	} {
		code, out, errb := runOut(c.stdin, append(c.args, "--no-shipped-data")...)
		if code != 0 || out != c.want {
			t.Errorf("%s: %s with %v = %d, %q, stderr %q; want %q", c.name, c.stdin, c.args, code, out, errb, c.want)
		}
	}
}

func TestRunRefusesAFlagTheObjectsOutputCannotTake(t *testing.T) {
	for _, c := range []struct {
		stdin string
		args  []string
		want  string
	}{
		{`{"columns":{"id":null},"output":"sql"}`, []string{"--null-text", "NULL"}, `--null-text spells a null in --format csv; output "sql" writes NULL`},
		{`{"columns":{"id":null}}`, []string{"--null-text", "NULL"}, "--null-text spells a null in --format csv; --format text writes no record"},
		{`{"columns":{"id":null},"output":"csv"}`, []string{"--null-text", "a,b"}, `--null-text "a,b" would be quoted in csv`},
		{`{"columns":{"id":null},"output":{"csv":{"null-text":"a,b"}}}`, nil, `output's "null-text" is "a,b", which csv would quote`},
		{`{"columns":{"id":"1"},"output":"sql"}`, []string{"--table", ""}, "--table names the INSERT target, so it cannot be empty"},
		{`{"columns":{"id":"1"},"output":"xml"}`, []string{"--null-text", "NULL"}, `got "xml"`},
		{`{"columns":{"id":"1"},"output":{"csv":null}}`, []string{"--null-text", "NULL"}, `output's "csv" takes an object of its settings`},
		{`{"columns":{"id":"1"},"output":"csv"}`, []string{"--separator", ","}, `--separator joins text renders; output "csv" always separates fields with ","`},
		{`{"columns":{"id":"1"},"output":"text"}`, []string{"--separator", ",", "--format", "csv"}, `--separator joins text renders; --format csv always separates fields with ","`},
	} {
		code, out, errb := runOut(c.stdin, append(c.args, "--no-shipped-data")...)
		if code != 2 || out != "" || !strings.Contains(errb, c.want) {
			t.Errorf("%s with %v = %d, %q, stderr %q; want exit 2 saying %s", c.stdin, c.args, code, out, errb, c.want)
		}
	}
}

func TestRunReadsAKeyInAnotherCaseAsAField(t *testing.T) {
	for _, c := range []struct {
		name, stdin string
		args        []string
		want        string
	}{
		{"-n", `{"format":"{Output} ","Output":"o"}`, []string{"-n", "3"}, "o o o "},
		{"--separator", `{"format":"{Output}","Output":"o"}`, []string{"--separator", "|", "-n", "2"}, "o|o"},
		{"a formatter's name", `{"format":"{OUTPUT}","OUTPUT":"csv"}`, []string{"--separator", "|", "-n", "2"}, "csv|csv"},
		{"after the object's output", `{"format":"{Output} ","output":"text","Output":"o"}`, []string{"-n", "3"}, "o o o "},
		{"--table", `{"format":"{Output}","output":"sql","Output":"o"}`, []string{"--table", "u", "-n", "2"}, "INSERT INTO \"u\" (\"Output\") VALUES ('o'),('o');\n"},
		{"--format", `{"format":"{Output}","Output":"o"}`, []string{"--format", "csv", "-n", "2"}, "Output\no\no\n"},
		{"repeat and separator", `{"format":"{Repeat}{Separator}","Repeat":"r","Separator":"s"}`, []string{"--separator", "|", "-n", "2"}, "rs|rs"},
	} {
		code, out, errb := runOut(c.stdin, append(c.args, "--no-shipped-data")...)
		if code != 0 || out != c.want {
			t.Errorf("%s: %s with %v = %d, %q, stderr %q; want %q", c.name, c.stdin, c.args, code, out, errb, c.want)
		}
	}
}

func TestRunIgnoresAnObjectsOwnSeparatorUnderARecordFormat(t *testing.T) {
	for stdin, args := range map[string][]string{
		`{"columns":{"id":"{seq()}"},"repeat":2,"separator":"|","output":"csv"}`: nil,
		`{"columns":{"id":"{seq()}"},"repeat":2,"separator":"|"}`:                {"--format", "csv"},
	} {
		code, out, errb := runOut(stdin, append(args, "--no-shipped-data")...)
		if want := "id\n1\n2\n"; code != 0 || out != want {
			t.Errorf("%s with %v = %d, %q, stderr %q; want %q", stdin, args, code, out, errb, want)
		}
	}
}
