package load

import (
	"fmt"
	"slices"
	"strings"

	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
	"github.com/larvit/fejkdata/internal/invariant"
	"github.com/larvit/fejkdata/internal/jsonvalue"
	"github.com/larvit/fejkdata/internal/rows"
)

var tableOptions = []string{"format", "key", "name", "parent", "rows", "weight"}

func compileTable(m map[string]any, dir []string, name string, readRows func(file string) (string, error)) (*tree.Table, error) {
	o, err := readTableOptions(m)
	if err != nil {
		return nil, err
	}
	data, err := readRows(o.rows)
	if err != nil {
		return nil, err
	}
	t := &tree.Table{}
	rs, err := rows.Parse(t, name, CategoryPath(dir, name), o.rows, data, o.options)
	if err != nil {
		return nil, err
	}
	t.SetRows(rs)
	cells, err := compileCells(rs)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", o.rows, err)
	}
	format, err := compileRowFormat(t, rs, o.format)
	if err != nil {
		return nil, err
	}
	t.SetSyntax(format, cells)
	return t, nil
}

type tableOptionValues struct {
	format, rows string
	options      rows.Options
}

// readStringOptions writes into o each option of m that a table spells as a string.
func readStringOptions(m map[string]any, o *tableOptionValues) error {
	for k, into := range map[string]*string{"format": &o.format, "key": &o.options.Key, "name": &o.options.Name, "parent": &o.options.Parent, "rows": &o.rows, "weight": &o.options.Weight} {
		v, ok := m[k]
		if !ok {
			continue
		}
		s, isString := v.(string)
		if !isString {
			return fmt.Errorf("%s must be a string, not %s", k, jsonvalue.Kind(v))
		}
		if k != "format" && s == "" {
			return fmt.Errorf("%s names a column, so it cannot be empty; drop it", k)
		}
		*into = s
	}
	return nil
}

func readTableOptions(m map[string]any) (tableOptionValues, error) {
	var o tableOptionValues
	for k := range m {
		if !slices.Contains(tableOptions, k) {
			return o, fmt.Errorf("a table takes %s; %q is none of them", strings.Join(tableOptions, ", "), k)
		}
	}
	if err := readStringOptions(m, &o); err != nil {
		return o, err
	}
	if _, ok := m["format"]; !ok {
		return o, fmt.Errorf("template object missing string \"format\"")
	}
	if !strings.HasSuffix(o.rows, ".tsv") || strings.Contains(o.rows, "/") {
		return o, fmt.Errorf("rows names a .tsv file beside the category, not %q", o.rows)
	}
	return o, nil
}

// compileCells compiles each cell of rs that carries tokens, by cellIndex.
func compileCells(rs *tree.Rows) (map[int]*tree.Template, error) {
	var cells map[int]*tree.Template
	header := rs.Header()
	for row := 0; row < rs.Len(); row++ {
		for col := range header {
			cell := rs.Cell(row, col)
			if strings.IndexByte(cell, '{') < 0 && strings.IndexByte(cell, '}') < 0 {
				continue
			}
			n, err := compileCell(cell)
			if err != nil {
				return nil, fmt.Errorf("line %d, %s: %w", rs.Line(row), header[col], err)
			}
			if cells == nil {
				cells = map[int]*tree.Template{}
			}
			cells[tree.CellIndex(len(header), row, col)] = n
		}
	}
	return cells, nil
}

// compileCell compiles a cell carrying a token. A cell sits in no name scope, so it binds no
// name and reads only references.
func compileCell(cell string) (*tree.Template, error) {
	n, err := compileString(cell)
	if err != nil {
		return nil, err
	}
	if err := refuseInTable(n.Tokens()); err != nil {
		return nil, err
	}
	if len(n.Unbound()) > 0 {
		return nil, n.Unbound()[0].Refusal()
	}
	return n, nil
}

