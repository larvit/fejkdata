package fence

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

// weighted is one part of a mixture and its weight.
type weighted struct {
	o odds
	w float64
}

func mix(parts ...weighted) odds {
	m := mixture{weigh: true}
	for _, p := range parts {
		m.add(Pool{odds: p.o}, p.w)
	}
	return m.odds()
}

func TestOddsHeldIsTheShareTheLikeliestPathsHold(t *testing.T) {
	heavy := mix(weighted{certain, 7}, weighted{certain, 2}, weighted{certain, 1})
	endless := evenOdds(math.Inf(1))
	for name, c := range map[string]struct {
		o       odds
		n, want float64
	}{
		"an even pool":                      {evenOdds(4), 3, 0.75},
		"one heavy value and two light":     {heavy, 1, 0.7},
		"a part of the second value":        {heavy, 1.25, 0.75},
		"every value of a pool":             {heavy, 3, 1},
		"more paths than a pool has":        {heavy, 10, 1},
		"two even pools side by side":       {evenOdds(2).times(evenOdds(3)), 4.5, 0.75},
		"a heavy pool beside itself":        {heavy.times(heavy), 3, 0.49 + 0.14 + 0.14},
		"a seq":                             {endless, 1e9, 0},
		"a seq beside a heavy pool":         {heavy.times(endless), 1e9, 0},
		"a seq in a quarter of the draws":   {mix(weighted{certain, 3}, weighted{endless, 1}), 1e9, 0.75},
		"a seq in a tenth of the draws":     {mix(weighted{certain, 9}, weighted{endless, 1}), 1, 0.9},
		"an item of weight 0":               {mix(weighted{certain, 3}, weighted{evenOdds(5), 0}, weighted{certain, 1}), 2, 1},
		"a mixture of even pools":           {mix(weighted{evenOdds(2), 1}, weighted{evenOdds(3), 1}), 3.5, 0.75},
		"parts whose weights add up to 0":   {mixWithoutWeight(evenOdds(2), evenOdds(2)), 3, 0.75},
		"no paths":                          {heavy, 0, 0},
		"a pool beside one that is certain": {certain.times(evenOdds(4)), 3, 0.75},
	} {
		if got := c.o.held(c.n); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%s: held(%v) = %v, want %v", name, c.n, got, c.want)
		}
	}
}

func mixWithoutWeight(parts ...odds) odds {
	m := mixture{weigh: true}
	for _, o := range parts {
		m.add(Pool{Paths: 2, odds: o}, 0)
	}
	return m.odds()
}

func TestOddsOfACountThatDoesNotWeighStayEmpty(t *testing.T) {
	m := mixture{}
	m.add(Pool{Paths: 1, odds: certain}, 1)
	if o := m.odds(); len(o.buckets) != 0 {
		t.Errorf("odds = %+v, want none from a count that doesn't weigh anything", o)
	}
}

// gapped is the odds of a draw of ten heavy values, a part of a million light paths, and a ladder
// of 290 lighter values, each 1.045 times as likely as the next. The ladder alone fills more than
// maxBuckets keys, so the buckets merge, and the heavy values hold more than three quarters of a
// draw from the eighth on.
func gapped() (odds, []float64) {
	var parts []weighted
	var exact []float64
	for range 10 {
		parts, exact = append(parts, weighted{certain, 8e14}), append(exact, 8e14)
	}
	parts = append(parts, weighted{evenOdds(1000).times(evenOdds(1000)), 4e14})
	for range 1000 * 1000 {
		exact = append(exact, 4e14/1e6)
	}
	for i := range 290 {
		w := 2 * math.Floor(0.5e8/math.Pow(1.045, float64(i)))
		parts, exact = append(parts, weighted{certain, w}), append(exact, w)
	}
	return mix(parts...), likeliestFirst(normalised(exact))
}

func TestOddsKeepAtMostMaxBucketsAndNeverHoldLessThanTheExactOdds(t *testing.T) {
	ladder := []weighted{}
	var ladderExact []float64
	for i := range 1000 {
		w := math.Pow(1.03, float64(i))
		ladder, ladderExact = append(ladder, weighted{certain, w}), append(ladderExact, w)
	}
	o, exact := gapped()
	for name, c := range map[string]struct {
		o     odds
		exact []float64
	}{
		"a ladder of 1000 values": {mix(ladder...), likeliestFirst(normalised(ladderExact))},
		"a gap between keys":      {o, exact},
	} {
		if len(c.o.buckets) > maxBuckets {
			t.Errorf("%s: %d buckets, want at most %d", name, len(c.o.buckets), maxBuckets)
		}
		for _, n := range []float64{1, 7, 8, 9, 10, 11, 100, 999, 1e4, 1e6, 1e6 + 10, 1e6 + 200, 1e6 + 300} {
			if got, want := c.o.held(n), exactHeld(c.exact, n); got < want*(1-1e-9) {
				t.Errorf("%s: held(%v) = %v, want at least the exact %v", name, n, got, want)
			}
		}
	}
}

