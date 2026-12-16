package fence

import (
	"errors"
	"fmt"
	"math"
	"slices"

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
	odds  odds // how a draw spreads over the paths, where WeighPool counted them
}

// poolCount counts nodes, each node once: two columns may read one category. A read of a parent
// row is counted by the values it can reach, as any other read is: the count is an upper bound,
// and a run that asks for too many of them stops at the row it cannot make different.
type poolCount struct {
	memo   map[pooled]Pool
	inside map[tree.Node]bool // the nodes the count is inside, since a category may reference itself
	// pinned is set where the read counted pins its row through a selector or "..", its own or
	// its name's bind, and so may print a row of weight 0, which a draw never does.
	pinned bool
	weigh  bool // set where the count also weighs each path by the odds a draw takes it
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

// WeighPool counts the values n can print, and weighs each path by the odds a draw takes it. Where
// the load cannot tell those odds, it spreads them evenly over the paths it counts, which never
// makes the likeliest paths hold more of a draw together than a draw gives them.
func WeighPool(n tree.Node) Pool {
	p := newPoolCount()
	p.weigh = true
	return p.count(n)
}

// Likeliest is how many of a's likeliest paths hold share of its draws together, the last of them
// counted by the part of its odds within share. It is +Inf where the paths a draw can print again
// hold no more than share, and for a pool CountPool counted.
func (a Pool) Likeliest(share float64) float64 { return a.odds.likeliest(share) }

func (p poolCount) one() Pool {
	if !p.weigh {
		return Pool{Paths: 1}
	}
	return Pool{Paths: 1, odds: certain}
}

func (p poolCount) even(paths float64) odds {
	if !p.weigh {
		return odds{}
	}
	return evenOdds(paths)
}

func (p poolCount) mixture() mixture { return mixture{weigh: p.weigh} }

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

// of is the count of read a: pinned where a pins its row, and drawn where it draws it. A name's
// bind pins no row by itself: {/weighed as k} draws its row, and {/picked[Beta] as k} pins one
// through its selector, a step of every read of k.
func (p poolCount) of(a tree.Read) poolCount {
	p.pinned = slices.ContainsFunc(a.Steps(), func(s tree.PathStep) bool {
		return s.Kind == tree.StepSelect || s.Kind == tree.StepParent
	})
	return p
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
		return p.one()
	}
	panic(invariant.Broken("countNode has no case for node %T", n))
}

// drawnItems is the items of c a draw can pick, those whose weight is above 0, with their
// weights. The weights are nil where c draws its items evenly.
func drawnItems(c *tree.Choice) (items []tree.Node, weights []float64) {
	if c.Cum() == nil {
		return c.Items(), nil
	}
	before := 0.0
	for i, item := range c.Items() {
		if w := c.Cum()[i] - before; w > 0 {
			items, weights = append(items, item), append(weights, w)
		}
		before = c.Cum()[i]
	}
	return items, weights
}

// sum counts a draw of one of nodes, each by its weight, or evenly where weights is nil.
func (p poolCount) sum(nodes []tree.Node, weights []float64) Pool {
	if len(nodes) == 0 {
		return Pool{Doubt: "it reads a path the load resolves only in a run"}
	}
	m := p.mixture()
	for i, n := range nodes {
		v := p.count(n)
		if v.Doubt != "" {
			return v
		}
		m.add(v, weightOf(weights, i))
	}
	return Pool{Paths: m.paths, odds: m.odds()}
}

func weightOf(weights []float64, i int) float64 {
	if weights == nil {
		return 1
	}
	return weights[i]
}

// times counts a and b printed side by side. No values beside any number is still no values,
// and a seq beside text the load cannot count still makes every value new.
func (a Pool) times(b Pool) Pool {
	switch {
	case a.endless() || b.endless():
		return Pool{Paths: math.Inf(1), odds: a.odds.times(b.odds)}
	case a.Doubt != "":
		return a
	case b.Doubt != "":
		return b
	}
	return Pool{Paths: a.Paths * b.Paths, odds: a.odds.times(b.odds)}
}

// countTemplate counts what t's ops print side by side. A repeat of 0 prints one text, the empty
// one. A repeat of a seq prints a new value each time.
func (p poolCount) countTemplate(t *tree.Template) Pool {
	if t.Repeat() == 0 {
		return p.one()
	}
	v := p.one()
	for _, o := range t.Compiled().Ops() {
		v = v.times(p.countOp(o))
	}
	switch {
	case t.Repeat() == 1:
		return v
	case v.endless():
		return Pool{Paths: v.Paths, odds: p.even(v.Paths)}
	}
	return Pool{Doubt: fmt.Sprintf("%q carries a repeat, which composes text rather than one value", t.Format())}
}

// countOp counts what o prints. A name's bind prints nothing: its draw prints where the name is read.
func (p poolCount) countOp(o tree.Op) Pool {
	tok := o.Token()
	switch {
	case tok.Kind == grammar.LiteralRun || tok.Kind == grammar.NameBind:
		return p.one()
	case tok.Kind == grammar.BuiltinCall:
		return p.countCall(o)
	case joinsMembers(o):
		return Pool{Doubt: fmt.Sprintf("{%s} prints several members joined", tok.Body)}
	}
	if draw, filtered := o.Draw().(*tree.ValueDraw); filtered {
		return p.countFiltered(draw, true)
	}
	return p.sumReads(o.Alternatives())
}

