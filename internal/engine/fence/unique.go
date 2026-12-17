package fence

import (
	"cmp"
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
// selected, or stepped up to from a row. A row drawn under one of these weighs its share of the
// rows under its parent row. A where clause that leaves out the text a name reads, and a later member of a
// unique draw, weigh each text by the most a draw can give it, whatever the name reads and the
// earlier members take. A where clause that reads a length end from a name, or leaves out the texts
// that hold a name's text, weighs every text it may print and its fallback evenly. A later read of
// a name weighs as certain where it draws only what earlier reads of the name drew, and as a draw
// of its own where it draws at a level they don't pass. Such a read may depend on the draws it
// shares with earlier reads. So weighing it alone, like weighing a where clause evenly, can spread
// the paths more evenly than a draw does, and make the likeliest paths hold less of a draw than
// they do.
func WeighPool(n tree.Node) Pool {
	return newPoolCount(true).count(n)
}

// Held is the share of draws that the n likeliest of a's paths hold together, a part of the next
// path's odds counted where n is not whole. It is for a pool WeighPool weighed, and is never less
// than the share a draw gives those paths, save in the two cases WeighPool's doc ends with: a
// read of a name weighed as its own draw, and a where clause weighed evenly.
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
// The parent row of the row a name holds isn't weighed. Another read of the name may print from the
// same row, and the two are weighed as two draws. So each row weighs 1 there, a bound that holds
// whichever row the name holds.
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
	row  int        // selected: the row
	from *tree.Rows // steppedUp: the table of the row the read steps up from first
	ups  int        // steppedUp: the generations the read steps up from that row
}

type rowPick uint8

const (
	drawnWhole rowPick = iota // drawn over the whole of its table, by the rows' weights
	selected                  // the row a selector names, or the parent row of that row
	steppedUp                 // the parent row of a row drawn over the whole of its table
	unweighed                 // any other row, such as the parent row of a row drawn under a parent row
)

// descentOf is how steps pick the row of their leaf: each draw under a parent row adds the
// generations of its step down, back to the first row that no step down leads to.
func descentOf(steps []tree.PathStep) descent {
	var d descent
	at := lastPick(steps)
	if at < 0 {
		return d
	}
	for down, under := stepDownTo(steps, at); under; down, under = stepDownTo(steps, at) {
		d.up += down.Down
		at -= 2
	}
	d.first = firstRowAt(steps, at)
	return d
}

