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
//
// A poolCount is how one read reaches the node it counts, and is passed by value: of gives the
// count of a read a poolCount of its own. What the reads of one count share is the weighing, which
// every copy points to.
type poolCount struct {
	*weighing
	// pinned is set where the read counted pins its row through a selector or "..", its own or
	// its name's bind, and so may print a row of weight 0, which a draw never does.
	pinned  bool
	descent descent // how a weighing's read draws its row under a parent row
}

// pooled is a node as a read reaches it: drawn over its table or under a parent row, or pinned.
type pooled struct {
	n       tree.Node
	pinned  bool
	descent descent
}

func newPoolCount(weigh bool) poolCount {
	w := &weighing{memo: map[pooled]Pool{}, inside: map[tree.Node]bool{}, weigh: weigh}
	if weigh {
		w.names = &namesRead{recorded: map[pooled][]nameRead{}}
	}
	return poolCount{weighing: w}
}

// CountPool counts the values n can print.
func CountPool(n tree.Node) Pool { return newPoolCount(false).count(n) }

// WeighPool counts the values n can print, and weighs each path by the odds a draw takes it. A
// later read of a name weighs as certain where it draws only what earlier reads of the name drew,
// and as a draw of its own where it draws at a level they don't pass. A row drawn under a parent
// row weighs its share of the rows under that parent row, times the parent row's odds. Where a
// selector or a step up pins a row above it, that row's odds are taken as 1, which bounds the odds
// of the rows under it. Where the load can't tell the odds, it spreads them evenly over the
// paths it counts. That can weigh them more evenly than a draw does, and so make the likeliest
// paths hold less of a draw than they do. So can a read of a name weighed as its own draw, which
// may depend on the draws it shares with earlier reads.
func WeighPool(n tree.Node) Pool {
	return newPoolCount(true).count(n)
}

// Held is the share of draws that the n likeliest of a's paths hold together, a part of the next
// path's odds counted where n is not whole. It is for a pool WeighPool weighed, and is never less
// than the share a draw gives those paths, save where WeighPool spreads odds evenly or weighs a
// read of a name as its own draw.
func (a Pool) Held(n float64) float64 { return a.odds.held(n) }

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

// count is the count of n as this read reaches it. It counts n alone where the weighing keeps no
// count of it, and then weighs that count against the names read before (weighing.recall).
func (p poolCount) count(n tree.Node) Pool {
	key := pooled{n, p.pinned, p.descent}
	v, done := p.memo[key]
	if !done {
		if p.inside[n] {
			return Pool{Doubt: "it reads itself"}
		}
		before := p.startAlone(n)
		v = p.countNode(n)
		p.keepAlone(key, n, v, before)
	}
	return p.recall(key, v)
}

// of is the count of read a: pinned where a pins its row, and drawn where it draws it, under a
// parent row where a steps down to it. A name's bind pins no row by itself: {/weighed as k} draws
// its row, and {/picked[Beta] as k} pins one through its selector, a step of every read of k.
func (p poolCount) of(a tree.Read) poolCount {
	p.pinned = slices.ContainsFunc(a.Steps(), func(s tree.PathStep) bool {
		return s.Kind == tree.StepSelect || s.Kind == tree.StepParent
	})
	p.descent = descent{}
	if p.weigh {
		p.descent = descentOf(a.Steps())
	}
	return p
}

// descent is how a read draws its row down a line of tables, each linked to the one above it: up
// is the generations from the row's table to the line's first table, 0 where the read draws no
// row under a parent row. known is set where a draw over that whole table picks the line's first
// row, so the walk knows that row's odds.
type descent struct {
	up    int
	known bool
}

// descentOf is how steps draw the row of their leaf: each step down to the table of a draw adds
// its generations, back to the first draw that no step down leads to.
func descentOf(steps []tree.PathStep) descent {
	if reachOf(steps) != drawnUnder {
		return descent{}
	}
	var d descent
	at := lastDraw(steps)
	for drawAfter(steps[:at]) == drawnUnder {
		d.up += steps[at-1].Down // drawnUnder: the step before the draw is the step down to its table
		if at = parentDraw(steps, at); at < 0 {
			return d
		}
	}
	d.known = drawAfter(steps[:at]) == drawnOver
	return d
}

