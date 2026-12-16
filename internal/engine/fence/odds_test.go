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

func TestOddsLikeliestCountsTheLikeliestPathsWithinAShare(t *testing.T) {
	heavy := mix(weighted{certain, 7}, weighted{certain, 2}, weighted{certain, 1})
	endless := evenOdds(math.Inf(1))
	for name, c := range map[string]struct {
		o     odds
		share float64
		want  float64
	}{
		"an even pool":                          {evenOdds(4), 0.75, 3},
		"one heavy value and two light":         {heavy, 0.75, 1.25},
		"a share the heaviest value passes":     {heavy, 0.5, 0.5 / 0.7},
		"two even pools side by side":           {evenOdds(2).times(evenOdds(3)), 0.75, 4.5},
		"a heavy pool beside itself":            {heavy.times(heavy), 0.75, 2 + 0.12/0.14},
		"a seq":                                 {endless, 0.75, math.Inf(1)},
		"a seq beside a heavy pool":             {heavy.times(endless), 0.75, math.Inf(1)},
		"a seq in a quarter of the draws":       {mix(weighted{certain, 3}, weighted{endless, 1}), 0.75, math.Inf(1)},
		"a seq in a tenth of the draws":         {mix(weighted{certain, 9}, weighted{endless, 1}), 0.75, 0.75 / 0.9},
		"an item of weight 0":                   {mix(weighted{certain, 3}, weighted{evenOdds(5), 0}, weighted{certain, 1}), 0.5, 2.0 / 3},
		"a mixture of even pools":               {mix(weighted{evenOdds(2), 1}, weighted{evenOdds(3), 1}), 0.75, 3.5},
		"parts whose weights add up to nothing": {mixWithoutWeight(evenOdds(2), evenOdds(2)), 0.75, 3},
	} {
		if got := c.o.likeliest(c.share); math.Abs(got-c.want) > 1e-9 && got != c.want {
			t.Errorf("%s: likeliest(%v) = %v, want %v", name, c.share, got, c.want)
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

func TestOddsSpreadEvenlyOverEveryPartsPaths(t *testing.T) {
	m := mixture{weigh: true, evenly: true}
	m.add(Pool{Paths: 1, odds: certain}, 1000)
	m.add(Pool{Paths: 3, odds: evenOdds(3)}, 1)
	if got := m.odds().likeliest(0.75); got != 3 {
		t.Errorf("likeliest(0.75) = %v, want 3, three quarters of the 4 paths", got)
	}
}

func TestOddsOfACountThatWeighsNothingStayEmpty(t *testing.T) {
	m := mixture{}
	m.add(Pool{Paths: 1, odds: certain}, 1)
	if o := m.odds(); len(o.buckets) != 0 || o.endless != 0 {
		t.Errorf("odds = %+v, want none from a count that doesn't weigh anything", o)
	}
	if o := (odds{}).times(odds{}); len(o.buckets) != 0 || o.endless != 0 {
		t.Errorf("odds = %+v, want none from two counts that don't weigh anything", o)
	}
}

func TestOddsKeepAtMostMaxBuckets(t *testing.T) {
	var parts []weighted
	var exact []float64
	for i := range 1000 {
		w := math.Pow(1.03, float64(i))
		parts, exact = append(parts, weighted{certain, w}), append(exact, w)
	}
	o := mix(parts...)
	if len(o.buckets) > maxBuckets {
		t.Errorf("%d buckets, want at most %d", len(o.buckets), maxBuckets)
	}
	for _, share := range []float64{0.25, 0.5, 0.75} {
		if got, want := o.likeliest(share), exactLikeliest(exact, share); got < want*(1-1e-9) {
			t.Errorf("likeliest(%v) = %v, want at least the exact %v", share, got, want)
		}
	}
}

// TestOddsNeverMakeValuesLikelierThanTheyAre compares the odds of random draws with each path's
// exact odds: a bucket averages its paths' odds, so its likeliest values hold no more of a draw
// than the exact likeliest ones, and differ from them only by the buckets' width.
func TestOddsNeverMakeValuesLikelierThanTheyAre(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	for range 500 {
		o, exact := randomDraw(rng, 2)
		for _, share := range []float64{0.25, 0.5, 0.75} {
			got, low, high := o.likeliest(share), exactLikeliest(exact, share), exactLikeliest(exact, min(1, share*1.5))
			if got < low*(1-1e-9)-1e-9 || got > high*(1+1e-9)+1e-9 {
				t.Fatalf("likeliest(%v) = %v for paths of odds %v, want between %v and %v", share, got, exact, low, high)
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

// exactLikeliest is how many of paths, likeliest first, hold at most share of a draw, a fraction
// where the last splits; +Inf where they all fit.
func exactLikeliest(paths []float64, share float64) float64 {
	sorted := slices.Clone(paths)
	slices.SortFunc(sorted, func(a, b float64) int { return cmp.Compare(b, a) })
	held := 0.0
	for i, o := range sorted {
		if o == 0 {
			break
		}
		if held+o > share {
			return float64(i) + (share-held)/o
		}
		held += o
	}
	return math.Inf(1)
}
