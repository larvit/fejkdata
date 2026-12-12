package fejkdata

import (
	"errors"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"testing"
)

var runData = map[string]string{
	"customers": `{ "columns": { "id": "{seq()}", "name": ["Ada", "Bo", "Cy", "Di", "Ed"] } }`,
	"orders":    `{ "columns": { "id": "{seq()}", "customer_id": "{/run.customers as c}{c.id}", "customer": "{c.name}" } }`,
	"line":      `{ "columns": { "order_id": "{/run.orders as o}{o.id}", "customer": "{o.customer}", "sku": "{/part}" } }`,
	"part":      `{ "format": "{/run.products.sku}" }`,
	"products":  `{ "columns": { "sku": "{upper(4)}" } }`,
}

// fakeRun runs emits over files and returns each template's CSV lines, and the templates in the order written.
func fakeRun(t *testing.T, files map[string]string, emits ...Emit) (map[string][]string, []string, error) {
	t.Helper()
	lines := map[string][]string{}
	var order []string
	err := FakeRun(emits, func(e Emit, fake func() (*Record, error)) error {
		order = append(order, e.Template)
		for i := 0; i < e.Count; i++ {
			r, err := fake()
			if err != nil {
				return err
			}
			lines[e.Template] = append(lines[e.Template], r.CSVLine())
		}
		return nil
	}, WithDataPath(writeData(t, files)), WithSeed(1), onTestDay)
	return lines, order, err
}

func TestFakeRunWritesParentsFirstAndAChildReadsItsParentsRows(t *testing.T) {
	lines, order, err := fakeRun(t, runData, Emit{Template: "line", Count: 30}, Emit{Template: "orders", Count: 6}, Emit{Template: "products", Count: 3}, Emit{Template: "customers", Count: 2})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(order, " "); got != "customers orders products line" {
		t.Fatalf("order = %q, want each parent ahead of its first child, else as named", got)
	}
	customers, orders, products := map[string]bool{}, map[string]string{}, map[string]bool{}
	for _, l := range lines["customers"] {
		customers[l] = true
	}
	for _, l := range lines["orders"] {
		id, customer, _ := strings.Cut(l, ",")
		if !customers[customer] {
			t.Fatalf("order %q names a customer outside %v", l, lines["customers"])
		}
		_, name, _ := strings.Cut(customer, ",")
		orders[id] = name
	}
	for _, l := range lines["products"] {
		products[l] = true
	}
	for _, l := range lines["line"] {
		cells := strings.Split(l, ",")
		if name, exists := orders[cells[0]]; !exists || name != cells[1] || !products[cells[2]] {
			t.Fatalf("line %q, want an order of %v with its customer, and a sku of %v", l, orders, lines["products"])
		}
	}
}

