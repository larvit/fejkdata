package fejkdata

import (
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
)

// writeEach writes template over files and returns what each entry's writer got, and the entries
// in the order opened.
func writeEach(t *testing.T, files map[string]string, template string) (map[string]string, []string, error) {
	t.Helper()
	f, err := New(WithDataPath(writeData(t, files)), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	written, order := map[string]*strings.Builder{}, []string{}
	_, err = f.WriteEach(template, func(name string) (io.Writer, error) {
		order = append(order, name)
		written[name] = &strings.Builder{}
		return written[name], nil
	})
	out := map[string]string{}
	for name, b := range written {
		out[name] = b.String()
	}
	return out, order, err
}

const shopDataset = `{ "output": "csv", "dataset": {
	"orders":    { "repeat": 5, "columns": { "id": "{seq()}", "customer_id": "{/dataset.customers as c}{c.id}", "customer": "{c.name}" } },
	"customers": { "repeat": 3, "columns": { "id": "{seq()}", "name": ["Ada", "Bo", "Cy"] } } } }`

func TestWriteEachWritesEachInlineEntryAndALaterOneReadsAnEarlierOnesRows(t *testing.T) {
	out, order, err := writeEach(t, nil, shopDataset)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(order, " "); got != "customers orders" {
		t.Fatalf("opened %q, want customers ahead of orders, which reads its rows", got)
	}
	customers := strings.Split(strings.TrimSpace(out["customers"]), "\n")
	orders := strings.Split(strings.TrimSpace(out["orders"]), "\n")
	if len(customers) != 4 || customers[0] != "id,name" || len(orders) != 6 || orders[0] != "id,customer_id,customer" {
		t.Fatalf("customers = %q and orders = %q, want a header over 3 and over 5 records", customers, orders)
	}
	for _, order := range orders[1:] {
		if _, customer, _ := strings.Cut(order, ","); !slices.Contains(customers[1:], customer) {
			t.Errorf("order %q names a customer outside %q", order, customers[1:])
		}
	}
}

func TestWriteEachNamesAnEntrysTableByItsKeyUnlessItsOutputNamesOne(t *testing.T) {
	out, _, err := writeEach(t, map[string]string{"people": `{ "columns": { "id": "{seq()}" } }`}, `{ "output": "sql", "dataset": {
		"buyers": { "format": "{/people}", "repeat": 2 },
		"orders": { "output": { "sql": { "table": "app.orders" } }, "columns": { "buyer": "{/dataset.buyers.id}" } } } }`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out["buyers"], `INSERT INTO "buyers" ("id") VALUES `) || !strings.Contains(out["buyers"], "('1'),('2')") {
		t.Errorf("buyers = %q, want two rows inserted into buyers, the entry's key", out["buyers"])
	}
	if !strings.HasPrefix(out["orders"], `INSERT INTO "app"."orders" ("buyer") VALUES `) {
		t.Errorf("orders = %q, want an insert into app.orders", out["orders"])
	}
}

func TestWriteEachGivesEachRowOfThePerEntryItsRepeat(t *testing.T) {
	out, _, err := writeEach(t, nil, `{ "output": "tsv", "dataset": {
		"customers": { "repeat": 3, "columns": { "id": "{seq()}" } },
		"orders":    { "repeat": 2, "per": "customers", "columns": { "customer_id": "{/dataset.customers as c}{c.id}" } } } }`)
	if err != nil {
		t.Fatal(err)
	}
	if want := "customer_id\n1\n1\n2\n2\n3\n3\n"; out["orders"] != want {
		t.Errorf("orders = %q, want %q", out["orders"], want)
	}
}

func TestWriteEachWritesTheRecordsFakeRunDrawsForTheSameNames(t *testing.T) {
	out, _, err := writeEach(t, runData, `{ "output": "csv", "dataset": {
		"customers": { "format": "{/customers}", "repeat": 4 },
		"orders":    { "format": "{/orders}", "repeat": 6 } } }`)
	if err != nil {
		t.Fatal(err)
	}
	lines, _, err := fakeRun(t, runData, Emit{Template: "customers", Count: 4}, Emit{Template: "orders", Count: 6})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"customers", "orders"} {
		_, records, _ := strings.Cut(out[name], "\n")
		if want := strings.Join(lines[name], "\n") + "\n"; records != want {
			t.Errorf("%s = %q, want FakeRun's %q", name, records, want)
		}
	}
}

