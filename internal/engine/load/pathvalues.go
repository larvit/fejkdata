package load

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"unicode/utf8"

	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
	"github.com/larvit/fejkdata/internal/invariant"
)

// maxDrawValues caps the values a walk of one path lists at load.
const maxDrawValues = 1 << 20

type weightedText struct {
	text   string
	weight float64
}

// valueWalk lists every value a path renders with its odds, refusing a path whose values are not
// fixed at load.
type valueWalk struct {
	finds *tree.LoadFinds
	seen  map[tree.Node]bool // the nodes the walk is inside
	out   []weightedText
	// product lists a format of several reads too, as every combination of what they read. It
	// is set for the walk of a unique column's values.
	product bool
	limit   int // the most values the walk lists, maxDrawValues where 0
	// runWrote is set once the walk lists the rows of a table that a template of the run wrote.
	runWrote bool
	// name is set where the walk lists the texts of a name for ListNameTexts, and nil otherwise.
	name *nameListing
}

// walk lists the values of the path tail into n, each with weight times its odds, written
// between pre and suf.
func (w *valueWalk) walk(n tree.Node, tail []string, weight float64, pre, suf string) error {
	if w.seen[n] {
		return errors.New("the path reads itself")
	}
	w.seen[n] = true
	defer delete(w.seen, n)
	return w.walkNode(n, tail, weight, pre, suf)
}

// walkNode lists the values of n, once walk has marked n as seen.
func (w *valueWalk) walkNode(n tree.Node, tail []string, weight float64, pre, suf string) error {
	switch n := n.(type) {
	case *tree.Choice:
		return w.walkChoice(n, tail, weight, pre, suf)
	case *tree.Template:
		return w.walkTemplate(n, tail, weight, pre, suf)
	case *tree.Table:
		return w.walkTable(n, tail, weight, pre, suf)
	case *tree.TableRow:
		return w.walkTable(n.Table(), nil, weight, pre, suf)
	case *tree.TableColumn:
		return w.walkRows(n.Table(), []rowPart{{column: n}}, weight, pre, suf)
	case *tree.NullItem:
		return w.walkNull(weight, pre, suf)
	}
	panic(invariant.Broken("a value walk reaches %T", n))
}

// walkNull lists a null as the empty text a name prints for it. Any other walk refuses it.
func (w *valueWalk) walkNull(weight float64, pre, suf string) error {
	if w.name == nil {
		return errors.New("the path may draw a null")
	}
	return w.emit(pre+suf, weight)
}

func (w *valueWalk) walkChoice(c *tree.Choice, tail []string, weight float64, pre, suf string) error {
	return w.walkOneOf(c.Items(), c.Cum(), tail, weight, pre, suf)
}

// walkOneOf lists the values of tail into a draw of one of nodes, by the running total cum of their
// weights, or evenly where cum is nil.
func (w *valueWalk) walkOneOf(nodes []tree.Node, cum []float64, tail []string, weight float64, pre, suf string) error {
	if err := w.name.spend(len(nodes)); err != nil {
		return err
	}
	total, prev := float64(len(nodes)), 0.0
	if cum != nil {
		total = cum[len(cum)-1]
	}
	for i, n := range nodes {
		odds := 1.0
		if cum != nil {
			odds, prev = cum[i]-prev, cum[i]
		}
		if odds == 0 {
			continue
		}
		if err := w.walk(n, tail, weight*odds/total, pre, suf); err != nil {
			return err
		}
	}
	return nil
}

func (w *valueWalk) walkTemplate(t *tree.Template, tail []string, weight float64, pre, suf string) error {
	if len(tail) > 0 {
		return w.walk(t.Fields()[tail[0]], tail[1:], weight, pre, suf)
	}
	return w.walkFormat(t, weight, pre, suf)
}

func (w *valueWalk) walkFormat(t *tree.Template, weight float64, pre, suf string) error {
	if t.Repeat() == 0 {
		return w.emit(pre+suf, weight)
	}
	if t.Repeat() != 1 {
		return fmt.Errorf("%q repeats", t.Format())
	}
	if lit, fixed := t.FixedText(); fixed {
		return w.emit(pre+lit+suf, weight)
	}
	if w.product {
		return w.walkProduct(t, weight, pre, suf)
	}
	return w.walkOneOp(t, weight, pre, suf)
}

