package engine

import (
	"cmp"
	"errors"
	"fmt"

	"github.com/larvit/fejkdata/internal/datatype"
	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/engine/fence"
	"github.com/larvit/fejkdata/internal/engine/load"
	"github.com/larvit/fejkdata/internal/engine/pool"
	"github.com/larvit/fejkdata/internal/engine/render"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
	"github.com/larvit/fejkdata/internal/invariant"
	"github.com/larvit/fejkdata/internal/mistakes"
)

// Column is one drawn column of a record. Value is the rendered text, which every serializer writes
// as the load proved it; a Go value of any type would hand each caller a type switch. Valid while a serializer needs only the text.
type Column struct {
	Name     string
	DataType datatype.DataType
	Value    string
	Null     bool
}

// Record is a record template whose load fixed its columns, and the table row its columns
// read, if any.
type Record struct {
	template *tree.Template
	row      render.Row
	hidden   bool // set by WithHidden
}

// WithHidden is r drawing its template's "hidden" fields too, as columns after the written ones,
// in name order. A run of linked templates draws them so, for a child to read.
func (r Record) WithHidden() Record {
	r.hidden = true
	return r
}

// RowWeight is the column or hidden field r's "weight" names, empty where it names none.
func (r Record) RowWeight() string { return r.template.RowWeight() }

// WrittenCount is how many columns r writes: all of them, save the hidden ones of WithHidden.
func (r Record) WrittenCount() int { return len(r.template.Columns()) }

// ColumnCount is how many columns r draws.
func (r Record) ColumnCount() int {
	if r.hidden {
		return len(r.template.Columns()) + len(r.template.HiddenColumns())
	}
	return len(r.template.Columns())
}

// column is r's column i, a written one or, after those, a hidden one.
func (r Record) column(i int) tree.RecordColumn {
	if written := r.template.Columns(); i < len(written) {
		return written[i]
	}
	return r.template.HiddenColumns()[i-len(r.template.Columns())]
}

// Name is the name of r's column i.
func (r Record) Name(i int) string { return r.column(i).Name() }

// Draw draws r's written columns in name order, then any hidden ones, handing each to set with
// its index: a written column's place in the order written, and a hidden one's after those, in
// name order.
func (r Record) Draw(s *drawstate.State, set func(i int, c Column)) {
	render.Record(s, r.template, r.row, r.hidden, func(i int, text string, null bool) {
		c := r.column(i)
		set(i, Column{Name: c.Name(), DataType: c.DataType(), Value: text, Null: null})
	})
}

// RecordAt walks a caller's path to the record it names, drawing the row of a table it ends on.
// Only a category-level template or a table's row is a record. A failed load matches ErrLoad.
func RecordAt(s *drawstate.State, root *tree.Folder, path string) (Record, error) {
	path, segments, err := loadCallerPath(root, path)
	if err != nil {
		return Record{}, err
	}
	at := mistakes.Place{Root: path}
	_, n, tail, err := load.ResolveCategory(root.Children(), segments)
	if err != nil {
		return Record{}, noDataNote(root, at.Errorf(": %w", err))
	}
	var row render.Row
	if t, isTable := n.(*tree.Table); isTable {
		if n, row, err = tableRecord(s, t, tail); err != nil {
			return Record{}, at.Errorf(": %w", err)
		}
	} else if len(tail) > 0 {
		return Record{}, at.Errorf(" descends into %q, a field; only a category-level template is a record", tail[0])
	}
	return recordAtNode(path, segments, n, row)
}

// recordAtNode is the record n makes in row, or an error naming path.
func recordAtNode(path string, segments []string, n tree.Node, row render.Row) (Record, error) {
	record, err := recordOf(n)
	if errors.Is(err, ErrNoColumns) {
		ns := grammar.IdentifierSegments(segments)
		return Record{}, NoColumnsError{Path: path, Reason: err, leaf: ns[len(ns)-1]}
	}
	if err != nil {
		return Record{}, mistakes.Place{Root: path}.Errorf(" %w", err)
	}
	return Record{template: record, row: row}, nil
}

