package fence

import (
	"cmp"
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

// WeighPool counts the values n can print, and weighs each path by the odds a draw takes it, or
// by a bound no lower than those odds. A row is weighed as the read picks it: drawn over its table,
// selected, stepped up to from a row, or drawn under any of these, by its share of the rows under
// its parent row. A where clause that reads a name, and a later member of a unique draw, weigh each
// text by the most a draw can give it, whatever the name reads and the earlier members take. A
// later read of a name weighs as certain where it draws only what earlier reads of the name drew,
// and as a draw of its own where it draws at a level they don't pass. Such a read may depend on the
// draws it shares with earlier reads, so its own draw can weigh the paths more evenly than a draw
// does, and make the likeliest paths hold less of a draw than they do.
func WeighPool(n tree.Node) Pool {
	return newPoolCount(true).count(n)
}

// Held is the share of draws that the n likeliest of a's paths hold together, a part of the next
// path's odds counted where n is not whole. It is for a pool WeighPool weighed, and is never less
// than the share a draw gives those paths, save where WeighPool weighs a read of a name as its own
// draw.
func (a Pool) Held(n float64) float64 { return a.odds.held(n) }

func (p poolCount) one() Pool {
	if !p.weigh {
		return Pool{Paths: 1}
	}
	return Pool{Paths: 1, odds: certain}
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
// The parent row of the row a name holds isn't weighed: another read of the name may print from the
// same row, and the two are weighed as two draws, so the bound holds whichever row the name holds.
// todo.md item 01a2832c-000e-7774-a933-51eee09fca62 weighs the two together.
func (p poolCount) of(a tree.Read) poolCount {
	p.pinned = slices.ContainsFunc(a.Steps(), func(s tree.PathStep) bool {
		return s.Kind == tree.StepSelect || s.Kind == tree.StepParent
	})
	p.descent = descent{}
	if p.weigh {
		p.descent = descentOf(a.Steps())
	}
	if a.Kind() == tree.NamedRead && p.descent.first.how == steppedUp {
		p.descent.first = firstRow{how: unweighed}
	}
	return p
}

// descent is how a read picks the row its leaf prints from, down a line of tables, each linked to
// the one above it: up is the generations from the row's table to the line's first table, 0 where
// the read draws no row under a parent row, and first is how the read picks the line's first row.
// The zero descent draws its row over the whole of its table.
type descent struct {
	up    int
	first firstRow
}

// firstRow is how a read picks the first row of a line of tables.
type firstRow struct {
	how  rowPick
	row  int             // selected: the row
	from *tree.RowsTable // steppedUp: the table of the row the read steps up from
}

type rowPick uint8

const (
	drawnWhole rowPick = iota // drawn over the whole of its table, by the rows' weights
	selected                  // the row a selector names, or the parent row of that row
	steppedUp                 // the parent row of a row drawn over the whole of its table
	unweighed                 // any other row, such as the parent row of a row drawn under a parent row
)

// descentOf is how steps pick the row of their leaf: each step down to the table of a draw adds
// its generations, back to the first row that no step down leads to.
func descentOf(steps []tree.PathStep) descent {
	var d descent
	at := lastPick(steps)
	if at < 0 {
		return d
	}
	for at >= 0 && steps[at].Kind == tree.StepDraw && drawAfter(steps[:at]) == drawnUnder {
		d.up += steps[at-1].Down
		at -= 2
	}
	d.first = firstRowAt(steps, at)
	return d
}

// lastPick is the index of the last step of steps that picks a row, or -1 where none does.
func lastPick(steps []tree.PathStep) int {
	for i := len(steps) - 1; i >= 0; i-- {
		switch steps[i].Kind {
		case tree.StepSelect, tree.StepParent, tree.StepDraw:
			return i
		}
	}
	return -1
}

// firstRowAt is how the step at at picks its row, where no step down leads to that row. A draw
// after a selector or a step up returns the row that step pins.
func firstRowAt(steps []tree.PathStep, at int) firstRow {
	if at < 0 {
		return firstRow{how: unweighed}
	}
	switch s := steps[at]; {
	case s.Kind == tree.StepSelect:
		return firstRow{how: selected, row: s.Row}
	case s.Kind == tree.StepParent:
		return steppedFrom(descentOf(steps[:at]), s.From)
	case s.Kind != tree.StepDraw:
		return firstRow{how: unweighed}
	case drawAfter(steps[:at]) == pinnedRow:
		return firstRowAt(steps, at-1)
	}
	return firstRow{}
}

// steppedFrom is the parent row of the row d picks in from.
func steppedFrom(d descent, from *tree.RowsTable) firstRow {
	switch {
	case d.up > 0:
		return firstRow{how: unweighed}
	case d.first.how == drawnWhole:
		return firstRow{how: steppedUp, from: from}
	case d.first.how == selected && d.first.row < from.Len():
		return firstRow{how: selected, row: from.ParentRow(d.first.row)}
	}
	return firstRow{how: unweighed}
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
// holds as much of a draw in its likeliest values as the whole text, or more. A table's format
// reads its row's columns from one row, so they are counted together, row by row.
func (p poolCount) countTemplate(t *tree.Template) Pool {
	if t.Repeat() == 0 {
		return p.one()
	}
	v := p.one()
	table, reads, others := formatReads(t)
	if len(reads) > 0 {
		v = p.countRows(table, reads)
	}
	for _, o := range others {
		v = v.times(p.countOp(o))
	}
	if t.Repeat() == 1 || v.endless() {
		return v
	}
	return Pool{Doubt: fmt.Sprintf("%q carries a repeat, which composes text rather than one value", t.Format())}
}

// formatReads splits t's ops into reads, the columns each read of a column of table's row may
// print, where t is the format of table, and others, every other op but literal text.
func formatReads(t *tree.Template) (table *tree.Table, reads [][]*tree.TableColumn, others []tree.Op) {
	table = formatOf(t)
	for _, o := range t.Compiled().Ops() {
		if o.Token().Kind == grammar.LiteralRun {
			continue
		}
		if columns := ownColumns(table, o); columns != nil {
			reads = append(reads, columns)
			continue
		}
		others = append(others, o)
	}
	return table, reads, others
}

// formatOf is the table whose format t is, or nil.
func formatOf(t *tree.Template) *tree.Table {
	for _, field := range t.Fields() {
		if c, isColumn := field.(*tree.TableColumn); isColumn && c.Table().FormatTemplate() == t {
			return c.Table()
		}
	}
	return nil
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
		return p.countFiltered(draw, 1)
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

// countLeaves counts what a's leaves print: a draw of one of them, each by the odds a draw lands
// on it.
func (p poolCount) countLeaves(a tree.Read) Pool {
	return p.of(a).sum(a.Leaves(), a.LeafOdds())
}

// countNamed counts a read of a name: what the name's filtered draw prints, where it binds one, and
// what a's leaves print otherwise. A read that an earlier read of the name covers weighs as
// certain.
func (p poolCount) countNamed(a tree.Read) Pool {
	read := newNameRead(a)
	again := p.names.covers(read)
	p.names.add(read)
	var v Pool
	if values := a.Named().Values(); values != nil {
		v = p.countFiltered(values, max(1, a.Member()))
	} else {
		v = p.countLeaves(a)
	}
	if p.weigh && v.Doubt == "" && again {
		v.odds = certain
	}
	return v
}

// countFiltered counts what member member of d's draw prints, counted from 1: the texts between the
// clause's length ends, every length where an end reads a name, and what the fallback prints where
// the clause reads a name.
func (p poolCount) countFiltered(d *tree.ValueDraw, member int) Pool {
	from, to := d.Index().Span(endOr(d.Lo(), 0), endOr(d.Hi(), math.MaxInt))
	v := Pool{Paths: float64(to - from), odds: p.filteredOdds(d, from, to, member)}
	if !d.MayFallBack() {
		return v
	}
	return p.withFallback(d.Fallback(), v)
}

// endOr is the length e holds, or n where e reads it from a name.
func endOr(e tree.LengthEnd, n int) int {
	if e.Read() != nil {
		return n
	}
	return e.N()
}

// filteredOdds weighs the texts of d's index from from to to, as member member of d's draw prints
// them. A draw takes a text by its share of the odds of the texts that pass and that no earlier
// member took. The load doesn't know what a name reads, nor which texts the earlier members took,
// so it weighs each text by the largest share a draw can give it: its odds over those of the
// narrowest span of lengths that holds it, less the likeliest other texts, one for each string
// the clause leaves out by a name and one for each earlier member. Where the clause leaves out the
// texts that contain a name's string, any text may be the only one left, and weighs 1. Where the
// clause reads no name and the member is the first, the share is the text's odds in a draw.
func (p poolCount) filteredOdds(d *tree.ValueDraw, from, to, member int) odds {
	if !p.weigh {
		return odds{}
	}
	x := d.Index()
	taken := likeliestOf(x, from, to, len(d.Strings().Not())+member-1)
	parts := make([]oddsBucket, 0, to-from)
	for i := from; i < to; i++ {
		top := 1.0
		if len(d.Strings().NotContaining()) == 0 {
			top = x.Odds(i) / max(x.Odds(i), spanOdds(d, i)-taken.besides(x.Odds(i)))
		}
		parts = append(parts, oddsBucket{odds: top, top: top})
	}
	return merged(parts)
}

// spanOdds is the odds of the narrowest span of lengths d's clause may pass that holds text i: an
// end that reads a name may be the text's own length.
func spanOdds(d *tree.ValueDraw, i int) float64 {
	x := d.Index()
	from, to := x.Span(endOr(d.Lo(), x.Lengths()[i]), endOr(d.Hi(), x.Lengths()[i]))
	return x.Before(to) - x.Before(from)
}

// likeliest is the likeliest of some texts: their odds added, the least of them, and the odds of
// the likeliest text after them.
type likeliest struct {
	sum, least, next float64
}

// likeliestOf is the k likeliest of x's texts from from to to.
func likeliestOf(x *tree.LengthIndex, from, to, k int) likeliest {
	l := likeliest{least: math.Inf(1)}
	k = min(k, to-from)
	if k <= 0 {
		return l
	}
	all := make([]float64, 0, to-from)
	for i := from; i < to; i++ {
		all = append(all, x.Odds(i))
	}
	slices.SortFunc(all, func(a, b float64) int { return cmp.Compare(b, a) })
	for _, o := range all[:k] {
		l.sum += o
	}
	l.least = all[k-1]
	if k < len(all) {
		l.next = all[k]
	}
	return l
}

// besides is the odds of the likeliest texts beside one of odds o, which may be one of them.
func (l likeliest) besides(o float64) float64 {
	if o >= l.least {
		return l.sum - o + l.next
	}
	return l.sum
}

// withFallback counts v, what a draw's texts print, beside what fallback prints. The load doesn't
// know how often the fallback prints, so each side keeps its odds, as a bound.
func (p poolCount) withFallback(fallback tree.Fallback, v Pool) Pool {
	other := p.one()
	if r := fallback.Read(); r != nil {
		other = p.countRead(*r)
	}
	if other.Doubt != "" {
		return other
	}
	either := p.mixture()
	either.bounds = true
	either.add(v, 1)
	either.add(other, 1)
	return Pool{Paths: either.paths, odds: either.odds()}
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
	_, reads, others := formatReads(t.FormatTemplate())
	if len(others) > 0 {
		return p.count(t.FormatTemplate())
	}
	return p.countRows(t, reads)
}

// ownColumns is the columns of t that o may print, or nil where o reads anything else or t is nil. A column
// is read by its name: a path through a reference, even to t itself, draws another row.
func ownColumns(t *tree.Table, o tree.Op) []*tree.TableColumn {
	if t == nil || o.Token().Kind != grammar.PathRead {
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
// and by lineWeights where p picks the row any other way. Where the load doesn't weigh the line's
// first row, a row's weight bounds its odds whichever row that is, so bounds is set: the weights
// add up to the count of the line's first table's rows, not to 1.
func (p poolCount) rowOdds(t *tree.Table) (weight func(row int) float64, bounds bool) {
	if p.descent == (descent{}) {
		return t.Rows().Weight, false
	}
	weights, bounds := lineWeights(t.Rows(), p.descent)
	return func(row int) float64 { return weights[row] }, bounds
}

// lineWeights weighs each row of rows picked down d: by its share of the rows under its parent row,
// times what its parent row weighs, and so on up to the line's first row, which firstWeights
// weighs. The share is taken first, since two weights multiplied may pass the largest number or
// fall to 0.
func lineWeights(rows *tree.RowsTable, d descent) (weights []float64, bounds bool) {
	if d.up == 0 {
		return firstWeights(rows, d.first)
	}
	parent, bounds := lineWeights(rows.Parent(), descent{up: d.up - 1, first: d.first})
	under := make([]float64, len(parent))
	for row := range rows.Len() {
		under[rows.ParentRow(row)] += rows.Weight(row)
	}
	weights = make([]float64, rows.Len())
	for row := range weights {
		if w := rows.Weight(row); w > 0 {
			weights[row] = parent[rows.ParentRow(row)] * (w / under[rows.ParentRow(row)])
		}
	}
	return weights, bounds
}

// firstWeights weighs each row of rows as the first row of a line: 1 for the row a selector picks,
// the weights of the rows under it for a row stepped up to, and its own weight for a row drawn over
// the table. Any other row weighs 1, a bound, and so does a row whose pick belongs to another
// variant's table than rows.
func firstWeights(rows *tree.RowsTable, first firstRow) (weights []float64, bounds bool) {
	weights = make([]float64, rows.Len())
	switch {
	case first.how == selected && first.row < len(weights):
		weights[first.row] = 1
	case first.how == steppedUp && first.from.Parent() == rows:
		for row := range first.from.Len() {
			weights[first.from.ParentRow(row)] += first.from.Weight(row)
		}
	case first.how == drawnWhole:
		return rowWeights(rows.Len(), rows.Weight), false
	default:
		return rowWeights(rows.Len(), func(int) float64 { return 1 }), true
	}
	return weights, false
}

func rowWeights(rows int, weight func(row int) float64) []float64 {
	weights := make([]float64, rows)
	for row := range weights {
		weights[row] = weight(row)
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
