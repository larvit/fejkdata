package fence

import (
	"slices"

	"github.com/larvit/fejkdata/internal/engine/tree"
)

// maxPicks bounds the picks a weighing takes as given at once, and so the times it counts a node
// again: a node is counted once for each pick of each name whose reads it weighs together.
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
// Where the reads share anything else, where the picks are more than maxPicks, and where a run
// wrote the table, every read after the first weighs as certain instead. A read weighs as certain
// too where another read of the name, before or after it, prints whole a level it passes. Weighing
// a read as certain can only raise the share its pool's likeliest values hold.
type given struct {
	b       *tree.NameBinding
	member  int
	certain []nameRead // the reads that weigh as certain whatever the pick
	count   int        // the picks the node is counted under
	// Where the items of choices are given: guide is a read that passes level, the deepest level
	// whose item is given, and items is the items given, of the choices at level and above it.
	guide nameRead
	level int
	items []tree.DrawnItem
	// Where a row is given: from is the table the name draws its row from, at the level drawn, and
	// row is the row given, of held.
	from, held *tree.Rows
	drawn, row int
	memo       map[pooled]Pool // the counts that hold under this pick and those of up
	up         *given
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

// picks is how many times a node counted under g is counted.
func (g *given) picks() int {
	n := 1
	for ; g != nil; g = g.up {
		n *= max(1, g.count)
	}
	return n
}

func (g *given) weighsCertain(read nameRead) bool {
	return g != nil && slices.ContainsFunc(g.certain, read.same)
}

// shares is how many of read's levels the pick of g covers: those read shares with g's guide, down
// to g's level.
func (g *given) shares(read nameRead) int {
	return min(g.level+1, sharedLevels(read.levels, g.guide.levels))
}

// leaves is the leaves of a that a draw may land on under g's items, with their odds. Every leaf
// stays where g gives no item a passes.
func (g *given) leaves(a tree.Read, read nameRead) ([]tree.Node, []float64) {
	if g == nil || g.from != nil || g.guide.levels == nil {
		return a.Leaves(), a.LeafOdds()
	}
	shared := g.shares(read)
	var leaves []tree.Node
	var odds []float64
	for i, items := range a.LeafItems() {
		if under(items, g.items, shared) {
			leaves, odds = append(leaves, a.Leaves()[i]), append(odds, a.LeafOdds()[i])
		}
	}
	if len(leaves) == 0 {
		return a.Leaves(), a.LeafOdds()
	}
	return leaves, odds
}

// under is whether a leaf reached through items is reached under given, of the levels before
// shared.
func under(items, given []tree.DrawnItem, shared int) bool {
	for _, item := range items {
		if item.Level < shared && !slices.Contains(given, item) {
			return false
		}
	}
	return true
}

// steps is a's steps as g's row leaves them. ok is unset where g gives no row that a draws.
func (g *given) steps(a tree.Read) (steps []tree.PathStep, ok bool) {
	if g == nil || g.from == nil {
		return nil, false
	}
	at := drawAt(a.Steps(), g.drawn, g.from)
	if at < 0 {
		return nil, false
	}
	return g.rowSteps(a.Steps(), at), true
}

// rowSteps is steps, whose step at at draws the name's row, as g's row leaves them. The steps up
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

// lastRowAfter is the table of the row that steps reach from the draw at at, by the steps up that
// follow it, or by the steps down that do, each a step down and the draw of a row under the row
// before it. last is the index of the last of those steps, at where none follows.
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
		if generations(other, rows) >= 0 {
			return rows
		}
	}
	return nil
}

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

// jointly is the count of n, which alone is with each read of a name weighed alone: counted again
// under each pick of the names whose reads print from one draw, where n is where those reads are
// weighed together. That is the node whose scope binds the name, or the node the weighing started
// from.
func (p poolCount) jointly(n tree.Node, alone Pool) Pool {
	if p.names == nil || alone.Doubt != "" {
		return alone
	}
	plans := p.plans(n)
	if len(plans) == 0 {
		return alone
	}
	outer, reads := p.given, p.names.order
	defer func() { p.weighing.given = outer }()
	v := p.underEach(n, plans)
	p.names.order = reads
	if v.Doubt == "" {
		v.Paths = alone.Paths
	}
	return v
}

// underEach counts n under each pick of plans' first, and under each of the rest inside it.
func (p poolCount) underEach(n tree.Node, plans []pickPlan) Pool {
	if len(plans) == 0 {
		p.names.order = nil
		return p.countNode(n)
	}
	outer := p.given
	var parts []oddsBucket
	for _, pick := range plans[0].picks {
		g := plans[0].given
		g.row, g.items, g.memo, g.up = pick.row, pick.items, map[pooled]Pool{}, outer
		p.weighing.given = &g
		v := p.underEach(n, plans[1:])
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
