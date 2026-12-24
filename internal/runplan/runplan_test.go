package runplan

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

var shop = []Category{
	{Path: "customers"},
	{Path: "orders", Reads: [][]string{{"dataset", "customers", "id"}}, Whole: [][]string{{"dataset", "customers", "id"}}},
	{Path: "lines", Reads: [][]string{{"orders", "total"}}},
	{Path: "audits", Reads: [][]string{{"dataset", "ledger"}}},
}

func TestNewWritesAParentBeforeItsFirstChild(t *testing.T) {
	p, err := New([]Entry{{Name: "orders", Category: "orders", Count: 4}, {Name: "customers", Category: "customers", Count: 2}}, shop, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []Entry{{Name: "customers", Category: "customers", Count: 2}, {Name: "orders", Category: "orders", Count: 4}}; !reflect.DeepEqual(p.Entries, want) {
		t.Errorf("Entries = %v, want %v", p.Entries, want)
	}
	if !p.IsRead(p.Entries[0]) || p.IsRead(p.Entries[1]) {
		t.Errorf("IsRead(customers) = %v and IsRead(orders) = %v, want true and false", p.IsRead(p.Entries[0]), p.IsRead(p.Entries[1]))
	}
}

func TestNewRefusesARun(t *testing.T) {
	for _, tc := range []struct {
		entries []Entry
		want    string
	}{
		{nil, "the run names no template"},
		{[]Entry{{Name: "orders", Category: "orders", Count: 1}}, "orders reads /dataset.customers.id, which names no entry of the dataset; /dataset.<name> reads the rows this run wrote for the entry <name>, not a category"},
		{[]Entry{{Name: "lines", Category: "lines", Count: 1}}, "orders reads /dataset.customers.id, which names no entry of the dataset; /dataset.<name> reads the rows this run wrote for the entry <name>, not a category"},
		{[]Entry{{Name: "customers", Category: "customers", Count: 0}, {Name: "orders", Category: "orders", Count: 1}}, "orders reads the rows of customers, whose count is 0"},
	} {
		if _, err := New(tc.entries, shop, nil); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("New(%v) = %v, want an error holding %q", tc.entries, err, tc.want)
		}
	}
}

func TestNewRefusesAFreshDrawOfATemplateTheRunWrites(t *testing.T) {
	data := append(shop[:len(shop):len(shop)], Category{Path: "receipts", Reads: [][]string{{"lines"}}})
	want := "lines reads /orders.total afresh, though the run writes orders; read its written rows with /dataset.orders.total"
	for _, entries := range [][]Entry{
		{{Name: "customers", Category: "customers", Count: 1}, {Name: "orders", Category: "orders", Count: 1}, {Name: "lines", Category: "lines", Count: 1}},
		{{Name: "customers", Category: "customers", Count: 1}, {Name: "orders", Category: "orders", Count: 1}, {Name: "receipts", Category: "receipts", Count: 1}},
	} {
		if _, err := New(entries, data, nil); err == nil || err.Error() != want {
			t.Errorf("New(%v) = %v, want %q", entries, err, want)
		}
	}
}

func TestNewTakesAFreshDrawOfACategoryTheRunDoesntWriteOrOfItself(t *testing.T) {
	data := append(shop[:len(shop):len(shop)],
		Category{Path: "threads", Reads: [][]string{{"threads", "id"}}},
		Category{Path: "posts", Reads: [][]string{{"dataset", "threads", "id"}}},
	)
	for _, entries := range [][]Entry{{{Name: "customers", Category: "customers", Count: 1}, {Name: "lines", Category: "lines", Count: 1}}, {{Name: "threads", Category: "threads", Count: 1}}, {{Name: "threads", Category: "threads", Count: 1}, {Name: "posts", Category: "posts", Count: 1}}} {
		if _, err := New(entries, data, nil); err != nil {
			t.Errorf("New(%v) = %v, want no error", entries, err)
		}
	}
}