func TestWriteEachWritesTheSameBytesOnEachCall(t *testing.T) {
	f, err := New(WithDataFS(), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	var calls [2]strings.Builder
	for i := range calls {
		if _, err := f.WriteEach(shopDataset, func(string) (io.Writer, error) { return &calls[i], nil }); err != nil {
			t.Fatal(err)
		}
	}
	if calls[0].String() != calls[1].String() || calls[0].Len() == 0 {
		t.Errorf("two calls wrote %q and %q, want the same: an entry draws from the seed and its name", calls[0].String(), calls[1].String())
	}
}

func TestWriteEachRefuses(t *testing.T) {
	for _, tc := range []struct {
		name, template string
		files          map[string]string
		is             error
		want           []string
	}{
		{"a read of an entry the dataset lacks", `{ "output": "csv", "dataset": { "orders": { "columns": { "c": "{/dataset.customers.id}" } } } }`, nil, ErrRun,
			[]string{"/dataset.customers.id", "names no entry of the dataset", "the rows this run wrote", "not a category"}},
		{"data at the root name dataset", `{ "output": "csv", "dataset": { "a": { "columns": { "id": "1" } } } }`, map[string]string{"dataset/x": `{ "format": "x" }`}, ErrRun,
			[]string{`"dataset"`, "rename it"}},
		{"no dataset", `{ "output": "csv", "columns": { "id": "1" } }`, nil, ErrRun, []string{`declares no "dataset"`, "Write"}},
		{"no output", `{ "dataset": { "a": { "columns": { "id": "1" } } } }`, nil, ErrRun, []string{`the template's "output" names one of csv`}},
		{"a repeat beside the dataset", `{ "output": "csv", "repeat": 2, "dataset": { "a": { "columns": { "id": "1" } } } }`, nil, ErrRun, []string{`"repeat" beside "dataset"`}},
		{"a per naming no entry", `{ "output": "csv", "dataset": { "a": { "per": "b", "columns": { "id": "1" } } } }`, nil, ErrRun, []string{"a is given 1 records per row of b"}},
		{"an entry with no columns", `{ "output": "csv", "dataset": { "a": { "format": "x" } } }`, nil, ErrNoColumns, []string{"a"}},
		{"two entries with a mistake each", `{ "output": "csv", "dataset": { "a": { "repeat": "x", "columns": { "id": "1" } }, "b": { "per": 2, "columns": { "id": "1" } } } }`, nil, ErrRun,
			[]string{`dataset's "a"`, `dataset's "b"`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, _, err := writeEach(t, tc.files, tc.template)
			if !errors.Is(err, tc.is) {
				t.Fatalf("WriteEach = %v, want an error matching %v", err, tc.is)
			}
			for _, want := range tc.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("WriteEach = %v, want it to hold %q", err, want)
				}
			}
			if strings.Contains(err.Error(), "dataset entry") {
				t.Errorf("WriteEach = %v, want each entry named as the template writes it", err)
			}
			if len(out) != 0 {
				t.Errorf("WriteEach opened %v before it failed, want no writer opened", out)
			}
		})
	}
}

