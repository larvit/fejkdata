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

// plans is a pickPlan for each name whose reads the weighing weighs together, where the reads need
// one: see given. The names share budget, the most picks: each plan leaves the next its share of it.
func (p poolCount) plans(budget int) []pickPlan {
	var plans []pickPlan
	for _, group := range p.names.groups() {
		if plan, needed := p.plan(group, budget); needed {
			plans = append(plans, plan)
			budget /= len(plan.picks)
		}
	}
	return plans
}

// pickBudget is the most picks n is counted under: maxPicks, or fewer where weighing the where
// clauses counted again under each pick would take more than maxClauseWork.
func (p poolCount) pickBudget(n tree.Node) int {
	reads := p.names.order
	defer func() { p.names.order = reads }()
	work := 0
	for _, read := range p.readsUnderPicks(n) {
		work += read.clauseWork
	}
	return min(maxPicks, max(1, maxClauseWork/max(1, work)))
}

// readsUnderPicks is the reads of names that n makes in what splitOps counts under each pick of the
// names that a plan may weigh together: those that two reads or more read, one of which prints.
func (p poolCount) readsUnderPicks(n tree.Node) []nameRead {
	if !slices.ContainsFunc(p.names.order, func(read nameRead) bool { return read.inClause }) {
		return nil
	}
	ops := opsBeside(n)
	if ops == nil {
		return p.names.order
	}
	var names []*tree.NameBinding
	for _, group := range p.names.groups() {
		if !allInClauses(group) {
			names = append(names, group[0].b)
		}
	}
	read := p.readsOfOps(ops)
	var under []nameRead
	for i, picked := range pickedOps(read, names) {
		if picked {
			under = append(under, read[i]...)
		}
	}
	return under
}

func allInClauses(group []nameRead) bool {
	return !slices.ContainsFunc(group, func(read nameRead) bool { return !read.inClause })
}

