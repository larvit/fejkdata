package fejkdata

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/larvit/fejkdata/internal/engine/tree"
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

// countedFS counts the opens of each file of the file system it wraps.
type countedFS struct {
	fs.FS
	opens map[string]int
}

func (c countedFS) Open(name string) (fs.File, error) {
	c.opens[name]++
	return c.FS.Open(name)
}

func TestFakeRunReadsACategoryThatReadsNoRowsOnceHoweverManyTemplatesTheRunNames(t *testing.T) {
	data := countedFS{fstest.MapFS{
		"town.json":      {Data: []byte(`{ "format": "Lund" }`)},
		"customers.json": {Data: []byte(`{ "columns": { "id": "{seq()}", "town": "{/town}" } }`)},
		"orders.json":    {Data: []byte(`{ "columns": { "customer": "{/run.customers.id}" } }`)},
		"visits.json":    {Data: []byte(`{ "columns": { "customer": "{/run.customers.town}" } }`)},
	}, map[string]int{}}
	var lines []string
	err := FakeRun([]Emit{{Template: "customers", Count: 1}, {Template: "orders", Count: 1}, {Template: "visits", Count: 1}}, func(e Emit, fake func() (*Record, error)) error {
		r, err := fake()
		if err != nil {
			return err
		}
		lines = append(lines, r.CSVLine())
		return nil
	}, WithDataFS(data), WithSeed(1), onTestDay)
	if want := []string{"1,Lund", "1", "Lund"}; err != nil || !reflect.DeepEqual(lines, want) {
		t.Fatalf("FakeRun wrote %q, %v, want %q", lines, err, want)
	}
	if data.opens["town.json"] != 1 || data.opens["customers.json"] != 1 {
		t.Errorf("FakeRun opened town.json %d times and customers.json %d times, want once each", data.opens["town.json"], data.opens["customers.json"])
	}
}

func TestFakeRunLeavesUnloadedACategoryNoTemplateReachesThatReadsRows(t *testing.T) {
	files := map[string]string{
		"customers": runData["customers"],
		"orders":    `{ "columns": { "c": "{/run.customers.id}" } }`,
		"report":    `{ "format": "{/run.customers.nope}" }`,
	}
	if _, _, err := fakeRun(t, files, Emit{Template: "customers", Count: 1}, Emit{Template: "orders", Count: 1}); err != nil {
		t.Errorf("FakeRun = %v, want no error for a category that reads rows and that no template reaches", err)
	}
}

