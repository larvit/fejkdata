package pool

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
	// The name, set by newGiven.
	b       *tree.NameBinding
	member  int
	certain []nameRead // the reads that weigh as certain whatever the pick
	// landed is byItems of each read counted, by the read's first leaf. Every pick of the plan shares
	// it, so a read's leaves are sorted once, not once for each pick.
	landed map[*tree.Node]map[string]*landing
	// Where the items of choices are given, set once for the name by planOf: guide is a read that
	// passes level, the deepest level whose item is given.
	guide nameRead
	level int
	// Where a table's row is given, set once for the name by picksFor: from is the table the name draws
	// its row from, and drawn the level of that draw. rowPicks sets rowTable, the table whose row is given.
	from, rowTable *tree.Rows
	drawn          int
	// The pick being counted, set by underEach: items is the items given, of the choices at level and
	// above it, or row is the row given, of rowTable. up is the pick of the name outside this one. memo
	// keeps the counts made under this pick and up's.
	items []tree.DrawnItem
	row   int
	memo  map[pooled]Pool
	up    *given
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

// picks is a's row picks as g's row leaves them. ok is unset where g gives no row.
func (g *given) picks(a tree.Read) (picks []tree.RowPick, ok bool) {
	if g == nil || g.from == nil {
		return nil, false
	}
	picks = g.picksOf(a)
	return g.rowGiven(picks, drawAt(picks, g.drawn, g.from)), true
}

// picksOf is a's row picks, where a read of the name whole, with no step, stands for the draw of the
// name's row.
func (g *given) picksOf(a tree.Read) []tree.RowPick {
	if len(a.Steps()) == 0 {
		return []tree.RowPick{{Move: tree.DrawsRow, At: g.drawn, Table: g.from}}
	}
	return tree.RowPicks(a.Steps())
}

// rowGiven is picks as g's row leaves them, where picks[at] draws the name's row. The steps up
// or down that follow that draw end at a row of one table. Where that table is g's or one above
// it, g's row fixes the row, and a selector of it stands for the steps to it. Where it isn't,
// the selector is of the last table above it whose row g's row fixes, and one step down draws from
// there.
func (g *given) rowGiven(picks []tree.RowPick, at int) []tree.RowPick {
	last, table := lastRowAfter(picks, at)
	fixed := tableAbove(table, g.rowTable)
	row := g.rowTable.AncestorRow(g.row, g.rowTable.GenerationsBelow(fixed))
	out := []tree.RowPick{{Move: tree.SelectsRow, At: g.drawn, Row: row}}
	if fixed != table {
		out = append(out, tree.RowPick{Move: tree.DrawsRowUnder, At: g.drawn, Table: table, Down: table.GenerationsBelow(fixed)})
	}
	return append(out, picks[last+1:]...)
}

