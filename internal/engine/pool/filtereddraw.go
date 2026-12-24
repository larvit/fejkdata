package pool

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"github.com/larvit/fejkdata/internal/avoid"
	"github.com/larvit/fejkdata/internal/engine/tree"
)

// maxClauseWork bounds the work of weighing the where clauses in one phase of a count: listing the
// texts of the names a clause reads, caseWork for each case it is weighed in, and the parts
// leftOutByEach cuts texts into. A clause that needs more than what is left is weighed in one case, its
// worst, which still goes through the clause's texts.
const maxClauseWork = 1 << 21

// workBudget is what is left of maxClauseWork, or of maxListWork, in one phase of a count. A count
// has up to three phases, each with the whole of it: the count of each read by itself, the count
// that plans the picks to weigh reads together under, and the count under those picks.
type workBudget struct{ left int }

// take spends work and returns true. Where less than work is left, it doesn't spend any and returns
// false.
func (b *workBudget) take(work int) bool {
	if work > b.left {
		return false
	}
	b.left -= work
	return true
}

// countFiltered counts what member member of d's draw prints, counted from 1: the texts between the
// clause's length ends, an end that reads a name left open, and what the fallback prints where the
// clause leaves out a name's string. It weighs them in each of the clause's cases.
func (p poolCount) countFiltered(d *tree.ValueDraw, member int) Pool {
	texts := drawnTexts(d)
	v := Pool{Paths: float64(len(texts))}
	shares, fallsBack := make([]float64, len(texts)), 0.0
	if p.weigh {
		v.reads = p.eachClauseCase(d, func(c clauseCase) {
			passing := p.passingIn(d, c)
			passing.addShares(shares, texts, member)
			fallsBack += c.odds * passing.fallbackWeight(member)
		})
	}
	passing := textsWithShares(d, texts, shares, p.weigh)
	if d.MayFallBack() {
		other := p.after(v.reads).countFallback(d.Fallback())
		v.reads = v.reads.and(other.reads)
		if other.Doubt != "" {
			other.reads = v.reads
			return other
		}
		v.Paths += other.Paths
		v.Repeats = other.Repeats
		passing.add(other, fallsBack)
	}
	if !passing.list.paidBy(&p.listWork, 0) {
		passing.list = textList{}
		v = v.unlisted()
	}
	return passing.of(v)
}

// filteredTexts is what a filtered draw prints, as buckets and, where list is known, by text.
type filteredTexts struct {
	parts []oddsBucket
	list  textList
}

// textsWithShares holds each of texts, of d's index, with its share of a draw.
func textsWithShares(d *tree.ValueDraw, texts []drawnText, shares []float64, weigh bool) filteredTexts {
	f := filteredTexts{parts: make([]oddsBucket, 0, len(texts)), list: textList{known: weigh}}
	for i, share := range shares {
		f.parts = append(f.parts, oddsBucket{odds: share, top: share})
		if weigh {
			f.list.texts = append(f.list.texts, weighedText{text: d.Index().Texts()[texts[i].i], odds: share})
		}
	}
	return f
}

// add adds what a fallback prints, which holds share of the draws.
func (f *filteredTexts) add(fallback Pool, share float64) {
	f.parts = addPart(f.parts, fallback.odds, share)
	f.list.known = f.list.known && fallback.texts.known
	for _, t := range fallback.texts.texts {
		t.odds *= share
		f.list.texts = append(f.list.texts, t)
	}
}

// of is v, weighed by f.
func (f filteredTexts) of(v Pool) Pool {
	if f.list.known {
		return v.listed(f.list)
	}
	v.odds = merged(f.parts)
	return v
}

// countFallback counts what a where clause's fallback prints: its read, or its one text.
func (p poolCount) countFallback(fallback tree.Fallback) Pool {
	if r := fallback.Read(); r != nil {
		return p.countRead(*r)
	}
	return p.text(fallback.Text())
}

// drawnText is one text the load counts of a draw: the index of its first entry in the draw's
// index, and its odds.
type drawnText struct {
	i    int
	odds float64
}

// drawnTexts is the texts of d's index between the clause's length ends, an end that reads a name
// left open, as the load counts them: each entry on its own. Where a run's rows are among the
// values, many rows may hold the same text, so the entries of one text count once, with their odds
// added, as rowsCounted counts a plain read of those rows.
func drawnTexts(d *tree.ValueDraw) []drawnText {
	x := d.Index()
	from, to := x.Span(endOr(d.Lo(), 0), endOr(d.Hi(), math.MaxInt))
	texts := make([]drawnText, 0, to-from)
	at := map[string]int{}
	for i := from; i < to; i++ {
		if !d.RunWrote() {
			texts = append(texts, drawnText{i, x.Odds(i)})
			continue
		}
		k, seen := at[x.Texts()[i]]
		if seen {
			texts[k].odds += x.Odds(i)
			continue
		}
		at[x.Texts()[i]] = len(texts)
		texts = append(texts, drawnText{i, x.Odds(i)})
	}
	return texts
}

