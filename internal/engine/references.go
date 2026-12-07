package engine

import (
	"github.com/larvit/fejkdata/internal/engine/fence"
	"github.com/larvit/fejkdata/internal/engine/load"
	"github.com/larvit/fejkdata/internal/engine/tree"
)

// CategoryReads is a category Compile compiles, and the path from the root of each reference its
// templates spell.
type CategoryReads struct {
	Path  string
	Reads [][]string
}

// References is what each compiled category of c references, and the path of each category an
// index leaves unloaded.
func (c Compiled) References() (compiled []CategoryReads, unloaded []string) {
	for _, s := range categorySites(c.root) {
		compiled = append(compiled, CategoryReads{Path: s.path, Reads: spelledReads(s.dir, siteNodes([]categorySite{s}))})
	}
	return compiled, unloadedPaths(nil, c.root)
}

// spelledReads is the path of each reference the templates of nodes spell, each read from the
// folder dir, save one that no path can be read from, which resolveRefs reports.
func spelledReads(dir []string, nodes fence.NodeSet) [][]string {
	var reads [][]string
	_ = nodes(func(_ string, n tree.Node) error {
		t, isTemplate := n.(*tree.Template)
		if !isTemplate {
			return nil
		}
		for _, spelling := range load.RefSpellings(t.Tokens()) {
			if segs, err := load.RefSegments(spelling, dir); err == nil {
				reads = append(reads, segs)
			}
		}
		return nil
	})
	return reads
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