// stepDownTo is the step down that leads to the table of the draw at index at, where the step at
// at is such a draw. A path lists the pair as the step down and then the draw, so the step that
// picks a row before the pair is two steps back.
func stepDownTo(steps []tree.PathStep, at int) (down tree.PathStep, under bool) {
	if at < 1 || steps[at].Kind != tree.StepDraw || steps[at-1].Kind != tree.StepChild {
		return tree.PathStep{}, false
	}
	return steps[at-1], true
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
func steppedFrom(d descent, from *tree.Rows) firstRow {
	switch {
	case d.up > 0:
		return firstRow{how: unweighed}
	case d.first.how == drawnWhole:
		return firstRow{how: steppedUp, from: from, ups: 1}
	case d.first.how == steppedUp:
		return firstRow{how: steppedUp, from: d.first.from, ups: d.first.ups + 1}
	case d.first.how == selected:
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
// prints its row's columns from one row, so the ops that read them are counted together.
func (p poolCount) countTemplate(t *tree.Template) Pool {
	if t.Repeat() == 0 {
		return p.one()
	}
	table, reads, others := formatReads(t)
	v := p.countRowReads(table, reads)
	for _, o := range others {
		v = v.times(p.countOp(o))
	}
	if t.Repeat() == 1 || v.endless() {
		return v
	}
	return Pool{Doubt: fmt.Sprintf("%q carries a repeat, which composes text rather than one value", t.Format())}
}

// formatReads splits t's ops into reads, those that may print a column of table's row, where t is
// the format of table, and others, every other op but literal text.
func formatReads(t *tree.Template) (table *tree.Table, reads []rowRead, others []tree.Op) {
	table = formatOf(t)
	for _, o := range t.Compiled().Ops() {
		if o.Token().Kind == grammar.LiteralRun {
			continue
		}
		if r, readsRow := rowReadOf(table, &o); readsRow {
			reads = append(reads, r)
			continue
		}
		others = append(others, o)
	}
	return table, reads, others
}

// rowRead is an op of a table's format that may print a column of the format's row. A draw picks
// one of its alternatives, each as likely as another: own holds those that print a column of the
// row, and free the reads of anything else.
type rowRead struct {
	own  []*tree.TableColumn
	free []tree.Read
}

// rowReadOf is o as a rowRead of t, where o may print a column of t's row: through a read of the
// column, or through a transform of it, which prints one text for each text of the cell.
func rowReadOf(t *tree.Table, o *tree.Op) (r rowRead, readsRow bool) {
	if t == nil {
		return rowRead{}, false
	}
	for _, a := range printedReads(o) {
		if c := ownColumn(t, a); c != nil {
			r.own = append(r.own, c)
		} else {
			r.free = append(r.free, a)
		}
	}
	return r, len(r.own) > 0
}

// printedReads is the reads o prints one of: its alternatives, or a transform's one operand.
func printedReads(o *tree.Op) []tree.Read {
	switch tok := o.Token(); {
	case tok.Kind == grammar.PathRead:
		return o.Alternatives()
	case tok.Kind == grammar.BuiltinCall && builtinfunc.IsTransform(tok.Fn):
		return o.Operands()
	}
	return nil
}

// ownColumn is the column of t's row that a reads, or nil where a reads anything else. A column is
// read by its name alone, since the load refuses a path that goes on after one. A path through a
// reference, even to t itself, draws another row.
func ownColumn(t *tree.Table, a tree.Read) *tree.TableColumn {
	c, _ := t.FormatTemplate().Fields()[a.Head()].(*tree.TableColumn)
	return c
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
	if again && v.Doubt == "" {
		v.odds = certain
	}
	return v
}

// countFiltered counts what member member of d's draw prints, counted from 1: the texts between the
// clause's length ends, an end that reads a name left open, and what the fallback prints where the
// clause leaves out a name's string. Where the clause reads a length end from a name, or leaves out
// the texts that hold a name's string, the load doesn't bound the share a draw gives a text, and
// spreads the draw evenly, which may be more even than a draw is, until todo.md item
// 01a283f9-05f5-75ff-9742-ad64d229fed9 weighs the clause together with the name.
func (p poolCount) countFiltered(d *tree.ValueDraw, member int) Pool {
	from, to := d.Index().Span(endOr(d.Lo(), 0), endOr(d.Hi(), math.MaxInt))
	texts := drawnTexts(d, from, to)
	v := Pool{Paths: float64(len(texts))}
	if d.Lo().Read() != nil || d.Hi().Read() != nil || len(d.Strings().NotContaining()) > 0 {
		return p.evenly(d, v)
	}
	v.odds = p.filteredOdds(d, texts, from, to, member)
	if !d.MayFallBack() {
		return v
	}
	return p.withFallback(d.Fallback(), v, fallbackWeight(d, from, to, member))
}

// evenly counts v, what d's texts print, beside what d's fallback prints where d may fall back, and
// spreads a draw evenly over them all.
func (p poolCount) evenly(d *tree.ValueDraw, v Pool) Pool {
	if d.MayFallBack() {
		other := p.countFallback(d.Fallback())
		if other.Doubt != "" {
			return other
		}
		v.Paths += other.Paths
	}
	if p.weigh {
		v.odds = evenOdds(v.Paths)
	}
	return v
}

// endOr is the length e holds, or n where e reads it from a name.
func endOr(e tree.LengthEnd, n int) int {
	if e.Read() != nil {
		return n
	}
	return e.N()
}

// drawnText is one text the load counts of a draw: the index of its first entry in the draw's
// index, and its odds.
type drawnText struct {
	i    int
	odds float64
}

// drawnTexts is the texts of d's index from from to to, as the load counts them: each entry on its
// own. Where a run's rows are among the values, many rows may hold the same text, so the entries of
// one text count once, with their odds added, as rowsCounted counts a plain read of those rows.
func drawnTexts(d *tree.ValueDraw, from, to int) []drawnText {
	x := d.Index()
	texts := make([]drawnText, 0, to-from)
	at := map[string]int{}
	for i := from; i < to; i++ {
		k, seen := at[x.Texts()[i]]
		if seen && d.RunWrote() {
			texts[k].odds += x.Odds(i)
			continue
		}
		at[x.Texts()[i]] = len(texts)
		texts = append(texts, drawnText{i, x.Odds(i)})
	}
	return texts
}

// filteredOdds weighs texts, those of d's index from from to to, as member member of d's draw prints
// them, where d's length ends are fixed. A draw takes a text by its share of the odds of the texts
// that pass and that no earlier member took. The load doesn't know what a name reads, nor which
// texts the earlier members took, so it weighs each text by the largest share a draw can give it:
// its odds over those of the span, less the most that takenBeside says the others can take. For a
// text of several entries, takenBeside counts its other entries among the others, so the share is
// still a bound.
func (p poolCount) filteredOdds(d *tree.ValueDraw, texts []drawnText, from, to, member int) odds {
	if !p.weigh {
		return odds{}
	}
	x := d.Index()
	span := x.Before(to) - x.Before(from)
	taken := takenBeside(d, from, to, member)
	parts := make([]oddsBucket, 0, len(texts))
	for _, t := range texts {
		top := t.odds / max(t.odds, span-taken(t.i))
		parts = append(parts, oddsBucket{odds: top, top: top})
	}
	return merged(parts)
}

// takenBeside is, for text i of d's index, the most odds of the span from from to to that the
// strings d's clause leaves out by a name and the earlier members of member member's draw can take
// beside it: the likeliest other texts, one for each string, and the likeliest other copies, one for
// each member. A string leaves out every copy of the text it equals, so it takes their odds added.
func takenBeside(d *tree.ValueDraw, from, to, member int) func(i int) float64 {
	if len(d.Strings().Not()) == 0 && member == 1 {
		return func(int) float64 { return 0 }
	}
	x := d.Index()
	texts := make(map[string]float64)
	copies := make([]float64, 0, to-from)
	for i := from; i < to; i++ {
		texts[x.Texts()[i]] += x.Odds(i)
		copies = append(copies, x.Odds(i))
	}
	each := make([]float64, 0, len(texts))
	for _, o := range texts {
		each = append(each, o)
	}
	left := likeliestOf(each, len(d.Strings().Not()))
	taken := likeliestOf(copies, member-1)
	return func(i int) float64 {
		return left.besides(texts[x.Texts()[i]]) + taken.besides(x.Odds(i))
	}
}

// likeliest is the likeliest of some texts: their odds added, the least of them, and the odds of
// the likeliest text after them.
type likeliest struct {
	sum, least, next float64
}

// likeliestOf is the k likeliest of odds, which it sorts.
func likeliestOf(odds []float64, k int) likeliest {
	l := likeliest{least: math.Inf(1)}
	k = min(k, len(odds))
	if k <= 0 {
		return l
	}
	slices.SortFunc(odds, func(a, b float64) int { return cmp.Compare(b, a) })
	for _, o := range odds[:k] {
		l.sum += o
	}
	l.least = odds[k-1]
	if k < len(odds) {
		l.next = odds[k]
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
// know how often the fallback prints, so each side keeps its odds, as a bound, and the fallback's
// are multiplied by weight, the most share of the draws it may print in.
func (p poolCount) withFallback(fallback tree.Fallback, v Pool, weight float64) Pool {
	other := p.countFallback(fallback)
	if other.Doubt != "" {
		return other
	}
	either := p.mixture()
	either.bounds = true
	either.add(v, 1)
	either.add(other, weight)
	return Pool{Paths: either.paths, odds: either.odds()}
}

// fallbackWeight bounds the odds that member member of d's draw prints the fallback: 0 where the
// texts from from to to are more than the strings the clause leaves out by a name and the earlier
// members can take, and 1 elsewhere. A string leaves out every copy of the text it equals, so the
// texts are counted once each.
func fallbackWeight(d *tree.ValueDraw, from, to, member int) float64 {
	taken := len(d.Strings().Not()) + member - 1
	seen := map[string]bool{}
	for _, text := range d.Index().Texts()[from:to] {
		seen[text] = true
		if len(seen) > taken {
			return 0
		}
	}
	return 1
}

// countFallback counts what a where clause's fallback prints: its read, or its one text.
func (p poolCount) countFallback(fallback tree.Fallback) Pool {
	if r := fallback.Read(); r != nil {
		return p.countRead(*r)
	}
	return p.one()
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

// countColumn counts a column by its cells. So a column a run's template wrote counts the values
// its rows printed, not those its field can print.
func (p poolCount) countColumn(c *tree.TableColumn) Pool {
	return p.countRows(c.Table(), []rowRead{{own: []*tree.TableColumn{c}}})
}

// countTable counts a table read whole, as what its format prints.
func (p poolCount) countTable(t *tree.Table) Pool {
	return p.count(t.FormatTemplate())
}

// countRowReads counts reads printed side by side from one row of t. Where the first read prints a
// free alternative, the text it prints is the same whatever the row, so the alternative is counted
// once beside what the other reads print, and not once for each row.
func (p poolCount) countRowReads(t *tree.Table, reads []rowRead) Pool {
	if len(reads) == 0 {
		return p.one()
	}
	first, rest := reads[0], reads[1:]
	either := p.mixture()
	var after restCount
	b := p.names.branch()
	defer b.close()
	own := p.countRows(t, append([]rowRead{{own: first.own}}, rest...))
	if own.Doubt != "" {
		return own
	}
	either.add(own, float64(len(first.own)))
	b.next()
	for _, a := range first.free {
		v := p.countRead(a).times(p.restAfter(t, rest, b.from, &after))
		if v.Doubt != "" {
			return v
		}
		either.add(v, 1)
		b.next()
	}
	return Pool{Paths: either.paths, odds: either.odds()}
}

// restCount keeps the count of the reads after a row read's free alternative, for the alternatives
// that read no name: the reads after them are counted from the same reads of names, so they count
// the same. Counting them again for each alternative doubles the work at each read of the format.
// After an alternative that reads a name they are counted again, since they may read that name.
type restCount struct {
	counted bool
	v       Pool
	names   []nameRead // the reads of names the count made
}

// restAfter counts rest after a free alternative, where from marks the reads of names before it.
func (p poolCount) restAfter(t *tree.Table, rest []rowRead, from int, kept *restCount) Pool {
	switch {
	case p.names.mark() != from:
		return p.countRowReads(t, rest)
	case !kept.counted:
		*kept = restCount{counted: true, v: p.countRowReads(t, rest), names: p.names.since(from)}
	default:
		p.names.addAll(kept.names)
	}
	return kept.v
}

// countRows counts each row of t a read can reach, as what reads print of its cells side by side:
// each read of a template cell draws afresh. A draw never reaches a row of weight 0. The rows are
// counted in order, so every load returns the doubt of the first row that has one. Where the run
// fixes the row, the reads print from that one row, and every row of a table a run wrote counts
// alike, so the first stands for it.
func (p poolCount) countRows(t *tree.Table, reads []rowRead) Pool {
	if p.fixes(t) {
		p.readFixed = true
		return p.countRow(t, 0, reads)
	}
	rows := p.mixture()
	weight, bounds := p.rowOdds(t)
	rows.bounds = bounds
	b := p.names.branch()
	defer b.close()
	counted := p.rowsCounted(t, reads, weight)
	for row := range t.Rows().Len() {
		w, counts := counted(row)
		if !counts {
			continue
		}
		v := p.countRow(t, row, reads)
		if v.Doubt != "" {
			return v
		}
		rows.add(v, w)
		b.next()
	}
	return Pool{Paths: rows.paths, odds: rows.odds()}
}

// rowsCounted tells of each row of t whether countRows counts it, and what it then weighs: a row
// of weight 0 isn't counted. In a table a run wrote, many rows may hold the same text, and a read
// finds only the texts the rows hold. So rows that differ in no column listed in reads count
// once: as the first of them, with their weights added.
func (p poolCount) rowsCounted(t *tree.Table, reads []rowRead, weight func(row int) float64) func(row int) (float64, bool) {
	reached := func(row int) bool { return p.pinned || t.Rows().Weight(row) != 0 }
	if !t.RunWrote() {
		return func(row int) (float64, bool) { return weight(row), reached(row) }
	}
	first, together := map[string]int{}, map[int]float64{}
	for row := range t.Rows().Len() {
		if !reached(row) {
			continue
		}
		key := printedCells(t, row, reads)
		at, seen := first[key]
		if !seen {
			at, first[key] = row, row
		}
		together[at] += weight(row)
	}
	return func(row int) (float64, bool) {
		w, isFirst := together[row]
		return w, isFirst
	}
}

// printedCells is the cells of row that reads print, as one string that two rows share only where
// they hold the same text in each: a cell of a TSV holds no tab.
func printedCells(t *tree.Table, row int, reads []rowRead) string {
	var key strings.Builder
	for _, r := range reads {
		for _, c := range r.own {
			key.WriteString(t.Rows().Cell(row, c.Index()))
			key.WriteByte('\t')
		}
	}
	return key.String()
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
// fall to 0. d.first is a row of the table d.up generations above rows, and of rows itself where
// d.up is 0. What that row weighs, by d.first.how:
//
//	drawnWhole  its own weight in its table
//	selected    1 for the selector's row, 0 for every other
//	steppedUp   the weights of the rows under it in d.first.from, the table first stepped up from
//	unweighed   1 for every row, a bound, so bounds is set
func lineWeights(rows *tree.Rows, d descent) (weights []float64, bounds bool) {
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
// the table. Any other row weighs 1, a bound.
func firstWeights(rows *tree.Rows, first firstRow) (weights []float64, bounds bool) {
	weights = make([]float64, rows.Len())
	switch first.how {
	case selected:
		weights[first.row] = 1
	case steppedUp:
		for row := range first.from.Len() {
			weights[ancestorRow(first.from, row, first.ups)] += first.from.Weight(row)
		}
	case drawnWhole:
		return rowWeights(rows.Len(), rows.Weight), false
	default:
		return rowWeights(rows.Len(), func(int) float64 { return 1 }), true
	}
	return weights, false
}

// ancestorRow is the row ups generations above row of rows.
func ancestorRow(rows *tree.Rows, row, ups int) int {
	for ; ups > 0; ups-- {
		row, rows = rows.ParentRow(row), rows.Parent()
	}
	return row
}

func rowWeights(rows int, weight func(row int) float64) []float64 {
	weights := make([]float64, rows)
	for row := range weights {
		weights[row] = weight(row)
	}
	return weights
}

func (p poolCount) countRow(t *tree.Table, row int, reads []rowRead) Pool {
	v := p.one()
	for _, r := range reads {
		v = v.times(p.countCells(t, row, r))
	}
	return v
}

// countCells counts r in row: a draw of one of its alternatives, a cell or a free read.
func (p poolCount) countCells(t *tree.Table, row int, r rowRead) Pool {
	either := p.mixture()
	b := p.names.branch()
	defer b.close()
	for _, c := range r.own {
		v := p.countCell(t, row, c)
		if v.Doubt != "" {
			return v
		}
		either.add(v, 1)
		b.next()
	}
	for _, a := range r.free {
		v := p.countRead(a)
		if v.Doubt != "" {
			return v
		}
		either.add(v, 1)
		b.next()
	}
	return Pool{Paths: either.paths, odds: either.odds()}
}

// countCell counts the cell of c in row: one value where it holds fixed text, and as many as it
// prints where it holds a template.
func (p poolCount) countCell(t *tree.Table, row int, c *tree.TableColumn) Pool {
	if cell := t.CellTemplate(row, c.Index()); cell != nil {
		return p.count(cell)
	}
	return p.one()
}

// endless is true of a pool a seq makes: counted, and never spent.
func (a Pool) endless() bool {
	return a.Doubt == "" && math.IsInf(a.Paths, 1)
}
