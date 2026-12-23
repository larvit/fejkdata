package load

import (
	"fmt"
	"strings"

	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
	"github.com/larvit/fejkdata/internal/mistakes"
)

func categoryOf(head string) string { return strings.TrimPrefix(head, "/") }

// RefSegments resolves a reference written in folder to a path from the root.
func RefSegments(spelling string, folder []string) ([]string, error) {
	sigil, rest, err := grammar.RefShape(spelling)
	if err != nil {
		return nil, err
	}
	var base []string
	switch sigil {
	case ".":
		base = folder
	case "..":
		if len(folder) == 0 {
			return nil, fmt.Errorf("no folder above the root")
		}
		base = folder[:len(folder)-1]
	}
	segs, _ := grammar.SplitPath(rest) // grammar.RefShape proved it splits
	return append(append([]string{}, base...), segs...), nil
}

// resolveRefs resolves every reference t reads.
func resolveRefs(t *tree.Template, folder []string, at mistakes.Place, root map[string]tree.Node) (tree.TemplateRefs, error) {
	spellings := RefSpellings(t.Tokens())
	if len(spellings) == 0 {
		return tree.TemplateRefs{}, nil
	}
	bySpelling, categories := make(map[string]tree.ResolvedRef, len(spellings)), make(map[string]tree.Node, len(spellings))
	for _, spelling := range spellings {
		segments, err := RefSegments(spelling, folder)
		if err != nil {
			return tree.TemplateRefs{}, at.Errorf(": reference {%s}: %w", spelling, err)
		}
		categorySegs, target, tail, err := ResolveCategory(root, segments)
		if err != nil {
			return tree.TemplateRefs{}, at.Errorf(": reference {%s}: %w", spelling, err)
		}
		head := "/" + strings.Join(categorySegs, ".")
		if err := provePath(target, tail, head, 0); err != nil {
			return tree.TemplateRefs{}, at.Errorf(": reference {%s}: %w", spelling, err)
		}
		categories[head] = target
		bySpelling[spelling] = tree.NewResolvedRef(head, tail)
	}
	return tree.NewTemplateRefs(bySpelling, categories), nil
}

// ResolveCategory walks a dotted path through the folders to the category it
// names, returning that category's segments, the node, and the tail left to read into it.
func ResolveCategory(root map[string]tree.Node, segments []string) (categorySegs []string, target tree.Node, tail []string, err error) {
	g, i := FolderAt(tree.NewFolderOf(root), segments)
	switch {
	case i == len(segments):
		return nil, nil, nil, fmt.Errorf("names a folder, not a value")
	case grammar.IsSelector(segments[i]):
		return nil, nil, nil, fmt.Errorf("%w is a folder, not a table, so it has no row to select", mistakes.Place{Root: strings.Join(segments[:i], ".")}.Name())
	}
	n, ok := g.Children()[segments[i]]
	if !ok && i == 0 {
		return nil, nil, nil, noRootEntry(segments)
	}
	if !ok {
		return nil, nil, nil, NoEntry{segments[i]}
	}
	return segments[:i+1], n, segments[i+1:], nil
}

// noRootEntry is the error for a path whose first name the root lacks. /dataset is the root name
// a run keeps for the rows it wrote, so the error says where such a path resolves. /run was that
// name through 0.9, so the error names the path's new spelling.
func noRootEntry(segments []string) error {
	switch segments[0] {
	case "dataset":
		return fmt.Errorf(`%w: /dataset.<name> reads the rows this run wrote for the entry <name> of a template's "dataset", not a category, so this reference resolves only in a template that declares a dataset, or under --emit`, NoEntry{"dataset"})
	case "run":
		return fmt.Errorf("%w: the rows a run wrote are read at /dataset since 0.10.0, no longer at /run; write /%s", NoEntry{"run"}, strings.Join(append([]string{"dataset"}, segments[1:]...), "."))
	}
	return NoEntry{segments[0]}
}

// FolderAt is the deepest folder a path from root walks into, and the index of the first
// segment naming no folder in it, len(segs) where every segment does.
func FolderAt(root *tree.Folder, segs []string) (*tree.Folder, int) {
	g := root
	for i, seg := range segs {
		sub, isFolder := g.Children()[seg].(*tree.Folder)
		if !isFolder {
			return g, i
		}
		g = sub
	}
	return g, len(segs)
}

// RefSpellings returns the reference spellings a format reads, as tokens or as operands, or binds.
func RefSpellings(toks []grammar.Token) []string { return spellings(toks, grammar.IsRef) }

// WholeRefSpellings returns the reference spellings a format reads or binds with no where clause
// and no unique draw: each such read of a table draws one row over the whole table.
func WholeRefSpellings(toks []grammar.Token) []string {
	var whole []grammar.Token
	for _, tok := range toks {
		if tok.Where == nil && tok.Unique == nil {
			whole = append(whole, tok)
		}
	}
	return RefSpellings(whole)
}

// LocalSpellings returns the spellings a format reads that are no reference: the path of a field
// or of a name, or an operand's literal.
func LocalSpellings(toks []grammar.Token) []string {
	return spellings(toks, func(spelling string) bool { return !grammar.IsRef(spelling) })
}

func spellings(toks []grammar.Token, keep func(spelling string) bool) []string {
	var refs []string
	seen := map[string]bool{}
	add := func(spelling string) {
		if keep(spelling) && !seen[spelling] {
			seen[spelling] = true
			refs = append(refs, spelling)
		}
	}
	for _, tok := range toks {
		own, clause := tokenReads(tok)
		if tok.Kind == grammar.NameBind {
			own, clause = []string{tok.BoundRef}, nil
		}
		for _, spelling := range own {
			add(spelling)
		}
		for _, c := range clause {
			add(c.spelling)
		}
	}
	return refs
}

// NoEntry is a path segment naming nothing in the folder it reads.
type NoEntry struct{ seg string }

func (e NoEntry) Error() string { return fmt.Sprintf("no entry %q", e.seg) }