// endOr is the length e holds, or n where e reads it from a name.
func endOr(e tree.LengthEnd, n int) int {
	if e.Read() != nil {
		return n
	}
	return e.N()
}

// passing is the texts of a draw that may pass its clause in one case.
type passing struct {
	d     *tree.ValueDraw
	in    clauseCase
	from  int       // the first entry of the widest span the case allows
	cum   []float64 // the odds of the entries that pass before entry from+i
	holds []bool    // whether entry from+i passes
	left  []leftOut // what each string the case doesn't fix leaves out
}

// leftOut bounds what a string leaves out of the entries that pass, where the string may be any of
// several. entries is the most entries one of them leaves out. by is what each of them leaves out,
// the highest odds first. Where the load can't tell, by is empty, and every is the odds of all the
// entries that pass.
type leftOut struct {
	entries int
	every   float64
	by      []leftOutBy
}

type leftOutBy struct {
	text    string
	odds    float64
	entries int
}

// beside is the most odds the string leaves out where text prints, so where text doesn't hold it.
func (l leftOut) beside(text string) float64 {
	for _, by := range l.by {
		if !strings.Contains(text, by.text) {
			return by.odds
		}
	}
	return l.every
}

func (p poolCount) passingIn(d *tree.ValueDraw, c clauseCase) *passing {
	x := d.Index()
	from, to := x.Span(c.lo.least, c.hi.most)
	to = max(from, to)
	s := &passing{d: d, in: c, from: from, cum: make([]float64, 1, to-from+1), holds: make([]bool, to-from)}
	for i := range s.holds {
		odds := 0.0
		if !avoid.HoldsAny(x.Texts()[from+i], c.without) {
			s.holds[i], odds = true, x.Odds(from+i)
		}
		s.cum = append(s.cum, s.cum[i]+odds)
	}
	for _, texts := range c.either {
		s.left = append(s.left, p.leftOutOf(s, texts))
	}
	return s
}

// addShares adds to shares what each of texts weighs as member member of the draw, times the odds of
// the case. A draw takes a text by its share of the odds of the texts that pass and that no earlier
// member took. Where the load doesn't know which those are, a text weighs the largest share a draw
// can give it: its odds over those of the narrowest span that holds its length, less the most the
// other texts left out and taken can hold. For a text of several entries, takenBeside counts its
// other entries among the others, so the share is still a bound.
func (s *passing) addShares(shares []float64, texts []drawnText, member int) {
	taken := s.takenBeside(member)
	x := s.d.Index()
	first, _ := slices.BinarySearchFunc(texts, s.from, func(t drawnText, from int) int { return cmp.Compare(t.i, from) })
	for k, t := range texts[first:] {
		if t.i >= s.from+len(s.holds) {
			return
		}
		if s.holds[t.i-s.from] {
			beside := s.spanOdds(x.Lengths()[t.i]) - taken(t.i)
			for _, left := range s.left {
				beside -= left.beside(x.Texts()[t.i])
			}
			shares[first+k] += s.in.odds * t.odds / max(t.odds, beside)
		}
	}
}

// spanOdds is the odds of the texts that pass in the narrowest span the case allows that holds length n.
func (s *passing) spanOdds(n int) float64 {
	from, to := s.d.Index().Span(min(n, s.in.lo.most), max(n, s.in.hi.least))
	return s.cum[to-s.from] - s.cum[from-s.from]
}

// takenBeside is, for text i of the draw's index, the most odds that the strings the clause leaves
// out by "not" and the earlier members of member member's draw can take beside it: the likeliest
// other texts, one for each string, and the likeliest other entries, one for each member. A string
// leaves out every entry of the text it equals, so it takes their odds added.
func (s *passing) takenBeside(member int) func(i int) float64 {
	nots := len(s.d.Strings().Not())
	if nots == 0 && member == 1 {
		return func(int) float64 { return 0 }
	}
	x := s.d.Index()
	texts := make(map[string]float64)
	var entries []float64
	for i, holds := range s.holds {
		if holds {
			texts[x.Texts()[s.from+i]] += x.Odds(s.from + i)
			entries = append(entries, x.Odds(s.from+i))
		}
	}
	each := make([]float64, 0, len(texts))
	for _, o := range texts {
		each = append(each, o)
	}
	left := likeliestOf(each, nots)
	taken := likeliestOf(entries, member-1)
	return func(i int) float64 {
		return left.besides(texts[x.Texts()[i]]) + taken.besides(x.Odds(i))
	}
}

