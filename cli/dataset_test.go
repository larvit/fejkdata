package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const shopDataset = `{ "output": "sql", "dataset": {
	"customers": { "repeat": 2, "columns": { "id": "{seq()}", "name": ["Ada", "Bo", "Cy"] } },
	"orders":    { "repeat": 3, "columns": { "id": "{seq()}", "customer_id": "{/dataset.customers as c}{c.id}" } } } }`

func TestRunWritesEachEntryOfADatasetOnStdin(t *testing.T) {
	code, out, errb := runOut(shopDataset, "--no-shipped-data", "--seed", "1")
	if code != 0 || strings.Count(out, "\n") != 2 {
		t.Fatalf("run = %d, %q, stderr %q; want one INSERT per entry", code, out, errb)
	}
	customers, orders, _ := strings.Cut(out, "\n")
	if !strings.HasPrefix(customers, `INSERT INTO "customers" ("id", "name") VALUES ('1',`) || strings.Count(orders, "),(") != 2 || !strings.HasPrefix(orders, `INSERT INTO "orders" ("id", "customer_id") VALUES `) {
		t.Errorf("run = %q, want 2 customers ahead of 3 orders, each in the table its key names", out)
	}
}

func TestRunWritesADatasetsEntriesToFilesUnderOutDir(t *testing.T) {
	out := t.TempDir()
	code, stdout, errb := runOut(shopDataset, "--no-shipped-data", "--seed", "1", "--format", "csv", "--out-dir", out)
	if code != 0 || stdout != "" {
		t.Fatalf("run = %d, %q, stderr %q; want nothing on stdout", code, stdout, errb)
	}
	if rows := csvFile(t, filepath.Join(out, "orders.csv")); len(rows) != 4 || strings.Join(rows[0], ",") != "id,customer_id" {
		t.Errorf("orders.csv = %v, want a header over 3 orders", rows)
	}
	if rows := csvFile(t, filepath.Join(out, "customers.csv")); len(rows) != 3 {
		t.Errorf("customers.csv = %v, want a header over 2 customers", rows)
	}
}

func TestPrintTemplatePrintsTheDatasetThatEmitAndTableMake(t *testing.T) {
	for _, c := range []struct {
		name, stdin string
		args        []string
		want        string
	}{
		{"--emit alone makes an entry per flag", "", []string{"--format", "sql", "--emit", "customers=2", "--emit", "orders=3/customers"},
			`{"dataset":{"customers":{"format":"{/customers}","repeat":2},"orders":{"format":"{/orders}","repeat":3,"per":"customers"}},"output":{"sql":{}}}`},
		{"--table sets one entry's table", "", []string{"--format", "sql", "--emit", "customers=2", "--table", "customers=app.people"},
			`{"dataset":{"customers":{"format":"{/customers}","repeat":2,"output":{"sql":{"table":"app.people"}}}},"output":{"sql":{}}}`},
		{"--table is left out under a format with no table", "", []string{"--format", "csv", "--emit", "customers=2", "--table", "customers=people"},
			`{"dataset":{"customers":{"format":"{/customers}","repeat":2}},"output":{"csv":{}}}`},
		{"--emit sets the repeat of an entry stdin holds, and adds one it lacks", `{"output":"sql","dataset":{"orders":{"repeat":1,"per":"customers","columns":{"c":"{/dataset.customers as c}{c.id}"}}}}`,
			[]string{"--emit", "orders=4", "--emit", "customers=2"},
			`{"output":"sql","dataset":{"orders":{"repeat":4,"per":"customers","columns":{"c":"{/dataset.customers as c}{c.id}"}},"customers":{"format":"{/customers}","repeat":2}}}`},
		{"--table keeps the settings an entry's output holds", `{"output":{"csv":{"null-text":"NULL"}},"dataset":{"a":{"output":{"sql":{"table":"x"}},"columns":{"id":"1"}}}}`,
			[]string{"--format", "sql", "--table", "a=y"},
			`{"dataset":{"a":{"output":{"sql":{"table":"y"}},"columns":{"id":"1"}}},"output":{"sql":{}}}`},
		{"a dataset with no flag stays as written", shopDataset, nil, shopDataset},
	} {
		code, out, errb := runOut(c.stdin, append([]string{"--print-template"}, c.args...)...)
		if code != 0 || out != c.want+"\n" {
			t.Errorf("%s: %v = %d, %q, stderr %q; want %q", c.name, c.args, code, out, errb, c.want)
		}
	}
}

