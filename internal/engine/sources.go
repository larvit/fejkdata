package engine

import (
	"errors"
	"slices"
	"strings"

	"github.com/larvit/fejkdata/internal/datafiles"
	"github.com/larvit/fejkdata/internal/engine/load"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/invariant"
	"github.com/larvit/fejkdata/internal/mistakes"
)

// ErrLoad marks data that fails to load: in Load, or on the first call reaching a category
// of an indexed source.
var ErrLoad = errors.New("data fails to load")

// loadError is a load's error, unchanged in its text, matching ErrLoad.
type loadError struct{ error }

func (e loadError) Unwrap() error { return e.error }

func (loadError) Is(target error) bool { return target == ErrLoad }

// Load merges sources in order, the last winning a clash. A source whose manifest
// carries an index leaves its categories unloaded; every other source loads here, with
// the unloaded categories it needs. Its error matches ErrLoad.
// docs/decisions.md#a-source-whose-manifest-carries-an-index-loads-each-category-on-first-reach-any-other-loads-in-new-with-what-it-reads
func Load(sources []datafiles.Source) (tree.Folder, error) {
	c, err := Compile(sources)
	if err != nil {
		return tree.Folder{}, err
	}
	return c.LoadHolding(func(string) bool { return false })
}

// Compiled is sources merged in order into one root, each category compiled and none resolved.
// A run asks it what each category references, then finishes the load with LoadHolding.
type Compiled struct {
	root  *tree.Folder
	finds *tree.LoadFinds
	// from is the source each compiled category came from.
	from map[tree.Node]datafiles.Source
}

// Compile reads sources as Load does and stops before resolving a reference, so it takes data Load
// would refuse for a reference to nothing. Its error matches ErrLoad.
func Compile(sources []datafiles.Source) (Compiled, error) {
	c := Compiled{root: tree.NewFolder(), finds: tree.NewLoadFinds(), from: map[tree.Node]datafiles.Source{}}
	for _, src := range sources {
		if err := c.Merge(src); err != nil {
			return Compiled{}, err
		}
	}
	return c, nil
}

// Merge reads src into c after the sources c holds, src winning a clash. Its error matches ErrLoad.
func (c Compiled) Merge(src datafiles.Source) error {
	m, err := src.Manifest()
	if err != nil {
		return loadError{err}
	}
	if err := c.addSource(src.Mounted(m.Namespace), m); err != nil {
		return loadError{err}
	}
	return nil
}

// HoldsRoot reports whether c holds a category or folder of that name at its root.
func (c Compiled) HoldsRoot(name string) bool {
	_, compiled := c.root.Children()[name]
	_, unloaded := c.root.Unloaded()[name]
	return compiled || unloaded
}

func (c Compiled) addSource(src datafiles.Source, m datafiles.Manifest) error {
	if m.Index != nil {
		placeIndex(c.root, src, m.Index)
		return nil
	}
	g := tree.NewFolder()
	compile := compileInto(func(dir []string) *tree.Folder { return madeFolder(g, dir) }, c.finds)
	err := src.Walk(func(category datafiles.Category) error {
		if err := compile(category); err != nil {
			return err
		}
		c.from[madeFolder(g, category.Folders).Children()[category.Name]] = src
		return nil
	})
	if err != nil {
		return err
	}
	mergeFolder(c.root, g)
	return nil
}

// LoadHolding finishes the load Compile began, as Load does, but holds back each category for
// whose path held returns true. A held category stays unloaded, and loads on the first call that
// reaches it, as a category of an indexed source does, so it may reference what AddRows puts into the
// data after this load. The caller holds every category that reads a held one, as References lists
// a category's reads. Otherwise this load loads the reader, and the held category with it. Its
// error matches ErrLoad.
func (c Compiled) LoadHolding(held func(path string) bool) (tree.Folder, error) {
	var sites []categorySite
	for _, s := range categorySites(c.root) {
		if !held(s.path) {
			sites = append(sites, s)
			continue
		}
		s.in.PutUnloaded(s.name, tree.NewHeld(parentOf(s.n), c.from[s.n]))
	}
	if err := loadReached(c.root, sites, c.finds, nil); err != nil {
		return *c.root, loadError{err}
	}
	return *c.root, nil
}

