package fence

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/larvit/fejkdata/internal/builtinfunc"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
	"github.com/larvit/fejkdata/internal/invariant"
)

// Pool is how many values a node can print, counted as the paths a draw can take through a
// finished tree. Two paths may print one text, so Paths is an upper bound. Doubt says why the
// load cannot count the node, and is empty where it can.
type Pool struct {
	Paths float64 // +Inf where a {seq()} makes every value new
	Doubt string
}

// poolCount counts nodes, each node once: two columns may read one category. A read of a parent
// row is counted by the values it can reach, as any other read is: the count is an upper bound,
// and a run that asks for too many of them stops at the row it cannot make different.
type poolCount struct {
	memo   map[pooled]Pool
	inside map[tree.Node]bool // the nodes the count is inside, since a category may reference itself
	// pinned is set where the read counted pins its row through a selector, ".." or a name, and
	// so may print a row of weight 0, which a draw never does.
	pinned bool
}

// pooled is a node as a read reaches it, drawn or pinned.
type pooled struct {
	n      tree.Node
	pinned bool
}

func newPoolCount() poolCount {
	return poolCount{memo: map[pooled]Pool{}, inside: map[tree.Node]bool{}}
}

// CountPool counts the values n can print.
func CountPool(n tree.Node) Pool { return newPoolCount().count(n) }

// checkUnique refuses each of a record's unique columns whose values the load cannot count: a run
// could neither say at load that it asks for more rows than the column has values, nor deal them.
func (p poolCount) checkUnique(label string, n tree.Node) error {
	t, ok := n.(*tree.Template)
	if !ok {
		return nil
	}
	var refused []error
	for _, c := range t.Columns() {
		if field, isTemplate := c.Field().(*tree.Template); !isTemplate || !field.Unique() {
			continue
		}
		if doubt := p.count(c.Field()).Doubt; doubt != "" {
			refused = append(refused, fmt.Errorf("%s: column %q: unique: %s, so the load cannot count the values the column prints; write the values out, or add {seq()} to the column's format, which makes every value new", label, c.Name(), doubt))
		}
	}
	return errors.Join(refused...)
}

func (p poolCount) count(n tree.Node) Pool {
	key := pooled{n, p.pinned}
	if v, done := p.memo[key]; done {
		return v
	}
	if p.inside[n] {
		return Pool{Doubt: "it reads itself"}
	}
	p.inside[n] = true
	v := p.countNode(n)
	delete(p.inside, n)
	p.memo[key] = v
	return v
}

// of is the count of read a: pinned where a pins its row, and drawn where it draws it.
func (p poolCount) of(a tree.Read) poolCount {
	p.pinned = bindsPinned(a) || slices.ContainsFunc(a.Steps(), func(s tree.PathStep) bool {
		return s.Kind == tree.StepSelect || s.Kind == tree.StepParent
	})
	return p
}

// bindsPinned is true of a read through a name whose bind may pin a row of weight 0: a bind of a
// reference up a level or of a selected row. A plain draw, such as {/weighed as k}, never reaches
// a row of weight 0.
func bindsPinned(a tree.Read) bool {
	if a.Kind() != tree.NamedRead {
		return false
	}
	b := a.Named()
	return strings.HasPrefix(b.Ref(), "..") || grammar.HasSelector(b.Target().Tail())
}

func (p poolCount) countNode(n tree.Node) Pool {
	switch n := n.(type) {
	case *tree.Choice:
		return p.sum(drawnItems(n))
	case *tree.Template:
		return p.countTemplate(n)
	case *tree.TableColumn:
		return p.countColumn(n)
	case *tree.Table:
		return p.countTable(n)
	case *tree.TableRow:
		return p.countTable(n.Table())
	case *tree.NullItem:
		return Pool{Paths: 1}
	}
	panic(invariant.Broken("countNode has no case for node %T", n))
}

