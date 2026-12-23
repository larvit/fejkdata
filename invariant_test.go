package fejkdata

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"reflect"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/invariant"
)

// panickingFS is a source whose category "item" panics with what it is given once armed,
// standing for any code of the library that reaches a state the load should have ruled out.
type panickingFS struct {
	fs.FS
	armed atomic.Bool
	value any
}

func (p *panickingFS) Open(name string) (fs.File, error) {
	if name == "item.json" && p.armed.Load() {
		panic(p.value)
	}
	return p.FS.Open(name)
}

// brokenGenerator is a generator over an indexed source whose category "item" panics with value
// on its first reach once the second result is true, and whose category "plain" never does.
func brokenGenerator(t *testing.T, value any) (*Generator, *atomic.Bool) {
	t.Helper()
	files := fstest.MapFS{
		".fejkdata.json": {Data: []byte(`{ "index": { "item": { "paths": [] }, "plain": { "paths": [] } } }`)},
		"item.json":      {Data: []byte(`{ "columns": { "n": ["a"] } }`)},
		"plain.json":     {Data: []byte(`{ "columns": { "n": ["a"] } }`)},
	}
	source := &panickingFS{FS: files, value: value}
	f, err := New(WithSeed(1), onTestDay, WithDataFS(source))
	if err != nil {
		t.Fatal(err)
	}
	return f, &source.armed
}

type itemStruct struct {
	N string `fake:"item.n"`
}

// publicCalls is one call of each kind that draws, each reaching category "item" and returning
// the error the call gave.
var publicCalls = map[string]func(f *Generator) error{
	"Fake":         func(f *Generator) error { _, err := f.Fake("item"); return err },
	"FakeRecord":   func(f *Generator) error { _, err := f.FakeRecord("item"); return err },
	"FakeStruct":   func(f *Generator) error { return f.FakeStruct(&itemStruct{}) },
	"NewTemplate":  func(f *Generator) error { _, _, err := f.NewTemplate("{/item.n}"); return err },
	"FakeTemplate": func(f *Generator) error { _, _, err := f.FakeTemplate("{/item.n}"); return err },
	"NewRecordTemplate": func(f *Generator) error {
		_, _, err := f.NewRecordTemplate(`{ "columns": { "n": "{/item.n}" } }`)
		return err
	},
	"FakeRecordTemplate": func(f *Generator) error {
		_, _, err := f.FakeRecordTemplate(`{ "columns": { "n": "{/item.n}" } }`)
		return err
	},
	"Write": func(f *Generator) error { return onlyError(f.Write(io.Discard, "{/item.n}")) },
	"FakeRows": func(f *Generator) error {
		_, _, err := f.FakeRows(`{ "columns": { "n": "{/item.n}" } }`)
		return err
	},
	"WriteEach": func(f *Generator) error {
		return onlyError(f.WriteEach(`{ "output": "csv", "dataset": { "rows": { "columns": { "n": "{/item.n}" } } } }`, func(string) (io.Writer, error) { return io.Discard, nil }))
	},
	"FakeRowsEach": func(f *Generator) error {
		return onlyError(f.FakeRowsEach(`{ "output": "csv", "dataset": { "rows": { "columns": { "n": "{/item.n}" } } } }`, func(string, int, func() (*Record, error)) error { return nil }))
	},
}

func TestAPublicCallReturnsABrokenInvariantAsAnError(t *testing.T) {
	for name, call := range publicCalls {
		t.Run(name, func(t *testing.T) {
			f, armed := brokenGenerator(t, invariant.Broken("a test reached a state the load rules out"))
			armed.Store(true)
			err := call(f)
			if !errors.Is(err, ErrInternal) || errors.Is(err, ErrLoad) || !strings.HasPrefix(err.Error(), "fejkdata: internal error: ") {
				t.Fatalf("%s = %v, want an error matching ErrInternal and not ErrLoad, opening with %q", name, err, "fejkdata: internal error: ")
			}
			armed.Store(false)
			if _, err := f.Fake("plain"); err != nil {
				t.Errorf("Fake(plain) after the break = %v, want no error: the generator's lock is released", err)
			}
		})
	}
}

