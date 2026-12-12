package drawstate

import (
	"fmt"
	"slices"
	"testing"
	"time"
)

func firstDrawThatDiffers(a, b *State, draws int) (at, x, y int) {
	for i := 0; i < draws; i++ {
		if x, y := a.IntN(1<<30), b.IntN(1<<30); x != y {
			return i, x, y
		}
	}
	return -1, 0, 0
}

func TestOneSeedDrawsOneSequence(t *testing.T) {
	a, b := New(42, time.Time{}), New(42, time.Time{})
	if i, x, y := firstDrawThatDiffers(a, b, 50); i >= 0 {
		t.Fatalf("seed 42 diverged at draw %d: %d != %d", i, x, y)
	}
}

func TestTwoSeedsDrawTwoSequences(t *testing.T) {
	a, b := New(1, time.Time{}), New(2, time.Time{})
	if i, _, _ := firstDrawThatDiffers(a, b, 50); i < 0 {
		t.Fatal("seeds 1 and 2 drew identical sequences")
	}
}

func nextSeqs(s *State, name string, n int) []uint64 {
	var seqs []uint64
	for range n {
		seqs = append(seqs, s.Seq(name))
	}
	return seqs
}

func TestCountersCountFromOneEach(t *testing.T) {
	s := New(1, time.Time{})
	if got := nextSeqs(s, "", 3); !slices.Equal(got, []uint64{1, 2, 3}) {
		t.Fatalf("Seq(\"\") = %d, want 1, 2 and 3", got)
	}
	if got := s.Seq("orders"); got != 1 {
		t.Fatalf("Seq(orders) = %d, want its own count from 1", got)
	}
	if got := s.Seq(""); got != 4 {
		t.Fatalf("Seq(\"\") after Seq(orders) = %d, want 4", got)
	}
	if got := New(1, time.Time{}).Seq(""); got != 1 {
		t.Fatalf("a new state's Seq = %d, want 1", got)
	}
}

func weightedDraws(s *State, weights []float64, draws int) []int {
	counts := make([]int, len(weights))
	for i := 0; i < draws; i++ {
		counts[s.Weighted(weights)]++
	}
	return counts
}

func TestWeightedDrawsByWeight(t *testing.T) {
	counts := weightedDraws(New(1, time.Time{}), []float64{1, 2, 6}, 30000)
	for i, want := range []float64{1.0 / 6, 1.0 / 6, 4.0 / 6} {
		t.Run(fmt.Sprintf("index %d", i), func(t *testing.T) {
			if share := float64(counts[i]) / 30000; share < want-0.02 || share > want+0.02 {
				t.Errorf("index %d drew a share of %.3f, want about %.3f", i, share, want)
			}
		})
	}
}

func TestSeedRowDrawsByTheRunsSeedAndTheRowAlone(t *testing.T) {
	a, b := New(1, time.Time{}), New(2, time.Time{})
	a.IntN(9)
	a.SeedRow(7, 3)
	b.SeedRow(7, 3)
	if i, x, y := firstDrawThatDiffers(a, b, 50); i >= 0 {
		t.Fatalf("row 3 of run 7 diverged at draw %d: %d != %d", i, x, y)
	}
	a.SeedRow(7, 3)
	b.SeedRow(7, 4)
	if i, _, _ := firstDrawThatDiffers(a, b, 50); i < 0 {
		t.Fatal("rows 3 and 4 of run 7 drew identical sequences")
	}
	a.SeedRow(7, 3)
	b.SeedRow(8, 3)
	if i, _, _ := firstDrawThatDiffers(a, b, 50); i < 0 {
		t.Fatal("row 3 of runs 7 and 8 drew identical sequences")
	}
}

func TestRunSeedIsDrawnFromTheState(t *testing.T) {
	a, b := New(42, time.Time{}), New(42, time.Time{})
	first := a.RunSeed()
	if first != b.RunSeed() {
		t.Fatal("two states of seed 42 drew two run seeds")
	}
	if a.RunSeed() == first {
		t.Fatal("a state drew one run seed twice")
	}
}

func TestAWorkerKeepsTheDateAndCountsApart(t *testing.T) {
	day := time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC)
	s := New(1, day)
	s.Seq("")
	w := s.Worker()
	if !w.Today().Equal(day) {
		t.Fatalf("worker: today %v, want %v", w.Today(), day)
	}
	w.Seq("")
	if got := s.Seq(""); got != 2 {
		t.Fatalf("after a worker's {seq()}, the state's own counted %d, want 2", got)
	}
}

// stepped is a state that counted to 3, and its counter a to 1, then drew one row that moved the
// first by 2 and b by 1. It returns the state and that row's steps.
func stepped() (*State, Steps) {
	s := New(1, time.Time{})
	s.Seq("")
	s.Seq("")
	s.Seq("")
	s.Seq("a")
	before := s.Counts()
	s.Seq("")
	s.Seq("")
	s.Seq("b")
	return s, s.StepsSince(before)
}

func TestCountFromSetsEachCounterARowMovesToWhatItHoldsBeforeThatRow(t *testing.T) {
	s, steps := stepped()
	w := s.Worker()
	w.CountFrom(steps, 10)
	if blank, b := w.Seq(""), w.Seq("b"); blank != 24 || b != 11 {
		t.Fatalf("row 10 counted %d and b %d, want 24 and 11: 3 and 0, plus ten rows of 2 and 1, plus 1", blank, b)
	}
	s.CountFrom(steps, 5)
	if blank, a, b := s.Seq(""), s.Seq("a"), s.Seq("b"); blank != 14 || a != 2 || b != 6 {
		t.Fatalf("row 5 counted %d, a %d and b %d, want 14, 2 and 6: a is a counter no row moves", blank, a, b)
	}
}

func TestCountsAtSaysWhetherAWorkersRowsMovedTheCountersAsTheFirstRowDid(t *testing.T) {
	s, steps := stepped()
	row := func(w *State) {
		w.Seq("")
		w.Seq("")
		w.Seq("b")
	}
	w := s.Worker()
	w.CountFrom(steps, 10)
	row(w)
	row(w)
	if !w.CountsAt(steps, 12) {
		t.Fatal("two rows that counted as the first row did don't leave the counters at row 12")
	}
	if w.CountsAt(steps, 11) {
		t.Fatal("the counters after two rows from row 10 are said to be those at row 11")
	}
	w.Seq("a")
	if w.CountsAt(steps, 12) {
		t.Fatal("a row that moved a counter the first row left alone is said to count as the first row did")
	}
	if none := s.Worker(); !none.CountsAt(Steps{}, 7) || none.Seq("") != 1 || none.CountsAt(Steps{}, 7) {
		t.Fatal("where the first row moved no counter, a worker counts as it did until it counts")
	}
}

func TestRowsCountsOnAndLeavesTheStatesNextDraw(t *testing.T) {
	s := New(42, time.Time{})
	s.Seq("")
	rows := s.Rows()
	rows.SeedRow(7, 0)
	rows.IntN(9)
	if got := rows.Seq(""); got != 2 {
		t.Fatalf("a {seq()} drawn for a row counted %d, want it to count on to 2", got)
	}
	if got := s.Seq(""); got != 3 {
		t.Fatalf("after a row's {seq()}, the state's own counted %d, want 3", got)
	}
	if i, x, y := firstDrawThatDiffers(s, New(42, time.Time{}), 50); i >= 0 {
		t.Fatalf("after drawing a row, seed 42 diverged at draw %d: %d != %d", i, x, y)
	}
}