// drawnItems is the items of c a draw can pick: those whose weight is above 0.
func drawnItems(c *tree.Choice) []tree.Node {
	if c.Cum() == nil {
		return c.Items()
	}
	var drawn []tree.Node
	before := 0.0
	for i, item := range c.Items() {
		if c.Cum()[i] > before {
			drawn = append(drawn, item)
		}
		before = c.Cum()[i]
	}
	return drawn
}

// sum counts a draw of one of nodes.
func (p poolCount) sum(nodes []tree.Node) Pool {
	if len(nodes) == 0 {
		return Pool{Doubt: "it reads a path the load resolves only in a run"}
	}
	var total Pool
	for _, n := range nodes {
		v := p.count(n)
		if v.Doubt != "" {
			return v
		}
		total.Paths += v.Paths
	}
	return total
}

// times counts a and b printed side by side. No values beside any number is still no values,
// and a seq beside text the load cannot count still makes every value new.
func (a Pool) times(b Pool) Pool {
	switch {
	case a.endless() || b.endless():
		return Pool{Paths: math.Inf(1)}
	case a.Doubt != "":
		return a
	case b.Doubt != "":
		return b
	}
	return Pool{Paths: a.Paths * b.Paths}
}

// countTemplate counts what t's ops print side by side. A repeat of 0 prints one text, the empty one.
func (p poolCount) countTemplate(t *tree.Template) Pool {
	if t.Repeat() == 0 {
		return Pool{Paths: 1}
	}
	v := Pool{Paths: 1}
	for _, o := range t.Compiled().Ops() {
		v = v.times(p.countOp(o))
	}
	if t.Repeat() != 1 && !v.endless() {
		return Pool{Doubt: fmt.Sprintf("%q carries a repeat, which composes text rather than one value", t.Format())}
	}
	return v
}

// countOp counts what o prints. A name's bind prints nothing: its draw prints where the name is read.
func (p poolCount) countOp(o tree.Op) Pool {
	tok := o.Token()
	switch {
	case tok.Kind == grammar.LiteralRun || tok.Kind == grammar.NameBind:
		return Pool{Paths: 1}
	case tok.Kind == grammar.BuiltinCall:
		return p.countCall(o)
	case joinsMembers(o):
		return Pool{Doubt: fmt.Sprintf("{%s} prints several members joined", tok.Body)}
	}
	if draw, filtered := o.Draw().(*tree.ValueDraw); filtered {
		return p.countFiltered(draw)
	}
	return p.sumReads(o.Alternatives())
}

// sumReads counts a draw of one of reads.
func (p poolCount) sumReads(reads []tree.Read) Pool {
	var total Pool
	for _, a := range reads {
		v := p.countRead(a)
		if v.Doubt != "" {
			return v
		}
		total.Paths += v.Paths
	}
	return total
}

// countRead counts what a prints: what its leaves print, or, where a reads a name bound to a
// filtered draw, what that draw prints.
func (p poolCount) countRead(a tree.Read) Pool {
	switch {
	case a.ReadsJoined():
		return Pool{Doubt: fmt.Sprintf("{%s} prints several members joined", a.Spelling())}
	case a.Kind() == tree.NamedRead && a.Named().Values() != nil:
		return p.countFiltered(a.Named().Values())
	}
	return p.of(a).sum(a.Leaves())
}

// countFiltered counts what a where clause lets through: the values between its length's ends
// where both are numbers, every value where a name sets one, and what its fallback prints.
func (p poolCount) countFiltered(d *tree.ValueDraw) Pool {
	n := len(d.Index().Texts())
	if d.Lo().Read() == nil && d.Hi().Read() == nil {
		from, to := d.Index().Span(d.Lo().N(), d.Hi().N())
		n = to - from
	}
	if !d.MayFallBack() {
		return Pool{Paths: float64(n)}
	}
	fallback := Pool{Paths: 1}
	if r := d.Fallback().Read(); r != nil {
		fallback = p.countRead(*r)
	}
	if fallback.Doubt != "" {
		return fallback
	}
	return Pool{Paths: float64(n) + fallback.Paths}
}