func TestWriteEachReportsAMistakeInAnEntryWrittenInlineAsTheTemplates(t *testing.T) {
	for _, tc := range []struct {
		name, template string
		want           []string
	}{
		{"a read under /run", `{ "output": "csv", "dataset": { "customers": { "columns": { "id": "1" } }, "orders": { "columns": { "c": "{/run.customers.id}" } } } }`,
			[]string{"dataset.orders.c", "/dataset.customers.id", "no longer at /run"}},
		{"a call left open", `{ "output": "csv", "dataset": { "app.orders": { "columns": { "c": "{upper(}" } } } }`, []string{`dataset.app.orders: field "c"`}},
		{"a call left open in an entry named with a colon", `{ "output": "csv", "dataset": { "a:b": { "columns": { "c": "{upper(}" } } } }`, []string{`dataset.a:b: field "c"`}},
		{"a mistake in each of two entries", `{ "output": "csv", "dataset": { "a": { "columns": { "c": "{/nopeA}" } }, "b": { "columns": { "c": "{/nopeB}" } }, "c": { "columns": { "c": "{/dataset.a.c}" } } } }`,
			[]string{"dataset.a.c", `"nopeA"`, "dataset.b.c", `"nopeB"`}},
		{"a weight that is no number", `{ "output": "csv", "dataset": { "p": { "repeat": 2, "weight": "w", "columns": { "id": "{seq()}", "w": "abc" } }, "q": { "repeat": 2, "columns": { "x": "{/dataset.p.id}" } } } }`,
			[]string{"p weighs its records by w", `weight "abc"`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, _, err := writeEach(t, nil, tc.template)
			if err == nil || errors.Is(err, ErrLoad) || len(out) != 0 {
				t.Fatalf("WriteEach = %v after opening %v, want an error that is no ErrLoad, since no data failed to load, and no writer opened", err, out)
			}
			for _, want := range append(tc.want, "fejkdata: ") {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("WriteEach = %v, want it to hold %q", err, want)
				}
			}
			if strings.Contains(err.Error(), "dataset entry") {
				t.Errorf("WriteEach = %v, want the entry named as the template writes it", err)
			}
		})
	}
}

func TestWriteEachTellsAnEntryWrittenInlineWithNoFieldsToGiveItColumns(t *testing.T) {
	_, _, err := writeEach(t, nil, `{ "output": "csv", "dataset": { "o": { "repeat": 1, "format": "abc" } } }`)
	if !errors.Is(err, ErrNoColumns) || errors.Is(err, ErrLoad) {
		t.Fatalf("WriteEach = %v, want an ErrNoColumns that is no ErrLoad", err)
	}
	for _, want := range []string{`dataset's "o"`, `{"o":{"columns":`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("WriteEach = %v, want it to hold %q", err, want)
		}
	}
	for _, banned := range []string{"{/dataset.o}", "dataset entry"} {
		if strings.Contains(err.Error(), banned) {
			t.Errorf("WriteEach = %v, want no %q, which reads the entry's rows rather than gives it columns", err, banned)
		}
	}
}

func TestWriteEachNamesAnEntryThatRendersNoCategoryAndTheCategory(t *testing.T) {
	_, _, err := writeEach(t, runData, `{ "output": "csv", "dataset": { "ids": { "format": "{/customers.id}" } } }`)
	if err == nil || !strings.Contains(err.Error(), `ids renders customers.id`) || strings.Contains(err.Error(), "template ") {
		t.Errorf("WriteEach = %v, want it to name the entry ids and what it renders, and no template", err)
	}
}

func TestNewLoadsAndListsDataHoldingADatasetRootAsAnyOtherData(t *testing.T) {
	f, err := New(WithDataPath(writeData(t, map[string]string{"dataset/names": `["Bo"]`, "greet": `"hi {/dataset.names}"`})), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatalf("New = %v, want data whose own dataset folder a category reads to load", err)
	}
	if list := f.listed(t); !slices.Contains(list, "greet") {
		t.Errorf("List = %v, want greet, which reads the data's own dataset folder", list)
	}
	_, err = New(WithDataPath(writeData(t, map[string]string{"dataset/names": `["Bo"]`, "greet": `"hi {/dataset.nope}"`})), WithSeed(1), onTestDay)
	if !errors.Is(err, ErrLoad) {
		t.Errorf("New = %v, want an ErrLoad for a read of a path the data's own dataset folder lacks", err)
	}
}

