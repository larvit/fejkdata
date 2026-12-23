package load

import (
	"testing"

	"github.com/larvit/fejkdata/internal/engine/tree"
)

func TestListNameTextsRefusesTooManyLeavesBeforeItSumsTheirOdds(t *testing.T) {
	allocs := func(leaves int) float64 {
		nodes, odds := make([]tree.Node, leaves), make([]float64, leaves)
		return testing.AllocsPerRun(10, func() {
			if _, _, _, listed := ListNameTexts(nodes, odds, nil, 1); listed {
				t.Fatalf("%d leaves are listed in one unit of work", leaves)
			}
		})
	}
	if few, many := allocs(2), allocs(2000); many > few {
		t.Errorf("refusing 2000 leaves allocates %v times, and 2 leaves %v, want the same", many, few)
	}
}

func TestListNameTextsListsWhatTakesAllItsWork(t *testing.T) {
	leaves := []tree.Node{&tree.NullItem{}, &tree.NullItem{}}
	for _, c := range []struct {
		limit, texts int
		listed       bool
	}{{1, 0, false}, {2, 1, true}} {
		if texts, _, work, listed := ListNameTexts(leaves, []float64{1, 1}, nil, c.limit); listed != c.listed || work != c.limit || len(texts) != c.texts {
			t.Errorf("a limit of %d lists %q (%t) in %d units, want %d texts (%t) in all of them", c.limit, texts, listed, work, c.texts, c.listed)
		}
	}
}
