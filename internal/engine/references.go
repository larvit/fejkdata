package engine

import (
	"slices"

	"github.com/larvit/fejkdata/internal/engine/fence"
	"github.com/larvit/fejkdata/internal/engine/load"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
	"github.com/larvit/fejkdata/internal/mistakes"
)

// CategoryReads is a category Compile compiles, and the path from the root of each reference its
// templates spell, then of each linked table their paths step into, then of the table its
// "parent" names, whose rows its load reads. Named is the path from the root
// of each read through a name bound to a reference, as nameReads gives it. Whole is those of Reads
// that a template spells with no where clause and no unique draw.
type CategoryReads struct {
	Path  string
	Reads [][]string
	Named [][]string
	Whole [][]string
}

// References is what each compiled category of c references, and the path of each category an
// index leaves unloaded.
func (c Compiled) References() (compiled []CategoryReads, unloaded []string) {
	return c.Reads(), unloadedPaths(nil, c.root)
}

// Reads is what each compiled category of c references.
func (c Compiled) Reads() (compiled []CategoryReads) {
	for _, s := range categorySites(c.root) {
		nodes := siteNodes([]categorySite{s})
		reads := spelledReads(s.dir, nodes, load.RefSpellings)
		for _, linked := range steppedInto(c.root, s.dir, nodes, reads) {
			reads = append(reads, append(slices.Clip(linked.dir), linked.name))
		}
		if parent := parentOf(s.n); parent != "" {
			reads = append(reads, append(slices.Clip(s.dir), parent))
		}
		compiled = append(compiled, CategoryReads{Path: s.path, Reads: reads, Named: nameReads(s.dir, nodes), Whole: spelledReads(s.dir, nodes, load.WholeRefSpellings)})
	}
	return compiled
}

// spelledReads is the path of each reference the templates of nodes spell, as spellings lists
// them, each read from the folder dir, save one that no path can be read from, which resolveRefs
// reports.
func spelledReads(dir []string, nodes fence.NodeSet, spellings func([]grammar.Token) []string) [][]string {
	var reads [][]string
	eachTemplate(nodes, func(t *tree.Template) {
		for _, spelling := range spellings(t.Tokens()) {
			if segs, err := load.RefSegments(spelling, dir); err == nil {
				reads = append(reads, segs)
			}
		}
	})
	return reads
}

// nameReads is the path of each read the templates of nodes make through a name bound to a
// reference: the reference's path, then what the read spells after the name. The reference is read
// from the folder dir. A name that two of the templates bind gives a path for each reference,
// whichever binding a read sees: the extra path lists at most one category more, as linkedOn's does.
func nameReads(dir []string, nodes fence.NodeSet) [][]string {
	bound := boundRefs(dir, nodes)
	if len(bound) == 0 {
		return nil
	}
	var reads [][]string
	eachTemplate(nodes, func(t *tree.Template) {
		for _, spelling := range load.LocalSpellings(t.Tokens()) {
			segs, err := grammar.SplitPath(spelling)
			if err != nil || len(segs) == 0 {
				continue
			}
			for _, ref := range bound[segs[0]] {
				reads = append(reads, slices.Concat(ref, segs[1:]))
			}
		}
	})
	return reads
}

// boundRefs is, by name, the path of each reference the templates of nodes bind to it.
func boundRefs(dir []string, nodes fence.NodeSet) map[string][][]string {
	bound := map[string][][]string{}
	eachTemplate(nodes, func(t *tree.Template) {
		for _, tok := range t.Tokens() {
			if tok.Kind != grammar.NameBind || !grammar.IsRef(tok.BoundRef) {
				continue
			}
			if segs, err := load.RefSegments(tok.BoundRef, dir); err == nil {
				bound[tok.Bound] = append(bound[tok.Bound], segs)
			}
		}
	})
	return bound
}

func eachTemplate(nodes fence.NodeSet, fn func(t *tree.Template)) {
	_ = nodes(func(_ mistakes.Place, n tree.Node) error {
		if t, isTemplate := n.(*tree.Template); isTemplate {
			fn(t)
		}
		return nil
	})
}

func unloadedPaths(dir []string, g *tree.Folder) []string {
	var paths []string
	for _, name := range tree.SortedNames(g.Unloaded()) {
		paths = append(paths, load.CategoryPath(dir, name))
	}
	for _, name := range tree.SortedNames(g.Children()) {
		if sub, isFolder := g.Children()[name].(*tree.Folder); isFolder {
			paths = append(paths, unloadedPaths(append(dir[:len(dir):len(dir)], name), sub)...)
		}
	}
	return paths
}
