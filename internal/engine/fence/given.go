package fence

import (
	"encoding/binary"
	"slices"

	"github.com/larvit/fejkdata/internal/engine/tree"
)

// maxPicks bounds the picks a weighing takes as given at once, and so the times it counts a node
// again: a node is counted once for each combination of a pick of each name whose reads it weighs
// together.
const maxPicks = 1 << 16

// given is how a weighing counts the reads of one name, or of one member of a unique draw, together.
// A name keeps its pick, so two reads of it may print from one draw. Where they do, the node that
// holds them is first counted with each read weighed alone, which lists the reads. It is then
// counted again, once for each pick of the level the reads share last, with each read counted as
// that pick leaves it. The counts are added up by the odds of their picks.
//
// A weighing takes a pick as given only of a choice's items, or of a table's rows. A name that
// holds a row keeps one row of each table its reads draw down to, and each table's row fixes the
// rows above it. So the row given is of the highest table whose row leaves the reads nothing to
// share: each read then prints from a row above the given one, or draws down from one on its own.
// Where the reads share anything else, where the counts under the rows don't add up to what a draw
// prints, where the picks are more than pickBudget, and where a run wrote the table, every read after
// the first weighs as certain instead. A read weighs as certain too where another read of the name,
// before or after it, lands on a level it passes and keeps a draw it takes below that level.
// Weighing a read as certain can only raise the share its pool's likeliest values hold.
type given struct {
	b       *tree.NameBinding
	member  int
	certain []nameRead // the reads that weigh as certain whatever the pick
	// Where the items of choices are given: guide is a read that passes level, the deepest level
	// whose item is given, and items is the items given, of the choices at level and above it.
	guide nameRead
	level int
	items []tree.DrawnItem
	// landed is byItems of each read counted, by the read's first leaf. Every pick of the plan shares
	// it, so a read's leaves are sorted once, not once for each pick.
	landed map[*tree.Node]map[string]*landing
	// Where a row is given: from is the table the name draws its row from, at the level drawn, and
	// row is the row given, of held.
	from, held *tree.Rows
	drawn, row int
	memo       map[pooled]Pool // the counts that hold under this pick and those of up
	up         *given
}

// newGiven is a given of the name and member read reads, with no pick, where certain weigh as certain.
func newGiven(read nameRead, certain []nameRead) given {
	return given{b: read.b, member: read.member, certain: certain, landed: map[*tree.Node]map[string]*landing{}}
}

// of is the given that holds read's name, or nil.
func (g *given) of(read nameRead) *given {
	for ; g != nil; g = g.up {
		if g.b == read.b && g.member == read.member {
			return g
		}
	}
	return nil
}

func (g *given) holds(read nameRead) bool { return g.of(read) != nil }

func (g *given) weighsCertain(read nameRead) bool {
	return g != nil && slices.ContainsFunc(g.certain, read.same)
}

// shares is how many of read's levels the pick of g covers: those read shares with g's guide, down
// to g's level.
func (g *given) shares(read nameRead) int {
	return min(g.level+1, sharedLevels(read.levels, g.guide.levels))
}

// leaves is the leaves of a that a draw may land on under g's items, with their odds. A leaf that
// is a choice at a level g gives stands for the item g gives of it. Every leaf stays where g gives
// no item a passes.
func (g *given) leaves(a tree.Read, read nameRead) ([]tree.Node, []float64) {
	if g == nil || g.from != nil {
		return a.Leaves(), a.LeafOdds()
	}
	shared := g.shares(read)
	under := g.byItems(a, shared)[itemsKey(above(g.items, shared))]
	if under == nil {
		return a.Leaves(), a.LeafOdds()
	}
	return under.leaves, under.odds
}

// landing is the leaves a draw may land on under the same items, with their odds.
type landing struct {
	leaves []tree.Node
	odds   []float64
}

// byItems is a's leaves by the itemsKey of the items above them at the levels before shared.
func (g *given) byItems(a tree.Read, shared int) map[string]*landing {
	first := &a.Leaves()[0]
	if sorted, done := g.landed[first]; done {
		return sorted
	}
	sorted := map[string]*landing{}
	for _, leaf := range drawnLeaves(a, shared) {
		key := itemsKey(above(leaf.items, shared))
		if sorted[key] == nil {
			sorted[key] = &landing{}
		}
		under := sorted[key]
		under.leaves, under.odds = append(under.leaves, leaf.n), append(under.odds, leaf.odds)
	}
	g.landed[first] = sorted
	return sorted
}

