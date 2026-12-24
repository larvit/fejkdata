package fejkdata

import (
	"io/fs"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/larvit/fejkdata/internal/fejktest"
)

func TestABareNewFailsNamingWithDataFS(t *testing.T) {
	for name, opts := range map[string][]Option{"no option": nil, "only a seed": {WithSeed(1)}} {
		t.Run(name, func(t *testing.T) {
			if _, err := New(opts...); err == nil || !strings.Contains(err.Error(), "WithDataFS(data.Modules()...)") {
				t.Errorf("New(%s) = %v, want it refused, naming WithDataFS(data.Modules()...)", name, err)
			}
		})
	}
}

func TestShippedDataStaysUnder100MiB(t *testing.T) {
	var size int64
	err := fs.WalkDir(os.DirFS("data"), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		size += info.Size()
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if size > 100<<20 {
		t.Errorf("data/ holds %d bytes, over 100 MiB: carry out todo.md item 01a2849b-6c75-7224-b7a0-1d669dcb3944, moving the largest packages into nested Go modules", size)
	}
}

func TestEveryShippedModuleLoads(t *testing.T) {
	f, err := New(withShipped(), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatalf("New() = %v", err)
	}
	paths := f.listed(t)
	for _, p := range []string{"sv_SE.person", "en_US.address", "misc.uuid"} {
		t.Run(p, func(t *testing.T) {
			if !slices.Contains(paths, p) {
				t.Errorf("List() omits shipped %q", p)
			}
		})
	}
}

func TestAShippedCategoryRenders(t *testing.T) {
	f, err := New(withShipped(), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatalf("New() = %v", err)
	}
	if got := fejktest.Fake(t, f, "sv_SE.person"); got == "" {
		t.Error("sv_SE.person rendered empty")
	}
}

func TestIPAndVersionLiveInMiscAlone(t *testing.T) {
	f, err := New(withShipped(), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatalf("New() = %v", err)
	}
	for p, want := range map[string]*regexp.Regexp{
		"misc.ip":      regexp.MustCompile(`^((\d{1,3}\.){3}\d{1,3}|([0-9a-f]{4}:){7}[0-9a-f]{4})$`),
		"misc.ipv6":    regexp.MustCompile(`^2001:db8(:[1-9a-f][0-9a-f]{0,3}){6}$`),
		"misc.version": regexp.MustCompile(`^v?\d+\.\d+\.\d+(-(alpha|beta|rc)\.\d+)?$`),
	} {
		fejktest.EachDraw(200, func() string { return fejktest.Fake(t, f, p) }, func(v string) {
			if !want.MatchString(v) {
				t.Fatalf("%s = %q, want %s", p, v, want)
			}
		})
	}
	for _, p := range []string{"sv_SE.ip", "en_US.ip", "sv_SE.ipv6", "en_US.ipv6", "sv_SE.version", "en_US.version"} {
		if got, err := f.Fake(p); err == nil {
			t.Errorf("Fake(%q) = %q, want it refused, since misc holds it", p, got)
		}
	}
}

func TestWithDataPathLayersOverShipped(t *testing.T) {
	dir := writeData(t, map[string]string{"sv_SE/word": `"only-mine"`, "greeting": `"hej"`})
	f, err := New(withShipped(), WithDataPath(dir), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatalf("New = %v", err)
	}
	if got := fejktest.Fake(t, f, "sv_SE.word"); got != "only-mine" {
		t.Errorf("sv_SE.word = %q, want the layered file to win", got)
	}
	if got := fejktest.Fake(t, f, "sv_SE.person"); got == "" {
		t.Error("sv_SE.person should still come from the shipped data")
	}
	if got := fejktest.Fake(t, f, "greeting"); got != "hej" {
		t.Errorf("greeting = %q, want hej", got)
	}
}

func TestUserDataMayReferenceShipped(t *testing.T) {
	dir := writeData(t, map[string]string{"greeting": `"Hej {/sv_SE.person}!"`})
	f, err := New(withShipped(), WithDataPath(dir), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatalf("New = %v", err)
	}
	if got := fejktest.Fake(t, f, "greeting"); !strings.HasPrefix(got, "Hej ") || !strings.HasSuffix(got, "!") {
		t.Errorf("greeting = %q", got)
	}
}

func TestAGeneratorWithDataSaysNothingOfNoData(t *testing.T) {
	if _, err := shippedGenerator(t).Fake("nope"); err == nil || strings.Contains(err.Error(), "no data is loaded") {
		t.Errorf("Fake(nope) = %v, want no entry without the no-data note", err)
	}
}

func optionsHoldingNoData(t *testing.T) map[string][]Option {
	t.Helper()
	return map[string][]Option{
		"no module":    {WithDataFS()},
		"empty folder": {WithDataPath(t.TempDir())},
	}
}

func newHoldingNoData(t *testing.T, name string, opts []Option) *Generator {
	t.Helper()
	f, err := New(append(opts, WithSeed(1), onTestDay)...)
	if err != nil {
		t.Fatalf("%s: New = %v, want a generator holding no data", name, err)
	}
	return f
}

func TestAGeneratorWithNoDataRendersWhatReadsNone(t *testing.T) {
	for name, opts := range optionsHoldingNoData(t) {
		t.Run(name, func(t *testing.T) {
			f := newHoldingNoData(t, name, opts)
			if v, _, err := f.FakeTemplate("{digits(3)}"); err != nil || len(v) != 3 {
				t.Errorf("%s: FakeTemplate = %q, %v, want three digits", name, v, err)
			}
		})
	}
}

func TestAGeneratorWithNoDataRefusesAReferenceSayingNoDataIsLoaded(t *testing.T) {
	for name, opts := range optionsHoldingNoData(t) {
		t.Run(name, func(t *testing.T) {
			f := newHoldingNoData(t, name, opts)
			if _, err := f.Fake("x"); err == nil || !strings.Contains(err.Error(), "no data is loaded") {
				t.Errorf("%s: Fake(x) = %v, want a reference to nothing refused, saying no data is loaded", name, err)
			}
			if _, _, err := f.NewTemplate("{/x}"); err == nil || !strings.Contains(err.Error(), "no data is loaded") {
				t.Errorf("%s: NewTemplate({/x}) = %v, want a reference to nothing refused, saying no data is loaded", name, err)
			}
			if _, err := f.FakeRecord("x"); err == nil || !strings.Contains(err.Error(), "no data is loaded") {
				t.Errorf("%s: FakeRecord(x) = %v, want a reference to nothing refused, saying no data is loaded", name, err)
			}
			var tagged struct {
				X string `fake:"x"`
			}
			if err := f.FakeStruct(&tagged); err == nil || !strings.Contains(err.Error(), "no data is loaded") {
				t.Errorf("%s: FakeStruct(tag x) = %v, want a reference to nothing refused, saying no data is loaded", name, err)
			}
		})
	}
}

func TestADataPathAloneListsOnlyItsOwn(t *testing.T) {
	dir := writeData(t, map[string]string{"greeting": `"hej"`})
	f := newGenerator(t, dir, WithSeed(1))
	if got := f.listed(t); !reflect.DeepEqual(got, []string{"greeting"}) {
		t.Errorf("List() = %v, want only the loaded dir", got)
	}
}

func TestWithDataFS(t *testing.T) {
	fsys := fstest.MapFS{
		"greeting.json":  {Data: []byte(`"hej"`)},
		"nested/x.json":  {Data: []byte(`{"format":"{y}","y":"z"}`)},
		".hidden.json":   {Data: []byte(`"ignored"`)},
		"broken/no.json": {Data: []byte(`"x"`)},
	}
	f, err := New(WithDataFS(fsys), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatalf("New(WithDataFS) = %v", err)
	}
	if got := fejktest.Fake(t, f, "greeting"); got != "hej" {
		t.Errorf("greeting = %q, want hej", got)
	}
	if got := fejktest.Fake(t, f, "nested.x.y"); got != "z" {
		t.Errorf("nested.x.y = %q, want z", got)
	}
}

func TestWithDataFSNamesTheFileThatFailsToParse(t *testing.T) {
	bad := fstest.MapFS{"broken.json": {Data: []byte(`{ not json`)}}
	if _, err := New(WithSeed(1), onTestDay, WithDataFS(bad)); err == nil || !strings.Contains(err.Error(), "broken.json") {
		t.Errorf("New(bad fs) = %v, want an error naming the file", err)
	}
}

func TestWithDataFSLayersEachModuleOverTheOneBefore(t *testing.T) {
	a := fstest.MapFS{"x.json": {Data: []byte(`"a"`)}, "y.json": {Data: []byte(`"a"`)}}
	b := fstest.MapFS{"x.json": {Data: []byte(`"b"`)}}
	f, err := New(WithSeed(1), onTestDay, WithDataFS(a, b))
	if err != nil {
		t.Fatalf("New(WithDataFS(a, b)) = %v", err)
	}
	if got := fejktest.Fake(t, f, "x") + fejktest.Fake(t, f, "y"); got != "ba" {
		t.Errorf("x and y = %q, want b's x and a's y", got)
	}
}

func TestWithDataFSRefusesANilModule(t *testing.T) {
	var unset fs.FS
	if _, err := New(WithSeed(1), onTestDay, WithDataFS(fstest.MapFS{}, unset)); err == nil || !strings.Contains(err.Error(), "WithDataFS module 2 is nil") {
		t.Errorf("New(WithDataFS(fsys, nil)) = %v, want module 2 named nil", err)
	}
}

func inEightGoroutines(work func()) {
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			work()
		}()
	}
	wg.Wait()
}

func fakeEveryWay200Times(t *testing.T, f *Generator) {
	for i := 0; i < 200; i++ {
		if _, err := f.Fake("sv_SE.person"); err != nil {
			t.Error(err)
			return
		}
		f.listed(t)
		if _, err := f.FakeRecord("sv_SE.person"); err != nil {
			t.Error(err)
			return
		}
		tmpl, _, err := f.NewTemplate("{/sv_SE.person.last}")
		if err != nil {
			t.Error(err)
			return
		}
		fejktest.Once(t, tmpl.Fake)
		var u struct {
			Last string `fake:"sv_SE.person.last"`
		}
		if err := f.FakeStruct(&u); err != nil {
			t.Error(err)
			return
		}
	}
}

func TestFakeIsSafeForConcurrentUse(t *testing.T) {
	t.Parallel()
	f, err := New(withShipped(), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	inEightGoroutines(func() { fakeEveryWay200Times(t, f) })
}