// compileRowFormat compiles the format a row renders through, over the columns as its
// fields.
func compileRowFormat(t *tree.Table, rs *tree.Rows, format string) (*tree.Template, error) {
	toks, err := grammar.ParseFormat(format)
	if err != nil {
		return nil, err
	}
	if err := refuseInTable(toks); err != nil {
		return nil, err
	}
	if err := refuseUnknownColumns(toks, rs); err != nil {
		return nil, err
	}
	fields := make(map[string]tree.Node, len(rs.Header()))
	for i, name := range rs.Header() {
		fields[name] = tree.NewTableColumn(t, i)
	}
	unbound, err := checkTokens(toks, fields)
	if err != nil {
		return nil, err
	}
	if len(unbound) > 0 {
		return nil, unbound[0].Refusal()
	}
	return tree.NewTemplate(tree.TemplateSyntax{Format: format, Tokens: toks, Fields: fields, Written: rs.Header(), Repeat: 1, IsRecord: true}), nil
}

// refuseUnknownColumns refuses a read in a row's format whose head is neither a column of rs nor a
// reference.
func refuseUnknownColumns(toks []grammar.Token, rs *tree.Rows) error {
	for _, tok := range toks {
		if tok.Kind != grammar.PathRead {
			continue
		}
		for _, name := range tok.Arms {
			a := splitRead(name, nil)
			if _, ok := rs.Column(a.head); !ok && !grammar.IsRef(a.head) && a.head != "" {
				return fmt.Errorf("format names no column %q of %s; the columns are %v", a.head, rs.File(), rs.Header())
			}
		}
	}
	return nil
}

// refuseInTable refuses a table's format or cell binding a name, filtering a draw or drawing
// unique values.
func refuseInTable(toks []grammar.Token) error {
	for _, tok := range toks {
		switch {
		case tok.Kind == grammar.NameBind:
			return fmt.Errorf("token {%s}: a table binds no name; bind it in a template reading the table", tok.Body)
		case tok.Where != nil:
			return fmt.Errorf("token {%s}: a table filters no draw; filter it in a template reading the table", tok.Body)
		case tok.Unique != nil:
			return fmt.Errorf("token {%s}: a table draws no unique values; draw them in a template reading the table", tok.Body)
		}
	}
	return nil
}

// LinkTable gives t its siblings, the entries of the folder holding it, and links it to the
// parent table among them.
func LinkTable(t *tree.Table, siblings map[string]tree.Node) error {
	t.SetSiblings(siblings)
	if t.Rows().Options().Parent == "" {
		return nil
	}
	return linkParent(t, siblings)
}

// linkParent links t to the table among siblings that its link column names.
func linkParent(t *tree.Table, siblings map[string]tree.Node) error {
	name := t.Rows().Options().Parent
	p, ok := siblings[name].(*tree.Table)
	switch {
	case siblings[name] == nil:
		return fmt.Errorf("parent %q names no table beside it", name)
	case !ok:
		return fmt.Errorf("parent %q is not a table; a link column reads a table's key", name)
	}
	return t.Rows().Link(p.Rows(), func(sibling string) *tree.Rows {
		if q, ok := siblings[sibling].(*tree.Table); ok {
			return q.Rows()
		}
		return nil
	})
}

// tableRoute is how a path passes one table: the row the path reads there, by selector or
// drawn, and where the walk stands past the table.
type tableRoute struct {
	sel  string
	draw bool
	then pathPos
	up   bool
}

// tablePass is what a path holds as it passes the table t: the selector on t, the segments after
// it, and what the first of them names.
type tablePass struct {
	t    *tree.Table
	sel  string
	tail []string
	// fromRow means the previous route stepped into t from a row of a table linked to it.
	fromRow bool
	// up means tail starts with "..".
	up     bool
	column tree.Node
	child  *tree.Table
}

// routeThrough is how tail passes t, where fromRow means the previous route stepped into t from
// a row of a table linked to it.
func routeThrough(t *tree.Table, tail []string, fromRow bool) (tableRoute, error) {
	sel, tail, err := splitSelector(t, tail)
	if err != nil {
		return tableRoute{}, err
	}
	p := tablePass{t: t, sel: sel, tail: tail, fromRow: fromRow, up: len(tail) > 0 && tail[0] == ".."}
	if p.up {
		err = t.Rows().ProveStepUp(tail[1:])
	} else {
		p.column, p.child, err = columnOrLinked(t, tail)
	}
	if err != nil {
		return tableRoute{}, err
	}
	return p.route(), nil
}