// parentDraw is the index of the draw of the parent row that the row drawn at steps[at] sits under,
// where steps[at-1] is the step down to that row's table. It reads that draw only right before the
// step down, and is -1 for anything else there, such as a selector or a step up that pins the parent
// row: the walk then doesn't know the odds of the line's first row.
func parentDraw(steps []tree.PathStep, at int) int {
	if at < 2 || steps[at-2].Kind != tree.StepDraw {
		return -1
	}
	return at - 2
}

// lastDraw is the index of the last draw in steps, or -1 where they take none.
func lastDraw(steps []tree.PathStep) int {
	for i := len(steps) - 1; i >= 0; i-- {
		if steps[i].Kind == tree.StepDraw {
			return i
		}
	}
	return -1
}

// reach is how a read reaches the row its leaf prints from.
type reach uint8

const (
	drawnOver  reach = iota // drawn over its whole table, or reaching no row
	drawnUnder              // drawn among the rows under the parent row a step down starts from
	pinnedRow               // fixed by a selector or by a step up to a parent row
)

// reachOf is how steps reach the row of their leaf: by the last step that picks a row.
func reachOf(steps []tree.PathStep) reach {
	for i := len(steps) - 1; i >= 0; i-- {
		switch steps[i].Kind {
		case tree.StepSelect, tree.StepParent:
			return pinnedRow
		case tree.StepDraw:
			return drawAfter(steps[:i])
		}
	}
	return drawnOver
}

