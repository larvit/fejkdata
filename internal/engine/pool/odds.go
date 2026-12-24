package pool

import (
	"cmp"
	"math"
	"slices"
)

// odds is how a draw of a pool spreads over its paths: buckets of paths of about equal odds,
// likeliest first. A bucket may hold an upper bound of its paths' odds, so the buckets may add up
// to more than 1. Where they add up to less, the rest is a {seq()}'s, whose every value is new.
// Count's odds hold no bucket, since that count doesn't weigh anything.
type odds struct {
	buckets []oddsBucket
}

// oddsBucket is paths of about equal odds, and the odds they hold together. top is at least the
// odds of each of them, and the bucket counts them as odds/top paths of odds top each, which holds
// as much of a draw in as few paths as the paths themselves, or more. key orders the buckets by top,
// likeliest first.
type oddsBucket struct {
	key       int
	odds, top float64
}

// keysPerHalving is the keys per halving of a bucket's top: buckets whose tops differ by less than
// a factor of 2^(1/16) may share a key, and the buckets of one key add up to one.
const keysPerHalving = 16

// maxBuckets bounds the buckets a pool keeps, and so the work of weighing two pools printed side by
// side, which pairs each bucket of one with each of the other. Past it, the keys halve their
// resolution until the buckets fit.
const maxBuckets = 256

func oddsKey(top float64) int {
	return int(math.Floor(-keysPerHalving * math.Log2(top)))
}

// certain is the odds of a pool of one path. No caller changes it.
var certain = odds{buckets: []oddsBucket{{key: 0, odds: 1, top: 1}}}

// times is the odds of a and b printed side by side: each path of one beside each path of the
// other. A value beside a {seq()}'s is new.
func (a odds) times(b odds) odds {
	switch {
	case a.isCertain():
		return b
	case b.isCertain():
		return a
	}
	pairs := make([]oddsBucket, 0, len(a.buckets)*len(b.buckets))
	for _, x := range a.buckets {
		for _, y := range b.buckets {
			pairs = append(pairs, oddsBucket{odds: x.odds * y.odds, top: x.top * y.top})
		}
	}
	return merged(pairs)
}

func (a odds) isCertain() bool {
	return len(a.buckets) == 1 && a.buckets[0].odds == 1 && a.buckets[0].top == 1
}

// merged is buckets, which it owns, keyed by their tops, likeliest first, with those of one key
// added up into one. While more than maxBuckets remain, it halves every key and adds them up again.
func merged(buckets []oddsBucket) odds {
	buckets = slices.DeleteFunc(buckets, func(b oddsBucket) bool { return b.odds <= 0 })
	for i := range buckets {
		buckets[i].key = oddsKey(buckets[i].top)
	}
	slices.SortStableFunc(buckets, func(x, y oddsBucket) int { return cmp.Compare(x.key, y.key) })
	buckets = sumKeys(buckets)
	for len(buckets) > maxBuckets {
		for i := range buckets {
			buckets[i].key >>= 1
		}
		buckets = sumKeys(buckets)
	}
	return odds{buckets: buckets}
}

// sumKeys adds up the neighbouring buckets of one key, in place. The sum's top is the larger top,
// so it stays at least the odds of each path.
func sumKeys(buckets []oddsBucket) []oddsBucket {
	out := buckets[:0]
	for _, b := range buckets {
		if last := len(out) - 1; last >= 0 && out[last].key == b.key {
			out[last].odds += b.odds
			out[last].top = max(out[last].top, b.top)
			continue
		}
		out = append(out, b)
	}
	return out
}

// mixture is the odds of a draw of one of several pools, each by its share of the weights. Where
// bounds is set, each weight is an upper bound of the odds of its pool, and the mixture keeps it
// as it is.
type mixture struct {
	weigh, bounds bool
	parts         []oddsBucket // the paths of the pools whose texts the load doesn't list
	total         float64      // the weights added
	paths         float64
	repeated      string        // the Repeats of the first of the pools that has one
	listWork      *workBudget   // what listing texts may still take; nil for no limit
	repeats       bool          // one of the pools isn't fresh
	unlisted      bool          // the load doesn't list the texts of one of the pools
	texts         []weighedText // the texts of the other pools, by their weights
	reads         nameReads     // the reads of names the pools' counts made
	doubted       Pool          // the first of the pools the load can't count
}

// add adds v, and is false where the load can't count v, and so can't count the mixture either. A
// read that any pool's count made counts as made, so a later read of the name weighs as certain
// even after a draw of a pool that doesn't read it.
func (m *mixture) add(v Pool, weight float64) bool {
	m.reads = m.reads.and(v.reads)
	if v.Doubt != "" {
		m.doubted = v
		return false
	}
	m.weighIn(v, weight)
	return true
}

func (m *mixture) weighIn(v Pool, weight float64) {
	m.paths += v.Paths
	m.repeated = cmp.Or(m.repeated, v.Repeats)
	m.repeats = m.repeats || !v.fresh
	if !m.weigh {
		return
	}
	m.total += weight
	if m.list(v.texts, weight) {
		return
	}
	m.unlisted = true
	for _, b := range v.odds.buckets {
		m.parts = append(m.parts, oddsBucket{odds: b.odds * weight, top: b.top * weight})
	}
}

// list adds l to the texts of m, and is false where l isn't known or costs too much.
func (m *mixture) list(l textList, weight float64) bool {
	if !l.known {
		return false
	}
	if !l.paidBy(m.listWork, 0) {
		m.repeated = cmp.Or(m.repeated, repeatsUnlisted)
		return false
	}
	for _, t := range l.texts {
		t.odds *= weight
		m.texts = append(m.texts, t)
	}
	return true
}

// pool is the draw of one of the pools added: by their texts where the load lists them, and by
// their paths otherwise.
func (m *mixture) pool() Pool {
	if m.doubted.Doubt != "" {
		m.doubted.reads = m.reads
		return m.doubted
	}
	v := Pool{Paths: m.paths, Repeats: m.repeated, fresh: !m.repeats, reads: m.reads}
	if !m.weigh {
		return v
	}
	if !m.bounds {
		m.share()
	}
	listed := textList{known: true, texts: m.texts}
	if !m.unlisted {
		return v.listed(listed)
	}
	listed = listed.merged()
	if !v.endless() {
		v.Paths -= float64(len(m.texts) - len(listed.texts))
	}
	v.odds = merged(append(m.parts, listed.spread().buckets...))
	return v
}

// share divides the weights m holds by their total.
func (m *mixture) share() {
	for i := range m.parts {
		m.parts[i].odds /= m.total
		m.parts[i].top /= m.total
	}
	for i := range m.texts {
		m.texts[i].odds /= m.total
	}
}

// held is the share of draws that the n likeliest paths hold together, a part of the next path's
// odds counted where n is not whole. Each bucket counts its paths at its top, so held is never
// less than the share the n likeliest paths hold.
func (a odds) held(n float64) float64 {
	held := 0.0
	for _, b := range a.buckets {
		paths := b.odds / b.top
		if n <= paths {
			return held + n*b.top
		}
		held += b.odds
		n -= paths
	}
	return held
}