// lastRowAfter follows the picks after picks[at], which draws the name's row: steps up, or draws of
// a row under the row before. table is the table of the row they end at. last is the index of the
// last of them, or at itself where none follows.
func lastRowAfter(picks []tree.RowPick, at int) (last int, table *tree.Rows) {
	last, table = at, picks[at].Table
	for last+1 < len(picks) && picks[last+1].Move == tree.StepsUp {
		last, table = last+1, table.Parent()
	}
	if last > at {
		return last, table
	}
	for last+1 < len(picks) && picks[last+1].Move == tree.DrawsRowUnder {
		last++
	}
	return last, picks[last].Table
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
func atOrBelow(rows, above *tree.Rows) bool { return rows.GenerationsBelow(above) >= 0 }

// drawAt is the index of the pick of picks that draws a row of from at level, or -1.
func drawAt(picks []tree.RowPick, level int, from *tree.Rows) int {
	return slices.IndexFunc(picks, func(p tree.RowPick) bool {
		return p.Draws() && p.At == level && p.Table == from
	})
}

// ofGiven is of(a) under g: where g gives the row a draws, the descent starts from that row.
func (p poolCount) ofGiven(a tree.Read, g *given) poolCount {
	p = p.of(a)
	picks, ok := g.picks(a)
	if !ok {
		return p
	}
	p.descent = descentOf(picks)
	if p.descent.first.how == selected {
		p.descent.first.how = givenRow
	}
	return p
}

// memoOf is the counts that hold key's count: those of the innermost given where the count depends
// on a pick, since the node read a name a pick is given of, and the weighing's own otherwise. A
// node counted from a given row holds that row in its key, so its count is kept for every pick that
// gives the row.
func (p poolCount) memoOf(key pooled) map[pooled]Pool {
	if p.given != nil && slices.ContainsFunc(p.recorded[key], p.given.holds) {
		return p.given.memo
	}
	return p.memo
}

// jointly counts n again under each pick of the names whose reads print from one draw, where n is
// the node the weighing started from. The pool alone is n's count with each read weighed by
// itself. A node counted inside that count keeps the pool alone, since the outermost count has
// made every read of every name by then. Where the count under a pick is in doubt, n keeps the pool
// alone too: a repeat's count is in doubt under a pick that prints none of its seqs, though the
// pool alone counts the seqs of every pick.
func (p poolCount) jointly(n tree.Node, alone Pool) Pool {
	if !p.weigh || alone.Doubt != "" || len(p.inside) != 1 {
		return alone
	}
	plans := p.planPicks(n, alone.reads)
	if len(plans) == 0 {
		return alone
	}
	v := p.countUnder(n, plans)
	if v.Doubt != "" {
		return alone
	}
	v.Paths, v.Repeats, v.reads = alone.Paths, alone.Repeats, alone.reads
	return v
}

// planPicks plans the picks of the names that n's reads read. Planning and countUnder each start a
// phase of their own. So the work one spends on where clauses doesn't make the other weigh its clauses
// as bounds.
func (p poolCount) planPicks(n tree.Node, reads nameReads) []pickPlan {
	p.startPhase()
	return plansOf(reads, p.pickBudget(n, reads))
}

// countUnder is n's count under each pick of plans, in a phase of its own.
func (p poolCount) countUnder(n tree.Node, plans []pickPlan) Pool {
	p.startPhase()
	named, free := p.splitOps(n, plans)
	return p.underEach(named, plans).times(free)
}

// splitOps is n's count in two parts printed side by side: named, which counts the ops of n that
// read a name of plans or a name another such op reads, and free, the count of the other ops. No
// pick of plans changes free, so it is counted once rather than under each pick. n is a unique
// column's template, never a table's format. Where it repeats, named counts it whole.
func (p poolCount) splitOps(n tree.Node, plans []pickPlan) (named func(poolCount) Pool, free Pool) {
	ops := opsBeside(n)
	if ops == nil {
		return func(p poolCount) Pool { return p.countNode(n) }, p.one()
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
	return func(p poolCount) Pool { return p.countOps(mine) }, p.countOps(rest)
}

// opsBeside is the ops n prints side by side, or nil where n is no template or repeats.
func opsBeside(n tree.Node) []tree.Op {
	t, isTemplate := n.(*tree.Template)
	if !isTemplate || t.Repeat() != 1 {
		return nil
	}
	return t.Compiled().Ops()
}

// readsOfOps is the reads of names each of ops makes.
func (p poolCount) readsOfOps(ops []tree.Op) []nameReads {
	reads := make([]nameReads, len(ops))
	for i, o := range ops {
		reads[i] = p.countOp(o).reads
	}
	return reads
}

// pickedOps is, for each op, whether it reads one of names or a name another such op reads, where
// read holds the reads each op makes.
func pickedOps(read []nameReads, names []*tree.NameBinding) []bool {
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
	line := p.sequence(p.one())
	for _, o := range ops {
		line.add(line.next.countOp(o))
	}
	return line.all
}

// underEach counts, with count, under each pick of plans' first, and under each of the rest inside
// it.
func (p poolCount) underEach(count func(poolCount) Pool, plans []pickPlan) Pool {
	if len(plans) == 0 {
		return count(p)
	}
	outer := p.given
	var parts []oddsBucket
	for _, pick := range plans[0].picks {
		g := plans[0].given
		g.row, g.items, g.memo, g.up = pick.row, pick.items, map[pooled]Pool{}, outer
		p.given = &g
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