func TestFakeRunLoadsATableWhoseCellReadsRowsOnlyWhenATemplateReachesIt(t *testing.T) {
	files := map[string]string{
		"customers": `{ "columns": { "id": "{seq()}", "name": ["Ada"] } }`,
		"region":    `{ "format": "{name}", "rows": "region.tsv", "key": "code" }`,
		"shop":      `{ "format": "{owner}", "rows": "shop.tsv", "parent": "region" }`,
		"orders":    `{ "columns": { "customer": "{/run.customers.id}", "owner": "{/shop}" } }`,
		"places":    `{ "columns": { "region": "{/region}" } }`,
		"through":   `{ "columns": { "customer": "{/run.customers.id}", "owner": "{/region.shop.owner}" } }`,
		"keyed":     `{ "columns": { "customer": "{/run.customers.id}", "shop": "{/region.shop.sid}" } }`,
		"selected":  `{ "columns": { "customer": "{/run.customers.id}", "owner": "{/region[N].shop.owner}" } }`,
		"named":     `{ "format": "{/region as r}", "customer": "{/run.customers.id}", "owner": "{r.shop.owner}" }`,
		"back":      `{ "columns": { "customer": "{/run.customers.id}", "region": "{/region.shop..region.name}" } }`,
		"rowless":   `{ "columns": { "owner": "{/region.shop.owner}" } }`,
	}
	tables := map[string]string{"region.tsv": "code\tname\nN\tNorth\n", "shop.tsv": "region\tsid\towner\nN\ts1\t{/run.customers.name}\n"}
	customer := Emit{Template: "customers", Count: 1}
	for name, c := range map[string]struct {
		emits []Emit
		want  []string
	}{
		"a template reaches the table":                     {[]Emit{customer, {Template: "orders", Count: 1}}, []string{"1,Ada", "1,Ada"}},
		"no template reaches it":                           {[]Emit{customer, {Template: "places", Count: 1}}, []string{"1,Ada", "North"}},
		"a path enters it through its parent":              {[]Emit{customer, {Template: "through", Count: 2}}, []string{"1,Ada", "1,Ada", "1,Ada"}},
		"a path reads its column through its parent":       {[]Emit{customer, {Template: "keyed", Count: 2}}, []string{"1,Ada", "1,s1", "1,s1"}},
		"a path enters it through a selected row":          {[]Emit{customer, {Template: "selected", Count: 1}}, []string{"1,Ada", "1,Ada"}},
		"a name bound to its parent enters it":             {[]Emit{customer, {Template: "named", Count: 1}}, []string{"1,Ada", "1,Ada"}},
		"a path enters it and steps back up":               {[]Emit{customer, {Template: "back", Count: 1}}, []string{"1,Ada", "1,North"}},
		"its parent is read before a path enters it":       {[]Emit{customer, {Template: "places", Count: 2}, {Template: "through", Count: 2}}, []string{"1,Ada", "North", "North", "1,Ada", "1,Ada"}},
		"a path enters it before a template names it":      {[]Emit{customer, {Template: "through", Count: 1}, {Template: "orders", Count: 1}}, []string{"1,Ada", "1,Ada", "1,Ada"}},
		"a template names it before a path enters it":      {[]Emit{customer, {Template: "orders", Count: 1}, {Template: "through", Count: 1}}, []string{"1,Ada", "1,Ada", "1,Ada"}},
		"a template that reads no rows itself enters it":   {[]Emit{customer, {Template: "rowless", Count: 1}}, []string{"1,Ada", "Ada"}},
		"that template is named ahead of the rows' parent": {[]Emit{{Template: "rowless", Count: 1}, customer}, []string{"1,Ada", "Ada"}},
	} {
		t.Run(name, func(t *testing.T) {
			dir := writeData(t, files)
			for name, tsv := range tables {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(tsv), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			var lines []string
			err := FakeRun(c.emits, func(e Emit, fake func() (*Record, error)) error {
				for i := 0; i < e.Count; i++ {
					r, err := fake()
					if err != nil {
						return err
					}
					lines = append(lines, r.CSVLine())
				}
				return nil
			}, WithDataPath(dir), WithSeed(1), onTestDay)
			if err != nil || !reflect.DeepEqual(lines, c.want) {
				t.Errorf("FakeRun wrote %q, %v, want %q", lines, err, c.want)
			}
		})
	}
}

func TestFakeRunFailsToLoadATemplateOfAnIndexedSourceThatReadsRows(t *testing.T) {
	files := map[string]string{
		".fejkdata": `{ "index": { "customers": { "paths": [] }, "orders": { "paths": [] } } }`,
		"customers": `{ "columns": { "id": "{seq()}", "name": ["Ada"] } }`,
		"orders":    `{ "columns": { "customer": "{/run.customers.id}" } }`,
	}
	for name, emits := range map[string][]Emit{
		"the parent named first": {{Template: "customers", Count: 1}, {Template: "orders", Count: 1}},
		"the child named first":  {{Template: "orders", Count: 1}, {Template: "customers", Count: 1}},
	} {
		t.Run(name, func(t *testing.T) {
			lines, _, err := fakeRun(t, files, emits...)
			if !errors.Is(err, ErrLoad) || !strings.Contains(err.Error(), "{/run.customers.id}") || len(lines) != 0 {
				t.Errorf("FakeRun = %v, after %v, want an ErrLoad naming {/run.customers.id} before any record", err, lines)
			}
		})
	}
}

func TestAFakeKeptAfterItsWriteReturnedStillRendersItsOwnTemplate(t *testing.T) {
	files := map[string]string{"a": `{ "columns": { "id": "a{seq()}" } }`, "b": `{ "columns": { "id": "b{seq()}" } }`}
	fakes := map[string]func() (*Record, error){}
	err := FakeRun([]Emit{{Template: "a", Count: 1}, {Template: "b", Count: 1}}, func(e Emit, fake func() (*Record, error)) error {
		fakes[e.Template] = fake
		_, err := fake()
		return err
	}, WithDataPath(writeData(t, files)), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	for template, want := range map[string]string{"a": "a2", "b": "b2"} {
		if r, err := fakes[template](); err != nil || r.CSVLine() != want {
			t.Errorf("the fake of %s rendered %v, %v after the run, want %s", template, r, err, want)
		}
	}
}

var conversations = `{ "columns": { "opened": "{date(2025-01-01,2025-12-31,'2006-01-02')}", "id": "{seq()}", "created": "{date(2026-01-01,2026-12-31,'2006-01-02')}", "seats": "{int(2,9)}" } }`

func TestFakeRunAChildAddsDaysToADateColumnOfItsParentRow(t *testing.T) {
	files := map[string]string{
		"conv": conversations,
		"msg":  `{ "columns": { "conv": "{/run.conv as c}{c.id}", "created": "{c.created}", "sent": "{adddays(c.created,3)}", "seats": { "format": "{calc(n + 1, 0)}", "n": "{c.seats}", "datatype": "integer" }, "of": "{c.seats}", "opened": "{c.opened}", "next": "{adddays(c.opened,1)}" } }`,
	}
	lines, _, err := fakeRun(t, files, Emit{Template: "conv", Count: 5}, Emit{Template: "msg", Count: 20})
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range lines["msg"] {
		cells := strings.Split(l, ",")
		created, err := time.Parse("2006-01-02", cells[1])
		if err != nil {
			t.Fatal(err)
		}
		of, err := strconv.Atoi(cells[4])
		if err != nil {
			t.Fatal(err)
		}
		opened, err := time.Parse("2006-01-02", cells[5])
		if err != nil {
			t.Fatal(err)
		}
		if want := opened.AddDate(0, 0, 1).Format("2006-01-02"); cells[6] != want {
			t.Fatalf("msg %q, want next %s, the day after its conversation opened, read from its parent's first column", l, want)
		}
		if want := created.AddDate(0, 0, 3).Format("2006-01-02"); cells[2] != want || cells[3] != strconv.Itoa(of+1) {
			t.Fatalf("msg %q, want sent %s, three days after its conversation, and seats %d", l, want, of+1)
		}
	}
}

func TestFakeRunAChildsAddDaysFailsToLoadOverAParentColumnNotProvenADate(t *testing.T) {
	for name, created := range map[string]string{
		"that may be null":                `["{date(2026-01-01,2026-12-31,'2006-01-02')}", null]`,
		"whose layout a table cell loses": `"{date(2026-01-01,2026-12-31,'2006-01-02\t15')}"`,
		"that is text":                    `"{upper(4)}"`,
	} {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{
				"conv": `{ "columns": { "id": "{seq()}", "created": ` + created + ` } }`,
				"msg":  `{ "columns": { "conv": "{/run.conv as c}{c.id}", "sent": "{adddays(c.created,3)}" } }`,
			}
			lines, _, err := fakeRun(t, files, Emit{Template: "conv", Count: 5}, Emit{Template: "msg", Count: 20})
			if !errors.Is(err, ErrLoad) || !strings.Contains(err.Error(), "c.created is not proven a date") || len(lines) != 0 {
				t.Errorf("FakeRun = %v, after %v, want an ErrLoad saying c.created is not proven a date, before any record", err, lines)
			}
		})
	}
}

