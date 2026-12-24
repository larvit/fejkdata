package fence

import (
	"errors"

	"github.com/larvit/fejkdata/internal/engine/pool"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/mistakes"
)

// checkUnique refuses each of a record's unique columns whose values the load cannot count: a run
// could neither say at load that it asks for more rows than the column has values, nor deal them.
func checkUnique(at mistakes.Place, n tree.Node, counter pool.Counter) error {
	t, ok := n.(*tree.Template)
	if !ok {
		return nil
	}
	var refused []error
	for _, c := range t.Columns() {
		if field, isTemplate := c.Field().(*tree.Template); !isTemplate || !field.Unique() {
			continue
		}
		if doubt := counter.Count(c.Field()).Doubt; doubt != "" {
			refused = append(refused, at.Errorf(": column %q: unique: %s, so the load cannot count the values the column prints; write the values out, or add {seq()} to the column's format, which makes every value new", c.Name(), doubt))
		}
	}
	return errors.Join(refused...)
}
