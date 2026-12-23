package load

import (
	"errors"
	"fmt"

	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
	"github.com/larvit/fejkdata/internal/jsonvalue"
)

// compileColumn compiles v, a column a record writes, and hands its "unique" to the column's
// template. A column of a struct's tags refuses it: FakeStruct fills one struct a call, so it has
// no rows to keep apart.
func compileColumn(v any, pos position) (tree.Node, error) {
	o, _ := v.(jsonvalue.Object)
	raw, written := o.Fields["unique"]
	if !written || !pos.allows().unique {
		return compileItem(v, pos)
	}
	unique, isBool := raw.(bool)
	switch {
	case !isBool:
		return nil, fmt.Errorf(`"unique" is an option and takes true or false, not %s; a field cannot be named "unique"`, jsonvalue.Kind(raw))
	case pos == inGoColumn:
		return nil, fmt.Errorf(`"unique": %t keeps a column's values apart across a run's rows, and FakeStruct fills one struct a call; drop "unique" from the tag, or draw the rows from a JSON template with FakeRows`, unique)
	}
	if _, err := weightOf(v); err != nil {
		return nil, err
	}
	rest, _ := o.Without("unique").Any().(jsonvalue.Object)
	return compileTemplate(rest, pos, unique)
}

// refuseUnique fails where o holds a "unique", whatever it holds, since compileColumn has taken off
// the one a record's column holds.
func refuseUnique(o jsonvalue.Object) error {
	if _, written := o.Fields["unique"]; !written {
		return nil
	}
	return errors.New(`"unique" is an option of a record's column, one a run writes: write it in a template directly under "columns", not in a choice item, a hidden field, a field under a column or the record itself; a field cannot be named "unique", so give such a field another name`)
}

// ListValues lists every text n prints, each once, with the odds of a draw printing it, in the
// order a walk of n first reaches them. It is false where n prints more than limit texts, or where
// a walk cannot list them: n draws through a builtin call, a clause or a name. A run deals a unique
// column from the list. ListNameTexts lists what a name prints, by the same walk, and its doc says
// how the two differ.
func ListValues(n tree.Node, limit int) (texts []string, odds []float64, listed bool) {
	w := newListing(limit, nil)
	if err := w.walk(n, nil, 1, "", ""); err != nil {
		return nil, nil, false
	}
	texts, odds = distinct(w.out)
	return texts, odds, true
}

// newListing is a walk of a finished tree that lists at most limit texts. Parameter name is nil but
// for ListNameTexts.
func newListing(limit int, name *nameListing) *valueWalk {
	return &valueWalk{finds: tree.NewLoadFinds(), seen: map[tree.Node]bool{}, product: true, limit: limit, name: name}
}

// distinct is each text of values once, in order, with its weights added.
func distinct(values []weightedText) (texts []string, odds []float64) {
	at := make(map[string]int, len(values))
	for _, v := range values {
		i, twice := at[v.text]
		if !twice {
			i, at[v.text] = len(texts), len(texts)
			texts, odds = append(texts, v.text), append(odds, 0)
		}
		odds[i] += v.weight
	}
	return texts, odds
}

// walkProduct lists t's format as every combination of what its tokens print.
func (w *valueWalk) walkProduct(t *tree.Template, weight float64, pre, suf string) error {
	texts := []weightedText{{pre, weight}}
	ops := w.finds.Of(t).Compiled().Ops()
	for i := range ops {
		part, err := w.partValues(t, &ops[i])
		if err != nil {
			return err
		}
		if len(texts)*len(part) > w.most() {
			return fmt.Errorf("%q renders more than %d values", t.Format(), w.most())
		}
		if err := w.name.spendJoined(texts, part); err != nil {
			return err
		}
		texts = combined(texts, part)
	}
	for _, v := range texts {
		if err := w.emit(v.text+suf, v.weight); err != nil {
			return err
		}
	}
	return nil
}

// partValues lists what the op o of t prints: its text, or the values of a plain read. A read
// through a name is refused, since two reads of one name print parts of one draw, not every
// combination.
func (w *valueWalk) partValues(t *tree.Template, o *tree.Op) ([]weightedText, error) {
	tok := o.Token()
	if tok.Kind == grammar.LiteralRun {
		return []weightedText{{tok.Lit, 1}}, nil
	}
	if err := refuseOwnDraw(t, tok); err != nil {
		return nil, err
	}
	part := &valueWalk{finds: w.finds, seen: w.seen, product: true, limit: w.limit, name: w.name}
	for _, a := range o.Alternatives() {
		if tok.Kind != grammar.PathRead || a.Kind() == tree.NamedRead {
			return nil, fmt.Errorf("%q reads {%s} through a name, which keeps one draw for a whole render", t.Format(), tok.Body)
		}
		if err := part.walkRead(t, a, 1/float64(len(o.Alternatives())), "", ""); err != nil {
			return nil, err
		}
	}
	return part.out, nil
}

// combined is each text of before followed by each of after.
func combined(before, after []weightedText) []weightedText {
	out := make([]weightedText, 0, len(before)*len(after))
	for _, b := range before {
		for _, a := range after {
			out = append(out, weightedText{b.text + a.text, b.weight * a.weight})
		}
	}
	return out
}
