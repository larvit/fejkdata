// Package rows holds a table's rows: the TSV they are read from, the options proved over
// them, the links between tables, and the rows a draw takes or a selector names.
package rows

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/grammar"
)

// Rows is the rows of one table category, and O is what owns them.
type Rows[O any] struct {
	owner       O
	segment     string // path's last segment
	path        string // the category's path from the data root, which a selector is written at
	file        string
	options     Options
	header      []string
	col         map[string]int
	cells       []string // rows × columns, flat
	keyIndex    int      // keyIndex through parentIndex are column indexes, -1 where the option is absent
	nameIndex   int
	weightIndex int
	parentIndex int
	parentRuns  []parentRun // nil without a parent column
	weights     []float64   // nil when uniform
	cum         []float64   // cumulative weights, nil when uniform
	byKey       map[string]int
	parent      *Rows[O]
	once        sync.Once
	lookup      rowLookup
}

// Options names the column each option reads, "" where the option is absent.
type Options struct {
	Key, Name, Parent, Weight string
}

// parentRun is the rows from from to to-1, which sit side by side and share one parent cell. A
// parent whose rows are scattered has several runs. parent is the row of the parent table that
// cell keys, which Link sets.
type parentRun struct{ from, to, parent int }

func (t *Rows[O]) runKey(run parentRun) string { return t.Cell(run.from, t.parentIndex) }

// rowLookup is what selection and linked draws look up, built on the first draw
// that needs it.
type rowLookup struct {
	byName       map[string][]int
	rowsByParent [][]int     // by parent row
	childCum     [][]float64 // cumulative weights by parent row, nil when uniform
}

// Parse reads the TSV data, the rows of the table at path, and proves what the options
// claim of them.
func Parse[O any](owner O, segment, path, file, data string, o Options) (*Rows[O], error) {
	t := &Rows[O]{owner: owner, segment: segment, path: path, file: file, options: o, keyIndex: -1, nameIndex: -1, weightIndex: -1, parentIndex: -1}
	if err := t.parseRows(data); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	if err := t.bindOptions(); err != nil {
		return nil, err
	}
	if err := t.checkSelectorCells(); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return t, nil
}

func (t *Rows[O]) Owner() O         { return t.owner }
func (t *Rows[O]) Segment() string  { return t.segment }
func (t *Rows[O]) File() string     { return t.file }
func (t *Rows[O]) Options() Options { return t.options }
func (t *Rows[O]) Header() []string { return t.header }
func (t *Rows[O]) Parent() *Rows[O] { return t.parent }

func (t *Rows[O]) Column(name string) (int, bool) {
	i, ok := t.col[name]
	return i, ok
}

func (t *Rows[O]) Len() int { return len(t.cells) / len(t.header) }

func (t *Rows[O]) Cell(row, col int) string { return t.cells[row*len(t.header)+col] }

// Line is row's line in the rows file, counting the header as line 1.
func (t *Rows[O]) Line(row int) int { return row + 2 }

// Weight is row's weight in a draw over the whole table: 1 for each row where the table names no weight column.
func (t *Rows[O]) Weight(row int) float64 {
	if t.weights == nil {
		return 1
	}
	return t.weights[row]
}

// parseRows reads the TSV: the header line names the columns, each following line
// is a row of as many cells. Cells are substrings of data, so the file is held once.
func (t *Rows[O]) parseRows(data string) error {
	data = strings.TrimSuffix(strings.TrimPrefix(data, "\xEF\xBB\xBF"), "\n")
	header, rest, _ := strings.Cut(data, "\n")
	header = strings.TrimSuffix(header, "\r")
	if header == "" {
		return fmt.Errorf("has no header line naming its columns")
	}
	if err := t.nameColumns(header); err != nil {
		return err
	}
	if header == data {
		return fmt.Errorf("has no rows below its header; a table holds at least one row")
	}
	m := len(t.header)
	t.cells = make([]string, 0, m*(strings.Count(rest, "\n")+1))
	for line := 2; ; line++ {
		row, more, found := strings.Cut(rest, "\n")
		row = strings.TrimSuffix(row, "\r")
		if err := t.appendRow(row, line); err != nil {
			return err
		}
		if !found {
			break
		}
		rest = more
	}
	return nil
}

// nameColumns reads the header line into the column names, each a valid identifier used once.
func (t *Rows[O]) nameColumns(header string) error {
	t.header = strings.Split(header, "\t")
	t.col = make(map[string]int, len(t.header))
	for i, name := range t.header {
		if err := grammar.CheckIdentifier(name); err != nil {
			return fmt.Errorf("column %w", err)
		}
		if _, dup := t.col[name]; dup {
			return fmt.Errorf("column %q is named twice", name)
		}
		t.col[name] = i
	}
	return nil
}