// AddRows loads src, the data files of the rows that the category at writer rendered, into root as
// the table at table. A later load proves a column of that table by the field that rendered it.
// Its error matches ErrLoad.
func AddRows(root *tree.Folder, src datafiles.Source, table, writer string) error {
	if err := add(root, src); err != nil {
		return err
	}
	writtenBy(root, table, writer)
	return nil
}

// add loads the categories of src into root, over what root holds at their paths.
func add(root *tree.Folder, src datafiles.Source) error {
	l := tree.NewLoadFinds()
	var sites []categorySite
	err := src.Walk(func(category datafiles.Category) error {
		in := madeFolder(root, category.Folders)
		if err := compileInto(func([]string) *tree.Folder { return in }, l)(category); err != nil {
			return err
		}
		sites = append(sites, siteIn(category.Folders, in, category.Name))
		return nil
	})
	if err == nil {
		err = loadReached(root, sites, l, nil)
	}
	if err != nil {
		return loadError{err}
	}
	return nil
}

// writtenBy records that the record template at writer rendered the rows of the table at table.
// A later load then proves a column of that table by the field that rendered it, a hidden field
// included. Both paths name loaded categories. Where writer names a table, writtenBy records
// no field, and a load proves each column by its cells. It proves by its cells too a
// column that holds what its field doesn't render, which RecordColumn.HoldsItsField tells.
func writtenBy(root *tree.Folder, table, writer string) {
	t, isTable := categoryNode(root, table).(*tree.Table)
	if !isTable {
		panic(invariant.Broken("%s is not a table whose rows %s wrote", table, writer))
	}
	fields := make([]tree.Node, len(t.Rows().Header()))
	t.SetWrittenBy(fields)
	record, isTemplate := categoryNode(root, writer).(*tree.Template)
	if !isTemplate {
		return
	}
	for _, c := range slices.Concat(record.Columns(), record.HiddenColumns()) {
		if i := slices.Index(t.Rows().Header(), c.Name()); i >= 0 && c.HoldsItsField() {
			fields[i] = c.Field()
		}
	}
}

// categoryNode is the category that path names. It is nil where path names no category, or
// reads into one.
func categoryNode(root *tree.Folder, path string) tree.Node {
	_, n, tail, err := load.ResolveCategory(root.Children(), strings.Split(path, "."))
	if err != nil || len(tail) > 0 {
		return nil
	}
	return n
}

func compileInto(place func(dir []string) *tree.Folder, l *tree.LoadFinds) func(datafiles.Category) error {
	return func(c datafiles.Category) error {
		n, err := load.CompileCategory(c, l)
		if err != nil {
			return err
		}
		place(c.Folders).Put(c.Name, n)
		return nil
	}
}

func madeFolder(root *tree.Folder, dir []string) *tree.Folder {
	g := root
	for _, seg := range dir {
		sub, isFolder := g.Children()[seg].(*tree.Folder)
		if !isFolder {
			sub = tree.NewFolder()
			g.Put(seg, sub)
		}
		g = sub
	}
	return g
}

func mergeFolder(dst, src *tree.Folder) {
	for k, v := range src.Children() {
		if dg, ok := dst.Children()[k].(*tree.Folder); ok {
			if sg, ok := v.(*tree.Folder); ok {
				mergeFolder(dg, sg)
				continue
			}
		}
		dst.Put(k, v)
	}
}

// categorySite is a loaded category, where it sits and its own dot path.
type categorySite struct {
	categoryAt
	n    tree.Node
	path string
}

func categorySites(root *tree.Folder) []categorySite {
	var out []categorySite
	var walk func(dir []string, g *tree.Folder)
	walk = func(dir []string, g *tree.Folder) {
		for _, name := range tree.SortedNames(g.Children()) {
			if sub, isFolder := g.Children()[name].(*tree.Folder); isFolder {
				walk(append(dir[:len(dir):len(dir)], name), sub)
				continue
			}
			out = append(out, siteIn(dir, g, name))
		}
	}
	walk(nil, root)
	return out
}

func (s categorySite) place() mistakes.Place { return mistakes.Place{Root: s.path} }

func siteIn(dir []string, in *tree.Folder, name string) categorySite {
	return categorySite{categoryAt: categoryAt{dir: dir, in: in, name: name}, n: in.Children()[name], path: load.CategoryPath(dir, name)}
}
