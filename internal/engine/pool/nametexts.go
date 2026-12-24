package fence

import (
	"github.com/larvit/fejkdata/internal/engine/load"
	"github.com/larvit/fejkdata/internal/engine/tree"
)

// nameTexts is the texts a read of a name can print, each once, with the odds of it. It isn't
// listed where the load can't tell them all. work is what trying took, in the unit of
// load.ListNameTexts.
type nameTexts struct {
	texts  []nameText
	listed bool
	work   int
}

// single is whether the read always prints one text.
func (t nameTexts) single() bool { return t.listed && len(t.texts) == 1 }

type nameText struct {
	text string
	odds float64
}

// maxTextNodes caps the work of listing the texts of one read, in the unit of load.ListNameTexts, and
// so the number of texts too. It allows four units for each row of a table of 65 536 rows. A row takes
// one to go through, and one or more for each time a format joins its text to another.
const maxTextNodes = 1 << 18

// textsOf lists the texts a, a read of a name, can print under the picks given. It lists none for a
// name bound to a filtered draw. load.ListNameTexts lists them, and says which it can't list. The
// work comes out of clauseWork, since each of many clauses may list a name.
func (p poolCount) textsOf(a tree.Read) nameTexts {
	if a.Named().Values() != nil {
		return nameTexts{}
	}
	read := newNameRead(a)
	g := p.given.of(read)
	leaves, leafOdds := g.leaves(a, read)
	limit := min(maxTextNodes, p.clauseWork.left)
	texts, odds, work, listed := load.ListNameTexts(leaves, leafOdds, nameRows{p.ofGiven(a, g)}, limit)
	p.clauseWork.left -= work
	if !listed || len(texts) == 0 {
		return nameTexts{work: work}
	}
	of := make([]nameText, len(texts))
	for i, text := range texts {
		of[i] = nameText{text, odds[i]}
	}
	return nameTexts{of, true, work}
}

// nameRows is the load.NameRows of the read that poolCount counts.
type nameRows struct{ poolCount }

func (r nameRows) Under(a tree.Read) load.NameRows { return nameRows{r.of(a)} }

func (r nameRows) RowsOf(t *tree.Table) (rows load.WeighedRows, known bool) {
	if r.fixes(t) {
		r.readFixed = true
		return load.WeighedRows{}, false
	}
	if r.descent.first.how == givenRow && !t.RunWrote() {
		under, weights := r.rowsUnder(t.Rows(), r.descent)
		return load.WeighedRows{N: len(under), At: func(i int) (int, float64) { return under[i], weights[i] }}, true
	}
	weight, bounds := r.rowOdds(t)
	return load.WeighedRows{N: t.Rows().Len(), At: func(row int) (int, float64) { return row, weight(row) }}, !bounds
}