// appendRow splits one line into as many cells as the header has columns.
func (t *Rows[O]) appendRow(row string, line int) error {
	if row == "" {
		return fmt.Errorf("line %d is empty; every line below the header is a row", line)
	}
	m := len(t.header)
	for n := 0; n < m; n++ {
		cell, next, tab := strings.Cut(row, "\t")
		if !tab && n < m-1 || tab && n == m-1 {
			return fmt.Errorf("line %d has %s cells than the %d columns", line, map[bool]string{true: "more", false: "fewer"}[tab], m)
		}
		t.cells = append(t.cells, cell)
		row = next
	}
	return nil
}

// bindOptions resolves each option to its column, and proves what the options claim of the cells: a
// key is unique, and a weight is a number of 0 or more.
func (t *Rows[O]) bindOptions() error {
	if err := t.bindColumns(); err != nil {
		return err
	}
	if t.nameIndex >= 0 && t.keyIndex < 0 && t.parentIndex < 0 {
		return fmt.Errorf("name selects a row as a key does, and lists the rows it matches by their keys, so it needs a key column, or a parent inside which each name is one row; add key")
	}
	t.readParentRuns()
	if err := t.proveKeys(); err != nil {
		return err
	}
	if err := t.proveNamesInsideParent(); err != nil {
		return err
	}
	return t.sumWeights()
}

// bindColumns resolves the key, name, parent and weight options to their column indexes.
func (t *Rows[O]) bindColumns() error {
	o := t.options
	for _, opt := range []struct {
		name, value string
		into        *int
	}{{"key", o.Key, &t.keyIndex}, {"name", o.Name, &t.nameIndex}, {"parent", o.Parent, &t.parentIndex}, {"weight", o.Weight, &t.weightIndex}} {
		if opt.value == "" {
			continue
		}
		i, ok := t.col[opt.value]
		if !ok {
			return fmt.Errorf("%s names no column %q of %s; the columns are %v", opt.name, opt.value, t.file, t.header)
		}
		*opt.into = i
	}
	return nil
}

// readParentRuns splits the parent column into its runs, in row order.
func (t *Rows[O]) readParentRuns() {
	if t.parentIndex < 0 {
		return
	}
	starts := func(r int) bool { return r == 0 || t.Cell(r, t.parentIndex) != t.Cell(r-1, t.parentIndex) }
	n := 0
	for r := 0; r < t.Len(); r++ {
		if starts(r) {
			n++
		}
	}
	t.parentRuns = make([]parentRun, 0, n)
	for r := 0; r < t.Len(); r++ {
		if starts(r) {
			t.parentRuns = append(t.parentRuns, parentRun{from: r})
		}
		t.parentRuns[len(t.parentRuns)-1].to = r + 1
	}
}

// proveNamesInsideParent proves a name without a key names one row inside its parent.
func (t *Rows[O]) proveNamesInsideParent() error {
	if t.keyIndex >= 0 || t.nameIndex < 0 {
		return nil
	}
	inside := make(map[string]int, t.Len())
	for r := 0; r < t.Len(); r++ {
		k := t.Cell(r, t.parentIndex) + "\t" + t.Cell(r, t.nameIndex)
		if first, dup := inside[k]; dup {
			return fmt.Errorf("%s line %d: name %q repeats line %d inside %s %q; a name selects one row inside its parent; drop one, or add a key column", t.file, t.Line(r), t.Cell(r, t.nameIndex), t.Line(first), t.header[t.parentIndex], t.Cell(r, t.parentIndex))
		}
		inside[k] = r
	}
	return nil
}

// proveKeys proves every key names one row, and keeps the map a link is proved by.
func (t *Rows[O]) proveKeys() error {
	if t.keyIndex < 0 {
		return nil
	}
	t.byKey = make(map[string]int, t.Len())
	for r := 0; r < t.Len(); r++ {
		k := t.Cell(r, t.keyIndex)
		if k == "" {
			return fmt.Errorf("%s line %d: the key is empty", t.file, t.Line(r))
		}
		if first, dup := t.byKey[k]; dup {
			return fmt.Errorf("%s line %d: key %q repeats line %d; a key selects one row", t.file, t.Line(r), k, t.Line(first))
		}
		t.byKey[k] = r
	}
	return t.proveNamesAreNotKeys()
}

