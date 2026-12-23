package fejkdata

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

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
		"orders.json":    {Data: []byte(`{ "columns": { "customer": "{/dataset.customers.id}" } }`)},
		"visits.json":    {Data: []byte(`{ "columns": { "customer": "{/dataset.customers.town}" } }`)},
	}, map[string]int{}}
	var lines []string
	_, err := FakeRun([]Emit{{Template: "customers", Count: 1}, {Template: "orders", Count: 1}, {Template: "visits", Count: 1}}, func(e Emit, fake func() (*Record, error)) error {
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
		"orders":    `{ "columns": { "c": "{/dataset.customers.id}" } }`,
		"report":    `{ "format": "{/dataset.customers.nope}" }`,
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
		"orders":    `{ "columns": { "customer": "{/dataset.customers.id}", "owner": "{/shop}" } }`,
		"places":    `{ "columns": { "region": "{/region}" } }`,
		"through":   `{ "columns": { "customer": "{/dataset.customers.id}", "owner": "{/region.shop.owner}" } }`,
		"keyed":     `{ "columns": { "customer": "{/dataset.customers.id}", "shop": "{/region.shop.sid}" } }`,
		"selected":  `{ "columns": { "customer": "{/dataset.customers.id}", "owner": "{/region[N].shop.owner}" } }`,
		"named":     `{ "format": "{/region as r}", "customer": "{/dataset.customers.id}", "owner": "{r.shop.owner}" }`,
		"back":      `{ "columns": { "customer": "{/dataset.customers.id}", "region": "{/region.shop..region.name}" } }`,
		"rowless":   `{ "columns": { "owner": "{/region.shop.owner}" } }`,
	}
	tables := map[string]string{"region.tsv": "code\tname\nN\tNorth\n", "shop.tsv": "region\tsid\towner\nN\ts1\t{/dataset.customers.name}\n"}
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
			_, err := FakeRun(c.emits, func(e Emit, fake func() (*Record, error)) error {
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
		"orders":    `{ "columns": { "customer": "{/dataset.customers.id}" } }`,
	}
	for name, emits := range map[string][]Emit{
		"the parent named first": {{Template: "customers", Count: 1}, {Template: "orders", Count: 1}},
		"the child named first":  {{Template: "orders", Count: 1}, {Template: "customers", Count: 1}},
	} {
		t.Run(name, func(t *testing.T) {
			lines, _, err := fakeRun(t, files, emits...)
			if !errors.Is(err, ErrLoad) || !strings.Contains(err.Error(), "{/dataset.customers.id}") || len(lines) != 0 {
				t.Errorf("FakeRun = %v, after %v, want an ErrLoad naming {/dataset.customers.id} before any record", err, lines)
			}
		})
	}
}

func TestAFakeKeptAfterItsWriteReturnedStillRendersItsOwnTemplate(t *testing.T) {
	files := map[string]string{"a": `{ "columns": { "id": "a{seq()}" } }`, "b": `{ "columns": { "id": "b{seq()}" } }`}
	fakes := map[string]func() (*Record, error){}
	_, err := FakeRun([]Emit{{Template: "a", Count: 1}, {Template: "b", Count: 1}}, func(e Emit, fake func() (*Record, error)) error {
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
