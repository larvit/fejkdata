package fence

import (
	"slices"

	"github.com/larvit/fejkdata/internal/engine/tree"
)

// pickPlan is how a node's count weighs the reads of one name together: a given without its pick,
// and each pick the node is counted under.
type pickPlan struct {
	given given
	picks []pick
}

// pick is one pick of a name: a row, or the items of the choices down to a level, and the odds a
// draw makes it.
type pick struct {
	row   int
	items []tree.DrawnItem
	odds  float64
}

// plans is a pickPlan for each name whose reads the count of n weighs together, where the reads
// need one: see given.
func (p poolCount) plans(n tree.Node) []pickPlan {
	var plans []pickPlan
	budget := maxPicks / p.given.picks()
	for _, group := range p.names.groups(ownScope(n), len(p.inside) == 1, p.given) {
		if plan, needed := p.plan(group, budget); needed {
			plans = append(plans, plan)
			budget /= len(plan.picks)
		}
	}
	return plans
}

// groups is the reads made so far, grouped by the name, or the member of a unique draw, they read:
// each group of two reads or more of a name that own binds, or of any name where all is set. It
// leaves out a name that binds a filtered draw, which countFiltered weighs, and one that outer
// already holds.
func (r *namesRead) groups(own *tree.NameScope, all bool, outer *given) [][]nameRead {
	var groups [][]nameRead
	for _, read := range r.order {
		if !all && read.b.Scope() != own || read.b.Values() != nil || outer.holds(read) {
			continue
		}
		groups = grouped(groups, read)
	}
	return slices.DeleteFunc(groups, func(g []nameRead) bool { return len(g) < 2 })
}

// grouped is groups with read added to the group of its name and member, a new one where it is
// their first read.
func grouped(groups [][]nameRead, read nameRead) [][]nameRead {
	at := slices.IndexFunc(groups, func(g []nameRead) bool { return g[0].b == read.b && g[0].member == read.member })
	if at < 0 {
		return append(groups, []nameRead{read})
	}
	groups[at] = append(groups[at], read)
	return groups
}

// plan is the pickPlan of group, the reads of one name in the order they were made. needed is unset
// where each read is weighed as it should be alone.
func (p poolCount) plan(group []nameRead, budget int) (plan pickPlan, needed bool) {
	g := given{b: group[0].b, member: group[0].member, certain: printedWhole(group), count: 1}
	rest := slices.DeleteFunc(slices.Clone(group), g.weighsCertain)
	one := []pick{{odds: 1}}
	guide, level, exact := lastShared(rest)
	if guide.levels == nil {
		return pickPlan{g, one}, len(g.certain) > 0
	}
	g.guide, g.level = guide, level
	if picks := p.picksOf(&g, rest, exact, budget); picks != nil {
		g.count = len(picks)
		return pickPlan{g, picks}, len(picks) > 1 || len(g.certain) > 0
	}
	return pickPlan{given{b: g.b, member: g.member, certain: group[1:], count: 1}, one}, true
}

// printedWhole is the reads of group that pass a level another read of group prints whole.
func printedWhole(group []nameRead) []nameRead {
	var passing []nameRead
	for _, read := range group {
		if slices.ContainsFunc(group, func(whole nameRead) bool {
			return len(whole.levels) < len(read.levels) && sharedLevels(whole.levels, read.levels) == len(whole.levels)
		}) {
			passing = append(passing, read)
		}
	}
	return passing
}

// lastShared is the deepest level that two of reads share where the later isn't weighed as certain
// beside the earlier, and guide the earlier of those two. guide holds no levels where no two
// reads share one so. exact is set where the pick of that level, with the picks above it, is all
// that any such two reads share: no two share a level that guide doesn't pass.
func lastShared(reads []nameRead) (guide nameRead, level int, exact bool) {
	type parting struct {
		read   nameRead
		shared int
	}
	var partings []parting
	for j, later := range reads {
		for _, earlier := range reads[:j] {
			if shared := sharedLevels(later.levels, earlier.levels); shared > 0 && !later.within(earlier) {
				partings = append(partings, parting{earlier, shared})
			}
		}
	}
	if len(partings) == 0 {
		return nameRead{}, 0, true
	}
	last := slices.MaxFunc(partings, func(a, b parting) int { return a.shared - b.shared })
	exact = !slices.ContainsFunc(partings, func(pt parting) bool {
		return sharedLevels(pt.read.levels, last.read.levels) < pt.shared
	})
	return last.read, last.shared - 1, exact
}