func TestWriteEachReturnsWhatOpenReturns(t *testing.T) {
	f, err := New(WithDataFS(), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	full := errors.New("disk full")
	if _, err := f.WriteEach(shopDataset, func(string) (io.Writer, error) { return nil, full }); err != full {
		t.Errorf("WriteEach = %v, want open's error as it is", err)
	}
}

func TestWriteRefusesATemplateWithADataset(t *testing.T) {
	f, err := New(WithDataFS(), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	_, err = f.Write(&out, shopDataset)
	if err == nil || !strings.Contains(err.Error(), "WriteEach") || out.Len() != 0 {
		t.Errorf("Write = %v after writing %q, want an error naming WriteEach and nothing written", err, out.String())
	}
	if _, _, err := f.FakeRows(shopDataset); err == nil || !strings.Contains(err.Error(), "FakeRowsEach") {
		t.Errorf("FakeRows = %v, want an error naming FakeRowsEach", err)
	}
}

func TestNewLoadsDataThatReadsADatasetsRowsAndADrawOutsideOneNamesTheDataset(t *testing.T) {
	f, err := New(WithDataPath(writeData(t, runData)), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatalf("New = %v, want a directory whose categories read /dataset to load", err)
	}
	if got, err := f.Fake("customers.name"); err != nil || got == "" {
		t.Errorf("Fake(customers.name) = %q, %v; want a name: customers reads no written row", got, err)
	}
	if list := f.listed(t); !slices.Contains(list, "customers.name") || slices.Contains(list, "orders") {
		t.Errorf("List = %v, want customers.name and no orders, which no call outside a dataset renders", list)
	}
	_, err = f.Fake("orders")
	if !errors.Is(err, ErrLoad) {
		t.Fatalf("Fake(orders) = %v, want an ErrLoad", err)
	}
	for _, want := range []string{"/dataset", "the rows this run wrote", "not a category", "--emit"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Fake(orders) = %v, want it to hold %q", err, want)
		}
	}
}

func TestNewNamesTheDatasetPathOfAReadUnderRun(t *testing.T) {
	_, err := New(WithDataPath(writeData(t, map[string]string{"orders": `{ "columns": { "c": "{/run.customers.id}" } }`})), WithSeed(1), onTestDay)
	if !errors.Is(err, ErrLoad) || !strings.Contains(err.Error(), "no longer at /run; write /dataset.customers.id") {
		t.Errorf("New = %v, want an ErrLoad naming /dataset.customers.id as the path to write", err)
	}
}

func TestWriteEachReportsEachEntrysMistakeOnceUnderOnePrefix(t *testing.T) {
	_, _, err := writeEach(t, nil, `{ "output": "csv", "dataset": { "a": { "columns": { "c": "{/nopeA}" } }, "b": { "columns": { "c": "{/dataset.a.c}" } }, "c": { "columns": { "c": "{/nopeC}" } } } }`)
	if err == nil {
		t.Fatal("WriteEach = nil, want the mistakes of a and c")
	}
	if text := err.Error(); strings.Count(text, "fejkdata: ") != 1 || strings.Count(text, "\n") != 1 || strings.Contains(text, "dataset.b") {
		t.Errorf("WriteEach = %q, want one line for a and one for c under one prefix, and none for b, which reads the rows a never wrote", text)
	}
}

func TestWriteEachReportsAMistakeInAnEntryAsTheTemplatesWhereDataReadsTheEntrysCategory(t *testing.T) {
	files := map[string]string{"dataset entry/a": `{ "columns": { "id": "1" } }`, "helper": `"{/dataset entry.a}"`}
	out, _, err := writeEach(t, files, `{ "output": "csv", "dataset": { "a": { "columns": { "c": "{/nope}" } } } }`)
	if err == nil || errors.Is(err, ErrLoad) || len(out) != 0 || !strings.Contains(err.Error(), "dataset.a.c") {
		t.Errorf("WriteEach = %v after opening %v, want the mistake of dataset.a.c, which is no ErrLoad, and no writer opened", err, out)
	}
}

func TestWriteEachReportsDataThatFailsToLoadThroughAnEntryWrittenInlineAsAnErrLoad(t *testing.T) {
	files := map[string]string{"orders": `{ "columns": { "cid": "{/dataset.customers as c}{c.nosuch}" } }`}
	out, _, err := writeEach(t, files, `{ "output": "csv", "dataset": { "customers": { "columns": { "id": "{seq()}" } }, "o": { "columns": { "x": "{/orders.cid}" } } } }`)
	if !errors.Is(err, ErrLoad) || len(out) != 0 || !strings.Contains(err.Error(), "orders.cid") {
		t.Errorf("WriteEach = %v after opening %v, want an ErrLoad naming orders.cid, the data's category, and no writer opened", err, out)
	}
}

func TestNewHoldsBackATableWhoseParentReadsADatasetsRows(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"region.json":       `{"format":"{name}","rows":"region.tsv","key":"code","name":"name"}`,
		"region.tsv":        "code\tname\tcustomer\n01\tStockholm\t{/dataset.customers.id}\n12\tSkåne\t{/dataset.customers.id}\n",
		"municipality.json": `{"format":"{name}","rows":"municipality.tsv","key":"code","name":"name","parent":"region"}`,
		"municipality.tsv":  "code\tname\tregion\n0180\tSolna\t01\n1280\tMalmö\t12\n",
		"plain.json":        `"x"`,
	})
	f, err := New(WithDataPath(dir), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatalf("New = %v, want the data to load: municipality loads with region, which reads the rows of a dataset", err)
	}
	if got, err := f.Fake("plain"); err != nil || got != "x" {
		t.Errorf("Fake(plain) = %q, %v; want x", got, err)
	}
	if _, err := f.Fake("municipality"); !errors.Is(err, ErrLoad) {
		t.Errorf("Fake(municipality) = %v, want an ErrLoad: its parent reads rows no run wrote", err)
	}
}

