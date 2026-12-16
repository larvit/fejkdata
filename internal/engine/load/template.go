package load

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/larvit/fejkdata/internal/datatype"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
	"github.com/larvit/fejkdata/internal/jsonvalue"
	"github.com/larvit/fejkdata/internal/mistakes"
	"math"
	"slices"
	"strings"
)

// compileTemplate compiles a template object. unique is the "unique" compileColumn took off it.
func compileTemplate(o jsonvalue.Object, pos position, unique bool) (tree.Node, error) {
	if _, isTable := o.Fields["rows"]; isTable {
		return nil, fmt.Errorf("rows names a TSV beside a category's file, so only a category is a table; an inline template has no file beside it")
	}
	o, err := besideOptions(o)
	if err != nil {
		return nil, err
	}
	m := o.Fields
	opts, err := readOptions(m, pos)
	if err != nil {
		return nil, err
	}
	fieldPos := inFormat
	if opts.repeat == 1 {
		fieldPos = pos.fieldPosition()
	}
	fields, hiddens, err := compileFields(m, fieldPos)
	if err != nil {
		return nil, err
	}
	toks, unbound, err := parseChecked(opts.format, fields)
	if err != nil {
		return nil, err
	}
	return tree.NewTemplate(tree.TemplateSyntax{Format: opts.format, Tokens: toks, Fields: fields, Written: writtenFields(o.Keys), Hiddens: hiddens, Repeat: opts.repeat, RowWeight: opts.rowWeight, Separator: opts.separator, DataType: opts.datatype, IsRecord: fieldPos.column(), Unbound: unbound, Unique: unique}), nil
}

// writtenFields is the keys of a template object that name a field, not an option, in the order written.
func writtenFields(keys []string) []string {
	var written []string
	for _, k := range keys {
		if !isOption(k) {
			written = append(written, k)
		}
	}
	return written
}

type templateOptions struct {
	datatype  *datatype.DataType
	format    string
	repeat    int
	rowWeight string
	separator string
}

func readOptions(m map[string]any, pos position) (templateOptions, error) {
	var o templateOptions
	format, ok := m["format"].(string)
	if !ok {
		return o, missingFormat(m)
	}
	o.format = format
	repeat, err := repeatOf(m)
	if err != nil {
		return o, err
	}
	o.repeat = repeat
	if o.datatype, err = datatypeOf(m, pos); err != nil {
		return o, err
	}
	if o.rowWeight, err = rowWeight(m); err != nil {
		return o, err
	}
	if o.separator, err = separatorOf(m); err != nil {
		return o, err
	}
	_, err = outputOf(m) // checked here; it counts only on the template a run writes, where SplitRun reads it
	return o, err
}

// separatorOf reads a template's "separator" (default empty): what stands between two repeats.
func separatorOf(m map[string]any) (string, error) {
	sv, ok := m["separator"]
	if !ok {
		return "", nil
	}
	separator, isString := sv.(string)
	if !isString {
		return "", fmt.Errorf("separator must be a string, not %s", jsonvalue.Kind(sv))
	}
	return separator, nil
}

// compileFields compiles the fields beside the options, and those the "hidden" option holds, which
// it also names in hiddens. A key of hidden that is an option name fails, as a field cannot take it.
// A record's fields beside the options are the columns it writes, which compileColumn compiles.
// It reports every field it refuses, in the order of their names.
func compileFields(m map[string]any, pos position) (fields map[string]tree.Node, hiddens map[string]bool, err error) {
	if _, old := m["let"]; old {
		return nil, nil, errors.New("the option let is now named hidden")
	}
	written := compileItem
	if _, isRecord := m["columns"]; isRecord {
		written = compileColumn
	}
	fields = make(map[string]tree.Node, len(m))
	var refused refusedFields
	refused.compileInto(fields, m, pos, true, written)
	if hidden, hasHidden := m["hidden"]; hasHidden {
		held, ok := jsonvalue.Fields(hidden)
		if !ok {
			return nil, nil, errors.Join(refused.joined(), fmt.Errorf("hidden is an option and takes an object of fields, not %s; a field cannot be named \"hidden\"", jsonvalue.Kind(hidden)))
		}
		refused.compileInto(fields, held, pos, false, compileItem)
		hiddens = make(map[string]bool, len(held))
		for k := range held {
			hiddens[k] = true
		}
	}
	if err := refused.joined(); err != nil {
		return nil, nil, err
	}
	return fields, hiddens, nil
}

// refusedFields is the mistakes of the fields that compileInto refused.
type refusedFields []refusedField

type refusedField struct {
	name string
	err  error
}

// compileInto compiles each field of raw into fields with compile, skipping the options where
// skipOptions and refusing them otherwise. A refused field stays in fields as a nil node, so a
// twin of it is still found; the fields are dropped with the error.
func (r *refusedFields) compileInto(fields map[string]tree.Node, raw map[string]any, pos position, skipOptions bool, compile func(any, position) (tree.Node, error)) {
	for _, k := range tree.SortedNames(raw) {
		if isOption(k) && skipOptions {
			continue
		}
		n, err := compileField(fields, k, raw[k], pos, compile)
		if err != nil {
			*r = append(*r, refusedField{k, err})
		}
		fields[k] = n
	}
}

