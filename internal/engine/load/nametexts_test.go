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