func TestFakeRunAChildsTypedCalcFailsToLoadOverAParentColumnNotProvenANumber(t *testing.T) {
	for name, n := range map[string]string{
		"that may be null":                   `["{int(1,9)}", null]`,
		"that reads a list holding one text": `"{/zip}"`,
	} {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{
				"zip":    `["11111", "22222", "33333", "44444", "55555", "abcde"]`,
				"orders": `{ "columns": { "id": "{seq()}", "n": ` + n + ` } }`,
				"lines":  `{ "columns": { "order": "{/run.orders as o}{o.id}", "c": { "format": "{calc(q*2,0)}", "q": "{o.n}", "datatype": "integer" } } }`,
			}
			lines, _, err := fakeRun(t, files, Emit{Template: "orders", Count: 1}, Emit{Template: "lines", Count: 3})
			if !errors.Is(err, ErrLoad) || !strings.Contains(err.Error(), `operand "q"`) || len(lines) != 0 {
				t.Errorf("FakeRun = %v, after %v, want an ErrLoad naming the operand \"q\" before any record, though no order drew the value that is not a number", err, lines)
			}
		})
	}
}

var hiddenContacts = `{
	"format": "{inbox as i}",
	"hidden": { "inbox": ["a", "b", "c", "d"], "due": "{date(2026-01-01,2026-06-30,'2006-01-02')}", "code": "{upper(4)}" },
	"id": "{seq()}",
	"tag": "{i}"
}`