func TestFakeRunRefusesARun(t *testing.T) {
	cycle := map[string]string{
		"a": `{ "columns": { "id": "{seq()}", "b": "{/run.b.id}" } }`,
		"b": `{ "columns": { "id": "{seq()}", "a": "{/helper}" } }`,
		// b reads a's rows through a category of its own folder.
		"helper": `{ "format": "{/run.a.id}" }`,
	}
	for _, c := range []struct {
		name  string
		files map[string]string
		emits []Emit
		want  string
	}{
		{"a read template is not named", runData, []Emit{{Template: "orders", Count: 1}}, "orders reads /run.customers"},
		{"a read template is not named, through another category", runData, []Emit{{Template: "line", Count: 1}, {Template: "orders", Count: 1}, {Template: "customers", Count: 1}}, "part reads /run.products.sku"},
		{"a parent has count 0", runData, []Emit{{Template: "customers", Count: 0}, {Template: "orders", Count: 1}}, "orders reads the rows of customers, whose count is 0"},
		{"a cycle", cycle, []Emit{{Template: "a", Count: 1}, {Template: "b", Count: 1}}, "a reads the rows of b, which reads the rows of a"},
		{"a template draws afresh from another the run writes", map[string]string{
			"customers": runData["customers"],
			"people":    `{ "columns": { "customer_id": "{.customers as c}{c.id}" } }`,
		}, []Emit{{Template: "customers", Count: 1}, {Template: "people", Count: 1}}, "people reads /customers afresh, though the run writes customers; read its written rows with /run.customers"},
		{"a template reads itself", map[string]string{"a": `{ "columns": { "id": "{seq()}", "prev": "{/run.a.id}" } }`}, []Emit{{Template: "a", Count: 1}}, "a reads the rows of a"},
		{"a template is named twice", runData, []Emit{{Template: "customers", Count: 1}, {Template: "customers", Count: 1}}, "customers is named twice"},
		{"a category is named run", map[string]string{"run": `{ "format": "x" }`, "a": `{ "columns": { "id": "1" } }`}, []Emit{{Template: "a", Count: 1}}, `"run"`},
		{"a folder is named run", map[string]string{"run/x": `{ "format": "x" }`, "a": `{ "columns": { "id": "1" } }`}, []Emit{{Template: "a", Count: 1}}, `"run"`},
		{"a template is no category", runData, []Emit{{Template: "nope", Count: 1}}, "nope"},
		{"no template", runData, nil, "no template"},
		{"a count below 0", runData, []Emit{{Template: "customers", Count: -1}}, "-1"},
	} {
		t.Run(c.name, func(t *testing.T) {
			lines, _, err := fakeRun(t, c.files, c.emits...)
			if !errors.Is(err, ErrRun) || !strings.Contains(err.Error(), c.want) || len(lines) != 0 {
				t.Fatalf("FakeRun = %v, after %v, want an ErrRun saying %q before any record", err, lines, c.want)
			}
		})
	}
}

func TestFakeRunKeepsATemplatesRowsWhateverElseTheRunNames(t *testing.T) {
	alone, _, err := fakeRun(t, runData, Emit{Template: "customers", Count: 5}, Emit{Template: "orders", Count: 9})
	if err != nil {
		t.Fatal(err)
	}
	beside, _, err := fakeRun(t, runData, Emit{Template: "products", Count: 4}, Emit{Template: "line", Count: 2}, Emit{Template: "customers", Count: 5}, Emit{Template: "orders", Count: 9})
	if err != nil {
		t.Fatal(err)
	}
	for _, template := range []string{"customers", "orders"} {
		if got, want := strings.Join(beside[template], "\n"), strings.Join(alone[template], "\n"); got != want {
			t.Errorf("%s beside two more templates:\n%s\nwant as without them:\n%s", template, got, want)
		}
	}
}

func TestFakeRunDrawsTwoTemplatesOfOneShapeApart(t *testing.T) {
	files := map[string]string{"buyers": runData["products"], "sellers": runData["products"]}
	lines, _, err := fakeRun(t, files, Emit{Template: "buyers", Count: 8}, Emit{Template: "sellers", Count: 8})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(lines["buyers"], "\n") == strings.Join(lines["sellers"], "\n") {
		t.Errorf("buyers and sellers both drew %v, want each template its own draws", lines["buyers"])
	}
}

func TestFakeRunBothCountsZeroStillRendersAChildForItsColumns(t *testing.T) {
	var headers []string
	err := FakeRun([]Emit{{Template: "orders", Count: 0}, {Template: "customers", Count: 0}}, func(e Emit, fake func() (*Record, error)) error {
		if e.Template == "customers" {
			return nil
		}
		r, err := fake()
		if err != nil {
			return err
		}
		headers = append(headers, r.CSVHeader())
		return nil
	}, WithDataPath(writeData(t, runData)), WithSeed(1), onTestDay)
	if err != nil || len(headers) != 1 || headers[0] != "id,customer_id,customer" {
		t.Fatalf("FakeRun = %v, headers %q, want the columns of orders", err, headers)
	}
}

func TestFakeRunReturnsWhatWriteReturns(t *testing.T) {
	stop := errors.New("disk full")
	err := FakeRun([]Emit{{Template: "customers", Count: 1}}, func(Emit, func() (*Record, error)) error { return stop }, WithDataPath(writeData(t, runData)), WithSeed(1), onTestDay)
	if !errors.Is(err, stop) {
		t.Errorf("FakeRun = %v, want write's error", err)
	}
}