// itemsKey is items as a map key: two lists share one only where they hold the same items in the
// same order.
func itemsKey(items []tree.DrawnItem) string {
	var key []byte
	for _, item := range items {
		key = binary.AppendVarint(binary.AppendVarint(key, int64(item.Level)), int64(item.Item))
	}
	return string(key)
}

// above is the items of items at the levels before level. A path lists its items outermost first,
// so they lead the list. Two choices nested straight in one another share a level, so the items
// are compared in their places, not as a set.
func above(items []tree.DrawnItem, level int) []tree.DrawnItem {
	n := slices.IndexFunc(items, func(item tree.DrawnItem) bool { return item.Level >= level })
	if n < 0 {
		return items
	}
	return items[:n]
}

// drawnLeaf is a leaf a draw lands on, the items it picks on its way there, and the odds it lands
// there.
type drawnLeaf struct {
	n     tree.Node
	items []tree.DrawnItem
	odds  float64
}

// drawnLeaves is a's leaves, where each leaf that is a choice at a level before bound is taken
// apart into its items. A read lands on a choice whole, and prints the item the pick keeps at that
// level, so a pick of the level gives the item.
func drawnLeaves(a tree.Read, bound int) []drawnLeaf {
	level := len(a.Levels()) - 1
	var leaves []drawnLeaf
	for i, items := range a.LeafItems() {
		leaves = appendDrawn(leaves, drawnLeaf{a.Leaves()[i], items, a.LeafOdds()[i]}, level, level < bound)
	}
	return leaves
}

// appendDrawn is leaves with leaf added, or, where apart is set and leaf is a choice, each item of
// it, with the odds a draw picks it, taken apart in turn.
func appendDrawn(leaves []drawnLeaf, leaf drawnLeaf, level int, apart bool) []drawnLeaf {
	c, isChoice := leaf.n.(*tree.Choice)
	if !apart || !isChoice {
		return append(leaves, leaf)
	}
	for i, item := range c.Items() {
		items := append(slices.Clip(leaf.items), tree.DrawnItem{Level: level, Item: i})
		leaves = appendDrawn(leaves, drawnLeaf{item, items, leaf.odds * c.Odds(i)}, level, apart)
	}
	return leaves
}

// steps is a's steps as g's row leaves them. ok is unset where g gives no row.
func (g *given) steps(a tree.Read) (steps []tree.PathStep, ok bool) {
	if g == nil || g.from == nil {
		return nil, false
	}
	steps = g.stepsOf(a)
	return g.rowSteps(steps, drawAt(steps, g.drawn, g.from)), true
}

// stepsOf is a's steps, where a read of the name whole, with no step, stands for the draw of the
// name's row.
func (g *given) stepsOf(a tree.Read) []tree.PathStep {
	if len(a.Steps()) == 0 {
		return []tree.PathStep{{Kind: tree.StepDraw, At: g.drawn, From: g.from}}
	}
	return a.Steps()
}

// rowSteps is steps as g's row leaves them, where steps[at] draws the name's row. The steps up
// or down that follow that draw end at a row of one table. Where that table is g's or one above
// it, g's row fixes the row, and a selector of it stands for the steps down to it. Where it isn't,
// the selector is of the last table above it whose row g's row fixes, and one step down draws from
// there.
func (g *given) rowSteps(steps []tree.PathStep, at int) []tree.PathStep {
	last, table := lastRowAfter(steps, at)
	fixed := tableAbove(table, g.held)
	out := []tree.PathStep{{Kind: tree.StepSelect, At: g.drawn, Row: ancestorRow(g.held, g.row, generations(g.held, fixed))}}
	if fixed != table {
		out = append(out,
			tree.PathStep{Kind: tree.StepChild, At: g.drawn, Down: generations(table, fixed)},
			tree.PathStep{Kind: tree.StepDraw, At: g.drawn, From: table})
	}
	return append(out, steps[last+1:]...)
}

// lastRowAfter follows the steps after steps[at], which draws the name's row. They are steps up,
// or pairs of a step down and the draw of a row under the row before. table is the table of the
// row they end at. last is the index of the last of them, or at itself where none follows.
func lastRowAfter(steps []tree.PathStep, at int) (last int, table *tree.Rows) {
	last, table = at, steps[at].From
	for last+1 < len(steps) && steps[last+1].Kind == tree.StepParent {
		last, table = last+1, table.Parent()
	}
	if last > at {
		return last, table
	}
	for last+2 < len(steps) && steps[last+1].Kind == tree.StepChild && steps[last+2].Kind == tree.StepDraw {
		last += 2
	}
	return last, steps[last].From
}

