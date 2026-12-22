package engine

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/larvit/fejkdata/internal/datafiles"
	"github.com/larvit/fejkdata/internal/engine/fence"
	"github.com/larvit/fejkdata/internal/engine/load"
	"github.com/larvit/fejkdata/internal/engine/tree"
)

// placeIndex sets every category the index names as unloaded in root, in place of what
// root holds at its path.
func placeIndex(root *tree.Folder, src datafiles.Source, index map[string]datafiles.IndexEntry) {
	for _, p := range tree.SortedNames(index) {
		segs := strings.Split(p, ".")
		madeFolder(root, segs[:len(segs)-1]).PutUnloaded(segs[len(segs)-1], tree.NewIndexed(index[p], src))
	}
}

// categoryAt is where a category, loaded or not, sits: the folder holding it, that
// folder's path, and its name.
type categoryAt struct {
	dir  []string
	in   *tree.Folder
	name string
}

func (c categoryAt) unloaded() bool { return c.in.Unloaded()[c.name] != nil }

// categoryOn is the category, loaded or not, that a path from root names or passes.
func categoryOn(root *tree.Folder, segs []string) (categoryAt, bool) {
	g, i := load.FolderAt(root, segs)
	if i == len(segs) {
		return categoryAt{}, false
	}
	c := categoryAt{dir: segs[:i:i], in: g, name: segs[i]}
	return c, c.unloaded() || g.Children()[c.name] != nil
}

// parentBeside is the parent table that the category name of g names, loaded or not, "" where it
// names none.
func parentBeside(g *tree.Folder, name string) string {
	if x := g.Unloaded()[name]; x != nil {
		return x.Entry().Parent
	}
	return parentOf(g.Children()[name])
}

// familyHead is the table of g that the parent columns from name lead up to, name where it names
// no parent.
func familyHead(g *tree.Folder, name string) string {
	for range len(g.Children()) + len(g.Unloaded()) {
		parent := parentBeside(g, name)
		if parent == "" {
			break
		}
		name = parent
	}
	return name
}

// linkedOn is each table that a path from root names after the category it enters, and that parent
// columns link to that category. A path steps from a table's row into a linked table's, so it
// reads that table too, which is a category of its own beside the first. linkedOn doesn't walk the
// path's rows, so it also lists a table of that family that a segment names as a column. That
// only holds back or loads one category more, and refuses a run only where that category reads
// rows the run doesn't write.
func linkedOn(root *tree.Folder, segs []string) []categoryAt {
	entered, ok := categoryOn(root, segs)
	if !ok {
		return nil
	}
	var out []categoryAt
	head := familyHead(entered.in, entered.name)
	for _, seg := range segs[len(entered.dir)+1:] {
		if parentBeside(entered.in, seg) != "" && familyHead(entered.in, seg) == head {
			out = append(out, categoryAt{dir: entered.dir, in: entered.in, name: seg})
		}
	}
	return out
}

// steppedInto is each linked table that a path steps into, as linkedOn says, among reads and the
// reads the templates of nodes make through a name.
func steppedInto(root *tree.Folder, dir []string, nodes fence.NodeSet, reads [][]string) []categoryAt {
	var out []categoryAt
	for _, segs := range slices.Concat(reads, nameReads(dir, nodes)) {
		out = append(out, linkedOn(root, segs)...)
	}
	return out
}

// referenced is every category, loaded or not, that the templates of nodes reference, each
// reference read from the folder dir, and every linked table their paths step into.
func referenced(root *tree.Folder, dir []string, nodes fence.NodeSet) []categoryAt {
	var out []categoryAt
	reads := spelledReads(dir, nodes, load.RefSpellings)
	for _, segs := range reads {
		if c, ok := categoryOn(root, segs); ok {
			out = append(out, c)
		}
	}
	return append(out, steppedInto(root, dir, nodes, reads)...)
}

// needs is every category, loaded or not, that s references or steps into, the table beside s that
// its parent column names, and every unloaded table beside s whose parent s is and that no load held
// back. A held table loads only with a category whose path names it.
func needs(root *tree.Folder, s categorySite) []categoryAt {
	out := referenced(root, s.dir, siteNodes([]categorySite{s}))
	if parent := parentOf(s.n); parent != "" {
		out = append(out, categoryAt{dir: s.dir, in: s.in, name: parent})
	}
	for _, name := range tree.SortedNames(s.in.Unloaded()) {
		if x := s.in.Unloaded()[name]; x.Entry().Parent == s.name && !x.Held() {
			out = append(out, categoryAt{dir: s.dir, in: s.in, name: name})
		}
	}
	return out
}

// loadReached loads the unloaded categories among wanted, and every unloaded category they
// or sites need, compiling each into l, the tree.LoadFinds sites were compiled into. It then runs
// sites and all it loaded through a whole load's pipeline. On an error, or a panic, it puts back
// what it loaded, so the next call fails the same way, or meets the same tree if the panic was
// a broken invariant a public call returned as an error.
func loadReached(root *tree.Folder, sites []categorySite, l *tree.LoadFinds, wanted []categoryAt) error {
	queue := wanted
	for _, s := range sites {
		queue = append(queue, needs(root, s)...)
	}
	var b batch
	done := false
	defer func() {
		if !done {
			b.putBack()
		}
	}()
	if err := b.load(root, queue, l); err != nil {
		return err
	}
	if err := b.run(root, sites, l); err != nil {
		return err
	}
	done = true
	return nil
}

// batch is the categories one loadReached loaded, each beside the entry it was loaded from.
type batch []loaded

type loaded struct {
	site categorySite
	was  *tree.Indexed
}

// load loads each unloaded category in queue and what it needs. It stops at a table whose
// parent column disagrees with its entry. Otherwise a table could load without its parent.
func (b *batch) load(root *tree.Folder, queue []categoryAt, l *tree.LoadFinds) error {
	for ; len(queue) > 0; queue = queue[1:] {
		c := queue[0]
		x := c.in.Unloaded()[c.name]
		if x == nil {
			continue
		}
		if err := x.Src().Load(c.dir, c.name, compileInto(func([]string) *tree.Folder { return c.in }, l)); err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				err = fmt.Errorf("%s indexes %s: %w", x.Src().ManifestPath(), load.CategoryPath(c.dir, c.name), err)
			}
			return err
		}
		s := siteIn(c.dir, c.in, c.name)
		*b = append(*b, loaded{site: s, was: x})
		if parent := parentOf(s.n); parent != x.Entry().Parent {
			return fmt.Errorf("%s: the index entry for %s %s, and its table %s", x.Src().ManifestPath(), s.path, namesParent(x.Entry().Parent), namesParent(parent))
		}
		queue = append(queue, needs(root, s)...)
	}
	return nil
}

func (b batch) run(root *tree.Folder, sites []categorySite, l *tree.LoadFinds) error {
	sites = slices.Clip(sites)
	for _, x := range b {
		sites = append(sites, x.site)
	}
	if len(sites) == 0 {
		return nil
	}
	return categoryPipeline(sites, root.Children(), l).run()
}

func (b batch) putBack() {
	for _, l := range b {
		l.site.in.PutUnloaded(l.site.name, l.was)
	}
}

func namesParent(parent string) string {
	if parent == "" {
		return "names no parent"
	}
	return fmt.Sprintf("names parent %q", parent)
}

func parentOf(n tree.Node) string {
	if t, isTable := n.(*tree.Table); isTable {
		return t.Rows().Options().Parent
	}
	return ""
}
