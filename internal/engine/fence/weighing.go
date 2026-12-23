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
	// fixed is the table whose row the run fixes before each draw, nil for none, and readFixed is
	// set once the count reads that row; see WeighUnderRow.
	fixed     *tree.Table
	readFixed bool
	// given is the picks of names the count takes as given, innermost first; nil for none.
	given *given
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
	w.memoOf(key)[key] = v
}

// recall is v, the pool of key's node counted alone, as this read of the node weighs it: certain
// where a read made before weighs one of the node's reads as certain, or read another member of
// its unique draw. Weighing the node as certain can only raise the share its pool's likeliest
// values hold. A pool whose odds hold no bucket keeps them: either a {seq()} makes each value it
// prints new, whatever the reads before it printed, or the load can't count it. recall then adds
// the node's reads to those made.
func (w *weighing) recall(key pooled, v Pool) Pool {
	if w.names == nil {
		return v
	}
	reads := w.names.recorded[key]
	if len(v.odds.buckets) > 0 && slices.ContainsFunc(reads, w.readBefore) {
		v = v.asCertain()
	}
	w.names.addAll(reads)
	return v
}

func (w *weighing) readBefore(read nameRead) bool {
	return w.names.covers(read) || w.names.others(read) > 0 || w.besideClause(read)
}

// weighsCertain is whether read, a read that prints, weighs as certain beside the reads made
// before it, or under the pick given of its name.
func (w *weighing) weighsCertain(read nameRead) bool {
	return w.given.of(read).weighsCertain(read) || w.names.covers(read) || w.besideClause(read)
}

// besideClause is whether read and a read made before are of one name, and a where clause makes one
// of the two. The clause that reads a name first weighs its texts by the odds of what the name
// prints, so what depends on the name after it weighs as certain. Under a pick given of the name,
// the clause weighs its texts for that pick, or as a bound, so the reads after it don't have to
// weigh as certain.
func (w *weighing) besideClause(read nameRead) bool {
	return w.names != nil && w.given.of(read) == nil && slices.ContainsFunc(w.names.order, func(earlier nameRead) bool {
		return earlier.b == read.b && (earlier.inClause || read.inClause)
	})
}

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

// namesRead is the reads of names a weighing has made on its way to the node it weighs. A name
// keeps its pick, so a later read of it may print what an earlier read printed. A count that
// doesn't weigh anything holds a nil namesRead, which every method leaves as it is.
type namesRead struct {
	order []nameRead
	// recorded is the reads each node's count made, save those of names the node's own scope binds,
	// which each render of the node draws afresh
	recorded map[pooled][]nameRead
}

// nameRead is a read of a name's pick, or of one member of a unique draw. levels is the levels of
// the pick it passes. draws is the deepest of them where it draws, or len(levels) where its leaf
// renders a draw below them all; up is the deepest where it steps up to a parent row. Each is -1
// where the read does neither. inClause is whether a where clause makes the read; any other read
// prints. clauseWork is the work of weighing that clause in one case, or of listing the read's texts
// where that is more. It is added up for the clauses that make the same read, maxClauseWork at most.
type nameRead struct {
	a          tree.Read
	b          *tree.NameBinding
	member     int
	levels     []tree.PickKey
	draws, up  int
	inClause   bool
	clauseWork int
}

func newNameRead(a tree.Read) nameRead {
	draws := deepest(a, tree.StepDraw)
	if slices.ContainsFunc(a.Leaves(), rendersADraw) {
		draws = len(a.Levels())
	}
	return nameRead{a: a, b: a.Named(), member: a.Member(), levels: a.Levels(), draws: draws, up: deepest(a, tree.StepParent)}
}

// deepest is the deepest of a's levels where a takes a step of kind, or -1 where it takes none.
func deepest(a tree.Read, kind tree.StepKind) int {
	at := -1
	for _, s := range a.Steps() {
		if s.Kind == kind {
			at = max(at, s.At)
		}
	}
	return at
}

// rendersADraw is whether rendering n may draw. A table's row and its cells weigh as what the row
// holds.
func rendersADraw(n tree.Node) bool {
	switch n.(type) {
	case *tree.TableRow, *tree.TableColumn:
		return false
	}
	return true
}

