package load

import (
	"strings"
	"testing"

	"github.com/larvit/fejkdata/internal/jsonvalue"
)

func splitDataset(t *testing.T, template string) (Dataset, bool, error) {
	t.Helper()
	v, err := jsonvalue.Decode([]byte(template))
	if err != nil {
		t.Fatal(err)
	}
	return SplitDataset(v)
}

func TestSplitDatasetReadsEachEntryInTheOrderWritten(t *testing.T) {
	d, declared, err := splitDataset(t, `{"output":"sql","dataset":{
		"orders":{"repeat":5,"per":"customers","output":{"sql":{"table":"app.orders"}},"columns":{"id":"{seq()}"},"weight":"id"},
		"customers":{"format":"{/shop.customers}","repeat":100},
		"one":{"columns":{"id":"1"}}}}`)
	if err != nil || !declared {
		t.Fatalf("SplitDataset = %v, declared %v", err, declared)
	}
	if d.Output.Formatter != "sql" || len(d.Entries) != 3 {
		t.Fatalf("dataset = %+v, want sql and three entries", d)
	}
	orders, customers, one := d.Entries[0], d.Entries[1], d.Entries[2]
	if orders.Name != "orders" || orders.Repeat != 5 || orders.Per != "customers" || orders.Output.Settings["table"] != "app.orders" || orders.Reference != "" {
		t.Errorf("orders = %+v, want 5 per customers into app.orders, inline", orders)
	}
	if got, want := jsonvalue.Compact(orders.Template.Any()), `{"columns":{"id":"{seq()}"},"weight":"id"}`; got != want {
		t.Errorf("orders' template = %s, want %s", got, want)
	}
	if customers.Name != "customers" || customers.Repeat != 100 || customers.Per != "" || customers.Reference != "shop.customers" || customers.Output.Formatter != "sql" || len(customers.Output.Settings) != 0 {
		t.Errorf("customers = %+v, want 100 of /shop.customers as sql, with no setting", customers)
	}
	if one.Repeat != 1 || one.Output.Formatter != "sql" {
		t.Errorf("one = %+v, want one sql record", one)
	}
}

func TestSplitDatasetLeavesATemplateWithoutOne(t *testing.T) {
	for _, template := range []string{`{"format":"a","repeat":2}`, `"dataset"`, `["dataset"]`} {
		if _, declared, err := splitDataset(t, template); declared || err != nil {
			t.Errorf("SplitDataset(%s) = declared %v, %v; want neither", template, declared, err)
		}
	}
}

func TestSplitDatasetLeadsWithTheFieldNamedDatasetWhereItHoldsNoObject(t *testing.T) {
	for _, template := range []string{`{"output":"csv","dataset":[]}`, `{"format":"{dataset}","dataset":["a","b"]}`} {
		_, _, err := splitDataset(t, template)
		if err == nil || !strings.HasPrefix(err.Error(), `a field of the template being run that is named "dataset" needs another name`) {
			t.Errorf("SplitDataset(%s) = %v, want it to lead with the field named dataset", template, err)
		}
	}
}

func TestSplitDatasetRefuses(t *testing.T) {
	for _, tc := range []struct{ template, want string }{
		{`{"output":"csv","dataset":{"a":{"columns":{"id":"1"}}},"repeat":3}`, `"repeat" beside "dataset"`},
		{`{"output":"csv","dataset":{"a":{"columns":{"id":"1"}}},"columns":{"id":"1"}}`, `"columns" beside "dataset"`},
		{`{"format":"x","output":"csv","dataset":{"a":{"columns":{"id":"1"}}}}`, `"format" beside "dataset"`},
		{`{"output":"csv","dataset":{}}`, "dataset holds no entry"},
		{`{"output":"csv","dataset":{"a":"{/a}"}}`, `dataset's "a" takes an object`},
		{`{"output":"sql","dataset":{"a":{"output":"csv","columns":{"id":"1"}}}}`, `dataset's "a" names the output "csv", and the template's is "sql"; an entry's output sets only that formatter's settings`},
		{`{"output":"csv","dataset":{"a":{"output":{"csv":{"table":"t"}},"columns":{"id":"1"}}}}`, `dataset's "a": output's "csv" takes the setting "null-text", not "table"`},
		{`{"output":"csv","dataset":{"a":{"repeat":"3","columns":{"id":"1"}}}}`, `dataset's "a": repeat must be a number`},
		{`{"output":"csv","dataset":{"a":{"per":3,"columns":{"id":"1"}}}}`, `dataset's "a": per names the entry whose rows this one is counted per, as a string, not a number`},
		{`{"output":"csv","dataset":{"a":{"per":"a","repeat":2,"columns":{"id":"1"}}},"separator":","}`, `"separator" beside "dataset"`},
		{`{"output":"csv","dataset":{"a/b":{"columns":{"id":"1"}}}}`, `dataset's entry "a/b" is no name`},
		{`{"output":"csv","dataset":{"a..b":{"columns":{"id":"1"}}}}`, `dataset's entry "a..b" is no name`},
		{`{"output":"csv","dataset":{"":{"columns":{"id":"1"}}}}`, `dataset's entry "" is no name`},
		{`{"output":"csv","dataset":{"a[1]":{"columns":{"id":"1"}}}}`, `dataset's entry "a[1]" is no name`},
		{`{"output":"csv","dataset":{"a\"b":{"columns":{"id":"1"}}}}`, `dataset's entry "a\"b": "a\"b" contains`},
		{`{"output":"csv","dataset":{"x.-":{"columns":{"id":"1"}}}}`, `dataset's entry "x.-": "-" is reserved`},
		{`{"output":"csv","dataset":{"a.b":{"columns":{"id":"1"}},"a":{"columns":{"id":"1"}}}}`, `dataset holds the entries "a" and "a.b"`},
		{`{"output":{"sql":{"table":"top"}},"dataset":{"a":{"columns":{"id":"1"}}}}`, `set "table" in an entry's own "output"`},
	} {
		if _, _, err := splitDataset(t, tc.template); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("SplitDataset(%s) = %v, want an error holding %q", tc.template, err, tc.want)
		}
	}
}

func TestCheckWritesRefusesADatasetWithNoRecordFormatAheadOfAnEntrysOutput(t *testing.T) {
	const want = `a dataset writes records, so the template's "output" names one of csv, json, ndjson, pgcopy, sql or tsv`
	for _, template := range []string{
		`{"dataset":{"a":{"columns":{"id":"1"}}}}`,
		`{"output":"text","dataset":{"a":{"columns":{"id":"1"}}}}`,
		`{"dataset":{"a":{"output":{"sql":{"table":"t"}},"columns":{"id":"1"}}}}`,
	} {
		d, _, err := splitDataset(t, template)
		if err != nil {
			t.Errorf("SplitDataset(%s) = %v, want a dataset whose records a run can draw", template, err)
		}
		if err := d.CheckWrites(); err == nil || err.Error() != want {
			t.Errorf("CheckWrites of %s = %v, want %s", template, err, want)
		}
	}
	d, _, err := splitDataset(t, `{"output":"csv","dataset":{"a":{"columns":{"id":"1"}}}}`)
	if err != nil || d.CheckWrites() != nil {
		t.Errorf("CheckWrites of a csv dataset = %v, %v, want none", err, d.CheckWrites())
	}
}
