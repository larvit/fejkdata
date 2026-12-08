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

func TestRunRefusesSeparatorOverAnObjectsRecordOutput(t *testing.T) {
	stdin := `{"columns":{"id":"1"},"output":"csv"}`
	code, out, errb := runOut(stdin, "--no-shipped-data", "--separator", ",")
	if code != 2 || out != "" || !strings.Contains(errb, "separator joins text renders") {
		t.Errorf("%s --separator , = %d, %q, stderr %q; want exit 2 naming the separator", stdin, code, out, errb)
	}
}
