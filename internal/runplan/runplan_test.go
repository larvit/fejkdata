package runplan

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

var shop = []Category{
	{Path: "customers"},
	{Path: "orders", Reads: [][]string{{"run", "customers", "id"}}, Whole: [][]string{{"run", "customers", "id"}}},
	{Path: "lines", Reads: [][]string{{"orders", "total"}}},
	{Path: "audits", Reads: [][]string{{"run", "ledger"}}},
}

func TestNewWritesAParentBeforeItsFirstChild(t *testing.T) {
	p, err := New([]Emit{{Template: "orders", Count: 4}, {Template: "customers", Count: 2}}, shop, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []Emit{{Template: "customers", Count: 2}, {Template: "orders", Count: 4}}; !reflect.DeepEqual(p.Emits, want) {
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
		{[]Emit{{Template: "orders", Count: 1}}, "orders reads /run.customers.id, and the run doesn't name the template those rows belong to"},
		{[]Emit{{Template: "lines", Count: 1}}, "orders reads /run.customers.id, and the run doesn't name the template those rows belong to"},
		{[]Emit{{Template: "customers", Count: 0}, {Template: "orders", Count: 1}}, "orders reads the rows of customers, whose count is 0"},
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
		{{Template: "customers", Count: 1}, {Template: "orders", Count: 1}, {Template: "lines", Count: 1}},
		{{Template: "customers", Count: 1}, {Template: "orders", Count: 1}, {Template: "receipts", Count: 1}},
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
	for _, emits := range [][]Emit{{{Template: "customers", Count: 1}, {Template: "lines", Count: 1}}, {{Template: "threads", Count: 1}}, {{Template: "threads", Count: 1}, {Template: "posts", Count: 1}}} {
		if _, err := New(emits, data, nil); err != nil {
			t.Errorf("New(%v) = %v, want no error", emits, err)
		}
	}
}

func TestTableIsTheRowsOfATemplateAsTheCategoryItsChildrenRead(t *testing.T) {
	tsv := "id\tname\n1\tAda\n"
	want := map[string]string{
		"run/shop/customers.json": `{"format":"{id}","rows":"customers.tsv"}`,
		"run/shop/customers.tsv":  tsv,
	}
	if got := Table("shop.customers", tsv, ""); !reflect.DeepEqual(got, want) {
		t.Errorf("Table(shop.customers) = %v, want %v", got, want)
	}
}

func TestTablePanicsOnRowsWithNoHeaderLine(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Table read rows with no header line, and did not panic")
		}
	}()
	Table("customers", "", "")
}

func TestReadsRowsHoldsForACategoryThatReadsARunsRowsItselfOrThroughAReference(t *testing.T) {
	p, err := New([]Emit{{Template: "customers", Count: 2}, {Template: "orders", Count: 4}}, shop, nil)
	if err != nil {
		t.Fatal(err)
	}
	for category, want := range map[string]bool{"customers": false, "orders": true, "lines": true, "audits": true} {
		if got := p.ReadsRows(category); got != want {
			t.Errorf("ReadsRows(%s) = %v, want %v", category, got, want)
		}
	}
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
	p, err := New([]Emit{{Template: "a", Count: 1}, {Template: "customers", Count: 1}}, chain, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []Emit{{Template: "customers", Count: 1}, {Template: "a", Count: 1}}; !reflect.DeepEqual(p.Emits, want) {
		t.Errorf("Emits = %v, want %v", p.Emits, want)
	}
	want := "reads /run.customers.id, and the run doesn't name the template those rows belong to"
	if _, err := New([]Emit{{Template: "a", Count: 1}}, chain, nil); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("New(a alone) = %v, want an error holding %q", err, want)
	}
}

func TestKeepsTheColumnsATemplateOfTheRunReadsThroughAPathOrAName(t *testing.T) {
	data := []Category{
		{Path: "posts"},
		{Path: "shop.users"},
		{Path: "comments", Reads: [][]string{{"run", "posts"}, {"run", "posts", "[3]", "path"}}, Named: [][]string{{"run", "posts", "community_id"}, {"run", "posts", "[1]", "published_at"}}},
		{Path: "votes", Reads: [][]string{{"run", "shop", "users", "name"}, {"run", "posts", "id"}, {}}},
	}
	p, err := New([]Emit{{Template: "posts", Count: 2}, {Template: "shop.users", Count: 2}, {Template: "comments", Count: 2}, {Template: "votes", Count: 2}}, data, nil)
	if err != nil {
		t.Fatal(err)
	}
	for template, columns := range map[string]map[string]bool{
		"posts":      {"id": true, "community_id": true, "published_at": true, "path": true, "body": false},
		"shop.users": {"name": true, "email": false},
	} {
		for column, want := range columns {
			if got := p.Keeps(template, column); got != want {
				t.Errorf("Keeps(%s, %s) = %v, want %v", template, column, got, want)
			}
		}
	}
}