// tableAbove is the lowest table that is both rows or above it, and other or above it; nil where
// the two share no table.
func tableAbove(rows, other *tree.Rows) *tree.Rows {
	for ; rows != nil; rows = rows.Parent() {
		if atOrBelow(other, rows) {
			return rows
		}
	}
	return nil
}

// atOrBelow is whether rows is above or a table under it.
func atOrBelow(rows, above *tree.Rows) bool { return generations(rows, above) >= 0 }

// drawAt is the index of the step of steps that draws a row of from at level, or -1.
func drawAt(steps []tree.PathStep, level int, from *tree.Rows) int {
	return slices.IndexFunc(steps, func(s tree.PathStep) bool {
		return s.Kind == tree.StepDraw && s.At == level && s.From == from
	})
}

// generations is how many tables rows sits below above, or -1 where above isn't rows or a table
// above it.
func generations(rows, above *tree.Rows) int {
	for n := 0; rows != nil; n, rows = n+1, rows.Parent() {
		if rows == above {
			return n
		}
	}
	return -1
}

// ofGiven is of(a) under g: where g gives the row a draws, the descent starts from that row.
func (p poolCount) ofGiven(a tree.Read, g *given) poolCount {
	p = p.of(a)
	steps, ok := g.steps(a)
	if !ok {
		return p
	}
	p.descent = descentOf(steps)
	if p.descent.first.how == selected {
		p.descent.first.how = givenRow
	}
	return p
}

// memoOf is the counts that hold key's count: those of the innermost given where the count depends
// on a pick, since the node read a name a pick is given of, and the weighing's own otherwise. A
// node counted from a given row holds that row in its key, so its count is kept for every pick that
// gives the row.
func (w *weighing) memoOf(key pooled) map[pooled]Pool {
	if w.given != nil && slices.ContainsFunc(w.names.recorded[key], w.given.holds) {
		return w.given.memo
	}
	return w.memo
}

// jointly counts n again under each pick of the names whose reads print from one draw, where n is
// the node the weighing started from. The pool alone is n's count with each read weighed by
// itself. A node counted inside that count keeps the pool alone, since the outermost count has
// made every read of every name by then. Where the count under a pick is in doubt, n keeps the pool
// alone too: a repeat's count is in doubt under a pick that prints none of its seqs, though the
// pool alone counts the seqs of every pick. The first phase jointly starts is the count that plans
// the picks, and the second the count under them, so what one spends on where clauses doesn't leave
// the next to weigh them as a bound.
func (p poolCount) jointly(n tree.Node, alone Pool) Pool {
	if p.names == nil || alone.Doubt != "" || len(p.inside) != 1 {
		return alone
	}
	p.clauseWork.startPhase()
	plans := p.plans(p.pickBudget(n))
	if len(plans) == 0 {
		return alone
	}
	outer, reads := p.given, p.names.order
	defer func() { p.weighing.given = outer }()
	p.clauseWork.startPhase()
	named, free := p.splitOps(n, plans)
	v := p.underEach(named, plans).times(free)
	p.names.order = reads
	if v.Doubt != "" {
		return alone
	}
	v.Paths = alone.Paths
	return v
}

// splitOps is n's count in two parts printed side by side: named, which counts the ops of n that
// read a name of plans or a name another such op reads, and free, the count of the other ops. No
// pick of plans changes free, so it is counted once rather than under each pick. n is a unique
// column's template, never a table's format. Where it repeats, named counts it whole.
func (p poolCount) splitOps(n tree.Node, plans []pickPlan) (named func() Pool, free Pool) {
	ops := opsBeside(n)
	if ops == nil {
		return func() Pool { return p.countNode(n) }, p.one()
	}
	var names []*tree.NameBinding
	for _, plan := range plans {
		names = append(names, plan.given.b)
	}
	picked := pickedOps(p.readsOfOps(ops), names)
	var mine, rest []tree.Op
	for i, o := range ops {
		if picked[i] {
			mine = append(mine, o)
		} else {
			rest = append(rest, o)
		}
	}
	p.names.order = nil
	return func() Pool { return p.countOps(mine) }, p.countOps(rest)
}