// within is whether read weighs as certain beside earlier, an earlier read of its name and member.
// A pick keeps one draw per level, so two reads print from the draws of the levels they share. read
// weighs as certain where earlier lands where read does, or lands on a level read passes and keeps
// a draw read takes below it. A read that lands on a table's row or cell weighs as certain too
// where it draws only at levels both pass, and earlier read on from the last of them rather than
// step up from it to a parent row: earlier then printed a value of the row read prints from. A
// read whose leaf renders a draw is never certain so, since it draws below the levels it passes.
// Weighing read as certain can only raise the share its pool's likeliest values hold. Any other
// read is weighed together with the earlier reads, as WeighPool's doc says.
func (read nameRead) within(earlier nameRead) bool {
	shared := sharedLevels(read.levels, earlier.levels)
	printsWithin := shared == len(earlier.levels) && (shared == len(read.levels) || earlier.keeps(read))
	readsOn := read.draws < shared && earlier.up < shared-1
	return printsWithin || readsOn
}

// sharesPick is whether read has to be weighed together with earlier, an earlier read of its name
// and member: where neither prints for the other. A read that a where clause makes doesn't
// print anything.
func (read nameRead) sharesPick(earlier nameRead) bool {
	return read.inClause || earlier.inClause || !read.within(earlier)
}

// keeps is whether the pick keeps, where whole lands, a draw that read takes below that level, so
// that whole prints it. whole lands on a level read passes. The pick keeps a draw of a template's
// read only where a read of the name addresses it, so a field the whole read's format doesn't
// print is kept apart.
func (whole nameRead) keeps(read nameRead) bool {
	return read.b.Slots().Keeps(whole.a.LeafSlot(), read.a.Slots()[len(whole.levels):])
}

// sharedLevels is how many levels a and b share from the start. Each level extends the one before
// it, so two reads share no level after the first one they part at.
func sharedLevels(a, b []tree.PickKey) int {
	n := min(len(a), len(b))
	for i := range n {
		if a[i] != b[i] {
			return i
		}
	}
	return n
}

func (read nameRead) same(other nameRead) bool {
	return read.b == other.b && read.member == other.member && read.inClause == other.inClause && slices.Equal(read.levels, other.levels)
}

// covers is whether an earlier read weighs read as certain. Both must print: a read that a where
// clause makes neither covers nor is covered.
func (r *namesRead) covers(read nameRead) bool {
	return r != nil && slices.ContainsFunc(r.order, func(earlier nameRead) bool {
		return earlier.b == read.b && earlier.member == read.member && !read.sharesPick(earlier)
	})
}

// others is how many other members of read's unique draw were read before.
func (r *namesRead) others(read nameRead) int {
	if r == nil {
		return 0
	}
	n := 0
	for _, before := range r.order {
		if before.b == read.b && before.member != read.member {
			n++
		}
	}
	return n
}

func (r *namesRead) add(read nameRead) {
	if r == nil {
		return
	}
	at := slices.IndexFunc(r.order, read.same)
	if at < 0 {
		r.order = append(r.order, read)
		return
	}
	r.order[at].clauseWork = min(r.order[at].clauseWork+read.clauseWork, maxClauseWork)
}

// since is the reads made after mark from.
func (r *namesRead) since(from int) []nameRead {
	if r == nil {
		return nil
	}
	return slices.Clone(r.order[from:])
}

func (r *namesRead) addAll(reads []nameRead) {
	for _, read := range reads {
		r.add(read)
	}
}

func (r *namesRead) mark() int {
	if r == nil {
		return 0
	}
	return len(r.order)
}

// branch is the reads of names before a draw of one of several parts, of which a render draws
// one. Each part's count starts from those reads.
type branch struct {
	names *namesRead
	from  int
	taken []nameRead
}

func (r *namesRead) branch() branch { return branch{names: r, from: r.mark()} }

// next ends a part's count, and sets the reads back to those before the draw.
func (b *branch) next() {
	if b.names == nil {
		return
	}
	b.taken = append(b.taken, b.names.order[b.from:]...)
	b.names.order = b.names.order[:b.from]
}

// close ends the draw. A read any part made counts as made, so a later read of the name weighs as
// certain even after a part that doesn't read it.
func (b *branch) close() {
	b.next()
	for _, read := range b.taken {
		b.names.add(read)
	}
}

func ownScope(n tree.Node) *tree.NameScope {
	if t, isTemplate := n.(*tree.Template); isTemplate {
		return t.OwnScope()
	}
	return nil
}