// picksOf is the picks that reads, the reads g doesn't weigh as certain, are counted under: the
// rows of the deepest table they draw down to from the name's row, or the items of the choices they
// pass down to g's level. It sets g's table where the picks are rows, and is nil where the load
// takes no pick as given.
func (p poolCount) picksOf(g *given, reads []nameRead, exact bool, budget int) []pick {
	steps := g.guide.a.Steps()
	at := slices.IndexFunc(steps, func(s tree.PathStep) bool {
		return s.Kind == tree.StepDraw && s.At == g.guide.a.Bound() && s.From != nil
	})
	if at >= 0 {
		g.from, g.drawn = steps[at].From, steps[at].At
		return p.rowPicks(g, reads, descentOf(steps[:at+1]), budget)
	}
	if !exact || slices.ContainsFunc(reads, func(read nameRead) bool { return read.a.LeafItems() == nil || picksARow(read.a, g.level) }) {
		return nil
	}
	return itemPicks(g, budget)
}

// picksARow is whether a picks a row at level or above it.
func picksARow(a tree.Read, level int) bool {
	return slices.ContainsFunc(a.Steps(), func(s tree.PathStep) bool {
		return s.At <= level && (s.Kind == tree.StepDraw || s.Kind == tree.StepSelect || s.Kind == tree.StepParent)
	})
}

// rowPicks is a pick for each row of g.held a draw can pick, by the odds a draw down d, the name's
// draw of its row, picks it or a row under it. It sets g.held, and is nil where no table's row
// leaves the reads nothing to share, where a run wrote or fixes a table, and where the rows are
// more than budget.
func (p poolCount) rowPicks(g *given, reads []nameRead, d descent, budget int) []pick {
	if !allOf(reads, g.followsRow) || redrawTogether(reads, g.drawn+1) {
		return nil
	}
	g.held = g.tableHeld(reads)
	if g.held == nil || p.fixesOrWrote(g.held) || p.fixesOrWrote(g.from) {
		return nil
	}
	weights, bounds := g.heldWeights(d)
	if bounds {
		return nil
	}
	return weightedPicks(weights, budget)
}

// fixesOrWrote is whether a run wrote rows' table, or the count holds one row of it fixed.
func (p poolCount) fixesOrWrote(rows *tree.Rows) bool {
	return rows.Owner().RunWrote() || rows.Owner() == p.fixed
}

func allOf(reads []nameRead, holds func(nameRead) bool) bool {
	return !slices.ContainsFunc(reads, func(read nameRead) bool { return !holds(read) })
}

// followsRow is whether a row given of the name's table, or of one above or below it, leaves read
// only draws of its own: read lands on one leaf, draws the name's row, and after the steps up or
// down from it picks no row before another step up.
func (g *given) followsRow(read nameRead) bool {
	steps := read.a.Steps()
	at := drawAt(steps, g.drawn, g.from)
	if len(read.a.Leaves()) != 1 || at < 0 {
		return false
	}
	last, table := lastRowAfter(steps, at)
	next := firstPickAfter(steps, last)
	return table != nil && next != tree.StepSelect && (next != tree.StepDraw || last > at && steps[last].Kind == tree.StepParent)
}