// sumReads counts a draw of one of reads, each as likely as the others.
func (p poolCount) sumReads(reads []tree.Read) Pool {
	m := p.mixture()
	for _, a := range reads {
		v := p.countRead(a)
		if v.Doubt != "" {
			return v
		}
		m.add(v, 1)
	}
	return Pool{Paths: m.paths, odds: m.odds()}
}

// countRead counts what a prints: what its leaves print, or, where a reads a name bound to a
// filtered draw, what that draw prints. The odds of a read that lands on more than one leaf, or
// whose row is not drawn by its own weight, spread evenly over what it prints.
func (p poolCount) countRead(a tree.Read) Pool {
	switch {
	case a.ReadsJoined():
		return Pool{Doubt: fmt.Sprintf("{%s} prints several members joined", a.Spelling())}
	case a.Kind() == tree.NamedRead && a.Named().Values() != nil:
		return p.countFiltered(a.Named().Values(), a.Member() <= 1)
	}
	v := p.of(a).sum(a.Leaves(), nil)
	if len(a.Leaves()) > 1 || pinsOrLinks(a) {
		v.odds = p.even(v.Paths)
	}
	return v
}

// pinsOrLinks is whether a reaches a row other than by the row's weight: a selector fixes a row,
// ".." steps up to the row above, and a linked row is drawn among the rows under the one above it.
func pinsOrLinks(a tree.Read) bool {
	return slices.ContainsFunc(a.Steps(), func(s tree.PathStep) bool {
		return s.Kind == tree.StepSelect || s.Kind == tree.StepParent || s.Kind == tree.StepChild
	})
}

// countFiltered counts what a where clause lets through: the values between its length's ends
// where both are numbers, every value where a name sets one, and what its fallback prints. It
// weighs them by the odds the clause draws them with only where first is set and nothing but those
// ends filters a draw in a run: a draw of a later member leaves out the members before it.
func (p poolCount) countFiltered(d *tree.ValueDraw, first bool) Pool {
	from, to := 0, len(d.Index().Texts())
	fixed := d.Lo().Read() == nil && d.Hi().Read() == nil
	if fixed {
		from, to = d.Index().Span(d.Lo().N(), d.Hi().N())
	}
	n := float64(to - from)
	switch {
	case d.MayFallBack():
		return p.withFallback(d.Fallback(), n)
	case !first || !fixed:
		return Pool{Paths: n, odds: p.even(n)}
	}
	return Pool{Paths: n, odds: p.indexOdds(d.Index(), from, to)}
}

// withFallback counts n values beside what fallback prints.
func (p poolCount) withFallback(fallback tree.Fallback, n float64) Pool {
	v := p.one()
	if r := fallback.Read(); r != nil {
		v = p.countRead(*r)
	}
	if v.Doubt != "" {
		return v
	}
	return Pool{Paths: n + v.Paths, odds: p.even(n + v.Paths)}
}

// indexOdds is the odds of a draw of one of x's texts from from to to, each by its odds in x.
func (p poolCount) indexOdds(x *tree.LengthIndex, from, to int) odds {
	if !p.weigh {
		return odds{}
	}
	m := p.mixture()
	for i := from; i < to; i++ {
		m.add(p.one(), x.Odds(i))
	}
	return m.odds()
}

// countCall counts a builtin call: a seq never repeats, a transform prints at most one text per
// value of its operand, and any other call draws from a range the load does not list.
func (p poolCount) countCall(o tree.Op) Pool {
	tok := o.Token()
	switch {
	case tok.Fn == "seq":
		return Pool{Paths: math.Inf(1), odds: p.even(math.Inf(1))}
	case !builtinfunc.IsTransform(tok.Fn):
		return Pool{Doubt: fmt.Sprintf("{%s} computes or draws its value from a range, not from listed values", tok.Body)}
	}
	v := p.one()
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
	rows := p.mixture()
	rows.evenly = p.weigh && linked(t)
	for row := range t.Rows().Len() {
		if !p.pinned && t.Rows().Weight(row) == 0 {
			continue
		}
		v := p.countRow(t, row, reads)
		if v.Doubt != "" {
			return v
		}
		rows.add(v, t.Rows().Weight(row))
	}
	return Pool{Paths: rows.paths, odds: rows.odds()}
}

// linked is whether t links to another table. A row of such a table is weighed evenly, not by its
// weight: a name's pick of a linked row may hold the row that a read of t is drawn under.
func linked(t *tree.Table) bool { return t.Rows().Parent() != nil || len(t.ChildTables()) > 0 }

func (p poolCount) countRow(t *tree.Table, row int, reads [][]*tree.TableColumn) Pool {
	v := p.one()
	for _, columns := range reads {
		v = v.times(p.countCells(t, row, columns))
	}
	return v
}

// countCells counts a read of one of columns in row: one value for a cell of fixed text, and as
// many as a template cell prints.
func (p poolCount) countCells(t *tree.Table, row int, columns []*tree.TableColumn) Pool {
	cells := p.mixture()
	for _, c := range columns {
		v := p.one()
		if cell := t.CellTemplate(row, c.Index()); cell != nil {
			v = p.count(cell)
		}
		if v.Doubt != "" {
			return v
		}
		cells.add(v, 1)
	}
	return Pool{Paths: cells.paths, odds: cells.odds()}
}

// endless is true of a pool a seq makes: counted, and never spent.
func (a Pool) endless() bool {
	return a.Doubt == "" && math.IsInf(a.Paths, 1)
}
