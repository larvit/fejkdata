package pool

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/invariant"
)

// clauseCase is what a where clause asks for some of the texts its names can print, and odds how
// often a draw meets those texts. A clause has a case of its own for each text its names can print
// where the load weighs it exactly. That takes three things: each name's texts are listed, no other read
// of the clause and nothing counted before depends on the pick of a name of several texts, and the
// cases fit in what is left of maxClauseWork. What prints beside the clause's draw and depends on
// such a pick then weighs as certain; see besideClause.
//
// Any other clause has one case that covers every text its names can print. Its odds are 1, and a
// text weighs the most that any of those texts gives it. That also holds beside a text of the name
// printed elsewhere, which weighs by its own odds.
type clauseCase struct {
	odds    float64
	lo, hi  lengthRange
	without []string    // strings from names: a text that contains one doesn't pass
	either  []nameTexts // for each string that may be one of several, the texts it may be
}

// lengthRange is the lengths one end of a clause's length may take. read is the read of a name the
// end takes them from, or nil: where both ends share one read, they always take the same length.
type lengthRange struct {
	read        *tree.Read
	least, most int
}

// eachClauseCase visits the cases d's clause is weighed in, one at a time, since there may be
// over two hundred thousand of them. It returns the clause's reads of names.
func (p poolCount) eachClauseCase(d *tree.ValueDraw, visit func(clauseCase)) nameReads {
	work := caseWork(d)
	reads := clauseReads(d)
	texts := make(map[*tree.Read]nameTexts, len(reads))
	for _, r := range reads {
		texts[r] = p.textsOf(*r)
	}
	cases, exact := p.weighsExactly(reads, texts)
	exact = exact && p.clauseWork.take(cases*work)
	var made nameReads
	for _, r := range reads {
		made = made.and(readInClause(*r, max(work, texts[r].work)))
	}
	if !exact {
		visit(p.caseOf(d, texts, 1))
		return made
	}
	eachCase(reads, texts, 1, func(one map[*tree.Read]nameTexts, odds float64) {
		visit(p.caseOf(d, one, odds))
	})
	return made
}

// caseWork is the work of weighing d's clause in one case, in the unit of maxClauseWork: going
// through each text of the draw, looking for each "not containing" string in it, and what a case
// takes however few the texts.
func caseWork(d *tree.ValueDraw) int {
	const perCase, bytesPerUnit = 8, 16
	work := perCase
	for _, text := range d.Index().Texts() {
		work += 1 + len(text)*len(d.Strings().NotContaining())/bytesPerUnit
	}
	return work
}

// clauseReads is the reads of names d's clause takes a length or a "not containing" string from,
// each once.
func clauseReads(d *tree.ValueDraw) []*tree.Read {
	var reads []*tree.Read
	for _, r := range append([]*tree.Read{d.Lo().Read(), d.Hi().Read()}, d.Strings().NotContaining()...) {
		if r != nil && !slices.Contains(reads, r) {
			reads = append(reads, r)
		}
	}
	return reads
}

// readInClause returns a as a read that a clause makes, with work as its clauseWork. It returns
// none where a's name is bound to a filtered draw, whose texts are never a pick to weigh reads
// together under.
func readInClause(a tree.Read, work int) nameReads {
	if a.Named().Values() != nil {
		return nil
	}
	read := newNameRead(a)
	read.inClause, read.clauseWork = true, min(work, maxClauseWork)
	return nameReads{read}
}

// weighsExactly is whether a clause that makes reads can have a case for each of their texts, and how
// many cases that takes. It is false past maxClauseWork cases, since each takes some work.
func (p poolCount) weighsExactly(reads []*tree.Read, texts map[*tree.Read]nameTexts) (cases int, exact bool) {
	cases = 1
	var several []*tree.NameBinding
	for _, r := range reads {
		if texts[r].single() {
			continue
		}
		cases *= len(texts[r].texts)
		if !texts[r].listed || cases > maxClauseWork || !p.unread(*r, several) {
			return 0, false
		}
		several = append(several, r.Named())
	}
	return cases, true
}

// unread is whether nothing counted so far depends on the pick of the name a reads, which isn't one
// of also.
func (p poolCount) unread(a tree.Read, also []*tree.NameBinding) bool {
	b := a.Named()
	return !slices.Contains(also, b) && p.given.of(newNameRead(a)) == nil &&
		!slices.ContainsFunc(p.names, func(earlier nameRead) bool { return earlier.b == b })
}

// eachCase visits each way to take one text of each of reads, with the odds of it.
func eachCase(reads []*tree.Read, texts map[*tree.Read]nameTexts, odds float64, visit func(one map[*tree.Read]nameTexts, odds float64)) {
	one := make(map[*tree.Read]nameTexts, len(reads))
	var take func(reads []*tree.Read, odds float64)
	take = func(reads []*tree.Read, odds float64) {
		if len(reads) == 0 {
			visit(one, odds)
			return
		}
		of := texts[reads[0]].texts
		for i, t := range of {
			one[reads[0]] = nameTexts{texts: of[i : i+1], listed: true}
			take(reads[1:], odds*t.odds)
		}
	}
	take(reads, odds)
}

// caseOf is the case of d's clause where each read of a name prints one of its texts.
func (w *weighing) caseOf(d *tree.ValueDraw, texts map[*tree.Read]nameTexts, odds float64) clauseCase {
	longest := 0
	if lengths := d.Index().Lengths(); len(lengths) > 0 {
		longest = lengths[len(lengths)-1]
	}
	c := clauseCase{odds: odds, lo: w.rangeOf(d.Lo(), texts, longest), hi: w.rangeOf(d.Hi(), texts, longest)}
	for _, r := range d.Strings().NotContaining() {
		switch t := texts[r]; {
		case !t.listed || len(t.texts) > 1:
			c.either = append(c.either, t)
		case t.texts[0].text != "":
			c.without = append(c.without, t.texts[0].text)
		}
	}
	return c
}

// rangeOf is the lengths e takes where its read prints one of texts. A length below 0 is cut
// to -1, and one above longest to longest+1. No text has either length, so the range holds the same
// texts as before the cut.
func (w *weighing) rangeOf(e tree.LengthEnd, texts map[*tree.Read]nameTexts, longest int) lengthRange {
	least, most := float64(e.N()), float64(e.N())
	if r := e.Read(); r != nil {
		least, most = w.lengthsIn(*r, texts[r])
	}
	cut := func(n float64) int { return int(min(max(math.Trunc(n), -1), float64(longest+1))) }
	return lengthRange{e.Read(), cut(least), cut(most)}
}

// lengthsIn is the least and the most length that texts, those a prints, spell. The load has proven
// that a prints whole numbers alone.
func (w *weighing) lengthsIn(a tree.Read, texts nameTexts) (least, most float64) {
	if !texts.listed {
		bounds, err := w.lengths(a)
		if err != nil {
			panic(invariant.Broken("a length the load proved: %v", err))
		}
		return bounds[0], bounds[1]
	}
	least, most = math.Inf(1), math.Inf(-1)
	for _, t := range texts.texts {
		n, err := strconv.ParseFloat(strings.TrimSpace(t.text), 64)
		if err != nil {
			panic(invariant.Broken("a length the load proved: %v", err))
		}
		least, most = min(least, n), max(most, n)
	}
	return least, most
}