// groups is the reads made so far, grouped by the name, or the member of a unique draw, they read:
// each group of two reads or more. It leaves out a name that binds a filtered draw, which
// countFiltered weighs.
func (r *namesRead) groups() [][]nameRead {
	var groups [][]nameRead
	for _, read := range r.order {
		if read.b.Values() == nil {
			groups = grouped(groups, read)
		}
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
// where each read is weighed as it should be alone. Where no pick can be given for the reads that
// where clauses make, the reads that print are weighed together without them, and each clause weighs
// as a bound under the pick.
func (p poolCount) plan(group []nameRead, budget int) (plan pickPlan, needed bool) {
	printing := slices.DeleteFunc(slices.Clone(group), func(read nameRead) bool { return read.inClause })
	switch {
	case len(printing) == 0:
		return pickPlan{}, false
	case len(printing) < len(group):
		if plan, needed := p.planOf(group, budget); needed && len(plan.picks) > 1 {
			return plan, true
		}
		return p.planOf(printing, budget)
	}
	return p.planOf(group, budget)
}

// planOf is plan for group whether its reads print or not.
func (p poolCount) planOf(group []nameRead, budget int) (plan pickPlan, needed bool) {
	g := newGiven(group[0], printedWhole(group))
	rest := slices.DeleteFunc(slices.Clone(group), g.weighsCertain)
	one := []pick{{odds: 1}}
	guide, level, exact := lastShared(rest)
	if guide.levels == nil || sharesOnlyASelectedRow(guide, level) && !drawTogether(rest, -1) {
		return pickPlan{g, one}, len(g.certain) > 0
	}
	g.guide, g.level = guide, level
	if picks := p.picksOf(&g, rest, exact, budget); picks != nil {
		return pickPlan{g, picks}, true
	}
	return pickPlan{newGiven(group[0], group[1:]), one}, true
}

// sharesOnlyASelectedRow is whether the steps of guide down to level select a row and draw none.
// Reads that share no more than those steps share no draw at a level both pass, so each is weighed
// as it should be alone, unless two of them drawTogether a row under the selected one.
func sharesOnlyASelectedRow(guide nameRead, level int) bool {
	shares := func(kind tree.StepKind) bool {
		return slices.ContainsFunc(guide.a.Steps(), func(s tree.PathStep) bool { return s.Kind == kind && s.At <= level })
	}
	return shares(tree.StepSelect) && !shares(tree.StepDraw)
}

// printedWhole is the reads of group that pass the level another read of group lands on, where
// that read prints and keeps a draw they take below it.
func printedWhole(group []nameRead) []nameRead {
	var passing []nameRead
	for _, read := range group {
		if slices.ContainsFunc(group, func(whole nameRead) bool {
			return !whole.inClause && sharedLevels(whole.levels, read.levels) == len(whole.levels) && whole.keeps(read)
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
	shared := -1
	eachParting(reads, func(earlier nameRead, n int) {
		if n > shared {
			guide, shared = earlier, n
		}
	})
	if shared < 0 {
		return nameRead{}, 0, true
	}
	exact = true
	eachParting(reads, func(earlier nameRead, n int) {
		exact = exact && sharedLevels(earlier.levels, guide.levels) >= n
	})
	return guide, shared - 1, exact
}

// eachParting calls visit for each two of reads where the later isn't weighed as certain beside the
// earlier, with the earlier and how many levels the two share. It keeps no list of them, since a
// name of many fields has a pair for each two of its reads.
func eachParting(reads []nameRead, visit func(earlier nameRead, shared int)) {
	for j, later := range reads {
		for _, earlier := range reads[:j] {
			if later.sharesPick(earlier) {
				visit(earlier, sharedLevels(later.levels, earlier.levels))
			}
		}
	}
}

// picksOf is the picks that reads, the reads g doesn't weigh as certain, are counted under: the
// rows of the deepest table they draw down to from the name's row, or the items of the choices they
// pass down to g's level. It sets g's table where the picks are rows, and is nil where the load
// takes no pick as given. The counts under the items are added as those of values that differ from
// item to item, so a read that prints must pass every level given.
func (p poolCount) picksOf(g *given, reads []nameRead, exact bool, budget int) []pick {
	if steps := nameDraw(reads); steps != nil {
		draw := steps[len(steps)-1]
		g.from, g.drawn = draw.From, draw.At
		return p.rowPicks(g, reads, descentOf(steps), budget)
	}
	if !exact || slices.ContainsFunc(reads, func(read nameRead) bool { return read.a.LeafItems() == nil || deepest(read.a, tree.StepDraw) >= 0 }) {
		return nil
	}
	if !slices.ContainsFunc(reads, func(read nameRead) bool { return !read.inClause && g.shares(read) == g.level+1 }) {
		return nil
	}
	return itemPicks(g, budget)
}

// nameDraw is the steps of a read of reads down to the draw of the name's row, or nil where the
// name draws no row. A read of the name whole takes no step, so another read gives the draw.
func nameDraw(reads []nameRead) []tree.PathStep {
	for _, read := range reads {
		steps, bound := read.a.Steps(), read.a.Bound()
		if at := slices.IndexFunc(steps, func(s tree.PathStep) bool {
			return s.Kind == tree.StepDraw && s.At == bound && s.From != nil
		}); at >= 0 {
			return steps[:at+1]
		}
	}
	return nil
}

// rowPicks is a pick for each row of g.held a draw can pick, by the odds a draw down d, the name's
// draw of its row, picks it or a row under it. It sets g.held, and is nil where the load takes no
// row as given: where two of reads drawTogether past the name's row, where no table's row leaves
// the reads nothing to share, where a run wrote the name's table, where the counts under the rows
// don't add up, and where the rows are more than budget.
func (p poolCount) rowPicks(g *given, reads []nameRead, d descent, budget int) []pick {
	if drawTogether(reads, g.drawn) {
		return nil
	}
	g.held = g.tableHeld(reads)
	if g.held == nil || g.from.Owner().RunWrote() || !g.addsUp(reads, d) {
		return nil
	}
	weights, bounds := g.heldWeights(d)
	if bounds {
		return nil
	}
	return weightedPicks(weights, budget)
}

// addsUp is whether the counts of reads under each row of g.held add up to what a draw prints,
// where d is how the name draws its row. The counts are added as those of values that differ from
// row to row. That holds where one of reads prints from the held row or a row under it, and not
// where every read steps above it, since two rows under one parent row then print the same values.
// Where g.held is above the name's table, a read of the name's row is counted as a row drawn under
// the held row by the weights of the name's table. That holds where the name draws its row so, and
// not where the name binds the parent row of a drawn row, which a draw picks by the weights of the
// rows under it.
func (g *given) addsUp(reads []nameRead, d descent) bool {
	redrawn := !atOrBelow(g.held, g.from) && d.up == 0 && d.first.how != drawnWhole
	if redrawn && slices.ContainsFunc(reads, g.readsNamesRow) {
		return false
	}
	return slices.ContainsFunc(reads, func(read nameRead) bool { return !read.inClause && g.printsUnderHeld(read) })
}

// readsNamesRow is whether read prints from the name's row or draws down from it, rather than step
// up from it first.
func (g *given) readsNamesRow(read nameRead) bool {
	table, _ := g.rowAfter(read)
	return atOrBelow(table, g.from)
}

// printsUnderHeld is whether read prints from g.held's row or a row under it: its steps reach that
// row, or draw down from it, and never step above it afterwards.
func (g *given) printsUnderHeld(read nameRead) bool {
	table, rest := g.rowAfter(read)
	depth := generations(table, g.held)
	for _, s := range rest {
		switch {
		case depth < 0:
			return false
		case s.Kind == tree.StepParent:
			depth--
		case s.Kind == tree.StepChild:
			depth += s.Down
		}
	}
	return depth >= 0
}

// rowAfter is the table of the row lastRowAfter gives for read past the name's draw, and the steps
// read takes after it.
func (g *given) rowAfter(read nameRead) (table *tree.Rows, rest []tree.PathStep) {
	steps := g.stepsOf(read.a)
	last, table := lastRowAfter(steps, drawAt(steps, g.drawn, g.from))
	return table, steps[last+1:]
}

// tableHeld is the table whose row g gives. Two reads that draw down from the name's row print from
// one row of each table both pass, so it is the lowest table that two such reads both pass, save a
// read that weighs as certain beside an earlier one. Where no two do, it is the table of the first
// row every read prints from: the parent table of the name's where a read steps up to the parent
// row, and the name's otherwise. It is nil where the tables that two reads both pass aren't on one
// line.
func (g *given) tableHeld(reads []nameRead) *tree.Rows {
	var down []*tree.Rows
	held := g.from
	for i, read := range reads {
		steps := g.stepsOf(read.a)
		last, table := lastRowAfter(steps, drawAt(steps, g.drawn, g.from))
		switch {
		case steps[last].Kind == tree.StepParent:
			held = table
		case !slices.ContainsFunc(reads[:i], func(earlier nameRead) bool { return !read.sharesPick(earlier) }):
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
			case lowest == nil || atOrBelow(shared, lowest):
				lowest = shared
			case !atOrBelow(lowest, shared):
				return nil
			}
		}
	}
	return lowest
}

// heldWeights is the odds a draw picks each row of g.held, or a row under it, where d is how the
// name draws its row.
func (g *given) heldWeights(d descent) (weights []float64, bounds bool) {
	if atOrBelow(g.held, g.from) {
		return lineWeights(g.held, descent{up: d.up + generations(g.held, g.from), first: d.first})
	}
	under, bounds := lineWeights(g.from, d)
	ups := generations(g.from, g.held)
	weights = make([]float64, g.held.Len())
	for row, w := range under {
		weights[ancestorRow(g.from, row, ups)] += w
	}
	return weights, bounds
}

// chain is the rows a read draws by steps down that follow one another, each row under the one
// before: at is the level of the row the first step starts from, low the table of the last row, and
// down the generations from that first row's table to low. A step down may pass a table, and it
// then draws a row of that table too.
type chain struct {
	at, down int
	low      *tree.Rows
}

// chains is the chains read draws past its name's row. A step down that follows a step up starts a
// chain, as the first step down does: a draw then draws afresh under the row stepped up to. The
// steps before the level the name holds bind the name, and every read of the name shares those.
func chains(read nameRead) []chain {
	var out []chain
	fresh := true
	binds := func(s tree.PathStep) bool { return s.At < read.a.Bound() }
	for _, s := range slices.DeleteFunc(slices.Clone(read.a.Steps()), binds) {
		switch s.Kind {
		case tree.StepParent:
			fresh = true
		case tree.StepChild:
			if fresh {
				out = append(out, chain{at: s.At})
			}
			fresh = false
			out[len(out)-1].down += s.Down
		case tree.StepDraw:
			if !fresh {
				out[len(out)-1].low = s.From
			}
		}
	}
	return out
}

// meets is whether c and other, chains of two reads that share the level c starts at, draw a row
// of one table. A pick keeps one row of each table for the chains that start at one level, so the
// two reads then print from one row, or from rows under it.
func (c chain) meets(other chain) bool {
	shared := generations(c.low, tableAbove(c.low, other.low))
	return c.at == other.at && shared >= 0 && shared < c.down
}

// drawTogether is whether two of reads print from one row, or from rows under one row, that a
// chain draws from a level past past, save a read that weighs as certain beside the earlier one.
// No row of the name's table fixes such a row where its chain follows a step up, and the row a
// selector gives a name fixes no row under it.
func drawTogether(reads []nameRead, past int) bool {
	for j, later := range reads {
		for _, earlier := range reads[:j] {
			if !later.within(earlier) && sharesAChain(later, earlier, past) {
				return true
			}
		}
	}
	return false
}

// sharesAChain is whether a chain of read meets one of other at a level past past that both reads
// pass.
func sharesAChain(read, other nameRead, past int) bool {
	shared := sharedLevels(read.levels, other.levels)
	theirs := chains(other)
	for _, c := range chains(read) {
		if c.at > past && c.at < shared && slices.ContainsFunc(theirs, c.meets) {
			return true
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
	places := map[string]int{}
	for _, leaf := range drawnLeaves(g.guide.a, g.level+1) {
		if leaf.odds <= 0 {
			continue
		}
		down := above(leaf.items, g.level+1)
		key := itemsKey(down)
		at, seen := places[key]
		if !seen {
			if len(picks) == budget {
				return nil
			}
			at, picks = len(picks), append(picks, pick{items: down})
			places[key] = at
		}
		picks[at].odds += leaf.odds
	}
	return picks
}
