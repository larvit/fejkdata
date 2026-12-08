package load

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"

	"github.com/larvit/fejkdata/internal/datafiles"
	"github.com/larvit/fejkdata/internal/datatype"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
	"github.com/larvit/fejkdata/internal/invariant"
	"github.com/larvit/fejkdata/internal/jsonvalue"
	"github.com/larvit/fejkdata/internal/proven"
)

// Compile converts parsed JSON — a category or an inline template — into a node tree,
// validating structure up front, and gives its names their scopes in l.
func Compile(v jsonvalue.Value, l *tree.LoadFinds) (tree.Node, error) {
	return compileFrom(v, atTop, l)
}

// CompileStruct compiles the record a Go struct's tags spell: they are its columns, in name order.
func CompileStruct(tags map[string]jsonvalue.Value, l *tree.LoadFinds) (*tree.Template, error) {
	record := map[string]jsonvalue.Value{"columns": jsonvalue.SortedObject(tags)}
	n, err := compileFrom(jsonvalue.SortedObject(record), atGoTop, l)
	if err != nil {
		return nil, err
	}
	return n.(*tree.Template), nil
}

func compileFrom(v jsonvalue.Value, pos position, l *tree.LoadFinds) (tree.Node, error) {
	n, err := compileItem(v.Any(), pos)
	if err != nil {
		return nil, err
	}
	return n, bindNames(n, l)
}

// CompileCategory compiles a data file's value, which may be a table over a rows
// file beside it.
func CompileCategory(c datafiles.Category, l *tree.LoadFinds) (tree.Node, error) {
	if m, ok := jsonvalue.Fields(c.JSON.Any()); ok {
		if _, isTable := m["rows"]; isTable {
			return compileTable(m, c.Folders, c.Name, c.ReadRows)
		}
	}
	return Compile(c.JSON, l)
}

// position is where a JSON value sits, which decides whether it may carry a datatype or
// be null. The zero position, inFormat, is a value a format renders, which may do neither.
type position struct {
	place place
	// typedByGo is a struct's tags or a column of them: a Go field's type sets the datatype.
	typedByGo bool
}

type place uint8

const (
	// placeFormat is a value a format renders.
	placeFormat place = iota
	// placeTop is a category, an inline template or a struct's tags: its fields may be columns.
	placeTop
	// placeColumn is a record column, or a choice item standing in for one.
	placeColumn
	// placeUnderColumn is a field of a template standing as a column.
	placeUnderColumn
)

var (
	inFormat = position{}
	atTop    = position{place: placeTop}
	atGoTop  = position{place: placeTop, typedByGo: true}
)

// column reports a column or a field under one, which may be null or typed.
func (p position) column() bool { return p.place == placeColumn || p.place == placeUnderColumn }

// fieldPosition is the position of a field of a template that sits at p and renders once. Under
// a top, the field is a column. Under a column whose datatype the data sets, it is a field under
// a column. Anywhere else it is a value a format renders, also under a column whose datatype a Go
// field sets.
func (p position) fieldPosition() position {
	switch {
	case p.place == placeTop:
		return position{place: placeColumn, typedByGo: p.typedByGo}
	case p.column() && !p.typedByGo:
		return position{place: placeUnderColumn}
	}
	return inFormat
}

// bareCouldBeTyped reports a position where a bare JSON number or boolean could be text or a
// typed value: a column the data types. A Go type decides it in a struct, and under a column it
// stays text.
func (p position) bareCouldBeTyped() bool { return p.place == placeColumn && !p.typedByGo }

// compileItem compiles one node; a weight on it skews only a choice drawing it.
func compileItem(v any, pos position) (tree.Node, error) {
	if _, err := weightOf(v); err != nil {
		return nil, err
	}
	switch v := v.(type) {
	case string:
		t, err := compileString(v)
		if err != nil {
			return nil, err
		}
		return t, nil
	case []any:
		return compileChoice(v, pos)
	case jsonvalue.Object:
		return compileTemplate(v, pos)
	}
	return compileScalar(v, pos)
}

// compileScalar compiles a JSON null, number or boolean.
func compileScalar(v any, pos position) (tree.Node, error) {
	switch v := v.(type) {
	case nil:
		if !pos.column() {
			return compileString("")
		}
		return &tree.NullItem{}, nil
	case json.Number:
		return compileBare(string(v), pos, datatype.Integer, datatype.Number)
	case bool:
		return compileBare(strconv.FormatBool(v), pos, datatype.Boolean)
	}
	panic(invariant.Broken("compileScalar has no case for the JSON value %T", v))
}

// compileBare compiles the text of a bare JSON number or boolean as a format string, refusing it in
// a record column, where it could also be a value of one of ds.
func compileBare(text string, pos position, ds ...datatype.DataType) (tree.Node, error) {
	if pos.bareCouldBeTyped() {
		return nil, typedOrText(text, ds...)
	}
	return compileString(text)
}

// typedOrText refuses a bare JSON number or boolean in a record column, which could be the
// text it spells or a typed value, naming the text and the first of ds that holds it.
func typedOrText(text string, ds ...datatype.DataType) error {
	held := proven.Literal(text)
	for _, d := range ds {
		if held.Not[d] == "" {
			return fmt.Errorf(`%s in a record column could be text or a value of datatype %s; write %q for text, or {"format":%q,"datatype":%q}`, text, d, text, text, d)
		}
	}
	return fmt.Errorf(`%s in a record column fits no datatype; write %q for text`, text, text)
}

