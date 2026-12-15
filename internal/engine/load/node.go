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
	// takesUnique is a written column of a record: the one template that may carry "unique".
	takesUnique bool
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

// fieldsOf is the position of the fields of a template at p with this repeat: a value a format
// renders under a repeat, else fieldPosition. The written columns of a record take "unique".
func (p position) fieldsOf(repeat int, isRecord bool) position {
	if repeat != 1 {
		return inFormat
	}
	fields := p.fieldPosition()
	fields.takesUnique = isRecord && fields.place == placeColumn
	return fields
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
	pos.takesUnique = false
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