func TestFakeRunReturnsABrokenInvariantAsAnError(t *testing.T) {
	source := &panickingFS{FS: fstest.MapFS{
		".fejkdata.json": {Data: []byte(`{ "index": { "item": { "paths": [] } } }`)},
		"item.json":      {Data: []byte(`{ "columns": { "n": ["a"] } }`)},
	}, value: invariant.Broken("a test reached a state the load rules out")}
	source.armed.Store(true)
	_, err := FakeRun([]Emit{{Template: "item", Count: 1}}, func(Emit, func() (*Record, error)) error { return nil }, WithSeed(1), onTestDay, WithDataFS(source))
	if !errors.Is(err, ErrInternal) {
		t.Errorf("FakeRun = %v, want an error matching ErrInternal", err)
	}
}

func TestAStructsCachedShapeThatBreaksAnInvariantReturnsAnError(t *testing.T) {
	f, _ := brokenGenerator(t, nil)
	var v itemStruct
	if err := f.FakeStruct(&v); err != nil {
		t.Fatal(err)
	}
	f.structs[reflect.TypeFor[itemStruct]()].shape.columns[0].name = "other"
	if err := f.FakeStruct(&v); !errors.Is(err, ErrInternal) {
		t.Errorf("FakeStruct = %v, want an error matching ErrInternal", err)
	}
}

func TestACallersPanicPassesThroughACall(t *testing.T) {
	for name, call := range publicCalls {
		t.Run(name, func(t *testing.T) {
			f, armed := brokenGenerator(t, "the caller's own bug")
			armed.Store(true)
			defer func() {
				if r := recover(); r != "the caller's own bug" {
					t.Errorf("%s recovered %v, want the caller's own panic to pass through", name, r)
				}
			}()
			_ = call(f)
		})
	}
}

func TestACallersCallbackThatPanicsStillPanics(t *testing.T) {
	f, _ := brokenGenerator(t, nil)
	for name, call := range map[string]func(){
		"open": func() {
			_, _ = f.WriteEach(`{ "output": "csv", "dataset": { "rows": { "columns": { "n": "{/plain.n}" } } } }`, func(string) (io.Writer, error) { panic("open") })
		},
		"each": func() {
			_, _ = f.FakeRowsEach(`{ "output": "csv", "dataset": { "rows": { "columns": { "n": "{/plain.n}" } } } }`, func(string, int, func() (*Record, error)) error { panic("each") })
		},
		"write": func() { _, _ = f.Write(panickingWriter{}, "{/plain.n}") },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != name {
					t.Errorf("recovered %v, want the callback's own panic %q", r, name)
				}
			}()
			call()
		})
	}
}

type panickingWriter struct{}

func (panickingWriter) Write([]byte) (int, error) { panic("write") }

func TestARunOnSeveralGoroutinesReturnsABrokenInvariantAsAnError(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(8))
	rows := rowRun{state: drawstate.New(1, time.Time{}), seed: 9, count: 3000}
	var onWorkers atomic.Int64
	_, err := invariant.Return(func() (struct{}, error) {
		return struct{}{}, rows.write(func(s *drawstate.State, i int) (row, error) {
			if s != rows.state {
				onWorkers.Add(1)
			}
			if i == 1500 {
				panic(invariant.Broken("row %d broke", i))
			}
			return row{line: fmt.Sprint(i)}, nil
		}, func(row) error { return nil })
	})
	if !errors.Is(err, ErrInternal) || onWorkers.Load() == 0 {
		t.Errorf("write = %v after %d rows on workers, want an error matching ErrInternal after rows drawn on workers", err, onWorkers.Load())
	}
}

type breakingOnceFS struct {
	fs.FS
	name   string
	broken atomic.Bool
}

func (b *breakingOnceFS) Open(name string) (fs.File, error) {
	if name == b.name && b.broken.CompareAndSwap(false, true) {
		panic(invariant.Broken("a test reached a state the load rules out"))
	}
	return b.FS.Open(name)
}

func TestACallAfterABrokenInvariantInAReferencedCategoryRendersAsIfItNeverBroke(t *testing.T) {
	source := &breakingOnceFS{name: "other.json", FS: fstest.MapFS{
		".fejkdata.json": {Data: []byte(`{ "index": { "item": { "paths": [] }, "other": { "paths": [] } } }`)},
		"item.json":      {Data: []byte(`["{/other}"]`)},
		"other.json":     {Data: []byte(`["a"]`)},
	}}
	f, err := New(WithSeed(1), onTestDay, WithDataFS(source))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Fake("item"); !errors.Is(err, ErrInternal) {
		t.Fatalf("first Fake = %v, want an error matching ErrInternal", err)
	}
	if got, err := f.Fake("item"); err != nil || got != "a" {
		t.Errorf("second Fake = %q, %v, want \"a\" and no error, as the source no longer breaks", got, err)
	}
}