func TestFakeRunAChildReadsAHiddenFieldOfItsParentThatWritesNoColumnForIt(t *testing.T) {
	files := map[string]string{
		"contacts": hiddenContacts,
		"links":    `{ "columns": { "contact": "{/run.contacts as c}{c.id}", "inbox": "{c.inbox}", "code": "{c.code}", "due": "{c.due}", "after": "{adddays(c.due,3)}" } }`,
	}
	lines, _, err := fakeRun(t, files, Emit{Template: "contacts", Count: 6}, Emit{Template: "links", Count: 30})
	if err != nil {
		t.Fatal(err)
	}
	tagOf := map[string]string{}
	for _, l := range lines["contacts"] {
		cells := strings.Split(l, ",")
		if len(cells) != 2 {
			t.Fatalf("contact %q, want its two columns, id and tag, and none for a hidden field", l)
		}
		tagOf[cells[0]] = cells[1]
	}
	codeOf := map[string]string{}
	for _, l := range lines["links"] {
		cells := strings.Split(l, ",")
		if tag, exists := tagOf[cells[0]]; !exists || cells[1] != tag {
			t.Fatalf("link %q, want the inbox its contact drew, of %v", l, tagOf)
		}
		if code, seen := codeOf[cells[0]]; len(cells[2]) != 4 || seen && code != cells[2] {
			t.Fatalf("link %q, want its contact's one code of four letters, after %v", l, codeOf)
		}
		codeOf[cells[0]] = cells[2]
		due, err := time.Parse("2006-01-02", cells[3])
		if err != nil {
			t.Fatal(err)
		}
		if want := due.AddDate(0, 0, 3).Format("2006-01-02"); cells[4] != want {
			t.Fatalf("link %q, want after %s, three days after its contact's hidden due", l, want)
		}
	}
}

func TestFakeRunKeepsATemplatesRowsWhetherOrNotAChildReadsItsHiddenFields(t *testing.T) {
	files := map[string]string{
		"contacts": hiddenContacts,
		"links":    `{ "columns": { "contact": "{/run.contacts as c}{c.id}", "code": "{c.code}" } }`,
	}
	alone, _, err := fakeRun(t, files, Emit{Template: "contacts", Count: 6})
	if err != nil {
		t.Fatal(err)
	}
	read, _, err := fakeRun(t, files, Emit{Template: "contacts", Count: 6}, Emit{Template: "links", Count: 3})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Join(read["contacts"], "\n"), strings.Join(alone["contacts"], "\n"); got != want {
		t.Errorf("contacts beside a child that reads a hidden field:\n%s\nwant as without it:\n%s", got, want)
	}
}