func TestRunEmitWritesWhatItsPrintedTemplateWrites(t *testing.T) {
	dir := emitDir(t)
	flags := []string{"--format", "sql", "--emit", "customers=3", "--emit", "orders=2/customers", "--table", "orders=shop.orders"}
	code, want, errb := runEmit(dir, flags...)
	if code != 0 || !strings.Contains(want, `INSERT INTO "shop"."orders"`) {
		t.Fatalf("run = %d, %q, stderr %q", code, want, errb)
	}
	_, template, _ := runEmit(dir, append(flags, "--print-template")...)
	if code, out, errb := runOut(strings.TrimSuffix(template, "\n"), "--no-shipped-data", "-d", dir); code != 0 || out != want {
		t.Errorf("the printed template %s = %d, %q, stderr %q; want the flags' %q", template, code, out, errb, want)
	}
}

func TestRunRefusesAFlagOrTemplateThatFitsNoDataset(t *testing.T) {
	record := `{ "columns": { "id": "{seq()}" } }`
	for _, c := range []struct {
		name, stdin string
		args        []string
		want        []string
	}{
		{"--repeat beside a dataset", shopDataset, []string{"-n", "3"}, []string{"--repeat", `"dataset"`, `"repeat"`}},
		{"--emit beside a template with no dataset", record, []string{"--format", "sql", "--emit", "customers=1"}, []string{"--emit", "stdin", `"dataset"`}},
		{"--out-dir beside a template with no dataset", record, []string{"--format", "csv", "--out-dir", "x"}, []string{"--out-dir", `"dataset"`, "--emit"}},
		{"two entries in one csv stream", shopDataset, []string{"--format", "csv"}, []string{"--out-dir", "csv", "sql or pgcopy"}},
		{"--table naming no entry", shopDataset, []string{"--table", "people=t"}, []string{"--table people=t", "customers"}},
		{"--table with no entry before its target", shopDataset, []string{"--table", "t"}, []string{"--table customers=<target>"}},
		{"--separator", shopDataset, []string{"--separator", ","}, []string{"--separator"}},
		{"a dataset with no record format", `{ "dataset": { "a": { "columns": { "id": "1" } } } }`, nil, []string{"--format", `"output"`}},
		{"a dataset written twice", `{ "output": "sql", "dataset": { "a": { "columns": { "id": "1" } } }, "dataset": [] }`, nil, []string{`"dataset" is written twice`}},
		{"an entry written twice", `{ "output": "sql", "dataset": { "a": { "columns": { "id": "1" } }, "a": { "columns": { "id": "2" } } } }`, []string{"--emit", "a=2"}, []string{`"dataset": "a" is written twice`}},
		{"a key written twice in an entry", `{ "output": "sql", "dataset": { "p": { "repeat": 1, "repeat": 5, "columns": { "c": "1" } } } }`, []string{"--emit", "p=3"}, []string{`"dataset": "p": "repeat" is written twice`}},
		{"--format beside an entry's output of another format", `{ "output": "sql", "dataset": { "orders": { "output": { "sql": { "table": "t" } }, "columns": { "id": "1" } } } }`, []string{"--format", "csv"},
			[]string{"--format csv", `"orders"`, `"output"`}},
		{"a read of an entry the dataset lacks", `{ "output": "sql", "dataset": { "orders": { "columns": { "c": "{/dataset.customers.id}" } } } }`, nil,
			[]string{"/dataset.customers.id", "the rows this run wrote", "not a category"}},
		{"a mistake in an entry written inline", `{ "output": "sql", "dataset": { "orders": { "columns": { "c": "{/run.customers.id}" } } } }`, nil,
			[]string{"dataset.orders.c", "/dataset.customers.id"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, out, errb := runOut(c.stdin, append([]string{"--no-shipped-data", "--seed", "1"}, c.args...)...)
			if code != 2 || out != "" {
				t.Fatalf("run = %d, stdout %q, stderr %q; want exit 2 and no output", code, out, errb)
			}
			for _, want := range c.want {
				if !strings.Contains(errb, want) {
					t.Errorf("stderr %q should say %q", errb, want)
				}
			}
		})
	}
}

