package pool

import (
	"cmp"
	"math"

	"github.com/larvit/fejkdata/internal/engine/tree"
)

// Pool is how many values a node can print, counted as the paths a draw can take through a
// finished tree. Two paths may print one text, so Paths is an upper bound. Weigh counts the
// texts instead where it can list them. Doubt says why the load cannot count the node, and is
// empty where it can.
type Pool struct {
	Paths float64 // +Inf where a {seq()} makes every value new
	Doubt string
	// Repeats is why two values may be one text though the load counts them apart, worded to follow
	// the column's name, and "" where they may not.
	Repeats string
	fresh   bool      // a {seq()} is part of every value, so no two are equal
	odds    odds      // how a draw spreads over the paths, where Weigh counted them
	reads   nameReads // the reads of names the count made; read only, since other pools may hold the list
	texts   textList  // the texts, where Weigh lists them; odds then spreads over these
}

// Weigh counts the values n can print, and weighs each path by the odds a draw takes it, or
// by a bound no lower than those odds, so the likeliest paths never weigh less than a draw gives
// them, save in two cases. Reads that step up with ".." from a row a selector fixed may weigh as
// separate draws of one row, until item 01a2a202-677b-75c6-8c57-893788a798f8. Paths that print one
// text weigh as one value only where the load lists the texts, as the type textList's doc says when.
// Each kind of read has its own rule:
//   - A row is weighed as the read picks it: drawn over its table, selected, or stepped up to from
//     a row. A row drawn under one of these weighs its share of the rows under its parent row.
//   - A later read of a name weighs as certain where it draws only what earlier reads of the name
//     drew. Reads of one name that draw at different levels are weighed together, as the type
//     given's doc says, or as a bound where the load follows no pick.
//   - A where clause is weighed for each text the names it reads can print, or as a bound: the type
//     clauseCase's doc says when. A name it leaves out with "not", and the earlier members of a
//     unique draw, always weigh as a bound.
//
// A null counts as the empty text, which is what a unique column prints for it. lengths bounds the
// lengths of a where clause that a name whose texts the load doesn't list gives.
func Weigh(n tree.Node, lengths LengthBounds) Pool {
	return newPoolCount(lengths).count(n)
}

// Count counts the values n can print.
func Count(n tree.Node) Pool { return NewCounter().Count(n) }

// Counter counts nodes as Count does, and counts a node that several of them read once.
type Counter struct{ p poolCount }

func NewCounter() Counter { return Counter{newPoolCount(nil)} }

func (c Counter) Count(n tree.Node) Pool { return c.p.count(n) }

// LengthBounds is the lowest and the highest whole number a read prints, and an error where it may
// print anything else.
type LengthBounds func(r tree.Read) ([2]float64, error)

// Held is the share of draws that the n likeliest of a's paths hold together, a part of the next
// path's odds counted where n is not whole. It is for a pool Weigh weighed, and is never less
// than the share a draw gives those paths, save in the cases Weigh's doc names.
func (a Pool) Held(n float64) float64 { return a.odds.held(n) }

// times counts a and b printed side by side. No values beside any number is still no values,
// and a seq beside text the load cannot count still makes every value new. The texts of two parts
// aren't listed: joining each with each costs the product of the two. A sequence adds up their reads
// of names.
func (a Pool) times(b Pool) Pool {
	both := Pool{Paths: a.Paths * b.Paths, odds: a.odds.times(b.odds), Repeats: repeatsBeside(a, b), fresh: a.fresh || b.fresh}
	switch {
	case a.endless() || b.endless():
		both.Paths = math.Inf(1)
	case a.Doubt != "":
		return a
	case b.Doubt != "":
		return b
	}
	return both
}

const (
	repeatsJoined   = "joins several drawn parts, which may join to one text in two rows"
	repeatsUnlisted = "prints more text than the load compares, and two of its values may be one text"
)

// repeatsBeside is Pool's Repeats for a and b printed side by side.
func repeatsBeside(a, b Pool) string {
	switch {
	case a.fresh || b.fresh:
		return ""
	case a.varies() && b.varies():
		return repeatsJoined
	}
	return cmp.Or(a.Repeats, b.Repeats)
}

// varies is whether a may print more than one value.
func (a Pool) varies() bool { return a.Doubt != "" || a.Paths > 1 }

// endless is true of a pool a seq makes: counted, and never spent.
func (a Pool) endless() bool {
	return a.Doubt == "" && math.IsInf(a.Paths, 1)
}