// opsBeside is the ops n prints side by side, or nil where n is no template or repeats.
func opsBeside(n tree.Node) []tree.Op {
	t, isTemplate := n.(*tree.Template)
	if !isTemplate || t.Repeat() != 1 {
		return nil
	}
	return t.Compiled().Ops()
}

// readsOfOps is the reads of names each of ops makes: those its count, made from no reads, adds.
func (p poolCount) readsOfOps(ops []tree.Op) [][]nameRead {
	reads := make([][]nameRead, len(ops))
	for i, o := range ops {
		p.names.order = nil
		p.countOp(o)
		reads[i] = p.names.order
	}
	return reads
}

// pickedOps is, for each op, whether it reads one of names or a name another such op reads, where
// read holds the reads each op makes.
func pickedOps(read [][]nameRead, names []*tree.NameBinding) []bool {
	picked := make([]bool, len(read))
	for grown := true; grown; {
		grown = false
		for i, of := range read {
			if !picked[i] && slices.ContainsFunc(of, func(r nameRead) bool { return slices.Contains(names, r.b) }) {
				picked[i], grown = true, true
				for _, r := range of {
					names = append(names, r.b)
				}
			}
		}
	}
	return picked
}

// countOps counts what ops print side by side.
func (p poolCount) countOps(ops []tree.Op) Pool {
	v := p.one()
	for _, o := range ops {
		v = v.times(p.countOp(o))
	}
	return v
}

// underEach counts, with count, under each pick of plans' first, and under each of the rest inside
// it. Each count starts from no reads of names.
func (p poolCount) underEach(count func() Pool, plans []pickPlan) Pool {
	if len(plans) == 0 {
		p.names.order = nil
		return count()
	}
	outer := p.given
	var parts []oddsBucket
	for _, pick := range plans[0].picks {
		g := plans[0].given
		g.row, g.items, g.memo, g.up = pick.row, pick.items, map[pooled]Pool{}, outer
		p.weighing.given = &g
		v := p.underEach(count, plans[1:])
		if v.Doubt != "" {
			return v
		}
		parts = addPart(parts, v.odds, pick.odds)
	}
	return Pool{odds: merged(parts)}
}

// addPart adds v's buckets to parts, as those of a pool a draw takes with odds share. It merges the
// parts where they grow many, since a name may hold many picks.
func addPart(parts []oddsBucket, v odds, share float64) []oddsBucket {
	for _, b := range v.buckets {
		parts = append(parts, oddsBucket{odds: b.odds * share, top: b.top * share})
	}
	if len(parts) > 16*maxBuckets {
		parts = merged(parts).buckets
	}
	return parts
}

// countRowsUnder is countRows where p's descent starts from a given row: it counts only the rows
// under that row, since a node is counted once for each row a name can hold.
func (p poolCount) countRowsUnder(t *tree.Table, reads []rowRead) Pool {
	rows := p.mixture()
	b := p.names.branch()
	defer b.close()
	at, weights := p.rowsUnder(t.Rows(), p.descent)
	for i, row := range at {
		v := p.countRow(t, row, reads)
		if v.Doubt != "" {
			return v
		}
		rows.add(v, weights[i])
		b.next()
	}
	return Pool{Paths: rows.paths, odds: rows.odds()}
}

// rowsUnder is the rows of rows that d picks from its first row, a given row, each with its share of
// the draws: lineWeights for those rows alone.
func (w *weighing) rowsUnder(rows *tree.Rows, d descent) (at []int, weights []float64) {
	if d.up == 0 {
		return []int{d.first.row}, []float64{1}
	}
	parents, shares := w.rowsUnder(rows.Parent(), descent{up: d.up - 1, first: d.first})
	children := w.childRows(rows)
	for i, parent := range parents {
		total := 0.0
		for _, row := range children[parent] {
			total += rows.Weight(row)
		}
		for _, row := range children[parent] {
			if weight := rows.Weight(row); weight > 0 {
				at, weights = append(at, row), append(weights, shares[i]*(weight/total))
			}
		}
	}
	return at, weights
}

// childRows is the rows of rows under each row of its parent table, listed once for the weighing.
func (w *weighing) childRows(rows *tree.Rows) [][]int {
	if children, listed := w.children[rows]; listed {
		return children
	}
	children := make([][]int, rows.Parent().Len())
	for row := range rows.Len() {
		children[rows.ParentRow(row)] = append(children[rows.ParentRow(row)], row)
	}
	if w.children == nil {
		w.children = map[*tree.Rows][][]int{}
	}
	w.children[rows] = children
	return children
}
