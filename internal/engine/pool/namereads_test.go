package pool

import (
	"testing"

	"github.com/larvit/fejkdata/internal/engine/tree"
)

func TestAReadOfANameIsHeldOnceWithTheClauseWorkOfEach(t *testing.T) {
	first := nameRead{b: &tree.NameBinding{}, clauseWork: 1}
	again := first
	again.clauseWork = 2
	held := nameReads{first}.and(nameReads{again})
	if len(held) != 1 || held[0].clauseWork != 3 {
		t.Errorf("a read added again is held as %d reads with clause work %d, want 1 with 3", len(held), held[0].clauseWork)
	}
}

func TestOnlyAReadOfAnotherMemberOfTheSameNameIsOne(t *testing.T) {
	name, other := &tree.NameBinding{}, &tree.NameBinding{}
	before := nameReads{{b: name, member: 1}}
	for what, c := range map[string]struct {
		read nameRead
		want bool
	}{
		"another member":          {nameRead{b: name, member: 2}, true},
		"the same member":         {nameRead{b: name, member: 1}, false},
		"a member of other names": {nameRead{b: other, member: 2}, false},
	} {
		if got := before.readsAnotherMember(c.read); got != c.want {
			t.Errorf("%s: readsAnotherMember is %t, want %t", what, got, c.want)
		}
	}
}

func TestTheDeepestPickOfAKindIsMinusOneWhereNoneIs(t *testing.T) {
	picks := []tree.RowPick{{Move: tree.DrawsRow, At: 0}, {Move: tree.StepsUp, At: 2}}
	for what, c := range map[string]struct {
		of   func(tree.RowPick) bool
		want int
	}{
		"draws":    {tree.RowPick.Draws, 0},
		"steps up": {tree.RowPick.StepsUp, 2},
		"none":     {func(tree.RowPick) bool { return false }, -1},
	} {
		if got := deepest(picks, c.of); got != c.want {
			t.Errorf("%s: deepest is %d, want %d", what, got, c.want)
		}
	}
}