func TestWriteNamesTheFixOfAFieldNamedDataset(t *testing.T) {
	f, err := New(WithDataPath(writeData(t, nil)), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.Write(io.Discard, `{"format":"{dataset}","dataset":["a","b"]}`)
	if err == nil || !strings.Contains(err.Error(), "needs another name") || strings.Contains(err.Error(), "WriteEach") {
		t.Errorf("Write = %v, want the field named dataset told to take another name, and no WriteEach, which refuses the template too", err)
	}
}

// drawnEntry is what FakeRowsEach handed for one entry: its rows as CSV, under their header.
type drawnEntry struct {
	name string
	rows int
	csv  string
}

// fakeRowsEach draws template's entries as CSV, in the order FakeRowsEach hands them.
func fakeRowsEach(t *testing.T, template string) ([]drawnEntry, error) {
	t.Helper()
	f, err := New(WithDataFS(), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	var entries []drawnEntry
	_, err = f.FakeRowsEach(template, func(name string, rows int, fake func() (*Record, error)) error {
		var out strings.Builder
		for n := range rows {
			r, err := fake()
			if err != nil {
				return err
			}
			if n == 0 {
				out.WriteString(r.CSVHeader() + "\n")
			}
			out.WriteString(r.CSVLine() + "\n")
		}
		entries = append(entries, drawnEntry{name, rows, out.String()})
		return nil
	})
	return entries, err
}

func TestFakeRowsEachDrawsTheRecordsWriteEachWritesInItsOrder(t *testing.T) {
	const template = `{ "output": "csv", "dataset": {
		"orders":    { "repeat": 2, "per": "customers", "columns": { "id": "{seq()}", "customer": "{/dataset.customers as c}{c.name}" } },
		"customers": { "repeat": 3, "columns": { "id": "{seq()}", "name": ["Ada", "Bo", "Cy"] } } } }`
	written, order, err := writeEach(t, nil, template)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := fakeRowsEach(t, template)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.name)
		if e.csv != written[e.name] {
			t.Errorf("FakeRowsEach drew %q for %s, want what WriteEach wrote, %q", e.csv, e.name, written[e.name])
		}
	}
	if !slices.Equal(names, order) || len(entries) != 2 || entries[0].rows != 3 || entries[1].rows != 6 {
		t.Errorf("FakeRowsEach handed %v, want customers with 3 rows and then orders with 6", entries)
	}
}

