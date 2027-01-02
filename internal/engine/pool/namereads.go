package pool

import (
	"slices"

	"github.com/larvit/fejkdata/internal/engine/tree"
)

// nameReads is reads of names, each once, in the order a render makes them. A name keeps its pick, so
// a later read of it may print what an earlier read printed. A count that doesn't weigh anything
// holds none.
type nameReads []nameRead

// and is r with more added, where r is the caller's own and more may be shared. A read r holds already
// adds its clauseWork to r's.
func (r nameReads) and(more nameReads) nameReads {
	if len(r) == 0 {
		return slices.Clone(more)
	}
	for _, read := range more {
		at := slices.IndexFunc(r, read.same)
		if at < 0 {
			r = append(r, read)
			continue
		}
		r[at].clauseWork = min(r[at].clauseWork+read.clauseWork, maxClauseWork)
	}
	return r
}

// outside is r without the reads of names scope binds. A nil scope binds none.
func (r nameReads) outside(scope *tree.NameScope) nameReads {
	if scope == nil {
		return r
	}
	var kept nameReads
	for _, read := range r {
		if read.b.Scope() != scope {
			kept = append(kept, read)
		}
	}
	return kept
}

// covers is whether an earlier read weighs read as certain. Both must print: a read that a where
// clause makes neither covers nor is covered.
func (r nameReads) covers(read nameRead) bool {
	return slices.ContainsFunc(r, func(earlier nameRead) bool {
		return earlier.b == read.b && earlier.member == read.member && !read.sharesPick(earlier)
	})
}

func (r nameReads) readsAnotherMember(read nameRead) bool {
	return slices.ContainsFunc(r, func(before nameRead) bool {
		return before.b == read.b && before.member != read.member
	})
}

// ofANameIn is whether a read of r is of a name a read of others is of. A count weighs a read
// against the reads before it of that name alone.
func (r nameReads) ofANameIn(others nameReads) bool {
	return slices.ContainsFunc(r, func(read nameRead) bool {
		return slices.ContainsFunc(others, func(other nameRead) bool { return other.b == read.b })
	})
}

// after returns the poolCount for what a render prints once it has also made reads. Its reads may
// share p's array, and write past p's own there. That is safe because only one count reads p's
// reads, and a part's count has ended before the next part's starts.
func (p poolCount) after(reads nameReads) poolCount {
	if !p.weigh {
		return p
	}
	for _, read := range reads {
		if !slices.ContainsFunc(p.names, read.same) {
			p.names = append(p.names, read)
		}
	}
	return p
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
	picks := tree.RowPicks(a.Steps())
	draws := deepest(picks, tree.RowPick.Draws)
	if slices.ContainsFunc(a.Leaves(), rendersADraw) {
		draws = len(a.Levels())
	}
	return nameRead{a: a, b: a.Named(), member: a.Member(), levels: a.Levels(), draws: draws, up: deepest(picks, tree.RowPick.StepsUp)}
}

// deepest is the deepest level of the picks that are of a kind, or -1 where none is.
func deepest(picks []tree.RowPick, of func(tree.RowPick) bool) int {
	at := -1
	for _, p := range picks {
		if of(p) {
			at = max(at, p.At)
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
// read is weighed together with the earlier reads, as Weigh's doc says.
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
