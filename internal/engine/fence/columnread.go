package fence

import (
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/mistakes"
	"github.com/larvit/fejkdata/internal/proven"
)

// checkReadColumns runs check on the column of another category that each of items reads, and on
// the choice of columns that an item of its own column, the one called name, reads through a choice.
func checkReadColumns(at mistakes.Place, name string, items []*tree.Template, check func(at mistakes.Place, name string, column tree.Node) error) error {
	for _, it := range items {
		r := it.ReadsColumn()
		switch {
		case r == nil:
		case r.Category() != "":
			if err := check(mistakes.Place{Root: r.Category()}, r.Field(), r.Column()); err != nil {
				return err
			}
		case r.Spread():
			if err := check(at, name, r.Column()); err != nil {
				return err
			}
		}
	}
	return nil
}

// proveColumnItem proves what a column item renders or, where the item is a column read, the column it reads.
func (p *valueProof) proveColumnItem(t *tree.Template) proven.Facts {
	r := t.ReadsColumn()
	if r == nil {
		return p.prove(t)
	}
	return p.proveColumn(r.Column())
}
