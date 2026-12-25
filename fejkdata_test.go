package fejkdata

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/larvit/fejkdata/data"
	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/engine/fence"
	"github.com/larvit/fejkdata/internal/engine/load"
	"github.com/larvit/fejkdata/internal/engine/render"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/jsonvalue"
	"github.com/larvit/fejkdata/internal/mistakes"
)

func withShipped() Option { return WithDataFS(data.Modules()...) }

var (
	onTestDay = WithToday(fejktest.TestDay)
)

// newGenerator creates a generator over a single data directory, failing on
// error. Most tests load one dir; newGeneratorN loads several (last-loaded wins
// on conflicts).
func newGenerator(t *testing.T, dir string, opts ...Option) *Generator {
	t.Helper()
	return newGeneratorN(t, []string{dir}, opts...)
}

func newGeneratorN(t *testing.T, dirs []string, opts ...Option) *Generator {
	t.Helper()
	var all []Option
	for _, dir := range dirs {
		all = append(all, WithDataPath(dir))
	}
	f, err := New(append(append(all, WithSeed(1), onTestDay), opts...)...)
	if err != nil {
		t.Fatalf("New(%q): %v", dirs, err)
	}
	return f
}

// newBareModule loads the shipped module in data/<module> without its manifest, so its
// categories sit at the root, failing on error.
func newBareModule(t *testing.T, module string, opts ...Option) *Generator {
	t.Helper()
	f, err := New(append([]Option{WithDataFS(withoutManifest{os.DirFS(filepath.Join("data", module))}), WithSeed(1), onTestDay}, opts...)...)
	if err != nil {
		t.Fatalf("New(%s without its manifest): %v", module, err)
	}
	return f
}

func TestNewMissingDirectory(t *testing.T) {
	_, err := New(WithSeed(1), onTestDay, WithDataPath("data/xx_XX"))
	if err == nil || !strings.Contains(err.Error(), "xx_XX") || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("New(missing) error = %v, want the real error, naming the path", err)
	}
}

func TestNewRejectsAnEmptyDataPath(t *testing.T) {
	_, err := New(WithSeed(1), onTestDay, WithDataPath(""))
	if err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("New(WithDataPath(\"\")) = %v, want the empty path named", err)
	}
}

func TestNewWithoutASeedFailsNamingWithSeed(t *testing.T) {
	for name, opts := range map[string][]Option{"no option": nil, "only data": {WithDataFS()}} {
		t.Run(name, func(t *testing.T) {
			if _, err := New(opts...); err == nil || !strings.Contains(err.Error(), "WithSeed(") {
				t.Errorf("New(%s) = %v, want it refused, naming WithSeed", name, err)
			}
		})
	}
}

func TestNewNamesBothAMissingSeedAndANilModule(t *testing.T) {
	if _, err := New(WithDataFS(nil)); err == nil || !strings.Contains(err.Error(), "WithSeed(") || !strings.Contains(err.Error(), "module 1 is nil") {
		t.Errorf("New(WithDataFS(nil)) = %v, want both the missing seed and the nil module named", err)
	}
}

func firstDifferingDraw(n int, drawA, drawB func() string) (i int, x, y string, differ bool) {
	for i = 0; i < n; i++ {
		if x, y = drawA(), drawB(); x != y {
			return i, x, y, true
		}
	}
	return 0, "", "", false
}

func TestWithSeedIsDeterministic(t *testing.T) {
	a, b := shippedGenerator(t, WithSeed(42)), shippedGenerator(t, WithSeed(42))
	i, x, y, differ := firstDifferingDraw(50, func() string { return fejktest.Fake(t, a, "sv_SE.person") }, func() string { return fejktest.Fake(t, b, "sv_SE.person") })
	if differ {
		t.Fatalf("same seed diverged at %d: %q != %q", i, x, y)
	}
}

func TestDifferentSeedsDiffer(t *testing.T) {
	a, b := shippedGenerator(t, WithSeed(1)), shippedGenerator(t, WithSeed(2))
	_, _, _, differ := firstDifferingDraw(50, func() string { return fejktest.Fake(t, a, "en_US.person") }, func() string { return fejktest.Fake(t, b, "en_US.person") })
	if !differ {
		t.Fatal("seeds 1 and 2 produced identical sequences")
	}
}

// emptyGenerator builds a seeded generator with no loaded categories, for rendering tests.
func emptyGenerator(seed uint64) *Generator {
	return &Generator{drawState: drawstate.New(seed, fejktest.TestDay)}
}

// parse unmarshals a JSON template fragment into its dynamic form.
func parse(t *testing.T, s string) jsonvalue.Value {
	t.Helper()
	v, err := jsonvalue.Decode([]byte(s))
	if err != nil {
		t.Fatalf("parse %q: %v", s, err)
	}
	return v
}

// resolved compiles a JSON fragment and resolves it against no data.
func resolved(t *testing.T, s string) (tree.Node, error) {
	t.Helper()
	l := tree.NewLoadFinds()
	n, err := load.Compile(parse(t, s), l)
	if err != nil {
		return nil, err
	}
	ts, err := load.ResolveInlineTemplates(n, mistakes.Place{Root: "template"}, nil, l)
	if err != nil {
		return n, err
	}
	l.Finish()
	return n, fence.Templates(ts)
}

// compiled parses, compiles and resolves a JSON fragment into a node.
func compiled(t *testing.T, s string) tree.Node {
	t.Helper()
	n, err := resolved(t, s)
	if err != nil {
		t.Fatalf("compile %q: %v", s, err)
	}
	return n
}

func mustRender(t *testing.T, f *Generator, s string) string {
	t.Helper()
	return render.Once(f.drawState, compiled(t, s))
}

// drawOf compiles s once and returns a function that draws it, for a test that draws it many times.
func drawOf(t *testing.T, f *Generator, s string) func() string {
	t.Helper()
	n := compiled(t, s)
	return func() string { return render.Once(f.drawState, n) }
}

// listed returns the paths List gives, and fails the test on its error.
func (f *Generator) listed(t testing.TB) []string {
	t.Helper()
	paths, err := f.List()
	if err != nil {
		t.Fatal(err)
	}
	return paths
}