func TestRunRefusesAKeyWrittenTwiceThatAFlagRewrites(t *testing.T) {
	for _, c := range []struct {
		name, stdin, key string
		args             []string
	}{
		{"--format over output", `{"output":"sql","output":"csv","columns":{"c":"1"}}`, "output", []string{"--format", "csv"}},
		{"--null-text over output", `{"output":"csv","output":"csv","columns":{"c":"1"}}`, "output", []string{"--null-text", "-"}},
		{"--format over a dataset's output", `{"output":"sql","output":"sql","dataset":{"a":{"columns":{"c":"1"}}}}`, "output", []string{"--format", "sql"}},
		{"-n over repeat", `{"repeat":1,"repeat":2,"format":"x"}`, "repeat", []string{"-n", "3"}},
		{"--separator over separator", `{"separator":",","separator":";","format":"x"}`, "separator", []string{"--separator", "|"}},
		{"--null-text over a key twice inside output", `{"output":{"csv":{"null-text":"a","null-text":"b"}},"columns":{"c":"1"}}`, "null-text", []string{"--null-text", "-"}},
		{"--print-template on one template", `{"repeat":1,"repeat":2,"format":"x"}`, "repeat", []string{"-n", "3", "--print-template"}},
		{"--print-template on a dataset", `{"output":"sql","dataset":{"a":{"repeat":1,"repeat":2,"columns":{"c":"1"}}}}`, "repeat", []string{"--emit", "a=3", "--print-template"}},
		{"--emit on a template with no dataset", `{"format":"a","format":"b"}`, "format", []string{"--emit", "a=1"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, out, errb := runOut(c.stdin, append([]string{"--no-shipped-data", "--seed", "1"}, c.args...)...)
			if want := `"` + c.key + `" is written twice`; code != 2 || out != "" || !strings.Contains(errb, want) {
				t.Errorf("run = %d, stdout %q, stderr %q; want exit 2 and %q", code, out, errb, want)
			}
		})
	}
}

func TestRunFailsOnADatasetEntryWithNoColumnsAsOnALoneReferenceWithNone(t *testing.T) {
	code, out, errb := runOut(`{ "output": "sql", "dataset": { "a": { "format": "x" } } }`, "--no-shipped-data", "--seed", "1")
	if code != 1 || out != "" || !strings.Contains(errb, `dataset's "a" has no fields`) {
		t.Errorf("run = %d, %q, stderr %q; want exit 1 naming the entry a", code, out, errb)
	}
}

func TestRunLeadsWithTheFieldNamedDatasetWhereItHoldsNoEntries(t *testing.T) {
	code, out, errb := runOut(`{"format":"{dataset}","dataset":["a","b"]}`, "--no-shipped-data", "--seed", "1")
	if code != 2 || out != "" || !strings.HasPrefix(errb, `fejkdata: a field of the template being run that is named "dataset" needs another name`) || strings.Contains(errb, "--format") {
		t.Errorf("run = %d, %q, stderr %q; want exit 2 leading with the field named dataset, and no --format", code, out, errb)
	}
}