// walkOneOp lists t's format around the one op that reads.
func (w *valueWalk) walkOneOp(t *tree.Template, weight float64, pre, suf string) error {
	before, op, after, err := oneOp(t, w.finds)
	if err != nil {
		return err
	}
	if op == nil {
		return w.emit(pre+before+after+suf, weight)
	}
	for _, a := range op.Alternatives() {
		if err := w.walkRead(t, a, weight/float64(len(op.Alternatives())), pre+before, after+suf); err != nil {
			return err
		}
	}
	return nil
}

// oneOp splits t's format around the one op that reads, refusing a format that draws anything else.
func oneOp(t *tree.Template, l *tree.LoadFinds) (before string, op *tree.Op, after string, err error) {
	ops := l.Of(t).Compiled().Ops()
	for i := range ops {
		o := &ops[i]
		tok := o.Token()
		if tok.Kind == grammar.LiteralRun {
			if op == nil {
				before += tok.Lit
			} else {
				after += tok.Lit
			}
			continue
		}
		if err := refuseOwnDraw(t, tok); err != nil {
			return "", nil, "", err
		}
		if op != nil {
			return "", nil, "", fmt.Errorf("%q reads both {%s} and {%s}", t.Format(), op.Token().Body, tok.Body)
		}
		op = o
	}
	return before, op, after, nil
}

// refuseOwnDraw refuses tok where it makes a draw of its own: a builtin call, or a read with a where
// or unique clause.
func refuseOwnDraw(t *tree.Template, tok grammar.Token) error {
	if tok.Kind == grammar.BuiltinCall {
		return fmt.Errorf("%q renders {%s}, which draws anew each time", t.Format(), tok.Body)
	}
	if tok.Where != nil || tok.Unique != nil {
		return fmt.Errorf("%q renders {%s}, which draws through a clause of its own", t.Format(), tok.Body)
	}
	return nil
}

// walkRead walks one alternative a of the op t reads through: a path from a field or a reference, or through a
// name t binds itself; that name's one read draws as a fresh read would.
func (w *valueWalk) walkRead(t *tree.Template, a tree.Read, weight float64, pre, suf string) error {
	if w.name != nil {
		return w.walkNameRead(t, a, weight, pre, suf)
	}
	if a.Kind() != tree.NamedRead {
		return w.walk(t.StartOf(a.Head(), w.finds.Of(t).Refs()), a.Tail(), weight, pre, suf)
	}
	if a.Named().Binder() != t {
		return fmt.Errorf("%q reads name %q, bound outside it, which keeps one draw for a whole render", t.Format(), a.Head())
	}
	target := w.finds.Binding(a.Named()).Target()
	return w.walk(target.Start(), slices.Concat(target.Tail(), a.Tail()), weight, pre, suf)
}

func (w *valueWalk) walkTable(t *tree.Table, tail []string, weight float64, pre, suf string) error {
	if len(tail) == 0 {
		if parts, own := ownColumnReads(t, w.finds); own {
			return w.walkRows(t, parts, weight, pre, suf)
		}
		if rowReads(t, w.finds) > 1 {
			return fmt.Errorf("%q reads its row in more than one token beside other reads", t.FormatTemplate().Format())
		}
		return w.walk(t.FormatTemplate(), nil, weight, pre, suf)
	}
	if c, isColumn := t.FormatTemplate().Fields()[tail[0]].(*tree.TableColumn); isColumn && len(tail) == 1 {
		return w.walk(c, nil, weight, pre, suf)
	}
	return fmt.Errorf("the path runs through a selector, a linked table or \"..\": %s of %s", grammar.JoinSegments(tail), t.Rows().Segment())
}

// rowReads counts the tokens of t's format that read one of t's columns by its name, and so print
// the row being rendered. A walk of the format lists each such token over every row on its own:
// right for one token, but two would pair the cells of different rows.
func rowReads(t *tree.Table, l *tree.LoadFinds) int {
	n := 0
	for _, o := range l.Of(t.FormatTemplate()).Compiled().Ops() {
		if slices.ContainsFunc(o.Alternatives(), func(a tree.Read) bool {
			_, isColumn := t.FormatTemplate().Fields()[a.Head()].(*tree.TableColumn)
			return isColumn
		}) {
			n++
		}
	}
	return n
}

// rowPart is one piece of a row's text: fixed text, or the row's cell in column.
type rowPart struct {
	lit    string
	column *tree.TableColumn
}