// tableHeld is the table whose row g gives. Two reads that draw down from the name's row print from
// one row of each table both pass, so it is the lowest table that two such reads both pass, save a
// read that weighs as certain beside an earlier one. Where no two do, it is the table of the first
// row every read prints from: the name's, or the lowest one that a read steps up to. It is nil
// where the tables that two reads both pass aren't on one line.
func (g *given) tableHeld(reads []nameRead) *tree.Rows {
	var down []*tree.Rows
	held, lowest := g.from, true
	for i, read := range reads {
		steps := read.a.Steps()
		last, table := lastRowAfter(steps, drawAt(steps, g.drawn, g.from))
		switch {
		case steps[last].Kind == tree.StepParent:
			if lowest || generations(held, table) < 0 {
				held, lowest = table, false
			}
		case !slices.ContainsFunc(reads[:i], read.within):
			down = append(down, table)
		}
	}
	if len(down) < 2 {
		return held
	}
	return lowestShared(down)
}

// lowestShared is the lowest table that two of tables are both at or under, or nil where the tables
// that two of them are both under aren't on one line.
func lowestShared(tables []*tree.Rows) *tree.Rows {
	var lowest *tree.Rows
	for j, later := range tables {
		for _, earlier := range tables[:j] {
			shared := tableAbove(later, earlier)
			switch {
			case lowest == nil || generations(shared, lowest) >= 0:
				lowest = shared
			case generations(lowest, shared) < 0:
				return nil
			}
		}
	}
	return lowest
}

// heldWeights is the odds a draw picks each row of g.held, or a row under it, where d is how the
// name draws its row.
func (g *given) heldWeights(d descent) (weights []float64, bounds bool) {
	if down := generations(g.held, g.from); down >= 0 {
		return lineWeights(g.held, descent{up: d.up + down, first: d.first})
	}
	under, bounds := lineWeights(g.from, d)
	ups := generations(g.from, g.held)
	weights = make([]float64, g.held.Len())
	for row, w := range under {
		weights[ancestorRow(g.from, row, ups)] += w
	}
	return weights, bounds
}

// firstPickAfter is the kind of the first step after at that picks a row, or 0 where none does.
func firstPickAfter(steps []tree.PathStep, at int) tree.StepKind {
	for _, s := range steps[at+1:] {
		switch s.Kind {
		case tree.StepDraw, tree.StepSelect, tree.StepParent:
			return s.Kind
		}
	}
	return 0
}

// redrawTogether is whether two of reads that draw a row after a step up to a parent row share
// more than shared levels. A step down after a step up is drawn once for each level, so two such
// reads may print from one draw that the name's row doesn't fix.
func redrawTogether(reads []nameRead, shared int) bool {
	redraws := func(read nameRead) bool { return read.up >= 0 && read.draws > read.up }
	for j, later := range reads {
		for _, earlier := range reads[:j] {
			if redraws(later) && redraws(earlier) && sharedLevels(later.levels, earlier.levels) > shared {
				return true
			}
		}
	}
	return false
}

// weightedPicks is a pick for each row whose weight is above 0, with its share of the weights, or
// nil where they are more than budget.
func weightedPicks(weights []float64, budget int) []pick {
	total := 0.0
	for _, w := range weights {
		total += w
	}
	var picks []pick
	for row, w := range weights {
		if w <= 0 {
			continue
		}
		if len(picks) == budget {
			return nil
		}
		picks = append(picks, pick{row: row, odds: w / total})
	}
	return picks
}

// itemPicks is a pick for each way a draw picks the items of the choices g's guide passes down to
// g's level, by the odds of the guide's leaves under it, or nil where they are more than budget.
func itemPicks(g *given, budget int) []pick {
	var picks []pick
	a := g.guide.a
	for i, items := range a.LeafItems() {
		down := slices.DeleteFunc(slices.Clone(items), func(item tree.DrawnItem) bool { return item.Level > g.level })
		at := slices.IndexFunc(picks, func(k pick) bool { return slices.Equal(k.items, down) })
		if at < 0 {
			at, picks = len(picks), append(picks, pick{items: down})
		}
		picks[at].odds += a.LeafOdds()[i]
	}
	picks = slices.DeleteFunc(picks, func(k pick) bool { return k.odds <= 0 })
	if len(picks) > budget {
		return nil
	}
	return picks
}