func TestFakeRowsEachHandsAnEntryOfNoRows(t *testing.T) {
	entries, err := fakeRowsEach(t, `{ "dataset": { "a": { "repeat": 0, "columns": { "id": "1" } } } }`)
	if err != nil || len(entries) != 1 || entries[0] != (drawnEntry{name: "a"}) {
		t.Errorf("FakeRowsEach = %v, %v, want a with no rows", entries, err)
	}
}

func TestFakeRowsEachDrawsARecordOfAnEntryOfNoRowsForItsHeader(t *testing.T) {
	f, err := New(WithDataFS(), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	const template = `{ "dataset": {
		"a": { "columns": { "id": "1" } },
		"b": { "repeat": 0, "per": "a", "columns": { "of": "{/dataset.a.id}" } } } }`
	header := ""
	_, err = f.FakeRowsEach(template, func(name string, rows int, fake func() (*Record, error)) error {
		r, err := fake()
		if err == nil && rows == 0 {
			header = name + ": " + r.CSVHeader()
		}
		return err
	})
	if err != nil || header != "b: of" {
		t.Errorf("FakeRowsEach = %q, %v, want the header of b, which has no rows", header, err)
	}
}

func TestFakeRowsEachRefuses(t *testing.T) {
	for _, tc := range []struct {
		name, template string
		is             error
		want           []string
	}{
		{"no dataset", `{ "columns": { "id": "1" } }`, ErrRun, []string{`declares no "dataset"`, "FakeRows draws"}},
		{"a repeat beside the dataset", `{ "repeat": 2, "dataset": { "a": { "columns": { "id": "1" } } } }`, ErrRun, []string{`"repeat" beside "dataset"`}},
		{"an entry with no columns", `{ "dataset": { "a": { "format": "x" } } }`, ErrNoColumns, []string{"a"}},
		{"two entries with a mistake each", `{ "dataset": { "a": { "repeat": "x", "columns": { "id": "1" } }, "b": { "per": 2, "columns": { "id": "1" } } } }`, ErrRun,
			[]string{`dataset's "a"`, `dataset's "b"`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entries, err := fakeRowsEach(t, tc.template)
			if !errors.Is(err, tc.is) {
				t.Fatalf("FakeRowsEach = %v, want an error matching %v", err, tc.is)
			}
			for _, want := range tc.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("FakeRowsEach = %v, want it to hold %q", err, want)
				}
			}
			if len(entries) != 0 {
				t.Errorf("FakeRowsEach handed %v before it failed, want no entry", entries)
			}
		})
	}
}