func TestFakeRunReturnsNewsErrorWhereAnOptionIsMissing(t *testing.T) {
	if err := FakeRun([]Emit{{Template: "customers", Count: 1}}, func(Emit, func() (*Record, error)) error { return nil }); err == nil || errors.Is(err, ErrRun) {
		t.Errorf("FakeRun with no option = %v, want New's error", err)
	}
}

func TestFakeRunFailsBeforeTheFirstRecordWhereAChildDoesNotLoad(t *testing.T) {
	for name, orders := range map[string]string{
		"a column its parent lacks": `{ "columns": { "c": "{/run.customers.nope}" } }`,
		"a reference to nothing":    `{ "columns": { "c": "{/run.customers.id}", "d": "{/nope}" } }`,
	} {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{"customers": runData["customers"], "orders": orders}
			lines, _, err := fakeRun(t, files, Emit{Template: "customers", Count: 3}, Emit{Template: "orders", Count: 1})
			if !errors.Is(err, ErrLoad) || errors.Is(err, ErrRun) || !strings.Contains(err.Error(), "nope") || len(lines) != 0 {
				t.Errorf("FakeRun = %v, after %v, want an ErrLoad naming nope before any record", err, lines)
			}
		})
	}
}

func TestFakeRunAChildDrawsFromEveryRowOfItsParent(t *testing.T) {
	for name, c := range map[string]struct {
		orders string
		want   []string
	}{
		"unique 2":      {`{ "columns": { "n": "{/run.customers unique 2 joined ' '}" } }`, []string{"1 2", "1 3", "2 1", "2 3", "3 1", "3 2"}},
		"where not '1'": {`{ "columns": { "n": "{/run.customers where not '1'}" } }`, []string{"2", "3"}},
	} {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{"customers": runData["customers"], "orders": c.orders}
			lines, _, err := fakeRun(t, files, Emit{Template: "customers", Count: 3}, Emit{Template: "orders", Count: 6})
			if err != nil || len(lines["orders"]) != 6 {
				t.Fatalf("FakeRun = %v, after %v, want 6 orders", err, lines)
			}
			for _, l := range lines["orders"] {
				if !slices.Contains(c.want, l) {
					t.Errorf("order %q, want one of %q", l, c.want)
				}
			}
		})
	}
}

func TestFakeRunFailsBeforeTheFirstRecordWhereAParentsFieldDoesNotProveAChildsTypedColumn(t *testing.T) {
	files := map[string]string{
		// ref is an integer in the first customer, and its field proves a number, not an integer.
		"customers": `{ "columns": { "ref": { "format": "{calc(2 / k)}", "k": "{seq()}" } } }`,
		"orders":    `{ "columns": { "ref": { "format": "{/run.customers.ref}", "datatype": "integer" } } }`,
	}
	lines, _, err := fakeRun(t, files, Emit{Template: "customers", Count: 3}, Emit{Template: "orders", Count: 3})
	if !errors.Is(err, ErrLoad) || !strings.Contains(err.Error(), "orders.ref: datatype integer") || len(lines) != 0 {
		t.Errorf("FakeRun = %v, after %v, want an ErrLoad on ref before any record", err, lines)
	}
}

func TestATemplateOfARunLoadedOutsideOneNamesTheRun(t *testing.T) {
	_, err := New(WithDataPath(writeData(t, runData)), WithSeed(1), onTestDay)
	if !errors.Is(err, ErrLoad) {
		t.Fatalf("New = %v, want an ErrLoad", err)
	}
	for _, want := range []string{"{/run.", "--emit", "FakeRun"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("New = %v, want it to name %s", err, want)
		}
	}
}