// proveNamesAreNotKeys proves no row's name is the key of another row: a selector reads keys first,
// so such a name could never select its row.
func (t *Rows[O]) proveNamesAreNotKeys() error {
	for r := 0; r < t.Len() && t.nameIndex >= 0; r++ {
		if n := t.Cell(r, t.nameIndex); t.byKey[n] != r {
			if other, isKey := t.byKey[n]; isKey {
				return fmt.Errorf("%s line %d: name %q is the key of line %d, which a selector reads first, so the name could never select this row", t.file, t.Line(r), n, t.Line(other))
			}
		}
	}
	return nil
}

// sumWeights proves every weight is a number of 0 or more, some above 0, and keeps the weights
// and their running sum.
func (t *Rows[O]) sumWeights() error {
	if t.weightIndex < 0 {
		return nil
	}
	t.weights, t.cum = make([]float64, t.Len()), make([]float64, t.Len())
	total := 0.0
	for r := range t.cum {
		w, err := t.parseWeight(r)
		if err != nil {
			return err
		}
		total += w
		t.weights[r], t.cum[r] = w, total
	}
	switch {
	case math.IsInf(total, 0):
		return fmt.Errorf("%s: the weights sum past the largest number", t.file)
	case total == 0:
		return fmt.Errorf("%s: every weight is 0, so no row is drawn", t.file)
	}
	return t.proveWeightUnderEachParent()
}

// parseWeight reads row r's weight, a number of 0 or more that does not underflow to 0.
func (t *Rows[O]) parseWeight(r int) (float64, error) {
	cell := t.Cell(r, t.weightIndex)
	w, err := strconv.ParseFloat(cell, 64)
	if err != nil || math.IsInf(w, 0) || math.IsNaN(w) || w < 0 {
		return 0, fmt.Errorf("%s line %d: weight %q is not a number of 0 or more", t.file, t.Line(r), cell)
	}
	if grammar.Underflows(cell, w) {
		return 0, fmt.Errorf("%s line %d: weight %s is too close to 0 to tell from it", t.file, t.Line(r), cell)
	}
	return w, nil
}

// proveWeightUnderEachParent proves each parent key's rows weigh more than 0 together, so a draw
// inside that parent's row has a row to draw.
func (t *Rows[O]) proveWeightUnderEachParent() error {
	if t.parentIndex < 0 {
		return nil
	}
	at, keys, sums := map[string]int{}, []string{}, []float64{}
	for _, run := range t.parentRuns {
		k := t.runKey(run)
		i, seen := at[k]
		if !seen {
			i = len(keys)
			at[k] = i
			keys, sums = append(keys, k), append(sums, 0)
		}
		for r := run.from; r < run.to; r++ {
			sums[i] += t.weights[r]
		}
	}
	for i, k := range keys {
		if sums[i] == 0 {
			return fmt.Errorf("%s: every row under %s %q weighs 0, so none is drawn there", t.file, t.header[t.parentIndex], k)
		}
	}
	return nil
}

// checkSelectorCells refuses a key or name cell a selector cannot spell.
func (t *Rows[O]) checkSelectorCells() error {
	for r := 0; r < t.Len(); r++ {
		for _, col := range []int{t.keyIndex, t.nameIndex} {
			if col < 0 {
				continue
			}
			if c := grammar.UnspellableInSelector(t.Cell(r, col)); c != "" {
				return fmt.Errorf("line %d: %s %q contains %q, which a selector cannot spell", t.Line(r), t.header[col], t.Cell(r, col), c)
			}
		}
	}
	return nil
}

// Link links t to p, the table its link column names, after proving p has a key, every
// link cell is one, and every row of p is linked to. sibling returns the table beside t
// named name, or nil. Link is the only writer of a table's parent, and doesn't write p.
// docs/decisions.md#a-parent-row-with-no-child-row-is-a-load-error
func (t *Rows[O]) Link(p *Rows[O], sibling func(name string) *Rows[O]) error {
	name := t.header[t.parentIndex]
	if p.keyIndex < 0 {
		return fmt.Errorf("parent %q has no key column to link to", name)
	}
	if err := t.checkAncestors(p, sibling); err != nil {
		return err
	}
	linked := make(map[string]bool, p.Len())
	for i, run := range t.parentRuns {
		k := t.runKey(run)
		pr, ok := p.byKey[k]
		if !ok {
			return fmt.Errorf("%s line %d: %s %q is no key of %s", t.file, t.Line(run.from), name, k, p.file)
		}
		t.parentRuns[i].parent, linked[k] = pr, true
	}
	for r := 0; r < p.Len(); r++ {
		if k := p.Cell(r, p.keyIndex); !linked[k] {
			return fmt.Errorf("%s links no row to %s %q; every %s row needs one, or drop line %d of %s", t.file, name, k, name, p.Line(r), p.file)
		}
	}
	t.parent = p
	return nil
}