// route is the one statement of when a path draws a row of the table it passes, and of where it
// stands afterwards. The first case that fits holds:
//
//	after the selector            draws a row                       then stands at
//	".."                          unless the selector picked it     the parent table, from a row
//	a linked table                unless a selector picked it,      the linked table, from a row
//	                                here or further down
//	a column                      as for a linked table             the column
//	nothing, after a selector     unless the selector picked it     the row
//	  or from a row
//	nothing                       never                             the table
//
// A table that the path only names is left to a render's own draw. A selector further down picks
// the row by ancestry, so drawing first could draw a row the selector is not inside.
func (p tablePass) route() tableRoute {
	r := tableRoute{sel: p.sel, draw: p.sel == "" && !grammar.HasSelector(p.tail), up: p.up}
	switch {
	case p.up:
		r.draw, r.then = p.sel == "", pathPos{n: p.t.Rows().Parent().Owner(), tail: p.tail[2:], fromRow: true}
	case p.child != nil:
		r.then = pathPos{n: p.child, tail: p.tail[1:], fromRow: true}
	case p.column != nil:
		r.then = pathPos{n: p.column, tail: p.tail[1:]}
	case p.sel != "" || p.fromRow:
		r.then = pathPos{n: p.t.RowNode()}
	default:
		r.draw, r.then = false, pathPos{n: p.t}
	}
	return r
}

// routeSteps appends the steps r takes past t, the first at at, pinning in pins the row
// it selects.
func routeSteps(steps []tree.PathStep, pins *tree.Pins, t *tree.Table, r tableRoute, at int) ([]tree.PathStep, error) {
	if r.sel != "" {
		row, err := pins.Select(t.Rows(), r.sel)
		if err != nil {
			return steps, err
		}
		steps = append(steps, tree.PathStep{Kind: tree.StepSelect, At: at, Name: r.sel, Row: row})
		at++
	}
	if r.draw {
		steps = append(steps, tree.PathStep{Kind: tree.StepDraw, At: at})
	}
	if step, ok := stepOnto(t, r, at); ok {
		steps = append(steps, step)
	}
	return steps, nil
}

// stepOnto is the step r takes from t onto r.then, at at; ok is false where r stays on t.
func stepOnto(t *tree.Table, r tableRoute, at int) (step tree.PathStep, ok bool) {
	switch next := r.then.n.(type) {
	case *tree.Table:
		if r.up {
			return tree.PathStep{Kind: tree.StepParent, At: at}, true
		}
		return tree.PathStep{Kind: tree.StepChild, At: at, Name: next.Rows().Segment(), Down: generations(t, next)}, next != t
	case *tree.TableRow:
		return tree.PathStep{Kind: tree.StepRow, At: at}, true
	case *tree.TableColumn:
		return tree.PathStep{Kind: tree.StepColumn, At: at, Name: next.Name()}, true
	}
	panic(invariant.Broken("%s: a route onto %T", t.Rows().Segment(), r.then.n))
}

// generations is how far below t its descendant d sits: 1 for a child, 2 for a grandchild.
func generations(t, d *tree.Table) int {
	n := 0
	for r := d.Rows(); r != t.Rows(); r = r.Parent() {
		n++
	}
	return n
}

func splitSelector(t *tree.Table, tail []string) (sel string, rest []string, err error) {
	if len(tail) == 0 || !grammar.IsSelector(tail[0]) {
		return "", tail, nil
	}
	sel, rest = grammar.SelectorOf(tail[0]), tail[1:]
	if len(rest) > 0 && grammar.IsSelector(rest[0]) {
		return "", nil, fmt.Errorf("%s[%s] is selected twice; one selector names its row", t.Rows().Segment(), sel)
	}
	return sel, rest, nil
}

func columnOrLinked(t *tree.Table, tail []string) (column tree.Node, child *tree.Table, err error) {
	if len(tail) == 0 {
		return nil, nil, nil
	}
	if column, ok := t.FormatTemplate().Fields()[tail[0]]; ok {
		return column, nil, nil
	}
	d := t.Descendant(tail[0])
	if d == nil {
		return nil, nil, fmt.Errorf("no column or linked table %q in %s", tail[0], t.Rows().Segment())
	}
	return nil, d, nil
}