// drawAfter is how a draw reaches its row after steps: under the parent row a step down starts
// from, or at the row a selector or a step up pins, which the draw returns.
func drawAfter(steps []tree.PathStep) reach {
	if len(steps) == 0 {
		return drawnOver
	}
	switch steps[len(steps)-1].Kind {
	case tree.StepChild:
		return drawnUnder
	case tree.StepSelect, tree.StepParent:
		return pinnedRow
	}
	return drawnOver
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
	b := p.names.branch()
	defer b.close()
	for i, n := range nodes {
		v := p.count(n)
		if v.Doubt != "" {
			return v
		}
		m.add(v, weightOf(weights, i))
		b.next()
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
// one. A repeat of a seq prints a new value each time, and weighs as its first iteration, which
// holds as much of a draw in its likeliest values as the whole text, or more.
func (p poolCount) countTemplate(t *tree.Template) Pool {
	if t.Repeat() == 0 {
		return p.one()
	}
	v := p.one()
	for _, o := range t.Compiled().Ops() {
		v = v.times(p.countOp(o))
	}
	if t.Repeat() == 1 || v.endless() {
		return v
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
	b := p.names.branch()
	defer b.close()
	for _, a := range reads {
		v := p.countRead(a)
		if v.Doubt != "" {
			return v
		}
		m.add(v, 1)
		b.next()
	}
	return Pool{Paths: m.paths, odds: m.odds()}
}

// countRead counts what a prints: what its leaves print, or what the name it reads holds.
func (p poolCount) countRead(a tree.Read) Pool {
	switch {
	case a.ReadsJoined():
		return Pool{Doubt: fmt.Sprintf("{%s} prints several members joined", a.Spelling())}
	case a.Kind() == tree.NamedRead:
		return p.countNamed(a)
	}
	return p.countLeaves(a)
}

// countLeaves counts what a's leaves print. The odds of a read that lands on more than one leaf, or
// on a row a selector or a step up pins, spread evenly over what it prints.
func (p poolCount) countLeaves(a tree.Read) Pool {
	v := p.of(a).sum(a.Leaves(), nil)
	if len(a.Leaves()) > 1 || reachOf(a.Steps()) == pinnedRow {
		v.odds = p.even(v.Paths)
	}
	return v
}

// countNamed counts a read of a name: what the name's filtered draw prints, where it binds one, and
// what a's leaves print otherwise. A read that an earlier read of the name covers weighs as
// certain. A later member of a unique draw weighs evenly over the values the members read before
// it leave.
func (p poolCount) countNamed(a tree.Read) Pool {
	read := newNameRead(a)
	again, others := p.names.covers(read), p.names.others(read)
	p.names.add(read)
	var v Pool
	if values := a.Named().Values(); values != nil {
		v = p.countFiltered(values, a.Member() <= 1)
	} else {
		v = p.countLeaves(a)
	}
	switch {
	case !p.weigh || v.Doubt != "":
		return v
	case again:
		v.odds = certain
	case others > 0:
		v.odds = evenOdds(max(1, v.Paths-float64(others)))
	}
	return v
}

// countFiltered counts what a where clause lets through: the values between its length's ends
// where both are numbers, every value where a name sets one, and what its fallback prints. first is
// set for a draw's first member; a later member is drawn without the members before it. The
// clause's own odds weigh the values only for a first member whose two ends are numbers, where the
// clause leaves out no string. Any other is weighed evenly.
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
	weight, bounds := p.rowOdds(t)
	rows.bounds = bounds
	b := p.names.branch()
	defer b.close()
	for row := range t.Rows().Len() {
		if !p.pinned && t.Rows().Weight(row) == 0 {
			continue
		}
		v := p.countRow(t, row, reads)
		if v.Doubt != "" {
			return v
		}
		rows.add(v, weight(row))
		b.next()
	}
	return Pool{Paths: rows.paths, odds: rows.odds()}
}

// rowOdds weighs the rows of t for countRows: by their weights where p draws over the whole table,
// and by lineWeights where p draws down a line of tables. Where a selector or a step up pins the
// line's first row, the walk doesn't know that row's odds and weighs it 1. A row's weight then
// bounds its odds whichever row is pinned, so bounds is set: the weights add up to the count of
// the line's first table's rows, not to 1.
func (p poolCount) rowOdds(t *tree.Table) (weight func(row int) float64, bounds bool) {
	if p.descent.up == 0 {
		return t.Rows().Weight, false
	}
	weights := lineWeights(t.Rows(), p.descent)
	return func(row int) float64 { return weights[row] }, !p.descent.known
}

// lineWeights weighs each row of rows drawn down d: by its share of the rows under its parent row,
// times what its parent row weighs, and so on up to the line's first row. That row weighs its
// weight where d knows its odds, and 1 where it doesn't. The share is taken first, since two
// weights multiplied may pass the largest number or fall to 0.
func lineWeights(rows *tree.RowsTable, d descent) []float64 {
	if d.up == 0 {
		return firstWeights(rows, d.known)
	}
	parent := lineWeights(rows.Parent(), descent{up: d.up - 1, known: d.known})
	under := make([]float64, len(parent))
	for row := range rows.Len() {
		under[rows.ParentRow(row)] += rows.Weight(row)
	}
	weights := make([]float64, rows.Len())
	for row := range weights {
		if w := rows.Weight(row); w > 0 {
			weights[row] = parent[rows.ParentRow(row)] * (w / under[rows.ParentRow(row)])
		}
	}
	return weights
}

// firstWeights weighs each row of rows as the first row of a line: by its weight where known is
// set, and 1 where it isn't.
func firstWeights(rows *tree.RowsTable, known bool) []float64 {
	weights := make([]float64, rows.Len())
	for row := range weights {
		weights[row] = 1
		if known {
			weights[row] = rows.Weight(row)
		}
	}
	return weights
}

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
	b := p.names.branch()
	defer b.close()
	for _, c := range columns {
		v := p.one()
		if cell := t.CellTemplate(row, c.Index()); cell != nil {
			v = p.count(cell)
		}
		if v.Doubt != "" {
			return v
		}
		cells.add(v, 1)
		b.next()
	}
	return Pool{Paths: cells.paths, odds: cells.odds()}
}

// endless is true of a pool a seq makes: counted, and never spent.
func (a Pool) endless() bool {
	return a.Doubt == "" && math.IsInf(a.Paths, 1)
}