// checkAncestors refuses a cycle in the chain of parents starting at p, t's parent, and
// refuses an ancestor that has a column named like t.
func (t *Rows[O]) checkAncestors(p *Rows[O], sibling func(name string) *Rows[O]) error {
	var ancestors []*Rows[O]
	for q, seen := p, map[*Rows[O]]bool{t: true}; q != nil; q = sibling(q.header[q.parentIndex]) {
		if seen[q] {
			return fmt.Errorf("parent cycle: %s reaches itself through its parents", q.segment)
		}
		seen[q] = true
		ancestors = append(ancestors, q)
		if q.parentIndex < 0 {
			break
		}
	}
	for _, q := range ancestors {
		if _, clash := q.col[t.segment]; clash {
			return fmt.Errorf("%q is named like a column of %q, its ancestor, so %s.%s could read either; rename one", t.segment, q.segment, q.segment, t.segment)
		}
	}
	return nil
}

// ProveStepUp proves a ".." after a row of t can step up: t has a parent, rest has no empty
// segment and names it, and no selector follows, since a row selected below the parent row
// could lie outside it.
func (t *Rows[O]) ProveStepUp(rest []string) error {
	if t.parent == nil {
		return fmt.Errorf(`%s has no parent table for ".." to step up to`, t.segment)
	}
	if err := grammar.CheckSegments(rest); err != nil {
		return err
	}
	switch {
	case len(rest) == 0 || rest[0] != t.parent.segment:
		return fmt.Errorf(`".." steps up from %s to its parent table, so name that next: %s`, t.segment, t.climbTo(rest))
	case grammar.HasSelector(rest):
		return fmt.Errorf(`no selector after "..": a row selected there could lie outside the row stepped up to; select from the table's path from the data root: %s`, grammar.JoinSegments(append([]string{t.parent.path}, rest[1:]...)))
	}
	return nil
}

// climbTo spells the ".." steps from t up to the ancestor rest names first, or the one step to
// t's parent where no ancestor is named.
func (t *Rows[O]) climbTo(rest []string) string {
	var b strings.Builder
	for a := t.parent; a != nil; a = a.parent {
		b.WriteString(".." + a.segment)
		if len(rest) > 0 && a.segment == rest[0] {
			return b.String()
		}
	}
	return ".." + t.parent.segment
}

func (t *Rows[O]) builtLookup() *rowLookup {
	t.once.Do(func() {
		if t.nameIndex >= 0 {
			t.lookup.byName = make(map[string][]int, t.Len())
			for r := 0; r < t.Len(); r++ {
				n := t.Cell(r, t.nameIndex)
				t.lookup.byName[n] = append(t.lookup.byName[n], r)
			}
		}
		if t.parentIndex >= 0 {
			t.groupByParent()
		}
	})
	return &t.lookup
}

// groupByParent lists each parent row's rows, and, in a table with a weight column, their cumulative weights.
func (t *Rows[O]) groupByParent() {
	t.lookup.rowsByParent = make([][]int, t.parent.Len())
	for _, run := range t.parentRuns {
		rows := t.lookup.rowsByParent[run.parent]
		if rows == nil {
			rows = make([]int, 0, run.to-run.from)
		}
		for r := run.from; r < run.to; r++ {
			rows = append(rows, r)
		}
		t.lookup.rowsByParent[run.parent] = rows
	}
	if t.weights == nil {
		return
	}
	t.lookup.childCum = make([][]float64, len(t.lookup.rowsByParent))
	for pr, rows := range t.lookup.rowsByParent {
		cum, total := make([]float64, len(rows)), 0.0
		for i, r := range rows {
			total += t.weights[r]
			cum[i] = total
		}
		t.lookup.childCum[pr] = cum
	}
}

// Draw draws a row over the whole table, by weight where it has one. Where s fixes a row of the
// table, Draw returns that row and draws nothing. A read with a where clause or a unique draw
// doesn't come here, so it picks among every row: a fixed row could fail the clause, and can't be
// several rows.
func (t *Rows[O]) Draw(s *drawstate.State) int {
	if r, fixed := s.FixedRow(t.path); fixed {
		return r
	}
	if t.cum == nil {
		return s.IntN(t.Len())
	}
	return s.Weighted(t.cum)
}