// countCall counts a builtin call: a seq never repeats, a transform prints at most one text per
// value of its operand, and any other call draws from a range the load does not list.
func (p poolCount) countCall(o tree.Op) Pool {
	tok := o.Token()
	switch {
	case tok.Fn == "seq":
		return Pool{Paths: math.Inf(1)}
	case !builtinfunc.IsTransform(tok.Fn):
		return Pool{Doubt: fmt.Sprintf("{%s} computes or draws its value from a range, not from listed values", tok.Body)}
	}
	v := Pool{Paths: 1}
	for _, a := range o.Operands() {
		v = v.times(p.countRead(a))
	}
	return v
}

// countColumn counts a column a run's template wrote by the field that wrote it, and any other
// by its cells.
func (p poolCount) countColumn(c *tree.TableColumn) Pool {
	if field := c.WrittenBy(); field != nil {
		return p.count(field)
	}
	return p.countRows(c.Table(), [][]*tree.TableColumn{{c}})
}

// countTable counts a table read whole: by its rows where its format reads only its own columns,
// and as a template where it reads anything else.
func (p poolCount) countTable(t *tree.Table) Pool {
	reads, own := ownColumnReads(t)
	if !own {
		return p.count(t.FormatTemplate())
	}
	return p.countRows(t, reads)
}

// ownColumnReads is the columns each read of t's format may print, and false where a read
// reaches anything but t's own columns.
func ownColumnReads(t *tree.Table) ([][]*tree.TableColumn, bool) {
	var reads [][]*tree.TableColumn
	for _, o := range t.FormatTemplate().Compiled().Ops() {
		if o.Token().Kind == grammar.LiteralRun {
			continue
		}
		columns := ownColumns(t, o)
		if columns == nil {
			return nil, false
		}
		reads = append(reads, columns)
	}
	return reads, true
}

// ownColumns is the columns of t that o may print, or nil where o reads anything else. A column
// is read by its name: a path through a reference, even to t itself, draws another row.
func ownColumns(t *tree.Table, o tree.Op) []*tree.TableColumn {
	if o.Token().Kind != grammar.PathRead {
		return nil
	}
	var columns []*tree.TableColumn
	for _, a := range o.Alternatives() {
		c, isColumn := t.FormatTemplate().Fields()[a.Head()].(*tree.TableColumn)
		if !isColumn || len(a.Tail()) > 0 {
			return nil
		}
		columns = append(columns, c)
	}
	return columns
}

// countRows counts each row of t a read can reach, as what reads print of its cells side by side:
// each read of a template cell draws afresh. A draw never reaches a row of weight 0. The rows are
// counted in order, so every load returns the doubt of the first row that has one.
func (p poolCount) countRows(t *tree.Table, reads [][]*tree.TableColumn) Pool {
	var total Pool
	for row := range t.Rows().Len() {
		if !p.pinned && t.Rows().Weight(row) == 0 {
			continue
		}
		v := Pool{Paths: 1}
		for _, columns := range reads {
			v = v.times(p.countCells(t, row, columns))
		}
		if v.Doubt != "" {
			return v
		}
		total.Paths += v.Paths
	}
	return total
}

// countCells counts a read of one of columns in row: one value for a cell of fixed text, and as
// many as a template cell prints.
func (p poolCount) countCells(t *tree.Table, row int, columns []*tree.TableColumn) Pool {
	var total Pool
	for _, c := range columns {
		v := Pool{Paths: 1}
		if cell := t.CellTemplate(row, c.Index()); cell != nil {
			v = p.count(cell)
		}
		if v.Doubt != "" {
			return v
		}
		total.Paths += v.Paths
	}
	return total
}

// endless is true of a pool a seq makes: counted, and never spent.
func (a Pool) endless() bool {
	return a.Doubt == "" && math.IsInf(a.Paths, 1)
}