// tableRecord walks a path's tail from a table to the table whose row is the record, and that
// row, selected or drawn.
func tableRecord(s *drawstate.State, t *tree.Table, tail []string) (tree.Node, render.Row, error) {
	n, pins, err := drawCallerPath(s, t, tail)
	if err != nil {
		return nil, render.Row{}, err
	}
	switch n := n.(type) {
	case *tree.Table:
		return n, render.Row{Table: n, Index: n.Rows().DrawIn(s, &pins)}, nil
	case *tree.TableRow:
		return n.Table(), render.Row{Table: n.Table(), Index: pins.MustRow(n.Table().Rows())}, nil
	case *tree.TableColumn:
		return nil, render.Row{}, fmt.Errorf("descends into %q, a column; a record is a table's row", n.Name())
	}
	return n, render.Row{}, nil
}

// ErrNoColumns matches the error for a record with no fields, naming a choice or holding every
// field in "hidden". RecordAt's error is then a NoColumnsError.
var ErrNoColumns = errors.New("has no fields, so no columns")

// NoColumnsError is RecordAt's error for the category at Path, which makes no record with a
// column. Reason says why, and matches ErrNoColumns. Its text also names the one-column record to
// write instead.
type NoColumnsError struct {
	Path   string
	Reason error
	leaf   string
}

func (e NoColumnsError) Error() string {
	reason := e.Reason
	if reason == holdsOnlyHidden {
		reason = holdsOnlyHiddenInData
	}
	return fmt.Sprintf(`%s %s; render it as a column of one: {"columns":{"%s":"{/%s}"}}`, e.Path, reason, e.leaf, e.Path)
}

func (e NoColumnsError) Unwrap() error { return e.Reason }

// noColumnsError keeps its own message and matches ErrNoColumns.
type noColumnsError string

func (e noColumnsError) Error() string { return string(e) }

func (noColumnsError) Is(target error) bool { return target == ErrNoColumns }

const (
	namesAChoice    = noColumnsError("names a choice, not a template; a record is a template whose fields are its columns")
	holdsOnlyHidden = noColumnsError(`holds every field in "hidden", which writes no column; move one out of "hidden"`)

	// holdsOnlyHiddenInData is holdsOnlyHidden as NoColumnsError names it: a caller can't edit the
	// category's data.
	holdsOnlyHiddenInData = noColumnsError(`holds every field in "hidden", which writes no column`)
)

// recordOf is the record template n is; its load fixed its columns.
func recordOf(n tree.Node) (*tree.Template, error) {
	if tb, isTable := n.(*tree.Table); isTable {
		n = tb.FormatTemplate()
	}
	t, ok := n.(*tree.Template)
	if !ok {
		return nil, namesAChoice
	}
	if len(t.Fields()) == 0 {
		return nil, ErrNoColumns
	}
	if !t.IsRecord() {
		return nil, fmt.Errorf("carries repeat %d, which composes its format into one string; a record projects columns instead — drop the repeat and render the record again for more rows; a repeat counts rows only at the top of the template being run", t.Repeat())
	}
	if !t.Finished() {
		panic(invariant.Broken("record %q was reached before its load finished", t.Format()))
	}
	if len(t.Columns()) == 0 {
		return nil, holdsOnlyHidden
	}
	return t, nil
}

// UniqueColumn is a written column of a record that carries "unique", with the values it prints.
type UniqueColumn struct {
	Index int // its place among the record's written columns
	Name  string
	// Paths is how many values the load counted, an upper bound, and +Inf under a {seq()}.
	Paths float64
	// Repeats is why two values may be one text though the load counts them apart, as pool.Pool says.
	Repeats string
	// Values is every text the column prints, each once, and Odds the odds of a draw printing
	// each. Both are nil where the pool is not listed: it counts more than ListedPool paths, or
	// draws through a builtin call, a clause or a name, whose values no walk lists.
	Values []string
	Odds   []float64
	// ParentColumn names a column of the parent's row that every value holds, where the record
	// is made per parent row and its values hold one. Alike is then how many of the record's rows
	// read parent rows that print the same text there, at most, and Each how many it makes per parent row.
	ParentColumn string
	Alike        float64
	Each         int
	field        tree.Node
	parent       *tree.Table // the table whose row a run fixes for each record, nil for none
}