func TestFakeRunDrawsHiddenFieldsAfterTheColumnsInNameOrder(t *testing.T) {
	files := map[string]string{
		"p": `{ "columns": { "id": "{seq()}" }, "hidden": { "n": "{seq()}", "m": "{seq()}" } }`,
		"k": `{ "columns": { "id": "{/run.p as p}{p.id}", "m": "{p.m}", "n": "{p.n}" } }`,
	}
	lines, _, err := fakeRun(t, files, Emit{Template: "p", Count: 3}, Emit{Template: "k", Count: 12})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(lines["p"], " "); got != "1 4 7" {
		t.Fatalf("p = %q, want ids 1 4 7: each record counts its id first, then its two hidden fields", got)
	}
	for _, l := range lines["k"] {
		if l != "1,2,3" && l != "4,5,6" && l != "7,8,9" {
			t.Fatalf("k %q, want an id, then its m and n counted after it in name order", l)
		}
	}
}

func TestFakeRunAOneColumnParentWithAHiddenFieldMayDrawAnEmptyColumn(t *testing.T) {
	files := map[string]string{
		"p": `{ "columns": { "note": "" }, "hidden": { "n": "{seq()}" } }`,
		"k": `{ "columns": { "n": "{/run.p as p}{p.n}", "note": "{p.note}" } }`,
	}
	lines, _, err := fakeRun(t, files, Emit{Template: "p", Count: 2}, Emit{Template: "k", Count: 4})
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range lines["k"] {
		if l != `1,""` && l != `2,""` {
			t.Fatalf("k %q, want its parent's hidden count and an empty note", l)
		}
	}
}

func TestFakeRunAChildsTypedCalcFailsToLoadOverAParentFieldBoundToAJoinedUniqueDraw(t *testing.T) {
	for name, fields := range map[string]string{
		"a column":       `"n": ["1", "2", "3"]`,
		"a hidden field": `"hidden": { "n": ["1", "2", "3"] }`,
	} {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{
				"orders": `{ "format": "{n unique 2 joined ',' as q}", "id": "{seq()}", ` + fields + ` }`,
				"lines":  `{ "columns": { "order": "{/run.orders as o}{o.id}", "c": { "format": "{calc(q*2,0)}", "q": "{o.n}", "datatype": "integer" } } }`,
			}
			lines, _, err := fakeRun(t, files, Emit{Template: "orders", Count: 1}, Emit{Template: "lines", Count: 3})
			if !errors.Is(err, ErrLoad) || !strings.Contains(err.Error(), `operand "q"`) || len(lines) != 0 {
				t.Errorf("FakeRun = %v, after %v, want an ErrLoad naming the operand \"q\" before any record: orders prints two of its n joined by a comma, which is no number", err, lines)
			}
		})
	}
}

func TestFakeRunAChildsTypedCalcFailsToLoadOverAParentFieldBoundToAWhereClauseThatMayFallBack(t *testing.T) {
	for name, orders := range map[string]string{
		"a hidden field with an else": `"format": "{t as u}{n where not u else 'none' as q}", "hidden": { "n": ["1"] }`,
		"a column with an else":       `"format": "{t as u}{n where not u else 'none' as q}", "n": ["1"]`,
		"a column without an else":    `"format": "{t as u}{n where not u as q}", "n": ["1"]`,
	} {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{
				"orders": `{ ` + orders + `, "id": "{seq()}", "t": ["1", "2"] }`,
				"lines":  `{ "columns": { "order": "{/run.orders as o}{o.id}", "c": { "format": "{calc(q*2,0)}", "q": "{o.n}", "datatype": "integer" } } }`,
			}
			lines, _, err := fakeRun(t, files, Emit{Template: "orders", Count: 6}, Emit{Template: "lines", Count: 6})
			if !errors.Is(err, ErrLoad) || !strings.Contains(err.Error(), `operand "q"`) || len(lines) != 0 {
				t.Errorf("FakeRun = %v, after %v, want an ErrLoad naming the operand \"q\" before any record: where t draws 1, no n passes the where clause, and orders prints its fallback or an empty text, which is no number", err, lines)
			}
		})
	}
}

