package runplan

import (
	"reflect"
	"strings"
	"testing"
)

var shop = []Category{
	{Path: "customers"},
	{Path: "orders", Reads: [][]string{{"run", "customers", "id"}}},
	{Path: "lines", Reads: [][]string{{"orders", "total"}}},
	{Path: "audits", Reads: [][]string{{"run", "ledger"}}},
}

func TestNewWritesAParentBeforeItsFirstChild(t *testing.T) {
	p, err := New([]Emit{{"orders", 4}, {"customers", 2}}, shop, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []Emit{{"customers", 2}, {"orders", 4}}; !reflect.DeepEqual(p.Emits, want) {
		t.Errorf("Emits = %v, want %v", p.Emits, want)
	}
	if !p.IsRead("customers") || p.IsRead("orders") {
		t.Errorf("IsRead(customers) = %v and IsRead(orders) = %v, want true and false", p.IsRead("customers"), p.IsRead("orders"))
	}
}

func TestNewRefusesARun(t *testing.T) {
	for _, tc := range []struct {
		emits []Emit
		want  string
	}{
		{nil, "the run names no template"},
		{[]Emit{{"orders", 1}}, "orders reads /run.customers.id, and the run doesn't name the template those rows belong to"},
		{[]Emit{{"lines", 1}}, "orders reads /run.customers.id, and the run doesn't name the template those rows belong to"},
		{[]Emit{{"customers", 0}, {"orders", 1}}, "orders reads the rows of customers, whose count is 0"},
	} {
		if _, err := New(tc.emits, shop, nil); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("New(%v) = %v, want an error holding %q", tc.emits, err, tc.want)
		}
	}
}

func TestNewRefusesAFreshDrawOfATemplateTheRunWrites(t *testing.T) {
	data := append(shop[:len(shop):len(shop)], Category{Path: "receipts", Reads: [][]string{{"lines"}}})
	want := "lines reads /orders.total afresh, though the run writes orders; read its written rows with /run.orders.total"
	for _, emits := range [][]Emit{
		{{"customers", 1}, {"orders", 1}, {"lines", 1}},
		{{"customers", 1}, {"orders", 1}, {"receipts", 1}},
	} {
		if _, err := New(emits, data, nil); err == nil || err.Error() != want {
			t.Errorf("New(%v) = %v, want %q", emits, err, want)
		}
	}
}

func TestNewTakesAFreshDrawOfACategoryTheRunDoesntWriteOrOfItself(t *testing.T) {
	data := append(shop[:len(shop):len(shop)],
		Category{Path: "threads", Reads: [][]string{{"threads", "id"}}},
		Category{Path: "posts", Reads: [][]string{{"run", "threads", "id"}}},
	)
	for _, emits := range [][]Emit{{{"customers", 1}, {"lines", 1}}, {{"threads", 1}}, {{"threads", 1}, {"posts", 1}}} {
		if _, err := New(emits, data, nil); err != nil {
			t.Errorf("New(%v) = %v, want no error", emits, err)
		}
	}
}

func TestFilesHoldTheRowsATemplateReadsAndStubWhatReadsOthers(t *testing.T) {
	p, err := New([]Emit{{"customers", 2}, {"orders", 4}}, shop, nil)
	if err != nil {
		t.Fatal(err)
	}
	tables := map[string]string{"customers": "id\tname\n1\tAda\n"}
	want := map[string]string{
		"run/customers.json": `{"format":"{id}","rows":"customers.tsv"}`,
		"run/customers.tsv":  tables["customers"],
		"audits.json":        `{"format":""}`,
	}
	if got := p.Files("orders", tables); !reflect.DeepEqual(got, want) {
		t.Errorf("Files(orders) = %v, want %v", got, want)
	}
	want = map[string]string{"orders.json": `{"format":""}`, "lines.json": `{"format":""}`, "audits.json": `{"format":""}`}
	if got := p.Files("customers", tables); !reflect.DeepEqual(got, want) {
		t.Errorf("Files(customers) = %v, want %v", got, want)
	}
}

func TestFilesPanicOnRowsWithNoHeaderLine(t *testing.T) {
	p, err := New([]Emit{{"customers", 2}, {"orders", 4}}, shop, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if recover() == nil {
			t.Error("Files read rows with no header line, and did not panic")
		}
	}()
	p.Files("orders", map[string]string{})
}

func TestSeedMixesInTheTemplateName(t *testing.T) {
	if Seed(1, "customers") == Seed(1, "orders") || Seed(1, "customers") == Seed(2, "customers") {
		t.Error("Seed gives two templates, or two seeds, one seed")
	}
}

var chain = []Category{
	{Path: "customers"},
	{Path: "a", Reads: [][]string{{"b"}}},
	{Path: "b", Reads: [][]string{{"c"}}},
	{Path: "c", Reads: [][]string{{"d"}}},
	{Path: "d", Reads: [][]string{{"e"}}},
	{Path: "e", Reads: [][]string{{"f"}}},
	{Path: "f", Reads: [][]string{{"run", "customers", "id"}}},
}

func TestNewFollowsAChainOfReferencesToTheRowsItReads(t *testing.T) {
	p, err := New([]Emit{{"a", 1}, {"customers", 1}}, chain, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []Emit{{"customers", 1}, {"a", 1}}; !reflect.DeepEqual(p.Emits, want) {
		t.Errorf("Emits = %v, want %v", p.Emits, want)
	}
	want := "reads /run.customers.id, and the run doesn't name the template those rows belong to"
	if _, err := New([]Emit{{"a", 1}}, chain, nil); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("New(a alone) = %v, want an error holding %q", err, want)
	}
}