// ownColumnReads is t's format as fixed text and plain reads of t's own columns; own is false where
// the format reads anything else.
func ownColumnReads(t *tree.Table, l *tree.LoadFinds) (parts []rowPart, own bool) {
	for _, o := range l.Of(t.FormatTemplate()).Compiled().Ops() {
		tok := o.Token()
		if tok.Kind == grammar.LiteralRun {
			parts = append(parts, rowPart{lit: tok.Lit})
			continue
		}
		c, ok := ownColumn(t, o)
		if !ok {
			return nil, false
		}
		parts = append(parts, rowPart{column: c})
	}
	return parts, true
}

// ownColumn is the column of t that o reads, where o reads only that column, fresh and unfiltered.
func ownColumn(t *tree.Table, o tree.Op) (*tree.TableColumn, bool) {
	tok := o.Token()
	if tok.Kind != grammar.PathRead || tok.Where != nil || tok.Unique != nil || len(o.Alternatives()) != 1 {
		return nil, false
	}
	a := o.Alternatives()[0]
	c, isColumn := t.FormatTemplate().Fields()[a.Head()].(*tree.TableColumn)
	return c, isColumn && a.Kind() == tree.FreshRead && len(a.Tail()) == 0
}

// walkRows lists each row of t as parts spell it, weighed by the row, as a draw over the whole table
// does: a row of weight 0 is never drawn. The listing of a name's texts takes the rows and their
// weights from its NameRows instead.
func (w *valueWalk) walkRows(t *tree.Table, parts []rowPart, weight float64, pre, suf string) error {
	w.runWrote = w.runWrote || t.RunWrote()
	rows, known := w.name.rowsOf(t)
	if !known {
		return fmt.Errorf("the load can't tell how often a draw reaches each row of %s", t.Rows().Segment())
	}
	if err := w.name.spend(rows.N); err != nil {
		return err
	}
	total := rows.total()
	for i := range rows.N {
		r, rowWeight := rows.At(i)
		if rowWeight == 0 {
			continue
		}
		if err := w.walkRow(t, r, parts, weight*rowWeight/total, pre, suf); err != nil {
			return err
		}
	}
	return nil
}

func (w *valueWalk) walkRow(t *tree.Table, r int, parts []rowPart, weight float64, pre, suf string) error {
	if cell := w.name.loneCell(t, r, parts); cell != nil {
		return w.walk(cell, nil, weight, pre, suf)
	}
	text, err := rowText(t, r, parts)
	if err != nil {
		return err
	}
	if len(parts) > 1 {
		err = w.name.spend((len(text) + len(parts)) / joinedPerUnit)
	}
	if err != nil {
		return err
	}
	return w.emit(pre+text+suf, weight)
}

// rowText is row r of t as parts spell it, refusing a cell that is not fixed text.
func rowText(t *tree.Table, r int, parts []rowPart) (string, error) {
	text := ""
	for _, p := range parts {
		if p.column == nil {
			text += p.lit
			continue
		}
		if cell := t.CellTemplate(r, p.column.Index()); cell != nil {
			return "", fmt.Errorf("column %s of %s holds %q, which is not fixed text", p.column.Name(), t.Rows().Segment(), cell.Format())
		}
		text += t.Rows().Cell(r, p.column.Index())
	}
	return text, nil
}

func (w *valueWalk) emit(text string, weight float64) error {
	if weight == 0 {
		return nil
	}
	if len(w.out) == w.most() {
		return fmt.Errorf("the path renders more than %d values", w.most())
	}
	w.out = append(w.out, weightedText{text, weight})
	return nil
}

func (w *valueWalk) most() int {
	if w.limit == 0 {
		return maxDrawValues
	}
	return w.limit
}

func newLengthIndex(values []weightedText) tree.LengthIndex {
	type sized struct {
		weightedText
		length int
	}
	vs := make([]sized, len(values))
	for i, v := range values {
		vs[i] = sized{v, utf8.RuneCountInString(v.text)}
	}
	sort.SliceStable(vs, func(i, j int) bool { return vs[i].length < vs[j].length })
	texts, lengths, cum := make([]string, len(vs)), make([]int, len(vs)), make([]float64, len(vs))
	total := 0.0
	for i, v := range vs {
		total += v.weight
		texts[i], lengths[i], cum[i] = v.text, v.length, total
	}
	return tree.NewLengthIndex(texts, lengths, cum)
}