func TestNewCountsATemplateGivenPerParentRowByItsParentsCount(t *testing.T) {
	data := append(shop[:len(shop):len(shop)], Category{Path: "notes", Reads: [][]string{{"run", "orders", "id"}}, Whole: [][]string{{"run", "orders", "id"}}})
	p, err := New([]Emit{{Template: "notes", Count: 2, Per: "orders"}, {Template: "orders", Count: 3, Per: "customers"}, {Template: "customers", Count: 4}}, data, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []Emit{{Template: "customers", Count: 4}, {Template: "orders", Count: 12, Per: "customers"}, {Template: "notes", Count: 24, Per: "orders"}}
	if !reflect.DeepEqual(p.Emits, want) {
		t.Errorf("Emits = %v, want %v: each count is the template's records in all", p.Emits, want)
	}
	if got := []int{p.Each("customers"), p.Each("orders"), p.Each("notes")}; !reflect.DeepEqual(got, []int{0, 3, 2}) {
		t.Errorf("Each of customers, orders, notes = %v, want 0, 3, 2", got)
	}
}

func TestNewTakesAParentOfCount0UnderATemplateGivenPerItsRows(t *testing.T) {
	p, err := New([]Emit{{Template: "customers", Count: 0}, {Template: "orders", Count: 5, Per: "customers"}}, shop, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []Emit{{Template: "customers", Count: 0}, {Template: "orders", Count: 0, Per: "customers"}}; !reflect.DeepEqual(p.Emits, want) {
		t.Errorf("Emits = %v, want %v", p.Emits, want)
	}
}

func TestNewRefusesATemplateGivenPerRowOfOneItCannotFollow(t *testing.T) {
	const most = int(^uint(0) >> 1)
	for _, tc := range []struct {
		emits []Emit
		want  string
	}{
		{[]Emit{{Template: "orders", Count: 2, Per: "users"}, {Template: "customers", Count: 1}}, "orders is given 2 records per row of users, and the run doesn't name users"},
		{[]Emit{{Template: "customers", Count: 2, Per: "customers"}}, "customers is given 2 records per row of customers, itself"},
		{[]Emit{{Template: "customers", Count: 2, Per: "orders"}, {Template: "orders", Count: 1, Per: "customers"}}, "customers is given 2 records per row of orders, and reads no row of orders without a where clause or a distinct draw; read one, as {/run.orders as p} does"},
		{[]Emit{{Template: "customers", Count: most}, {Template: "orders", Count: 2, Per: "customers"}}, "orders is given 2 records per row of customers, more in all than a count can hold"},
	} {
		if _, err := New(tc.emits, shop, nil); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("New(%v) = %v, want an error holding %q", tc.emits, err, tc.want)
		}
	}
}

func TestTableWeighsItsRowsByTheColumnGiven(t *testing.T) {
	got := Table("posts", "id\ta \"b\"\n1\t2\n", `a "b"`)["run/posts.json"]
	if want := `{"format":"{id}","rows":"posts.tsv","weight":"a \"b\""}`; got != want {
		t.Errorf("Table's json = %s, want %s", got, want)
	}
}

func TestNewRefusesAPerWhoseTemplateReadsItsParentOnlyFilteredOrDistinct(t *testing.T) {
	data := append(shop[:len(shop):len(shop)], Category{Path: "picks", Reads: [][]string{{"run", "customers", "id"}}})
	_, err := New([]Emit{{Template: "customers", Count: 2}, {Template: "picks", Count: 2, Per: "customers"}}, data, nil)
	if want := "picks is given 2 records per row of customers, and reads no row of customers without a where clause or a distinct draw"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("New = %v, want an error holding %q", err, want)
	}
}

func TestNewTakesAPerWhoseCountInAllIsTheLargestCount(t *testing.T) {
	p, err := New([]Emit{{Template: "customers", Count: 1}, {Template: "orders", Count: math.MaxInt, Per: "customers"}}, shop, nil)
	if err != nil || p.Emits[1].Count != math.MaxInt {
		t.Fatalf("New = %v, %v, want orders counted %d in all: that many is as many as a count can hold", p.Emits, err, math.MaxInt)
	}
}