// drawUnder draws a row among those linked to parent row pr.
func (t *Rows[O]) drawUnder(s *drawstate.State, pr int) int {
	lookup := t.builtLookup()
	rows := lookup.rowsByParent[pr]
	if lookup.childCum == nil {
		return rows[s.IntN(len(rows))]
	}
	return rows[s.Weighted(lookup.childCum[pr])]
}

// DrawIn returns the row of t that p pins. Where p pins no row of t but pins one of an ancestor's,
// it draws t's parent row through DrawIn, then t's row under it; with no ancestor pinned, it draws
// over the whole table. It pins the row drawn and its ancestors' rows in p.
func (t *Rows[O]) DrawIn(s *drawstate.State, p *Pins[O]) int {
	if r, ok := p.Pinned(t); ok {
		return r
	}
	var r int
	if p.nearestPinned(t.parent) != nil {
		r = t.drawUnder(s, t.parent.DrawIn(s, p))
	} else {
		r = t.Draw(s)
	}
	p.pin(t, r)
	return r
}

// ParentRow is the row of t's parent that row r links to: the parent of the run holding r. t has a
// parent.
func (t *Rows[O]) ParentRow(r int) int {
	i := sort.Search(len(t.parentRuns), func(i int) bool { return t.parentRuns[i].to > r })
	return t.parentRuns[i].parent
}

// AncestorRow is the row ups generations above row r of t.
func (t *Rows[O]) AncestorRow(r, ups int) int {
	for ; ups > 0; ups-- {
		r, t = t.ParentRow(r), t.parent
	}
	return r
}

// GenerationsBelow is how many tables t sits below above: 0 for above itself, and -1 where above is
// neither t nor a table above it.
func (t *Rows[O]) GenerationsBelow(above *Rows[O]) int {
	for n := 0; t != nil; n, t = n+1, t.parent {
		if t == above {
			return n
		}
	}
	return -1
}

// under reports whether row r of t sits inside row pr of ancestor a.
func (t *Rows[O]) under(r int, a *Rows[O], pr int) bool {
	for c, row := t, r; c.parent != nil; c, row = c.parent, c.ParentRow(row) {
		if c.parent == a {
			return c.ParentRow(row) == pr
		}
	}
	return false
}

// find is the row a selector names: by key first, then by name, where a name
// naming several rows resolves inside the ancestors pinned.
func (t *Rows[O]) find(sel string, pins *Pins[O]) (int, error) {
	if t.keyIndex < 0 && t.nameIndex < 0 {
		return 0, fmt.Errorf("%s has no key or name column to select a row by", t.path)
	}
	if r, ok := t.byKey[sel]; ok {
		return r, nil
	}
	rows := t.builtLookup().byName[sel]
	if len(rows) > 1 {
		rows = pins.inside(t, rows)
	}
	switch len(rows) {
	case 1:
		return rows[0], nil
	case 0:
		return 0, fmt.Errorf("no row of %s has key or name %q", t.path, sel)
	}
	return 0, t.ambiguous(sel, rows)
}

// ambiguous names each row a selector could have meant: a keyed table by its keys,
// and one told apart only by its parent by the path that selects it.
func (t *Rows[O]) ambiguous(sel string, rows []int) error {
	spellings := make([]string, len(rows))
	for i, r := range rows {
		if t.keyIndex < 0 {
			spellings[i] = t.selectorSpelling(r)
		} else {
			spellings[i] = t.Cell(r, t.keyIndex)
		}
	}
	listed := strings.Join(spellings, ", ")
	if t.keyIndex < 0 {
		return fmt.Errorf("%q names %d rows of %s; select it inside its %s, one of %s", sel, len(rows), t.path, t.parent.path, listed)
	}
	inside := ""
	if t.parent != nil {
		inside = fmt.Sprintf(", or select it inside its %s", t.parent.path)
	}
	return fmt.Errorf("%q names %d rows of %s; select one by key, one of %s%s", sel, len(rows), t.path, listed, inside)
}

// selectorSpelling is how a path writes a selected row, for messages: by key, or
// by name inside its parent's row. It writes from the table's own path, since a reference
// can reach the table by a path that carries no selector, so the walk that reached it can't
// tell where to write one. Goal 6. Valid while a reference may do so.
func (t *Rows[O]) selectorSpelling(r int) string {
	switch {
	case t.keyIndex >= 0:
		return t.path + "[" + t.Cell(r, t.keyIndex) + "]"
	case t.nameIndex >= 0:
		return t.parent.selectorSpelling(t.ParentRow(r)) + "." + t.segment + "[" + t.Cell(r, t.nameIndex) + "]"
	}
	return fmt.Sprintf("%s line %d", t.file, t.Line(r))
}
