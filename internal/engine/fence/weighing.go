package fence

import (
	"slices"

	"github.com/larvit/fejkdata/internal/engine/tree"
)

// weighing is what the reads of one count share: the count of each node counted so far, the nodes
// the count is inside, and, where it weighs, the reads of names made so far. One count makes one
// weighing, and each poolCount of that count points to it.
//
// A node's count is kept once and read many times, so it may not depend on which read reached the
// node first. Three steps, in this order, keep it so:
//  1. startAlone sets the reads of names aside, so the node is counted as though no name were read
//     before it.
//  2. keepAlone keeps that count, records the reads of names the count made, and puts back the
//     reads set aside.
//  3. recall, at each read of the node, the first included, weighs the kept count against the names
//     read before this read, and adds the node's recorded reads to them.
//
// So the names read grow in the order a render reads them, whichever read counted the node.
type weighing struct {
	memo   map[pooled]Pool
	inside map[tree.Node]bool // the nodes the count is inside, since a category may reference itself
	weigh  bool               // set where the count also weighs each path by the odds a draw takes it
	names  *namesRead         // the reads of names made so far; nil where the count doesn't weigh
}

// startAlone starts the count of n from no reads of names. It returns the reads made before, which
// keepAlone puts back.
func (w *weighing) startAlone(n tree.Node) []nameRead {
	w.inside[n] = true
	return w.names.isolate()
}

// keepAlone ends the count of key's node n, which startAlone started, and keeps v, the count, for
// each read of n.
func (w *weighing) keepAlone(key pooled, n tree.Node, v Pool, before []nameRead) {
	w.names.close(key, n, before)
	delete(w.inside, n)
	w.memo[key] = v
}

// recall is v, the pool of key's node counted alone, as this read of the node weighs it.
func (w *weighing) recall(key pooled, v Pool) Pool { return w.names.recall(key, v) }

// isolate starts the count of a node from no reads, so that the count holds wherever the node is
// read. It returns the reads made before, which close puts back.
func (r *namesRead) isolate() []nameRead {
	if r == nil {
		return nil
	}
	before := r.order
	r.order = nil
	return before
}

// close ends the count of key's node n, which isolate started. It records the reads the count
// made, save those of names n's own scope binds, and puts back the reads made before.
func (r *namesRead) close(key pooled, n tree.Node, before []nameRead) {
	if r == nil {
		return
	}
	own := ownScope(n)
	kept := slices.DeleteFunc(r.order, func(read nameRead) bool { return own != nil && read.b.Scope() == own })
	if len(kept) > 0 {
		r.recorded[key] = kept
	}
	r.order = before
}

// recall is v, the pool of key's node counted alone, as this read of the node weighs it: certain
// where a read made before weighs one of the node's reads as certain, or read another member of
// its unique draw. Weighing the node as certain can only raise the share its pool's likeliest
// values hold. A pool whose odds hold no bucket keeps them: either a {seq()} makes each value it
// prints new, whatever the reads before it printed, or the load can't count it. recall then adds
// the node's reads to those made.
func (r *namesRead) recall(key pooled, v Pool) Pool {
	if r == nil {
		return v
	}
	reads := r.recorded[key]
	if len(v.odds.buckets) > 0 && slices.ContainsFunc(reads, r.readBefore) {
		v.odds = certain
	}
	for _, read := range reads {
		r.add(read)
	}
	return v
}