func TestOddsOfAGapCountTheValuesThatHoldThreeQuarters(t *testing.T) {
	o, exact := gapped()
	if got, want := past(o.held, 0.75), past(func(n float64) float64 { return exactHeld(exact, n) }, 0.75); got != want || want != 8 {
		t.Errorf("the %d likeliest paths hold more than three quarters of a draw, want the exact %d, which is 8", got, want)
	}
}

// past is the fewest whole paths that hold more than share of a draw by held.
func past(held func(float64) float64, share float64) int {
	n := 0
	for held(float64(n)) <= share {
		n++
	}
	return n
}

// TestOddsNeverHoldLessThanTheExactOdds compares the odds of random draws with each path's exact
// odds: a bucket counts its paths at the odds of its likeliest one, so its likeliest paths hold at
// least the share the exact likeliest ones hold, and no more than a few more of them would.
func TestOddsNeverHoldLessThanTheExactOdds(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	for range 500 {
		o, exact := randomDraw(rng, 2)
		exact = likeliestFirst(exact)
		for _, n := range []float64{0.5, 1, 2, 3, 5, 10, 50} {
			got, low, high := o.held(n), exactHeld(exact, n), exactHeld(exact, n*1.5)
			if got < low*(1-1e-9)-1e-9 || got > high*(1+1e-9)+1e-9 {
				t.Fatalf("held(%v) = %v for paths of odds %v, want between %v and %v", n, got, exact, low, high)
			}
		}
	}
}

// randomDraw is the odds of a random draw, and the exact odds of each of its paths: a list of
// weighted values, two draws side by side, or a weighted pick of one of several draws.
func randomDraw(rng *rand.Rand, depth int) (odds, []float64) {
	switch n := rng.IntN(3); {
	case depth == 0 || n == 0:
		var parts []weighted
		var exact []float64
		for i := range 1 + rng.IntN(5) {
			w := []float64{0, 1, 1, 2, 7, 100}[rng.IntN(6)]
			if i == 0 {
				w++ // so that a draw has a value to print
			}
			parts, exact = append(parts, weighted{certain, w}), append(exact, w)
		}
		return mix(parts...), normalised(exact)
	case n == 1:
		a, exactA := randomDraw(rng, depth-1)
		b, exactB := randomDraw(rng, depth-1)
		var exact []float64
		for _, x := range exactA {
			for _, y := range exactB {
				exact = append(exact, x*y)
			}
		}
		return a.times(b), exact
	}
	var parts []weighted
	var exact []float64
	for range 2 + rng.IntN(2) {
		o, e := randomDraw(rng, depth-1)
		w := float64(1 + rng.IntN(9))
		parts = append(parts, weighted{o, w})
		for _, x := range e {
			exact = append(exact, x*w)
		}
	}
	return mix(parts...), normalised(exact)
}

func normalised(weights []float64) []float64 {
	total := 0.0
	for _, w := range weights {
		total += w
	}
	out := make([]float64, len(weights))
	for i, w := range weights {
		if total > 0 {
			out[i] = w / total
		}
	}
	return out
}

func likeliestFirst(paths []float64) []float64 {
	sorted := slices.Clone(paths)
	slices.SortFunc(sorted, func(a, b float64) int { return cmp.Compare(b, a) })
	return sorted
}

// exactHeld is the share of a draw that the n likeliest of paths, which likeliestFirst sorted,
// hold together, with a part of the next one's odds where n is not whole.
func exactHeld(paths []float64, n float64) float64 {
	held := 0.0
	for _, o := range paths {
		if n <= 1 {
			return held + n*o
		}
		held += o
		n--
	}
	return held
}

// TestLikeliestBesidesLeavesOutTheTextItself takes the one likeliest of texts that weigh 0.7 and
// 0.2. Beside the text of 0.7 the likeliest other text weighs 0.2, and beside the one of 0.2 it
// weighs 0.7.
func TestLikeliestBesidesLeavesOutTheTextItself(t *testing.T) {
	l := likeliest{sum: 0.7, least: 0.7, next: 0.2}
	for o, want := range map[float64]float64{0.7: 0.2, 0.2: 0.7} {
		if got := l.besides(o); math.Abs(got-want) > 1e-9 {
			t.Errorf("beside a text of %v the likeliest other weighs %v, want %v", o, got, want)
		}
	}
}