// joined is each refused field's mistakes in one error, in the order of the fields' names.
func (r refusedFields) joined() error {
	slices.SortStableFunc(r, func(a, b refusedField) int { return strings.Compare(a.name, b.name) })
	errs := make([]error, len(r))
	for i, f := range r {
		errs[i] = f.err
	}
	return errors.Join(errs...)
}

// compileField compiles the field k of a template, or the hidden field k where k is an option.
func compileField(fields map[string]tree.Node, k string, v any, pos position, compile func(any, position) (tree.Node, error)) (tree.Node, error) {
	if isOption(k) {
		return nil, fmt.Errorf("hidden holds fields, and %s; name the field otherwise", optionPhrase(k))
	}
	if err := grammar.CheckIdentifier(k); err != nil {
		return nil, fmt.Errorf("field %w", err)
	}
	if _, twice := fields[k]; twice {
		return nil, fmt.Errorf("field %q is in hidden and outside it; write it once", k)
	}
	n, err := compile(v, pos)
	return n, mistakes.Prefix(fmt.Sprintf("field %q", k), err)
}

// repeatOf reads a template's "repeat" (default 1): how many times its format
// is rendered and concatenated. A present one must be an integer of 0 or more.
func repeatOf(m map[string]any) (int, error) {
	r, written, err := repeatNumber(m)
	if err != nil {
		return 0, err
	}
	if r > MaxRepeat { // caps the renders one repeat asks for; fence.RepeatCheck bounds what nested ones multiply to
		return 0, fmt.Errorf("repeat %v exceeds the maximum %d", written, MaxRepeat)
	}
	return int(r), nil
}

// repeatNumber reads a "repeat" as it is written, uncapped: 1 where m holds none.
func repeatNumber(m map[string]any) (r float64, written any, err error) {
	rv, ok := m["repeat"]
	if !ok {
		return 1, nil, nil
	}
	r, ok = numberOf(rv)
	if !ok {
		return 0, nil, fmt.Errorf("repeat must be a number, not %s", jsonvalue.Kind(rv))
	}
	if err := notTiny("repeat", rv, r); err != nil {
		return 0, nil, err
	}
	if !isCount(r) {
		return 0, nil, fmt.Errorf("repeat must be an integer of 0 or more, got %v", rv)
	}
	return r, rv, nil
}

func isCount(r float64) bool {
	return !math.IsNaN(r) && !math.IsInf(r, 0) && r >= 0 && r == math.Trunc(r)
}

// weightOf reads a node's "weight" (default 1) from its raw JSON form. Only
// template objects carry weight; a present one must be finite and not negative, save a record's
// text weight, which rowWeightOf reads and which weighs no choice.
func weightOf(raw any) (float64, error) {
	m, ok := jsonvalue.Fields(raw)
	if !ok {
		return 1, nil
	}
	wv, ok := m["weight"]
	if !ok {
		return 1, nil
	}
	if _, named := rowWeightOf(m); named {
		return 1, nil
	}
	w, ok := numberOf(wv)
	if !ok {
		return 0, fmt.Errorf(`weight is an option and takes a number, not %s; a field cannot be named "weight"`, jsonvalue.Kind(wv))
	}
	if w < 0 || math.IsInf(w, 0) {
		return 0, fmt.Errorf("weight must be a finite number of 0 or more, got %v", wv)
	}
	return w, notTiny("weight", wv, w)
}

// rowWeightOf is the column a record's "weight" names, where m is a record whose weight is a
// text. A table's "weight" names the column its rows weigh by, and a record's does the same for
// the rows a run writes of it, which a child template picks from. Outside a run it does nothing.
// A bench of four readers seated as the README's audience chose this key, all four, over a flag
// and over a key of its own such as "run-weight": the table's key already means this. The choice
// is valid while a record takes no number weight of its own.
func rowWeightOf(m map[string]any) (column string, named bool) {
	if _, isRecord := m["columns"]; !isRecord {
		return "", false
	}
	column, named = m["weight"].(string)
	return column, named
}

// rowWeight is rowWeightOf's column, refused where the record m holds no such column or hidden field.
func rowWeight(m map[string]any) (string, error) {
	column, named := rowWeightOf(m)
	if !named {
		return "", nil
	}
	hidden, _ := jsonvalue.Fields(m["hidden"])
	_, isColumn := m[column]
	_, isHidden := hidden[column]
	if isOption(column) || !isColumn && !isHidden {
		return "", fmt.Errorf("weight names %q, and this record holds no such column or hidden field", column)
	}
	return column, nil
}

// notTiny refuses the number v of option name where grammar.Underflows does.
func notTiny(name string, v any, f float64) error {
	if grammar.Underflows(string(v.(json.Number)), f) {
		return fmt.Errorf("%s %s is too close to 0 to tell from it", name, v)
	}
	return nil
}

// numberOf reads a JSON number, one too large for a float64 as an infinity.
func numberOf(v any) (float64, bool) {
	n, ok := v.(json.Number)
	if !ok {
		return 0, false
	}
	f, _ := n.Float64()
	return f, true
}

// optionPhrase says what an option name is: let is the retired name of hidden, and stays reserved
// so that a template written with it fails rather than turns into a field.
func optionPhrase(name string) string {
	if name == "let" {
		return `"let" was the option now named hidden`
	}
	return fmt.Sprintf("%q is an option", name)
}

func isOption(name string) bool {
	switch name {
	case "columns", "datatype", "format", "hidden", "let", "output", "repeat", "separator", "weight":
		return true
	}
	return false
}
