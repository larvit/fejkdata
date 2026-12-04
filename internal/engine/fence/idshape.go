package fence

import (
	"slices"

	"github.com/larvit/fejkdata/internal/builtinfunc"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
)

// maxShapes caps the shapes the proof follows for one text, and the pairs it joins to find them:
// text of more is unproven.
const maxShapes = 1024

// unproven is the shapes of text the proof knows nothing of.
var unproven = []string{builtinfunc.ShapeAny}

// shapeProof finds every shape, as builtinfunc defines one, that text may take. What it cannot
// follow is of the shape builtinfunc.ShapeAny, so the text never takes a shape it leaves out.
// It follows a table column cell by cell, and doesn't follow a name from one read to the next,
// which would repeat what a render does with a pick. So fr_FR.department holds a commune's whole
// code in one column, commune-code, for fr_FR.nir to read.
type shapeProof struct {
	seen map[any]bool // the nodes and name bindings being followed, so a cycle ends
	done map[tree.Node][]string
}

// ops joins the shapes of each op to those of the ops before it.
func (p shapeProof) ops(ops []tree.Op) []string {
	shapes := []string{""}
	for _, o := range ops {
		next := p.op(o)
		if len(shapes)*len(next) > maxShapes {
			shapes = unproven
			continue
		}
		joined := map[string]bool{}
		for _, after := range next {
			for _, before := range shapes {
				joined[builtinfunc.JoinShapes(before, after)] = true
			}
		}
		shapes = shapeSet(joined)
	}
	return shapes
}

// shapeSet lists the shapes in order, so that an error names the same one on every load.
func shapeSet(shapes map[string]bool) []string {
	if len(shapes) == 0 || len(shapes) > maxShapes {
		return unproven
	}
	sorted := make([]string, 0, len(shapes))
	for s := range shapes {
		sorted = append(sorted, s)
	}
	slices.Sort(sorted)
	return sorted
}

// anyOf is the shapes of text that is one of the values.
func anyOf[T any](values []T, shapes func(T) []string) []string {
	all := map[string]bool{}
	for _, v := range values {
		for _, s := range shapes(v) {
			all[s] = true
		}
	}
	return shapeSet(all)
}

func (p shapeProof) op(o tree.Op) []string {
	tok := o.Token()
	switch {
	case tok.Kind == grammar.LiteralRun:
		return []string{builtinfunc.ShapeOf(tok.Lit)}
	case tok.Kind == grammar.NameBind:
		return []string{""}
	case readsOneValue(tok):
		return anyOf(o.Alternatives(), p.read)
	case tok.Kind == grammar.BuiltinCall && tok.Where == nil:
		if shapes := builtinfunc.CallShapes(tok.Fn, tok.Args); shapes != nil {
			return shapes
		}
	}
	return unproven
}

// read follows a, which prints one value or its where clause's fallback. A distinct draw's
// members joined are unproven.
func (p shapeProof) read(a tree.Read) []string {
	if a.ReadsJoined() {
		return unproven
	}
	value := anyOf(a.Leaves(), p.node)
	return anyOf([][]string{value, p.fallback(a)}, func(s []string) []string { return s })
}

// fallback follows what a prints in place of a value, where it reads a name whose where clause may
// leave none: the clause's fallback, or an empty string where it names none. It is nil where a
// always prints a value.
func (p shapeProof) fallback(a tree.Read) []string {
	if a.Kind() != tree.NamedRead {
		return nil
	}
	v := a.Named().Values()
	if v == nil || !v.MayFallBack() {
		return nil
	}
	if p.seen[a.Named()] {
		return unproven
	}
	p.seen[a.Named()] = true
	defer delete(p.seen, a.Named())
	if r := v.Fallback().Read(); r != nil {
		return p.read(*r)
	}
	return []string{builtinfunc.ShapeOf(v.Fallback().Text())}
}

func (p shapeProof) node(n tree.Node) []string {
	if p.seen[n] {
		return unproven
	}
	if shapes, isDone := p.done[n]; isDone {
		return shapes
	}
	p.seen[n] = true
	shapes := p.contents(n)
	delete(p.seen, n)
	p.done[n] = shapes
	return shapes
}

func (p shapeProof) contents(n tree.Node) []string {
	switch n := n.(type) {
	case *tree.Choice:
		return anyOf(n.Items(), p.node)
	case *tree.Template:
		if n.Repeat() == 1 {
			return p.ops(n.Compiled().Ops())
		}
	case *tree.TableColumn:
		return p.column(n)
	}
	return unproven
}

func (p shapeProof) column(c *tree.TableColumn) []string {
	rows := make([]int, c.Table().Rows().Len())
	for r := range rows {
		rows[r] = r
	}
	return anyOf(rows, func(r int) []string {
		if cell := c.Table().CellTemplate(r, c.Index()); cell != nil {
			return p.node(cell)
		}
		return []string{builtinfunc.ShapeOf(c.Table().Rows().Cell(r, c.Index()))}
	})
}