func TestRunRefusesAnEntryKeyThatWouldLeaveOutDir(t *testing.T) {
	parent := t.TempDir()
	out := filepath.Join(parent, "out")
	for _, key := range []string{"../escaped", "a/b", `a\\b`, ".."} {
		code, _, errb := runOut(`{ "output": "csv", "dataset": { "`+key+`": { "columns": { "id": "1" } } } }`, "--no-shipped-data", "--seed", "1", "--out-dir", out)
		if code != 2 || !strings.Contains(errb, "dataset") {
			t.Errorf("an entry named %s = %d, stderr %q; want exit 2", key, code, errb)
		}
	}
	entries, err := os.ReadDir(parent)
	if err != nil || len(entries) != 0 {
		t.Errorf("the run left %v in the folder above --out-dir (%v), want no file written", entries, err)
	}
}

func TestPrintTemplateOverADatasetOnStdinPrintsEveryEntryWithoutItsWhitespace(t *testing.T) {
	const stdin = `{ "dataset": { "customers": { "format": "{/customers}", "repeat": 2 } }, "output": { "sql": {} } }`
	const want = `{"dataset":{"customers":{"format":"{/customers}","repeat":2},"orders":{"format":"{/orders}","repeat":3}},"output":{"sql":{}}}` + "\n"
	if code, out, errb := runOut(stdin, "--emit", "orders=3", "--print-template"); code != 0 || out != want {
		t.Errorf("run = %d, %q, stderr %q; want %q", code, out, errb, want)
	}
}

func TestPrintTemplateSetsATableAloneOnAnEntryOfADatasetOnStdin(t *testing.T) {
	const stdin = `{"dataset":{"customers":{"format":"{/customers}","repeat":2}},"output":{"sql":{}}}`
	const want = `{"dataset":{"customers":{"format":"{/customers}","repeat":2,"output":{"sql":{"table":"shop.customers"}}}},"output":{"sql":{}}}` + "\n"
	if code, out, errb := runOut(stdin, "--table", "customers=shop.customers", "--print-template"); code != 0 || out != want {
		t.Errorf("run = %d, %q, stderr %q; want %q", code, out, errb, want)
	}
}

func TestADatasetFollowedByOtherTextOnStdinIsNoDatasetForAFlagToSet(t *testing.T) {
	stdin := `{ "output": "sql", "dataset": { "a": { "columns": { "id": "1" } } } } trailing`
	if code, out, errb := runOut(stdin, "--no-shipped-data", "--format", "sql"); code == 0 || out != "" || errb == "" {
		t.Errorf("run = %d, stdout %q, stderr %q; want a refusal, and no record of a dataset", code, out, errb)
	}
	_, out, _ := runOut(stdin, "--no-shipped-data", "--format", "sql", "--print-template")
	if strings.Contains(out, `"dataset":`) || !strings.Contains(out, "trailing") {
		t.Errorf("--print-template printed %q; want stdin as a format string, with the text after the object", out)
	}
}

func TestRunNamesTheMistakeInADatasetsOutputUnderNullTextAsWithout(t *testing.T) {
	const dataset = `"dataset":{"a":{"columns":{"c":"1"}}}}`
	for _, output := range []string{`{"csv":5}`, `{"sql":[]}`, `{"csv":{},"sql":{}}`, `5`} {
		for _, emit := range [][]string{nil, {"--emit", "a=1"}} {
			stdin := `{"output":` + output + `,` + dataset
			args := append([]string{"--no-shipped-data", "--seed", "1"}, emit...)
			code, _, want := runOut(stdin, args...)
			gotCode, out, got := runOut(stdin, append(args, "--null-text", "-")...)
			if gotCode != code || out != "" || got != want {
				t.Errorf("output %s %v under --null-text = %d, %q, stderr %q; want %d and stderr %q", output, emit, gotCode, out, got, code, want)
			}
		}
	}
}