func TestFakeRunFailsBeforeTheFirstRecordWhereATemplateOfAnIndexedSourceDoesNotLoad(t *testing.T) {
	files := map[string]string{
		".fejkdata": `{ "index": { "good": { "paths": [] }, "bad": { "paths": [] } } }`,
		"good":      `{ "columns": { "id": "{seq()}" } }`,
		"bad":       `{ "columns": { "id": "{/nope}" } }`,
	}
	lines, _, err := fakeRun(t, files, Emit{Template: "good", Count: 2}, Emit{Template: "bad", Count: 1})
	if !errors.Is(err, ErrLoad) || !strings.Contains(err.Error(), "nope") || len(lines) != 0 {
		t.Errorf("FakeRun = %v, after %v, want an ErrLoad naming nope before any record", err, lines)
	}
}

func TestFakeRunRefusesAOneColumnParentThatDrawsAnEmptyRow(t *testing.T) {
	files := map[string]string{
		"customers": `{ "columns": { "name": [null] } }`,
		"orders":    `{ "columns": { "customer": "{/run.customers.name}" } }`,
	}
	lines, _, err := fakeRun(t, files, Emit{Template: "customers", Count: 2}, Emit{Template: "orders", Count: 1})
	if err == nil || len(lines) != 0 {
		t.Fatalf("FakeRun = %v, after %v, want an error before any record", err, lines)
	}
	for _, want := range []string{"customers: record 1 holds", "second column"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("FakeRun = %v, want it to name %s", err, want)
		}
	}
}

func TestFakeRunDrawsARecordTheSameWhateverTheRecordsBeforeItDrew(t *testing.T) {
	first := func(last string) []string {
		lines, _, err := fakeRun(t, map[string]string{"t": `{ "columns": { "a": "{int(1,1000000)}", "z": "` + last + `" } }`}, Emit{Template: "t", Count: 20})
		if err != nil {
			t.Fatal(err)
		}
		cells := make([]string, len(lines["t"]))
		for i, line := range lines["t"] {
			cells[i], _, _ = strings.Cut(line, ",")
		}
		return cells
	}
	plain := first("x")
	for _, last := range []string{"{seq()}", "{int(1,9)}", "{upper(3)}{upper(3)}"} {
		if got := first(last); len(got) != 20 || !slices.Equal(got, plain) {
			t.Errorf("beside a column %s, column a = %v, want it as beside a constant, %v", last, got, plain)
		}
	}
}

func TestFakeRunWritesTheSameRecordsOnAnyNumberOfCPUs(t *testing.T) {
	run := func(cpus int) map[string][]string {
		defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(cpus))
		lines, _, err := fakeRun(t, runData, Emit{Template: "customers", Count: 3000}, Emit{Template: "orders", Count: 2, Per: "customers"}, Emit{Template: "products", Count: 700}, Emit{Template: "line", Count: 5000})
		if err != nil {
			t.Fatal(err)
		}
		return lines
	}
	one := run(1)
	for i, line := range one["orders"] {
		if want := fmt.Sprintf("%d,%d,", i+1, i/2+1); !strings.HasPrefix(line, want) {
			t.Fatalf("order %d = %q, want it to start %q: its {seq()}, then the id of its customer", i, line, want)
		}
	}
	if len(one["orders"]) != 6000 || len(one["line"]) != 5000 {
		t.Fatalf("wrote %d orders and %d lines, want 6000 and 5000", len(one["orders"]), len(one["line"]))
	}
	for _, cpus := range []int{2, 8} {
		got := run(cpus)
		for template := range one {
			if !slices.Equal(got[template], one[template]) {
				t.Errorf("on %d CPUs %s holds other records than on 1", cpus, template)
			}
		}
	}
}

func TestAFakeGoesOnCountingAfterItsWriteReturned(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(8))
	var later func() (*Record, error)
	err := FakeRun([]Emit{{Template: "customers", Count: 3000}}, func(_ Emit, fake func() (*Record, error)) error {
		for range 600 {
			if _, err := fake(); err != nil {
				return err
			}
		}
		later = fake
		return nil
	}, WithDataPath(writeData(t, runData)), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	for i := 601; i < 3003; i++ {
		r, err := later()
		if err != nil {
			t.Fatal(err)
		}
		if id, _, _ := strings.Cut(r.CSVLine(), ","); id != fmt.Sprint(i) {
			t.Fatalf("after its write returned, the fake's record %d holds id %s", i, id)
		}
	}
}