func TestTableIsTheRowsOfATemplateAsTheCategoryItsChildrenRead(t *testing.T) {
	tsv := "id\tname\n1\tAda\n"
	want := map[string]string{
		"dataset/shop/customers.json": `{"format":"{id}","rows":"customers.tsv"}`,
		"dataset/shop/customers.tsv":  tsv,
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
	p, err := New([]Entry{{Name: "customers", Category: "customers", Count: 2}, {Name: "orders", Category: "orders", Count: 4}}, shop, nil)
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
	{Path: "f", Reads: [][]string{{"dataset", "customers", "id"}}},
}

func TestNewFollowsAChainOfReferencesToTheRowsItReads(t *testing.T) {
	p, err := New([]Entry{{Name: "a", Category: "a", Count: 1}, {Name: "customers", Category: "customers", Count: 1}}, chain, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []Entry{{Name: "customers", Category: "customers", Count: 1}, {Name: "a", Category: "a", Count: 1}}; !reflect.DeepEqual(p.Entries, want) {
		t.Errorf("Entries = %v, want %v", p.Entries, want)
	}
	want := "reads /dataset.customers.id, which names no entry of the dataset; /dataset.<name> reads the rows this run wrote for the entry <name>, not a category"
	if _, err := New([]Entry{{Name: "a", Category: "a", Count: 1}}, chain, nil); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("New(a alone) = %v, want an error holding %q", err, want)
	}
}

func TestKeepsTheColumnsATemplateOfTheRunReadsThroughAPathOrAName(t *testing.T) {
	data := []Category{
		{Path: "posts"},
		{Path: "shop.users"},
		{Path: "comments", Reads: [][]string{{"dataset", "posts"}, {"dataset", "posts", "[3]", "path"}}, Named: [][]string{{"dataset", "posts", "community_id"}, {"dataset", "posts", "[1]", "published_at"}}},
		{Path: "votes", Reads: [][]string{{"dataset", "shop", "users", "name"}, {"dataset", "posts", "id"}, {}}},
	}
	p, err := New([]Entry{{Name: "posts", Category: "posts", Count: 2}, {Name: "shop.users", Category: "shop.users", Count: 2}, {Name: "comments", Category: "comments", Count: 2}, {Name: "votes", Category: "votes", Count: 2}}, data, nil)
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
	data := append(shop[:len(shop):len(shop)], Category{Path: "notes", Reads: [][]string{{"dataset", "orders", "id"}}, Whole: [][]string{{"dataset", "orders", "id"}}})
	p, err := New([]Entry{{Name: "notes", Category: "notes", Count: 2, Per: "orders"}, {Name: "orders", Category: "orders", Count: 3, Per: "customers"}, {Name: "customers", Category: "customers", Count: 4}}, data, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []Entry{{Name: "customers", Category: "customers", Count: 4}, {Name: "orders", Category: "orders", Count: 12, Per: "customers"}, {Name: "notes", Category: "notes", Count: 24, Per: "orders"}}
	if !reflect.DeepEqual(p.Entries, want) {
		t.Errorf("Entries = %v, want %v: each count is the template's records in all", p.Entries, want)
	}
	if got := []int{p.Each("customers"), p.Each("orders"), p.Each("notes")}; !reflect.DeepEqual(got, []int{0, 3, 2}) {
		t.Errorf("Each of customers, orders, notes = %v, want 0, 3, 2", got)
	}
}

func TestNewTakesAParentOfCount0UnderATemplateGivenPerItsRows(t *testing.T) {
	p, err := New([]Entry{{Name: "customers", Category: "customers", Count: 0}, {Name: "orders", Category: "orders", Count: 5, Per: "customers"}}, shop, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []Entry{{Name: "customers", Category: "customers", Count: 0}, {Name: "orders", Category: "orders", Count: 0, Per: "customers"}}; !reflect.DeepEqual(p.Entries, want) {
		t.Errorf("Entries = %v, want %v", p.Entries, want)
	}
}

func TestNewRefusesATemplateGivenPerRowOfOneItCannotFollow(t *testing.T) {
	const most = int(^uint(0) >> 1)
	for _, tc := range []struct {
		entries []Entry
		want    string
	}{
		{[]Entry{{Name: "orders", Category: "orders", Count: 2, Per: "users"}, {Name: "customers", Category: "customers", Count: 1}}, "orders is given 2 records per row of users, and the run doesn't name users"},
		{[]Entry{{Name: "customers", Category: "customers", Count: 2, Per: "customers"}}, "customers is given 2 records per row of customers, itself"},
		{[]Entry{{Name: "customers", Category: "customers", Count: 2, Per: "orders"}, {Name: "orders", Category: "orders", Count: 1, Per: "customers"}}, "customers is given 2 records per row of orders, and reads no row of orders without a where clause or a unique draw; read one, as {/dataset.orders as p} does"},
		{[]Entry{{Name: "customers", Category: "customers", Count: most}, {Name: "orders", Category: "orders", Count: 2, Per: "customers"}}, "orders is given 2 records per row of customers, more in all than a count can hold"},
	} {
		if _, err := New(tc.entries, shop, nil); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("New(%v) = %v, want an error holding %q", tc.entries, err, tc.want)
		}
	}
}

func TestTableWeighsItsRowsByTheColumnGiven(t *testing.T) {
	got := Table("posts", "id\ta \"b\"\n1\t2\n", `a "b"`)["dataset/posts.json"]
	if want := `{"format":"{id}","rows":"posts.tsv","weight":"a \"b\""}`; got != want {
		t.Errorf("Table's json = %s, want %s", got, want)
	}
}

func TestNewRefusesAPerWhoseTemplateReadsItsParentOnlyFilteredOrUnique(t *testing.T) {
	data := append(shop[:len(shop):len(shop)], Category{Path: "picks", Reads: [][]string{{"dataset", "customers", "id"}}})
	_, err := New([]Entry{{Name: "customers", Category: "customers", Count: 2}, {Name: "picks", Category: "picks", Count: 2, Per: "customers"}}, data, nil)
	if want := "picks is given 2 records per row of customers, and reads no row of customers without a where clause or a unique draw"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("New = %v, want an error holding %q", err, want)
	}
}

func TestNewTakesAPerWhoseCountInAllIsTheLargestCount(t *testing.T) {
	p, err := New([]Entry{{Name: "customers", Category: "customers", Count: 1}, {Name: "orders", Category: "orders", Count: math.MaxInt, Per: "customers"}}, shop, nil)
	if err != nil || p.Entries[1].Count != math.MaxInt {
		t.Fatalf("New = %v, %v, want orders counted %d in all: that many is as many as a count can hold", p.Entries, err, math.MaxInt)
	}
}

func TestNewReadsAnEntryByItsNameAndRendersItsCategory(t *testing.T) {
	read := []string{"dataset", "buyers", "id"}
	data := []Category{{Path: "people"}, {Path: "inline.orders", Reads: [][]string{read}, Whole: [][]string{read}}}
	p, err := New([]Entry{{Name: "orders", Category: "inline.orders", Count: 2, Per: "buyers"}, {Name: "buyers", Category: "people", Count: 3}}, data, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []Entry{{Name: "buyers", Category: "people", Count: 3}, {Name: "orders", Category: "inline.orders", Count: 6, Per: "buyers"}}
	if !reflect.DeepEqual(p.Entries, want) {
		t.Errorf("Entries = %v, want %v", p.Entries, want)
	}
	if !p.IsRead(p.Entries[0]) || p.IsRead(p.Entries[1]) || p.Per("orders") != "buyers" || p.Each("orders") != 2 || !p.Keeps("buyers", "id") {
		t.Errorf("the plan reads buyers by its category, not its name: IsRead(buyers) = %v, Per(orders) = %q, Each(orders) = %d, Keeps(buyers, id) = %v", p.IsRead(p.Entries[0]), p.Per("orders"), p.Each("orders"), p.Keeps("buyers", "id"))
	}
}

func TestNewRefusesAFreshDrawOfACategoryAnEntryOfAnotherNameWrites(t *testing.T) {
	data := []Category{{Path: "people"}, {Path: "orders", Reads: [][]string{{"people", "id"}}}}
	_, err := New([]Entry{{Name: "buyers", Category: "people", Count: 1}, {Name: "orders", Category: "orders", Count: 1}}, data, nil)
	if want := "orders reads /people.id afresh, though the run writes people as buyers; read its written rows with /dataset.buyers.id"; err == nil || err.Error() != want {
		t.Errorf("New = %v, want %q", err, want)
	}
}

func TestNewRefusesTwoEntriesOfOneCategory(t *testing.T) {
	_, err := New([]Entry{{Name: "a", Category: "customers", Count: 1}, {Name: "b", Category: "customers", Count: 1}}, shop, nil)
	if want := "a and b both write customers, and a run writes a category once"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("New = %v, want an error holding %q", err, want)
	}
}

func TestNewNamesAnEntryThatRendersNoCategoryAndWhatItRenders(t *testing.T) {
	_, err := New([]Entry{{Name: "ids", Category: "customers.id", Count: 1}}, shop, nil)
	if want := "ids renders customers.id, which is no category of the data"; err == nil || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), "template") {
		t.Errorf("New = %v, want an error holding %q and no template", err, want)
	}
}

func TestRowReadersHoldsEachCategoryThatReadsWrittenRowsItselfOrThroughAnother(t *testing.T) {
	got := RowReaders(shop)
	if want := map[string]bool{"orders": true, "lines": true, "audits": true}; !reflect.DeepEqual(got, want) {
		t.Errorf("RowReaders = %v, want %v", got, want)
	}
}

func TestRowReadersTakesAReadWithNoStepAsNoReadOfWrittenRows(t *testing.T) {
	got := RowReaders([]Category{{Path: "note", Reads: [][]string{{}}}})
	if len(got) != 0 {
		t.Errorf("RowReaders = %v, want no category", got)
	}
}