func TestFakeRunAChildsTypedCalcLoadsOverAParentFieldBoundToAWhereClauseThatNeverFallsBack(t *testing.T) {
	files := map[string]string{
		"orders": `{ "format": "{n where not '1' as q}", "id": "{seq()}", "n": ["1", "2"] }`,
		"lines":  `{ "columns": { "order": "{/run.orders as o}{o.id}", "c": { "format": "{calc(q*2,0)}", "q": "{o.n}", "datatype": "integer" } } }`,
	}
	lines, _, err := fakeRun(t, files, Emit{Template: "orders", Count: 2}, Emit{Template: "lines", Count: 2})
	if err != nil {
		t.Fatalf("FakeRun = %v, want no error: the where clause leaves out a quoted text, so orders always prints an n, which is a number", err)
	}
	for _, line := range lines["lines"] {
		if !strings.HasSuffix(line, ",4") {
			t.Errorf("lines wrote %q, want c to be 4: the only n that passes the where clause is 2", line)
		}
	}
}

var lemmyPosts = `{
	"hidden": { "tier": ["hot", "cold"] },
	"columns": {
		"id": "{seq()}",
		"community_id": "{seq()}",
		"path": "0.{seq()}",
		"body": "{upper(40)}"
	}
}`

// heldColumns runs emits up to their first write, and returns the columns the run holds of each row
// template wrote.
func heldColumns(t *testing.T, files map[string]string, template string, emits ...Emit) []string {
	t.Helper()
	r, err := newRun(emits, WithDataPath(writeData(t, files)), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.dryLoad(); err != nil {
		t.Fatal(err)
	}
	run := r.root.Children()["run"].(*tree.Folder)
	return run.Children()[template].(*tree.Table).Rows().Header()
}

func TestFakeRunHoldsOnlyTheFirstColumnAndTheColumnsAChildReadsOfItsParentsRows(t *testing.T) {
	for child, want := range map[string][]string{
		`{ "columns": { "post": "{/run.posts as p}{p.community_id}", "tier": "{p.tier}" } }`: {"id", "community_id", "tier"},
		`{ "columns": { "post": "{/run.posts}", "path": "{/run.posts.path}" } }`:             {"id", "path"},
		`{ "columns": { "post": "{/run.posts unique 2 as ps}{ps[2]}" } }`:                    {"id"},
	} {
		files := map[string]string{"posts": lemmyPosts, "comments": child}
		if got := heldColumns(t, files, "posts", Emit{Template: "posts", Count: 3}, Emit{Template: "comments", Count: 5}); !slices.Equal(got, want) {
			t.Errorf("under %s, the run holds %v of each post, want %v", child, got, want)
		}
	}
}

func TestFakeRunHoldsAColumnWhoseNameHoldsATabByTheNameItsTableReads(t *testing.T) {
	files := map[string]string{
		"posts":    `{ "columns": { "id": "{seq()}", "x\ty": "payload", "body": "b" } }`,
		"comments": `{ "columns": { "post": "{/run.posts.x y}" } }`,
	}
	if got, want := heldColumns(t, files, "posts", Emit{Template: "posts", Count: 2}, Emit{Template: "comments", Count: 2}), []string{"id", "x y"}; !slices.Equal(got, want) {
		t.Errorf("the run holds %q of each post, want %q", got, want)
	}
}

func TestFakeRunHoldsEveryColumnOfAParentWhoseOnlyColumnAChildReadsMayBeEmpty(t *testing.T) {
	files := map[string]string{
		"posts":    `{ "columns": { "code": [null, ""], "body": "{upper(40)}" } }`,
		"comments": `{ "columns": { "post": "{/run.posts}" } }`,
	}
	if got, want := heldColumns(t, files, "posts", Emit{Template: "posts", Count: 3}, Emit{Template: "comments", Count: 5}), []string{"code", "body"}; !slices.Equal(got, want) {
		t.Errorf("the run holds %v of each post, want %v", got, want)
	}
	if _, _, err := fakeRun(t, files, Emit{Template: "posts", Count: 3}, Emit{Template: "comments", Count: 5}); err != nil {
		t.Errorf("FakeRun = %v, want the run written", err)
	}
}

func TestFakeRunGivesEachParentRowTheChildrenItsChildsPerCounts(t *testing.T) {
	files := map[string]string{
		"customers": runData["customers"],
		"orders":    `{ "columns": { "customer_id": "{/run.customers as c}{c.id}", "again": "{/run.customers.id}", "customer": "{c.name}" } }`,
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
	err := FakeRun([]Emit{{Template: "customers", Count: 3}, {Template: "orders", Count: 2, Per: "customers"}}, func(e Emit, _ func() (*Record, error)) error {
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

func TestFakeRunRefusesAPerWhoseEveryReadOfTheParentIsFilteredOrDistinct(t *testing.T) {
	for _, read := range []string{"{/run.customers.id where not '9'}", "{/run.customers.id distinct 2 joined '+'}", "{/run.customers where not '9' as k}{k.id}"} {
		data := map[string]string{"customers": `{ "columns": { "id": "{seq()}" } }`, "orders": `{ "columns": { "c": "` + read + `" } }`}
		_, _, err := fakeRun(t, data, Emit{Template: "customers", Count: 3}, Emit{Template: "orders", Count: 2, Per: "customers"})
		if want := "reads no row of customers without a where clause or a distinct draw"; !errors.Is(err, ErrRun) || !strings.Contains(err.Error(), want) {
			t.Errorf("FakeRun with %s = %v, want an ErrRun saying %q", read, err, want)
		}
	}
}

// weighedCustomers holds a customer in ten whose weight is 1, and nine whose weight is 0.
var weighedCustomers = map[string]string{
	"customers": `{ "columns": { "id": "{seq()}" }, "hidden": { "active": [{ "format": "0", "weight": 9 }, "1"] }, "weight": "active" }`,
	"orders":    `{ "columns": { "customer_id": "{/run.customers as c}{c.id}", "active": "{c.active}" } }`,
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
	lines, _, err := fakeRun(t, weighedCustomers, Emit{Template: "customers", Count: 20}, Emit{Template: "orders", Count: 1, Per: "customers"})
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
		"orders":    `{ "columns": { "own": "{/run.customers.id}", "other": "{/run.customers.id where not '1'}" } }`,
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
		"orders":    `{ "columns": { "customer_id": "{/run.customers.id}" } }`,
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
	err := FakeRun([]Emit{{Template: "customers", Count: 2}, {Template: "orders", Count: 2, Per: "customers"}}, func(e Emit, fake func() (*Record, error)) error {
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
		"comments": `{ "columns": { "post": "{/run.posts.id}" } }`,
	}
	if lines, _, err := fakeRun(t, data, Emit{Template: "posts", Count: 0}, Emit{Template: "comments", Count: 0}); err != nil || len(lines["comments"]) != 0 {
		t.Fatalf("FakeRun = %v, after %v, want no error and no record: no child reads a row of a parent of count 0", err, lines)
	}
}
