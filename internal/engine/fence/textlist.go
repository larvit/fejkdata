package fence

import "cmp"

// textList is the texts a draw of a pool prints, each once, with the odds the weighing gives it.
// known is false where the load doesn't list them: a draw joins several parts, reads the row a run
// fixes, weighs as certain beside an earlier read, or needs more of maxListWork than is left. Then
// the odds are those of the pool's paths, and two paths may print one text. A {seq()}'s texts are left out, since each is new.
type textList struct {
	known bool
	texts []weighedText
}

// weighedText is one text of a textList. A null is no text, not even the empty one.
type weighedText struct {
	text string
	null bool
	odds float64
}

// maxListWork bounds the work of listing texts in one phase of a count, since each of many reads may
// list the texts of one large table. A list costs the bytes of its texts, and textWork for each. The
// largest shipped table, en_US's streets, costs about a fifth of it. A list that needs more than
// what is left isn't made, and its pool is weighed by its paths.
const (
	maxListWork = 1 << 27
	textWork    = 32
)

// paidBy takes the work of listing l again, with more bytes added to each text, out of b, and is
// false where b doesn't hold it. Nothing is left of b then, so a later list fails at once.
func (l textList) paidBy(b *workBudget, more int) bool {
	if b == nil {
		return true
	}
	for _, t := range l.texts {
		if !b.take(len(t.text) + more + textWork) {
			b.left = 0
			return false
		}
	}
	return true
}

// always is the one text a prints, and false where it may print another or has no list. A null's text
// is the empty one.
func (a Pool) always() (text string, one bool) {
	if a.varies() || len(a.texts.texts) != 1 {
		return "", false
	}
	return a.texts.texts[0].text, true
}

// unlisted is a weighed by its paths, since its texts are too many to list.
func (a Pool) unlisted() Pool {
	a.texts, a.Repeats = textList{}, cmp.Or(a.Repeats, repeatsUnlisted)
	return a
}

// surrounded is v, whose template prints pre before each of printed and suf after it.
func (p poolCount) surrounded(v Pool, printed textList, pre, suf string) Pool {
	v.texts = printed
	if pre == "" && suf == "" {
		return v
	}
	if !printed.paidBy(&p.listWork, len(pre)+len(suf)) {
		return v.unlisted()
	}
	v.texts = textList{known: printed.known, texts: make([]weighedText, len(printed.texts))}
	for i, t := range printed.texts {
		v.texts.texts[i] = weighedText{text: pre + t.text + suf, odds: t.odds}
	}
	return v
}

// merged is l with the odds of equal texts added up into the first of them.
func (l textList) merged() textList {
	type printed struct {
		text string
		null bool
	}
	at := make(map[printed]int, len(l.texts))
	out := textList{known: l.known, texts: make([]weighedText, 0, len(l.texts))}
	for _, t := range l.texts {
		key := printed{t.text, t.null}
		if i, twice := at[key]; twice {
			out.texts[i].odds += t.odds
			continue
		}
		at[key] = len(out.texts)
		out.texts = append(out.texts, t)
	}
	return out
}

// spread is the odds of a draw over l's texts.
func (l textList) spread() odds {
	buckets := make([]oddsBucket, len(l.texts))
	for i, t := range l.texts {
		buckets[i] = oddsBucket{odds: t.odds, top: t.odds}
	}
	return merged(buckets)
}

// listed is a counted by l, the texts it prints, in place of its paths.
func (a Pool) listed(l textList) Pool {
	a.texts = l.merged()
	a.odds = a.texts.spread()
	if !a.endless() {
		a.Paths = float64(len(a.texts.texts))
	}
	return a
}

// rewritten is a after rewrite, a transform, which may print one text for several. A nil rewrite
// changes no text.
func (p poolCount) rewritten(a Pool, rewrite func(string) string) Pool {
	if rewrite == nil || !a.texts.known {
		return a
	}
	if !a.texts.paidBy(&p.listWork, 0) {
		return a.unlisted()
	}
	out := textList{known: true, texts: make([]weighedText, len(a.texts.texts))}
	for i, t := range a.texts.texts {
		out.texts[i] = weighedText{text: rewrite(t.text), odds: t.odds}
	}
	return a.listed(out)
}

// asCertain is a weighed as one value, which an earlier read may have fixed.
func (a Pool) asCertain() Pool {
	if _, one := a.always(); one {
		return a
	}
	a.odds, a.texts = certain, textList{}
	return a
}
