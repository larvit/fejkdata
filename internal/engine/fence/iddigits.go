package fence

import (
	"math"

	"github.com/larvit/fejkdata/internal/builtinfunc"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
)

// digitProof bounds from below the digits that text always holds. What it cannot bound counts 0,
// so the text never holds fewer digits than it says.
type digitProof struct {
	seen map[any]bool // the nodes and name bindings being bounded, so a cycle ends
	done map[tree.Node]int
}

func (p digitProof) ops(ops []tree.Op) int {
	sum := 0
	for _, o := range ops {
		sum += p.op(o)
	}
	return sum
}

func (p digitProof) op(o tree.Op) int {
	tok := o.Token()
	switch {
	case tok.Kind == grammar.LiteralRun:
		return builtinfunc.DigitCount(tok.Lit)
	case readsOneValue(tok):
		return least(o.Alternatives(), p.read)
	case tok.Kind == grammar.BuiltinCall && tok.Where == nil:
		return builtinfunc.LeastDigits(tok.Fn, tok.Args)
	}
	return 0
}

// read bounds a, which prints one value or its where clause's fallback. A distinct draw's members
// joined count 0.
func (p digitProof) read(a tree.Read) int {
	if a.ReadsJoined() {
		return 0
	}
	return min(p.fallback(a), least(a.Leaves(), p.node))
}

// fallback bounds what a prints in place of a value, where it reads a name whose where clause may
// leave none: the clause's fallback, or an empty string where it names none. It is math.MaxInt
// where a always prints a value.
func (p digitProof) fallback(a tree.Read) int {
	if a.Kind() != tree.NamedRead {
		return math.MaxInt
	}
	v := a.Named().Values()
	if v == nil || !v.MayFallBack() {
		return math.MaxInt
	}
	if p.seen[a.Named()] {
		return 0
	}
	p.seen[a.Named()] = true
	defer delete(p.seen, a.Named())
	if r := v.Fallback().Read(); r != nil {
		return p.read(*r)
	}
	return builtinfunc.DigitCount(v.Fallback().Text())
}

func (p digitProof) node(n tree.Node) int {
	if p.seen[n] {
		return 0
	}
	if count, isDone := p.done[n]; isDone {
		return count
	}
	p.seen[n] = true
	count := p.contents(n)
	delete(p.seen, n)
	p.done[n] = count
	return count
}

func (p digitProof) contents(n tree.Node) int {
	switch n := n.(type) {
	case *tree.Choice:
		return least(n.Items(), p.node)
	case *tree.Template:
		return p.template(n)
	case *tree.TableColumn:
		return p.column(n)
	}
	return 0
}

func (p digitProof) template(t *tree.Template) int {
	if t.Repeat() < 1 {
		return 0
	}
	return p.ops(t.Compiled().Ops())
}

func (p digitProof) column(c *tree.TableColumn) int {
	rows := make([]int, c.Table().Rows().Len())
	for r := range rows {
		rows[r] = r
	}
	return least(rows, func(r int) int {
		if cell := c.Table().CellTemplate(r, c.Index()); cell != nil {
			return p.node(cell)
		}
		return builtinfunc.DigitCount(c.Table().Rows().Cell(r, c.Index()))
	})
}

// least is the lowest count of the values, 0 where there is none.
func least[T any](values []T, count func(T) int) int {
	if len(values) == 0 {
		return 0
	}
	lowest := math.MaxInt
	for _, v := range values {
		lowest = min(lowest, count(v))
	}
	return lowest
}
