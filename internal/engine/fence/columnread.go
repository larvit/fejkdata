package fence

import (
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/mistakes"
	"github.com/larvit/fejkdata/internal/proven"
)

// checkReadColumns runs check on two kinds of column that items read: a column of another category,
// and a choice of columns reached through a choice in their own record. items are those of one column,
// called name, and at is the place of its record. check gets the other category's place and column
// name for the first kind, and at and name for the second.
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
