package fence

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/larvit/fejkdata/internal/engine/tree"
)

// clauseCase is what a where clause asks for some of the texts its names can print, and odds how
// often a draw meets those texts. A clause has a case of its own for each text its names can print
// where the load weighs it exactly: each name's texts are listed, and nothing counted before prints
// or reads the same pick of a name of several texts. What prints beside the clause's draw
// and depends on such a pick then weighs as certain; see besideClause.
//
// Any other clause has one case that covers every text its names can print. Its odds are 1, and a
// text weighs the most that any of those texts gives it. That also holds beside a text of the name
// printed elsewhere, which weighs by its own odds.
type clauseCase struct {
	odds    float64
	lo, hi  lengthRange
	without []string    // the strings the clause leaves out the texts containing
	either  []nameTexts // for each other such string, the texts it may be
}

// lengthRange is the lengths one end of a clause's length may take. read is the read of a name the
// end takes them from, or nil: where both ends share one read, they always take the same length.
type lengthRange struct {
	read        *tree.Read
	least, most int
}

// clauseCases is the cases d's clause is weighed in. It records the clause's reads of names.
func (p poolCount) clauseCases(d *tree.ValueDraw) []clauseCase {
	size := len(d.Index().Texts())
	reads := clauseReads(d)
	texts := make(map[*tree.Read]nameTexts, len(reads))
	for _, r := range reads {
		texts[r] = p.textsOf(*r)
	}
	exact := p.weighsExactly(reads, texts, size)
	for _, r := range reads {
		p.recordInClause(*r, size+len(texts[r].texts))
	}
	if !exact {
		return []clauseCase{caseOf(d, texts, 1)}
	}
	var cases []clauseCase
	eachCase(reads, texts, 1, func(one map[*tree.Read]nameTexts, odds float64) {
		cases = append(cases, caseOf(d, one, odds))
	})
	return cases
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

// recordInClause records that a clause whose weighing goes through work texts makes read a. The
// texts of a name bound to a filtered draw are never a pick to weigh reads together under.
func (p poolCount) recordInClause(a tree.Read, work int) {
	if a.Named().Values() != nil {
		return
	}
	read := newNameRead(a)
	read.clauseWork = min(work, maxClauseWork)
	p.names.add(read)
}

// weighsExactly is whether a clause that makes reads has a case for each of their texts, where each
// case goes through size texts. It takes that work out of what the count may still do.
func (p poolCount) weighsExactly(reads []*tree.Read, texts map[*tree.Read]nameTexts, size int) bool {
	cases := 1
	var several []*tree.NameBinding
	for _, r := range reads {
		if texts[r].single() {
			continue
		}
		cases *= len(texts[r].texts)
		if !texts[r].listed || cases*size > p.clauseWork || !p.unread(*r, several) {
			return false
		}
		several = append(several, r.Named())
	}
	if len(several) > 0 {
		p.weighing.clauseWork -= cases * size
	}
	return true
}

// unread is whether nothing counted so far depends on the pick of the name a reads, which isn't one
// of also.
func (p poolCount) unread(a tree.Read, also []*tree.NameBinding) bool {
	b := a.Named()
	return b.Values() == nil && !slices.Contains(also, b) && p.given.of(newNameRead(a)) == nil &&
		!slices.ContainsFunc(p.names.order, func(earlier nameRead) bool { return earlier.b == b })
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
			one[reads[0]] = nameTexts{of[i : i+1], true}
			take(reads[1:], odds*t.odds)
		}
	}
	take(reads, odds)
}

// caseOf is the case of d's clause where each read of a name prints one of its texts.
func caseOf(d *tree.ValueDraw, texts map[*tree.Read]nameTexts, odds float64) clauseCase {
	longest := 0
	if lengths := d.Index().Lengths(); len(lengths) > 0 {
		longest = lengths[len(lengths)-1]
	}
	c := clauseCase{odds: odds, lo: rangeOf(d.Lo(), texts, longest), hi: rangeOf(d.Hi(), texts, longest)}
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

// rangeOf is the lengths e takes where its read prints one of texts. A length beyond any text's is
// cut to -1 or to one more than longest, which hold as few texts and as many.
func rangeOf(e tree.LengthEnd, texts map[*tree.Read]nameTexts, longest int) lengthRange {
	least, most := float64(e.N()), float64(e.N())
	if r := e.Read(); r != nil {
		least, most = lengthsIn(*r, texts[r])
	}
	cut := func(n float64) int { return int(min(max(math.Trunc(n), -1), float64(longest+1))) }
	return lengthRange{e.Read(), cut(least), cut(most)}
}

// lengthsIn is the least and the most length that texts, those a prints, spell.
func lengthsIn(a tree.Read, texts nameTexts) (least, most float64) {
	if !texts.listed {
		return provenLengths(a)
	}
	least, most = math.Inf(1), math.Inf(-1)
	for _, t := range texts.texts {
		n, err := strconv.ParseFloat(strings.TrimSpace(t.text), 64)
		if err != nil {
			return provenLengths(a)
		}
		least, most = min(least, n), max(most, n)
	}
	return least, most
}

// provenLengths is the bounds of the lengths a prints that the load of its clause proves.
func provenLengths(a tree.Read) (least, most float64) {
	bounds, err := lengthBounds(a)
	if err != nil {
		return math.Inf(-1), math.Inf(1)
	}
	return bounds[0], bounds[1]
}