// WeighedColumn is a UniqueColumn whose Paths and Repeats are what the weighing finds, in place of
// what the load counted. Under a parent row, Paths stays the counted one.
type WeighedColumn struct {
	UniqueColumn
	beside pool.Pool // the column's pool, beside the parent row where a run fixes one
}

// Weigh weighs the column by pool.Weigh, on each call, so a run calls it once. Under a parent row,
// pool.WeighUnderRow weighs what the column prints beside that row. That weighing takes the row's
// cell as one text, so a Repeats the count found is checked by pool.Weigh, which takes the
// cells of every row.
func (u UniqueColumn) Weigh() WeighedColumn {
	if u.parent == nil {
		whole := pool.Weigh(u.field, fence.LengthBounds)
		u.Paths, u.Repeats = whole.Paths, whole.Repeats
		return WeighedColumn{u, whole}
	}
	beside := pool.WeighUnderRow(u.field, u.parent, fence.LengthBounds)
	if u.Repeats != "" {
		u.Repeats = pool.Weigh(u.field, fence.LengthBounds).Repeats
	}
	u.Repeats = cmp.Or(u.Repeats, beside.Repeats)
	return WeighedColumn{u, beside}
}

// Held is the share of draws that the values of n earlier rows hold together, at most. Under a
// parent row, only the Alike rows can print what a row prints.
func (w WeighedColumn) Held(n float64) float64 {
	if w.parent != nil {
		n = min(n, w.Alike-1)
	}
	return w.beside.Held(n)
}

// ListedPool is the most paths a unique column counts and still has its values listed, so a
// run deals them rather than draws each row again on a collision. The limit is a
// choice no benchmark in the repository measures: a run builds the list before its first row,
// so a longer list delays that row and holds more memory.
const ListedPool = 1 << 16

// UniqueColumns is r's unique columns, each with its pool counted and, where small, listed.
// The list serves only a run's draws, so no load of data builds it: a run builds it as it
// starts, and NewRecordTemplate to name the column it refuses.
func (r Record) UniqueColumns() []UniqueColumn {
	var unique []UniqueColumn
	for i, c := range r.template.Columns() {
		if field, isTemplate := c.Field().(*tree.Template); !isTemplate || !field.Unique() {
			continue
		}
		counted := pool.Count(c.Field())
		u := UniqueColumn{Index: i, Name: c.Name(), Paths: counted.Paths, Repeats: counted.Repeats, field: c.Field()}
		if u.Paths <= ListedPool {
			u.Values, u.Odds, _ = load.ListValues(c.Field(), ListedPool)
		}
		unique = append(unique, u)
	}
	return unique
}

// UniqueColumnsPer is r's unique columns for a run that makes each rows of r for every row of the
// table at parent, and fixes that row before it draws them. A column that reads the fixed row
// keeps no Values, since a run can't deal them: the row decides what each prints.
func (r Record) UniqueColumnsPer(root *tree.Folder, parent string, each int) []UniqueColumn {
	t, isTable := categoryNode(root, parent).(*tree.Table)
	if !isTable {
		panic(invariant.Broken("%s is not a table of rows a record is made per", parent))
	}
	unique := r.UniqueColumns()
	for i := range unique {
		u := &unique[i]
		if !pool.ReadsFixedRow(u.field, t) {
			continue
		}
		u.Values, u.Odds, u.parent = nil, nil, t
		u.ParentColumn, u.Alike = pool.HeldColumn(u.field, t)
		u.Alike, u.Each = u.Alike*float64(each), each
	}
	return unique
}
