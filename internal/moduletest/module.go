// Package moduletest holds the tests that each module of the shipped data runs in its own folder's
// test package. Each module declares there what its data should hold, so a change to one module's
// data reruns only the tests that import it: go test's cache answers for the rest. A module's files
// are read from its embedded FS, never from disk: the cache knows a file read from disk by its
// modification time, which a fresh clone sets anew. The package imports no data package, or a
// change to one module would rerun them all.
package moduletest

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/datafiles"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/fejktest"
)

type Module struct {
	Namespace string
	FS        fs.FS
	// The module's FS, with that of each module it reads.
	Modules func() []fs.FS
}

// Generator returns a generator of the module and what it reads, from seed 1 unless opts say otherwise.
func (m Module) Generator(t *testing.T, opts ...fejkdata.Option) *fejkdata.Generator {
	t.Helper()
	defaults := []fejkdata.Option{fejkdata.WithDataFS(m.Modules()...), fejkdata.WithSeed(1), fejkdata.WithToday(fejktest.TestDay)}
	f, err := fejkdata.New(append(defaults, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// categories returns the module's categories by their paths below its namespace, sorted.
func (m Module) categories(t *testing.T) []string {
	t.Helper()
	manifest, err := datafiles.FS(m.FS).Manifest()
	if err != nil {
		t.Fatal(err)
	}
	paths := tree.SortedNames(manifest.Index)
	for i, path := range paths {
		paths[i] = strings.TrimPrefix(path, m.Namespace+".")
	}
	return paths
}

// Prove proves a module that is neither a locale nor a geo module.
func Prove(t *testing.T, m Module) {
	if strings.HasPrefix(m.Namespace, "geo.") {
		t.Errorf("%s is a geo module: prove it with ProveGeo", m.Namespace)
	}
	if strings.Contains(m.Namespace, "_") {
		t.Errorf("%s is a locale: prove it with ProveLocale", m.Namespace)
	}
	m.drawEachCategory(t)
}

// drawEachCategory checks that each category of m loads first on a generator of its own, and renders.
func (m Module) drawEachCategory(t *testing.T) {
	for _, category := range m.categories(t) {
		t.Run("Loads/"+category, func(t *testing.T) {
			t.Parallel()
			fejktest.Fake(t, m.Generator(t), m.Namespace+"."+category)
		})
	}
}
