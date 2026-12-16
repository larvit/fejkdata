package fence

import (
	"cmp"
	"math"
	"slices"
)

// odds is how a draw of a pool spreads over its paths: buckets of paths of about equal odds,
// likeliest first, and the share of draws that a {seq()} makes new. A weighed pool's buckets and
// endless share add up to 1. A pool that is not weighed holds none, and so neither do its odds.
type odds struct {
	buckets []oddsBucket
	endless float64
}

// oddsBucket is paths whose odds are within one key of each other, and the odds they hold together.
type oddsBucket struct {
	key         int
	paths, odds float64
}

// keysPerHalving is the buckets per halving of a path's odds: paths whose odds differ by less than
// a factor of 2^(1/16) may share a bucket. A bucket holds its paths at their average odds, which
// never makes the likeliest of them look likelier than they are.
const keysPerHalving = 16

// maxBuckets bounds the buckets a pool keeps, and so the work of printing two pools side by side.
// Past it, neighbouring buckets share one.
const maxBuckets = 256

// oddsKey orders buckets by the odds of one of their paths, likeliest first.
func oddsKey(paths, odds float64) int {
	return int(math.Floor(-keysPerHalving * math.Log2(odds/paths)))
}

// certain is the odds of a pool of one path. No caller changes it.
var certain = odds{buckets: []oddsBucket{{key: 0, paths: 1, odds: 1}}}

// evenOdds is the odds of n paths a draw takes evenly, and of a {seq()} where n is endless.
func evenOdds(n float64) odds {
	switch {
	case math.IsInf(n, 1):
		return odds{endless: 1}
	case n <= 0:
		return odds{}
	}
	return odds{buckets: []oddsBucket{{key: oddsKey(n, 1), paths: n, odds: 1}}}
}

// times is the odds of a and b printed side by side: each path of one beside each path of the
// other. A value beside a {seq()}'s is new where either is.
func (a odds) times(b odds) odds {
	switch {
	case a.empty() || b.empty():
		return odds{}
	case a.isCertain():
		return b
	case b.isCertain():
		return a
	}
	pairs := make([]oddsBucket, 0, len(a.buckets)*len(b.buckets))
	for _, x := range a.buckets {
		for _, y := range b.buckets {
			pairs = append(pairs, oddsBucket{paths: x.paths * y.paths, odds: x.odds * y.odds})
		}
	}
	return merged(pairs, a.endless+b.endless-a.endless*b.endless)
}

func (a odds) empty() bool { return len(a.buckets) == 0 && a.endless == 0 }

func (a odds) isCertain() bool {
	return a.endless == 0 && len(a.buckets) == 1 && a.buckets[0].paths == 1 && a.buckets[0].odds == 1
}

// merged is buckets, which it owns, keyed, likeliest first, and with those of one key added up.
// Past maxBuckets, each two neighbours are added up until no more remain.
func merged(buckets []oddsBucket, endless float64) odds {
	buckets = slices.DeleteFunc(buckets, func(b oddsBucket) bool { return b.odds <= 0 })
	for i := range buckets {
		buckets[i].key = oddsKey(buckets[i].paths, buckets[i].odds)
	}
	slices.SortStableFunc(buckets, func(x, y oddsBucket) int { return cmp.Compare(x.key, y.key) })
	buckets = sumKeys(buckets)
	for len(buckets) > maxBuckets {
		buckets = pairUp(buckets)
	}
	return odds{buckets: buckets, endless: endless}
}

// sumKeys adds up the neighbouring buckets of one key, in place.
func sumKeys(buckets []oddsBucket) []oddsBucket {
	out := buckets[:0]
	for _, b := range buckets {
		if last := len(out) - 1; last >= 0 && out[last].key == b.key {
			out[last].paths += b.paths
			out[last].odds += b.odds
			continue
		}
		out = append(out, b)
	}
	return out
}

// pairUp adds up each two neighbouring buckets, in place.
func pairUp(buckets []oddsBucket) []oddsBucket {
	out := buckets[:0]
	for i := 0; i < len(buckets); i += 2 {
		b := buckets[i]
		if i+1 < len(buckets) {
			b.paths += buckets[i+1].paths
			b.odds += buckets[i+1].odds
		}
		b.key = oddsKey(b.paths, b.odds)
		out = append(out, b)
	}
	return out
}

// mixture is the odds of a draw of one of several pools, each by its weight. Where evenly is
// set, it spreads the draw evenly over every path of the pools instead.
type mixture struct {
	weigh, evenly bool
	parts         []oddsBucket
	endless       float64
	total         float64 // the weights added
	paths         float64
}

func (m *mixture) add(v Pool, weight float64) {
	m.paths += v.Paths
	if !m.weigh || m.evenly {
		return
	}
	m.total += weight
	m.endless += v.odds.endless * weight
	for _, b := range v.odds.buckets {
		m.parts = append(m.parts, oddsBucket{paths: b.paths, odds: b.odds * weight})
	}
}

// odds is the mixture's odds. Where the weights add up to nothing, as where a selector reads a
// row of weight 0, it spreads the draw evenly.
func (m *mixture) odds() odds {
	switch {
	case !m.weigh:
		return odds{}
	case m.evenly || m.total <= 0:
		return evenOdds(m.paths)
	}
	for i := range m.parts {
		m.parts[i].odds /= m.total
	}
	return merged(m.parts, m.endless/m.total)
}

// likeliest is how many of the likeliest paths hold share of the draws together, the last of
// them counted by the part of its odds within share. It is endless where every path a draw can
// print again holds no more than share.
func (a odds) likeliest(share float64) float64 {
	held, paths := 0.0, 0.0
	for _, b := range a.buckets {
		if held+b.odds > share {
			return paths + b.paths*(share-held)/b.odds
		}
		held += b.odds
		paths += b.paths
	}
	return math.Inf(1)
}
