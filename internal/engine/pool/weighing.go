package pool

import (
	"slices"

	"github.com/larvit/fejkdata/internal/engine/tree"
)

// weighing is what the reads of one count share: the count of each node counted so far, the nodes
// the count is inside, and the budgets left. One count makes one weighing, and each poolCount of
// that count points to it. What differs from read to read is in the poolCount instead: the reads of
// names made before it, and the picks it is counted under.
//
// A node's count is kept once and read many times, so it may not depend on which read reached the
// node first. countAlone therefore counts the node as though no name were read before it, and
// records the reads of names that count made. recall, at each read of the node, the first included,
// weighs the kept count against the names read before this read, and returns it with the recorded
// reads, which the reads after it are then weighed against.
type weighing struct {
	memo   map[pooled]Pool
	inside map[tree.Node]bool // the nodes the count is inside, since a category may reference itself
	weigh  bool               // set where the count also weighs each path by the odds a draw takes it
	// lengths bounds the lengths a where clause reads; nil where the count doesn't weigh.
	lengths LengthBounds
	// recorded is the reads of names each node's count made, save those of names the node's own
	// scope binds, which each render of the node draws afresh.
	recorded map[pooled]nameReads
	// fixed is the table whose row the run fixes before each draw, nil for none, and readFixed is
	// set once the count reads that row; see WeighUnderRow.
	fixed     *tree.Table
	readFixed bool
	// children is the rows of a table under each row of its parent table, for each table a count
	// read from a given row.
	children map[*tree.Rows][][]int
	// clauseWork is the work that where clauses may still take in this phase of the count.
	clauseWork workBudget
	// listWork is the work of listing texts that may still be done in this phase of the count.
	listWork workBudget
}

func (w *weighing) startPhase() {
	w.clauseWork.left, w.listWork.left = maxClauseWork, maxListWork
}

// countAlone counts key's node n as though no name were read before it, and keeps the count, and the
// reads of names it made, for each read of n.
func (p poolCount) countAlone(key pooled, n tree.Node) Pool {
	p.names = nil
	p.inside[n] = true
	v := p.jointly(n, p.countNode(n))
	delete(p.inside, n)
	if kept := v.reads.outside(ownScope(n)); len(kept) > 0 {
		p.recorded[key] = kept
	}
	p.memoOf(key)[key] = v
	return v
}

// recall is v, the pool of key's node counted alone, as this read of the node weighs it: certain
// where a read made before weighs one of the node's reads as certain, or read another member of
// its unique draw. Weighing the node as certain can only raise the share its pool's likeliest
// values hold. A pool whose odds hold no bucket keeps them: either a {seq()} makes each value it
// prints new, whatever the reads before it printed, or the load can't count it.
func (p poolCount) recall(key pooled, v Pool) Pool {
	v.reads = p.recorded[key]
	if len(v.odds.buckets) > 0 && slices.ContainsFunc(v.reads, p.readBefore) {
		v = v.asCertain()
	}
	return v
}

func (p poolCount) readBefore(read nameRead) bool {
	return p.names.covers(read) || p.names.readsAnotherMember(read) || p.besideClause(read)
}

// weighsCertain is whether read, a read that prints, weighs as certain beside the reads made
// before it, or under the pick given of its name.
func (p poolCount) weighsCertain(read nameRead) bool {
	return p.given.of(read).weighsCertain(read) || p.names.covers(read) || p.besideClause(read)
}

// besideClause is whether read and a read made before are of one name, and a where clause makes one
// of the two. The clause that reads a name first weighs its texts by the odds of what the name
// prints, so what depends on the name after it weighs as certain. Under a pick given of the name,
// the clause weighs its texts for that pick, or as a bound, so the reads after it don't have to
// weigh as certain.
func (p poolCount) besideClause(read nameRead) bool {
	return p.given.of(read) == nil && slices.ContainsFunc(p.names, func(earlier nameRead) bool {
		return earlier.b == read.b && (earlier.inClause || read.inClause)
	})
}

func ownScope(n tree.Node) *tree.NameScope {
	if t, isTemplate := n.(*tree.Template); isTemplate {
		return t.OwnScope()
	}
	return nil
}