func compileString(s string) (*tree.Template, error) {
	toks, unbound, err := parseChecked(s, nil)
	if err != nil {
		return nil, err
	}
	return tree.NewTemplate(tree.TemplateSyntax{Format: s, Tokens: toks, Repeat: 1, FromString: true, Unbound: unbound}), nil
}

// PrintedOp is the one op of ops that prints, past the binds a where or unique clause compiles to,
// which print nothing; ok is false where more than one op prints, or none does.
func PrintedOp(ops []tree.Op) (printed tree.Op, ok bool) {
	n := 0
	for _, o := range ops {
		if o.Token().Kind != grammar.NameBind {
			printed, n = o, n+1
		}
	}
	return printed, n == 1
}

func compileChoice(items []any, pos position) (tree.Node, error) {
	switch len(items) {
	case 0:
		return nil, fmt.Errorf("empty choice")
	case 1:
		return compileLoneItem(items[0], pos)
	}
	itemPos := inFormat
	if pos.column() {
		itemPos = pos
	}
	compiled, cum, err := compileItems(items, itemPos)
	if err != nil {
		return nil, err
	}
	return tree.NewChoice(compiled, cum, sharedPaths(compiled, true)), nil
}

// compileItems compiles each of items at pos. cum is their cumulative weights, or nil where every
// weight is 1.
func compileItems(items []any, pos position) (compiled []tree.Node, cum []float64, err error) {
	compiled = make([]tree.Node, len(items))
	cum = make([]float64, len(items))
	var total float64
	weighted := false
	for i, raw := range items {
		w, err := weightOf(raw)
		if err != nil {
			return nil, nil, err
		}
		if w != 1 {
			weighted = true
		}
		total += w
		cum[i] = total
		if compiled[i], err = compileItem(raw, pos); err != nil {
			return nil, nil, err
		}
	}
	if !weighted {
		return compiled, nil, nil
	}
	return compiled, cum, checkWeightSum(total)
}

// compileLoneItem compiles a choice of one item, which is that item.
func compileLoneItem(raw any, pos position) (tree.Node, error) {
	w, err := weightOf(raw)
	if err != nil {
		return nil, err
	}
	if w == 0 {
		return nil, errNothingToDraw
	}
	return compileItem(raw, pos)
}

var errNothingToDraw = errors.New("every weight is 0, so the choice has nothing to draw")

func checkWeightSum(total float64) error {
	if math.IsInf(total, 1) {
		return fmt.Errorf("choice weights must sum to a finite number, got %v", total)
	}
	if total == 0 {
		return errNothingToDraw
	}
	return nil
}

func compileTemplate(o jsonvalue.Object, pos position) (tree.Node, error) {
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
	return tree.NewTemplate(tree.TemplateSyntax{Format: opts.format, Tokens: toks, Fields: fields, Written: writtenFields(o.Keys), Hiddens: hiddens, Repeat: opts.repeat, RowWeight: opts.rowWeight, Separator: opts.separator, DataType: opts.datatype, IsRecord: fieldPos.column(), Unbound: unbound}), nil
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
func compileFields(m map[string]any, pos position) (fields map[string]tree.Node, hiddens map[string]bool, err error) {
	if _, old := m["let"]; old {
		return nil, nil, errors.New("the option let is now named hidden")
	}
	fields = make(map[string]tree.Node, len(m))
	if err := compileFieldsInto(fields, m, pos, true); err != nil {
		return nil, nil, err
	}
	hidden, hasHidden := m["hidden"]
	if !hasHidden {
		return fields, nil, nil
	}
	held, ok := jsonvalue.Fields(hidden)
	if !ok {
		return nil, nil, fmt.Errorf("hidden is an option and takes an object of fields, not %s; a field cannot be named \"hidden\"", jsonvalue.Kind(hidden))
	}
	if err := compileFieldsInto(fields, held, pos, false); err != nil {
		return nil, nil, err
	}
	hiddens = make(map[string]bool, len(held))
	for k := range held {
		hiddens[k] = true
	}
	return fields, hiddens, nil
}

// compileFieldsInto compiles each field of raw into fields, skipping the options where skipOptions
// and refusing them otherwise.
func compileFieldsInto(fields map[string]tree.Node, raw map[string]any, pos position, skipOptions bool) error {
	for _, k := range tree.SortedNames(raw) {
		if isOption(k) {
			if skipOptions {
				continue
			}
			return fmt.Errorf("hidden holds fields, and %s; name the field otherwise", optionPhrase(k))
		}
		if err := grammar.CheckIdentifier(k); err != nil {
			return fmt.Errorf("field %w", err)
		}
		if _, twice := fields[k]; twice {
			return fmt.Errorf("field %q is in hidden and outside it; write it once", k)
		}
		n, err := compileItem(raw[k], pos)
		if err != nil {
			return fmt.Errorf("field %q: %w", k, err)
		}
		fields[k] = n
	}
	return nil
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