// leftOutOf bounds what one of names leaves out of the entries of s that pass.
func (p poolCount) leftOutOf(s *passing, names nameTexts) leftOut {
	by, counted := p.leftOutByEach(s, names)
	if !counted {
		return leftOut{entries: len(s.holds), every: s.cum[len(s.holds)]}
	}
	var left leftOut
	for _, one := range by {
		left.entries = max(left.entries, one.entries)
		left.by = append(left.by, *one)
	}
	slices.SortFunc(left.by, func(a, b leftOutBy) int { return cmp.Or(cmp.Compare(b.odds, a.odds), cmp.Compare(a.text, b.text)) })
	return left
}

// leftOutByEach is what each of names that an entry of s holds leaves out. It cuts each entry's text into
// its parts as long as one of names, so it doesn't compare each text with each name. It isn't
// counted where names aren't listed, or where the parts are more than what is left of maxClauseWork.
func (p poolCount) leftOutByEach(s *passing, names nameTexts) (by map[string]*leftOutBy, counted bool) {
	if !names.listed {
		return nil, false
	}
	by, sizes := byText(names.texts)
	x := s.d.Index()
	for i, holds := range s.holds {
		if !holds {
			continue
		}
		text := x.Texts()[s.from+i]
		if !p.clauseWork.take(lookUpWork(text, sizes)) {
			return nil, false
		}
		for one := range heldIn(text, sizes, by) {
			one.odds += x.Odds(s.from + i)
			one.entries++
		}
	}
	return by, true
}

// byText is an empty leftOutBy for each of texts, by its text, and the lengths of texts.
// The clause ignores an empty string.
func byText(texts []nameText) (by map[string]*leftOutBy, sizes map[int]bool) {
	by, sizes = map[string]*leftOutBy{}, map[int]bool{}
	for _, t := range texts {
		if t.text != "" {
			by[t.text] = &leftOutBy{text: t.text}
			sizes[len(t.text)] = true
		}
	}
	return by, sizes
}

// lookUpWork is the work of heldIn, in the unit of maxClauseWork: the text's length for each size, and
// for each part it looks up, one unit per 16 bytes, since a look-up reads the whole part.
// It doesn't overflow, since maxTextNodes holds a name's texts, and so the sum of sizes, to 4 MiB.
func lookUpWork(text string, sizes map[int]bool) int {
	const bytesPerUnit = 16
	work := len(text) * len(sizes)
	for size := range sizes {
		work += max(0, len(text)-size+1) * (size / bytesPerUnit)
	}
	return work
}

// heldIn is those of by that text holds, whose texts are as long as one of sizes.
func heldIn(text string, sizes map[int]bool, by map[string]*leftOutBy) map[*leftOutBy]bool {
	held := map[*leftOutBy]bool{}
	for size := range sizes {
		for at := 0; at+size <= len(text); at++ {
			if one := by[text[at:at+size]]; one != nil {
				held[one] = true
			}
		}
	}
	return held
}

// fallbackWeight bounds the odds that member member of the draw prints the fallback: 0 where every
// span the case allows holds more texts than the clause's strings and the earlier members can take,
// and 1 elsewhere. A string leaves out every entry of the text it equals, so the texts are counted
// once each.
func (s *passing) fallbackWeight(member int) float64 {
	taken := len(s.d.Strings().Not()) + member - 1
	for _, left := range s.left {
		taken += left.entries
	}
	if s.in.lo.read == nil || s.in.lo.read != s.in.hi.read {
		return s.spentWeight(s.in.lo.most, s.in.hi.least, taken)
	}
	for n := s.in.lo.least; n <= s.in.lo.most; n++ {
		if s.spentWeight(n, n, taken) > 0 {
			return 1
		}
	}
	return 0
}

// spentWeight is 0 where more than taken texts lo to hi long pass, and 1 elsewhere.
func (s *passing) spentWeight(lo, hi, taken int) float64 {
	from, to := s.d.Index().Span(lo, hi)
	seen := map[string]bool{}
	for i := from; i < to; i++ {
		if s.holds[i-s.from] {
			seen[s.d.Index().Texts()[i]] = true
		}
		if len(seen) > taken {
			return 0
		}
	}
	return 1
}

// likeliest is the likeliest of some texts: their odds added, the least of them, and the odds of
// the likeliest text after them.
type likeliest struct {
	sum, least, next float64
}

// likeliestOf is the k likeliest of odds, which it sorts.
func likeliestOf(odds []float64, k int) likeliest {
	l := likeliest{least: math.Inf(1)}
	k = min(k, len(odds))
	if k <= 0 {
		return l
	}
	slices.SortFunc(odds, func(a, b float64) int { return cmp.Compare(b, a) })
	for _, o := range odds[:k] {
		l.sum += o
	}
	l.least = odds[k-1]
	if k < len(odds) {
		l.next = odds[k]
	}
	return l
}

// besides is the odds of the likeliest texts beside one of odds o, which may be one of them.
func (l likeliest) besides(o float64) float64 {
	if o >= l.least {
		return l.sum - o + l.next
	}
	return l.sum
}