func TestFakeRowsEachReturnsWhatEachReturnsAndStops(t *testing.T) {
	f, err := New(WithDataFS(), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	full, calls := errors.New("enough"), 0
	_, err = f.FakeRowsEach(shopDataset, func(string, int, func() (*Record, error)) error {
		calls++
		return full
	})
	if err != full || calls != 1 {
		t.Errorf("FakeRowsEach = %v after %d calls, want each's error as it is after one", err, calls)
	}
}

// A category that reads the run's rows loads only once an entry reaches it, so its mistake shows
// in that entry's dry load, and its text may hold any words.
func TestDataWhoseMistakeHoldsTheWordsOfAnEntrysPlaceIsStillTheDatas(t *testing.T) {
	files := map[string]string{"helper": `{ "columns": { "id": "{/dataset.a.id}", "n": { "format": "{/dataset entry.gone}", "hidden": {} } } }`}
	_, _, err := writeEach(t, files, `{ "output": "csv", "dataset": { "a": { "columns": { "id": "1" } }, "b": { "columns": { "id": "{/helper.id}" } } } }`)
	if !errors.Is(err, ErrLoad) || !strings.Contains(err.Error(), "{/dataset entry.gone}") {
		t.Errorf("WriteEach = %v, want the data's mistake: an ErrLoad that quotes its reference", err)
	}
}

func TestAnEntrysMistakeQuotesItsTemplateAsWritten(t *testing.T) {
	_, _, err := writeEach(t, nil, `{ "output": "csv", "dataset": { "a": { "columns": { "id": "{/dataset entry.gone}" } } } }`)
	if err == nil || errors.Is(err, ErrLoad) {
		t.Fatalf("WriteEach = %v, want a mistake of the template, which matches no ErrLoad", err)
	}
	for _, want := range []string{"dataset.a.id: ", "{/dataset entry.gone}"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("WriteEach = %v, want it to hold %q", err, want)
		}
	}
}

func TestAnEntrysMistakeKeepsAFieldNamedAsTheInternalRoot(t *testing.T) {
	_, _, err := writeEach(t, nil, `{ "output": "csv", "dataset": { "x.y": { "columns": { "id": { "format": "{dataset entry.x}", "dataset entry": { "format": "{x}", "repeat": 2, "x": "1" } } } } } }`)
	want := `the level "dataset entry" carries a repeat, so a path cannot read one draw of it; read "dataset entry" whole`
	if err == nil || !strings.HasSuffix(err.Error(), want) {
		t.Errorf("WriteEach = %v, want it to end %q", err, want)
	}
}

func TestAnEntrysMistakeNamesNoInternalRoot(t *testing.T) {
	for _, tc := range []struct{ name, template, want string }{
		{
			"a level of the entry", `{ "output": "csv", "dataset": { "a": { "columns": { "id": "{.a.n.x}", "n": { "format": "{x}", "repeat": 2, "x": "1" } } } } }`,
			`dataset.a.id: reference {.a.n.x}: the level "/dataset.a.n" carries a repeat, so a path cannot read one draw of it; read "/dataset.a.n" whole`,
		},
		{
			"a folder of the entry", `{ "output": "csv", "dataset": { "auth.users": { "columns": { "id": "{..auth[1]}" } } } }`,
			`dataset.auth.users.id: reference {..auth[1]}: dataset.auth is a folder, not a table, so it has no row to select`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := writeEach(t, nil, tc.template)
			if err == nil || errors.Is(err, ErrLoad) || !strings.HasSuffix(err.Error(), tc.want) {
				t.Errorf("WriteEach = %v, want a mistake of the template ending %q", err, tc.want)
			}
		})
	}
}

func TestDeclaresDatasetReadsOnlyTheShape(t *testing.T) {
	for _, tc := range []struct {
		template string
		declared bool
		refusal  string
	}{
		{`{ "dataset": { "a": 1 }, "output": "sql" }`, true, ""},
		{`{ "dataset": [] }`, true, "an object of entries"},
		{`{ "dataset": {}, "format": "x" }`, true, `holds "format" beside "dataset"`},
		{`{ "format": "dataset" }`, false, ""},
		{`dataset`, false, ""},
		{``, false, ""},
	} {
		declared, err := DeclaresDataset(tc.template)
		if declared != tc.declared || (err != nil) != (tc.refusal != "") {
			t.Errorf("DeclaresDataset(%s) = %v, %v; want %v, refused with %q", tc.template, declared, err, tc.declared, tc.refusal)
		}
		if tc.refusal != "" && (!errors.Is(err, ErrRun) || !strings.Contains(err.Error(), tc.refusal)) {
			t.Errorf("DeclaresDataset(%s) = %v, want an ErrRun holding %q", tc.template, err, tc.refusal)
		}
	}
}
