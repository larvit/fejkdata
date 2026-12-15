package load

import (
	"fmt"
	"maps"
	"slices"

	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
	"github.com/larvit/fejkdata/internal/jsonvalue"
)

// withoutUnique is o without its "unique", and whether that was true. It also refuses o where
// a field and an option of it clash, as besideOptions does.
func withoutUnique(o jsonvalue.Object, pos position) (jsonvalue.Object, bool, error) {
	o, unique, err := takeUnique(o, pos)
	if err != nil {
		return o, false, err
	}
	o, err = besideOptions(o)
	return o, unique, err
}

// takeUnique reads a template's "unique" and returns the object without it. Only a JSON boolean
// is the option: the shipped email and username categories hold a field named unique, so until
// item 836 removes those fields any other value stays a field, and "unique" is not in isOption.
// It belongs on a record's written column, the one place a run can keep rows apart; anywhere
// else it fails, true or false, rather than be ignored or leave a read of {unique} with no field.
func takeUnique(o jsonvalue.Object, pos position) (jsonvalue.Object, bool, error) {
	unique, isOption := o.Fields["unique"].(bool)
	if !isOption {
		return o, false, nil
	}
	if !pos.takesUnique {
		return o, false, fmt.Errorf(`"unique": %t is an option of a record's column, one a run writes: write it in a template directly under "columns", not in a choice item, a hidden field, a field under a column or the record itself; a field cannot be named "unique" and hold true or false, so give such a field another name, or write its value as the string "%t"`, unique, unique)
	}
	rest := jsonvalue.Object{Keys: slices.DeleteFunc(slices.Clone(o.Keys), func(k string) bool { return k == "unique" }), Fields: maps.Clone(o.Fields)}
	delete(rest.Fields, "unique")
	return rest, unique, nil
}

// ListValues lists every text n prints, each once, with the odds of a draw printing it, in the
// order a walk of n first reaches them. It is false where n prints more than limit texts, or where
// a walk cannot list them: n draws through a builtin call, a clause or a name.
func ListValues(n tree.Node, limit int) (texts []string, odds []float64, listed bool) {
	w := &valueWalk{finds: tree.NewLoadFinds(), seen: map[tree.Node]bool{}, product: true, limit: limit}
	if err := w.walk(n, nil, 1, "", ""); err != nil {
		return nil, nil, false
	}
	at := make(map[string]int, len(w.out))
	for _, v := range w.out {
		i, twice := at[v.text]
		if !twice {
			i, at[v.text] = len(texts), len(texts)
			texts, odds = append(texts, v.text), append(odds, 0)
		}
		odds[i] += v.weight
	}
	return texts, odds, true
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
	part := &valueWalk{finds: w.finds, seen: w.seen, product: true, limit: w.limit}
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
