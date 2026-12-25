package fejkdata

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
)

// onEachIndex is eight categories that each load on their first reach, so goroutines reaching
// different ones load beside each other's reads, and a record category.
func onEachIndex() fstest.MapFS {
	data := fstest.MapFS{"person.json": {Data: []byte(`{ "columns": { "id": "{seq()}", "name": ["Ada", "Bo"] } }`)}}
	index := []string{`"person": { "paths": [""] }`}
	for i := range 8 {
		data[fmt.Sprintf("c%d.json", i)] = &fstest.MapFile{Data: []byte(`["a", "b"]`)}
		index = append(index, fmt.Sprintf(`"c%d": { "paths": [""] }`, i))
	}
	data[".fejkdata.json"] = &fstest.MapFile{Data: []byte(`{ "index": { ` + strings.Join(index, ", ") + ` } }`)}
	return data
}

// madeOnce is a template and the makers of record draws, each shared by every goroutine.
type madeOnce struct {
	template *Template
	record   *RecordTemplate
	rows     func() (*Record, error)
}

func makeOnce(t *testing.T, f *Generator) madeOnce {
	t.Helper()
	template, _, err := f.NewTemplate("{/person.name}")
	if err != nil {
		t.Fatal(err)
	}
	record, _, err := f.NewRecordTemplate(`{ "columns": { "id": "{seq()}" } }`)
	if err != nil {
		t.Fatal(err)
	}
	rows, _, err := f.FakeRows(`{ "columns": { "id": "{seq()}" } }`)
	if err != nil {
		t.Fatal(err)
	}
	return madeOnce{template, record, rows}
}

func callEveryMethod(t *testing.T, f *Generator, made madeOnce, category string) {
	var into struct {
		Name string `fake:"person.name"`
	}
	for _, call := range []func() error{
		func() error { _, err := f.List(); return err },
		func() error { _, err := f.Fake(category); return err },
		func() error { _, _, err := f.NewTemplate("{/" + category + "}"); return err },
		func() error { _, err := made.template.Fake(); return err },
		func() error { _, err := f.FakeRecord("person"); return err },
		func() error { _, err := made.record.Fake(); return err },
		func() error { return f.FakeStruct(&into) },
		func() error { _, err := f.Write(io.Discard, "{/person.name}"); return err },
		func() error { _, _, err := f.FakeRows(`{ "columns": { "id": "{seq()}" } }`); return err },
		func() error { _, err := made.rows(); return err },
	} {
		if err := call(); err != nil {
			t.Error(err)
		}
	}
}

func TestEveryMethodIsSafeBesideEveryOther(t *testing.T) {
	f, err := New(WithSeed(1), onTestDay, WithDataFS(onEachIndex()))
	if err != nil {
		t.Fatal(err)
	}
	made := makeOnce(t, f)
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 20 {
				callEveryMethod(t, f, made, fmt.Sprintf("c%d", g))
			}
		}()
	}
	wg.Wait()
}

func TestGeneratorsAreSafeBesideEachOther(t *testing.T) {
	data := onEachIndex()
	var wg sync.WaitGroup
	for g := range 8 {
		f, err := New(WithSeed(1), onTestDay, WithDataFS(data))
		if err != nil {
			t.Fatal(err)
		}
		once := makeOnce(t, f)
		wg.Add(1)
		go func() {
			defer wg.Done()
			callEveryMethod(t, f, once, fmt.Sprintf("c%d", g))
		}()
	}
	wg.Wait()
}

func TestARunsFakeIsSafeBesideItselfAndItsWriteReturning(t *testing.T) {
	var wg sync.WaitGroup
	_, err := FakeRun([]Emit{{Template: "person", Count: 2000}}, func(_ Emit, fake func() (*Record, error)) error {
		for range 8 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for range 50 {
					if _, err := fake(); err != nil {
						t.Error(err)
						return
					}
				}
			}()
		}
		return nil
	}, WithSeed(1), onTestDay, WithDataFS(onEachIndex()))
	wg.Wait()
	if err != nil {
		t.Fatal(err)
	}
}
