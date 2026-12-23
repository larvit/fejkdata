package fejkdata

import (
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestFakeRunGivesEachParentRowTheChildrenItsChildsPerCounts(t *testing.T) {
	files := map[string]string{
		"customers": runData["customers"],
		"orders":    `{ "columns": { "customer_id": "{/dataset.customers as c}{c.id}", "again": "{/dataset.customers.id}", "customer": "{c.name}" } }`,
	}
	lines, order, err := fakeRun(t, files, Emit{Template: "orders", Count: 2, Per: "customers"}, Emit{Template: "customers", Count: 3})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(order, " "); got != "customers orders" {
		t.Fatalf("order = %q, want customers orders", got)
	}
	var want []string
	for _, customer := range lines["customers"] {
		id, name, _ := strings.Cut(customer, ",")
		row := id + "," + id + "," + name
		want = append(want, row, row)
	}
	if !reflect.DeepEqual(lines["orders"], want) {
		t.Errorf("orders = %q, want %q: two per customer, in the customers' order, each read of the customer its own", lines["orders"], want)
	}
}

func TestFakeRunHandsWriteATemplatesCountInAll(t *testing.T) {
	var got []Emit
	_, err := FakeRun([]Emit{{Template: "customers", Count: 3}, {Template: "orders", Count: 2, Per: "customers"}}, func(e Emit, _ func() (*Record, error)) error {
		got = append(got, e)
		return nil
	}, WithDataPath(writeData(t, runData)), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	if want := []Emit{{Template: "customers", Count: 3}, {Template: "orders", Count: 6, Per: "customers"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("write got %v, want %v", got, want)
	}
}

func TestFakeRunRefusesAPerItCannotFollow(t *testing.T) {
	_, _, err := fakeRun(t, runData, Emit{Template: "customers", Count: 3}, Emit{Template: "products", Count: 2, Per: "customers"})
	if want := "products is given 2 records per row of customers, and reads no row of customers"; !errors.Is(err, ErrRun) || !strings.Contains(err.Error(), want) {
		t.Fatalf("FakeRun = %v, want an ErrRun saying %q", err, want)
	}
}

func TestFakeRunRefusesAPerWhoseEveryReadOfTheParentIsFilteredOrUnique(t *testing.T) {
	for _, read := range []string{"{/dataset.customers.id where not '9'}", "{/dataset.customers.id unique 2 joined '+'}", "{/dataset.customers where not '9' as k}{k.id}"} {
		data := map[string]string{"customers": `{ "columns": { "id": "{seq()}" } }`, "orders": `{ "columns": { "c": "` + read + `" } }`}
		_, _, err := fakeRun(t, data, Emit{Template: "customers", Count: 3}, Emit{Template: "orders", Count: 2, Per: "customers"})
		if want := "reads no row of customers without a where clause or a unique draw"; !errors.Is(err, ErrRun) || !strings.Contains(err.Error(), want) {
			t.Errorf("FakeRun with %s = %v, want an ErrRun saying %q", read, err, want)
		}
	}
}

// weighedCustomers holds a customer in ten whose weight is 1, and nine whose weight is 0.
var weighedCustomers = map[string]string{
	"customers": `{ "columns": { "id": "{seq()}" }, "hidden": { "active": [{ "format": "0", "weight": 9 }, "1"] }, "weight": "active" }`,
	"orders":    `{ "columns": { "customer_id": "{/dataset.customers as c}{c.id}", "active": "{c.active}" } }`,
}

func TestFakeRunAChildPicksAParentRowByTheColumnItsParentsWeightNames(t *testing.T) {
	lines, _, err := fakeRun(t, weighedCustomers, Emit{Template: "customers", Count: 200}, Emit{Template: "orders", Count: 300})
	if err != nil {
		t.Fatal(err)
	}
	for _, order := range lines["orders"] {
		if !strings.HasSuffix(order, ",1") {
			t.Fatalf("order %q reads a customer of weight 0, which no child may pick", order)
		}
	}
	if len(lines["customers"]) != 200 || lines["customers"][0] != "1" {
		t.Errorf("customers = %q, want 200 rows of the id alone: a weight writes no column", lines["customers"][:1])
	}
}

func TestFakeRunAPerReadsEachParentRowWhateverItsWeight(t *testing.T) {
	lines, _, err := fakeRun(t, weighedCustomers, Emit{Template: "customers", Count: 50}, Emit{Template: "orders", Count: 1, Per: "customers"})
	if err != nil {
		t.Fatal(err)
	}
	for i, order := range lines["orders"] {
		if id, _, _ := strings.Cut(order, ","); id != strconv.Itoa(i+1) {
			t.Fatalf("order %d reads customer %s, want customer %d", i+1, id, i+1)
		}
	}
}

func TestFakeRunAPersReadWithAWhereClauseStillPicksAmongEveryParentRow(t *testing.T) {
	lines, _, err := fakeRun(t, map[string]string{
		"customers": `{ "columns": { "id": "{seq()}" } }`,
		"orders":    `{ "columns": { "own": "{/dataset.customers.id}", "other": "{/dataset.customers.id where not '1'}" } }`,
	}, Emit{Template: "customers", Count: 2}, Emit{Template: "orders", Count: 3, Per: "customers"})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Join(lines["orders"], " "), "1,2 1,2 1,2 2,2 2,2 2,2"; got != want {
		t.Errorf("orders = %q, want %q: a where clause picks among every customer it passes", got, want)
	}
}

func TestFakeRunFailsBeforeTheFirstRecordWhereAWeightColumnHoldsNoWeight(t *testing.T) {
	files := map[string]string{
		"customers": `{ "columns": { "id": "{seq()}", "name": ["Ada", "Bo"] }, "weight": "name" }`,
		"orders":    `{ "columns": { "customer_id": "{/dataset.customers.id}" } }`,
	}
	lines, _, err := fakeRun(t, files, Emit{Template: "customers", Count: 2}, Emit{Template: "orders", Count: 2})
	if err == nil || !errors.Is(err, ErrLoad) || !strings.Contains(err.Error(), "customers weighs its records by name") || !strings.Contains(err.Error(), "line 2 is the first record") || len(lines) != 0 {
		t.Fatalf("FakeRun = %v, after %v, want an ErrLoad naming customers and its weight before any record", err, lines)
	}
}

func TestARecordsWeightNamesAColumnOrAHiddenField(t *testing.T) {
	for _, c := range []struct{ name, template, want string }{
		{"a field the record lacks", `{ "columns": { "id": "{seq()}" }, "weight": "activity" }`, `weight names "activity", and this record holds no such column or hidden field`},
		{"a text that is no record", `{ "format": "x", "weight": "activity" }`, "weight is an option and takes a number"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := New(WithDataPath(writeData(t, map[string]string{"a": c.template})), WithSeed(1), onTestDay)
			if !errors.Is(err, ErrLoad) || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("New = %v, want an ErrLoad saying %q", err, c.want)
			}
		})
	}
	g, err := New(WithDataPath(writeData(t, map[string]string{"a": `{ "columns": { "id": "{seq()}", "n": "7" }, "weight": "n" }`})), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	if r, err := g.FakeRecord("a"); err != nil || r.CSVLine() != "1,7" {
		t.Errorf("FakeRecord = %v, %v, want 1,7: outside a run a record's weight does nothing", r, err)
	}
}

func TestFakeRunAPersFakeReturnsAnErrorPastItsCount(t *testing.T) {
	var past error
	_, err := FakeRun([]Emit{{Template: "customers", Count: 2}, {Template: "orders", Count: 2, Per: "customers"}}, func(e Emit, fake func() (*Record, error)) error {
		for i := 0; i <= e.Count && e.Template == "orders"; i++ {
			_, past = fake()
		}
		return nil
	}, WithDataPath(writeData(t, runData)), WithSeed(1), onTestDay)
	if want := "orders holds 2 records for each of the 2 of customers"; err != nil || past == nil || !strings.Contains(past.Error(), want) {
		t.Fatalf("FakeRun = %v, and the fake past its count = %v, want an error saying %q", err, past, want)
	}
}

func TestFakeRunWeighsNoRowOfAParentOfCountZero(t *testing.T) {
	data := map[string]string{
		"posts":    `{ "columns": { "id": "{seq()}", "activity": "0", "title": "x" }, "weight": "activity" }`,
		"comments": `{ "columns": { "post": "{/dataset.posts.id}" } }`,
	}
	if lines, _, err := fakeRun(t, data, Emit{Template: "posts", Count: 0}, Emit{Template: "comments", Count: 0}); err != nil || len(lines["comments"]) != 0 {
		t.Fatalf("FakeRun = %v, after %v, want no error and no record: no child reads a row of a parent of count 0", err, lines)
	}
}
