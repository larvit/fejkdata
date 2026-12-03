package fence

import (
	"fmt"

	"github.com/larvit/fejkdata/internal/builtinfunc"
	"github.com/larvit/fejkdata/internal/engine/load"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
)

// dateProof proves that text is a date an id call can use, in one of two ways. An operand is one
// day of the years first to last written in layout and nothing else. Completed text, which the call's template
// printed before it, has digits ending in a day of any year written in layout.
type dateProof struct {
	seen      map[any]bool // the nodes and name bindings being proven, so a cycle ends
	proven    map[tree.Node]bool
	layout    string
	completed bool
	first     int // the first and last year of a day an operand may name
	last      int
}

// checkIDDates refuses an id call whose date operand is not proven a day the call can use: fixed
// text naming one, or a date call printing in builtinfunc.IDDateLayout, read directly, through a
// nested template or from a table column.
func checkIDDates(o tree.Op) error {
	if o.Token().Kind != grammar.BuiltinCall {
		return nil
	}
	first, last := builtinfunc.IDDateYears(o.Token().Fn)
	p := dateProof{seen: map[any]bool{}, proven: map[tree.Node]bool{}, layout: builtinfunc.IDDateLayout, first: first, last: last}
	for i, need := range builtinfunc.Needs(o.Token().Fn) {
		if need != builtinfunc.NeedsDate {
			continue
		}
		d := o.Operands()[i]
		if why := p.read(d); why != "" {
			return fmt.Errorf("%s is not proven a date written %s: %s; write one such as 19680528, or read a field whose format is {born(min,max,'%[2]s')} or {date(from,to,'%[2]s')}", d.Spelling(), builtinfunc.IDDateLayout, why)
		}
	}
	return nil
}

// read proves a, which prints one value or its where clause's fallback, unless it reads a
// distinct draw's members joined.
func (p dateProof) read(a tree.Read) string {
	if a.ReadsJoined() {
		return fmt.Sprintf("{%s} joins several values", a.Spelling())
	}
	if why := p.fallback(a); why != "" {
		return why
	}
	return p.nodes(a.Leaves())
}

// fallback proves what a prints in place of a value, where it reads a name whose where clause
// may leave none: the clause's fallback, or an empty string where it names none.
func (p dateProof) fallback(a tree.Read) string {
	if a.Kind() != tree.NamedRead {
		return ""
	}
	v := a.Named().Values()
	if v == nil || !v.MayFallBack() {
		return ""
	}
	if p.seen[a.Named()] {
		return fmt.Sprintf("the fallback of {%s} reads itself", a.Spelling())
	}
	p.seen[a.Named()] = true
	defer delete(p.seen, a.Named())
	if r := v.Fallback().Read(); r != nil {
		return p.read(*r)
	}
	return p.fixed(v.Fallback().Text())
}

func (p dateProof) nodes(nodes []tree.Node) string {
	for _, n := range nodes {
		if why := p.node(n); why != "" {
			return why
		}
	}
	return ""
}

func (p dateProof) node(n tree.Node) string {
	if p.seen[n] {
		return "it reads itself"
	}
	if p.proven[n] {
		return ""
	}
	p.seen[n] = true
	why := p.contents(n)
	delete(p.seen, n)
	p.proven[n] = why == ""
	return why
}

func (p dateProof) contents(n tree.Node) string {
	switch n := n.(type) {
	case *tree.Choice:
		return p.nodes(n.Items())
	case *tree.Template:
		return p.template(n)
	case *tree.TableColumn:
		return p.column(n)
	}
	return "it renders a table's row or a null"
}

// template proves a template that renders one date as an operand: fixed text, a date call, or a
// read of one. Completed text may hold more, so its template is proven by where its text ends.
func (p dateProof) template(t *tree.Template) string {
	if p.completed && t.Repeat() >= 1 {
		return p.textEnd(t.Compiled().Ops(), fmt.Sprintf("%q holds no digit", t.Format()))
	}
	if text, fixed := t.FixedText(); fixed && t.Repeat() == 1 {
		return p.fixed(text)
	}
	if o, alone := load.SoleOp(t, (*tree.Template).Compiled); alone && o.Token().Kind != grammar.LiteralRun {
		return p.op(o)
	}
	return fmt.Sprintf("it renders %q", t.Format())
}

// textEnd proves the last op that may print a digit, since the text's last digits are that op's.
// A literal without a digit and a token binding a name print none; noDigit is why the text is no
// date where every op is one of those.
func (p dateProof) textEnd(ops []tree.Op, noDigit string) string {
	for i := len(ops) - 1; i >= 0; i-- {
		if !printsNoDigit(ops[i].Token()) {
			return p.op(ops[i])
		}
	}
	return noDigit
}

func printsNoDigit(tok grammar.Token) bool {
	return tok.Kind == grammar.NameBind || (tok.Kind == grammar.LiteralRun && builtinfunc.DigitCount(tok.Lit) == 0)
}

func (p dateProof) op(o tree.Op) string {
	tok := o.Token()
	switch {
	case tok.Kind == grammar.LiteralRun:
		return p.fixed(tok.Lit)
	case readsOneValue(tok):
		return p.reads(o.Alternatives())
	case tok.Kind == grammar.BuiltinCall:
		return p.dateCall(tok)
	}
	return fmt.Sprintf("it renders {%s}", tok.Body)
}

func (p dateProof) reads(reads []tree.Read) string {
	for _, a := range reads {
		if why := p.read(a); why != "" {
			return why
		}
	}
	return ""
}

// readsOneValue says whether tok is a path read printing a value as it stands: a where clause may
// print a fallback in its place, and a distinct draw joins several.
func readsOneValue(tok grammar.Token) bool {
	return tok.Kind == grammar.PathRead && tok.Where == nil && tok.Distinct == nil
}

func (p dateProof) dateCall(tok grammar.Token) string {
	layout, isDate := builtinfunc.DateLayout(tok.Fn, tok.Args)
	switch {
	case !isDate:
		return fmt.Sprintf("it renders {%s}", tok.Body)
	case layout != p.layout:
		return fmt.Sprintf("it prints in '%s'", layout)
	case !p.completed && !builtinfunc.DrawsOnlyYears(tok.Fn, tok.Args, p.first, p.last):
		return fmt.Sprintf("{%s} may draw a day outside %d to %d", tok.Body, p.first, p.last)
	}
	return ""
}

// column proves a table column over every cell it may render.
func (p dateProof) column(c *tree.TableColumn) string {
	for r := 0; r < c.Table().Rows().Len(); r++ {
		why := ""
		if cell := c.Table().CellTemplate(r, c.Index()); cell != nil {
			why = p.node(cell)
		} else {
			why = p.fixed(c.Table().Rows().Cell(r, c.Index()))
		}
		if why != "" {
			return why
		}
	}
	return ""
}

func (p dateProof) fixed(text string) string {
	if p.completed {
		if !builtinfunc.EndsInDate(text, p.layout) {
			return fmt.Sprintf("%q does not end in a day written %s", text, p.layout)
		}
		return ""
	}
	if d, ok := builtinfunc.IDDate(text); !ok || d.Year() < p.first || d.Year() > p.last {
		return fmt.Sprintf("%q is no day of %d to %d written %s", text, p.first, p.last, p.layout)
	}
	return ""
}
