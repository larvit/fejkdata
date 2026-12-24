package pool

import (
	"strings"

	"github.com/larvit/fejkdata/internal/builtinfunc"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
)

// formatReads splits t's ops into reads, those that may print a column of table's row, where t is
// the format of table, and others, every other op but literal text.
func formatReads(t *tree.Template) (table *tree.Table, reads []rowRead, others []tree.Op) {
	table = formatOf(t)
	for _, o := range t.Compiled().Ops() {
		if o.Token().Kind == grammar.LiteralRun {
			continue
		}
		if r, readsRow := rowReadOf(table, &o); readsRow {
			reads = append(reads, r)
			continue
		}
		others = append(others, o)
	}
	return table, reads, others
}

// rowRead is an op of a table's format that may print a column of the format's row. A draw picks
// one of its alternatives, each as likely as another: own holds those that print a column of the
// row, and free the reads of anything else.
type rowRead struct {
	own  []*tree.TableColumn
	free []tree.Read
	// rewrite is the transform the op prints the alternative through, nil for none
	rewrite func(string) string
}

// rowReadOf is o as a rowRead of t, where o may print a column of t's row: through a read of the
// column, or through a transform of it, which prints one text for each text of the cell.
func rowReadOf(t *tree.Table, o *tree.Op) (r rowRead, readsRow bool) {
	if t == nil {
		return rowRead{}, false
	}
	for _, a := range printedReads(o) {
		if c := ownColumn(t, a); c != nil {
			r.own = append(r.own, c)
		} else {
			r.free = append(r.free, a)
		}
	}
	if tok := o.Token(); tok.Kind == grammar.BuiltinCall && len(r.own) > 0 {
		r.rewrite = builtinfunc.Transform(tok.Fn, tok.Args)
	}
	return r, len(r.own) > 0
}

// printedReads is the reads o prints one of: its alternatives, or a transform's one operand.
func printedReads(o *tree.Op) []tree.Read {
	switch tok := o.Token(); {
	case tok.Kind == grammar.PathRead:
		return o.Alternatives()
	case tok.Kind == grammar.BuiltinCall && builtinfunc.IsTransform(tok.Fn):
		return o.Operands()
	}
	return nil
}

// ownColumn is the column of t's row that a reads, or nil where a reads anything else. A column is
// read by its name alone, since the load refuses a path that goes on after one. A path through a
// reference, even to t itself, draws another row.
func ownColumn(t *tree.Table, a tree.Read) *tree.TableColumn {
	c, _ := t.FormatTemplate().Fields()[a.Head()].(*tree.TableColumn)
	return c
}

// formatOf is the table whose format t is, or nil.
func formatOf(t *tree.Template) *tree.Table {
	for _, field := range t.Fields() {
		if c, isColumn := field.(*tree.TableColumn); isColumn && c.Table().FormatTemplate() == t {
			return c.Table()
		}
	}
	return nil
}

// countColumn counts a column by its cells. So a column a run's template wrote counts the values
// its rows printed, not those its field can print.
func (p poolCount) countColumn(c *tree.TableColumn) Pool {
	return p.countRows(c.Table(), []rowRead{{own: []*tree.TableColumn{c}}})
}

// countTable counts a table read whole, as what its format prints.
func (p poolCount) countTable(t *tree.Table) Pool {
	return p.count(t.FormatTemplate())
}

// countRowReads counts reads printed side by side from one row of t. Where the first read prints a
// free alternative, the text it prints is the same whatever the row, so the alternative is counted
// once beside what the other reads print, and not once for each row.
func (p poolCount) countRowReads(t *tree.Table, reads []rowRead) Pool {
	if len(reads) == 0 {
		return p.text("")
	}
	first, rest := reads[0], reads[1:]
	either := p.mixture()
	if !either.add(p.countRows(t, append([]rowRead{{own: first.own}}, rest...)), float64(len(first.own))) {
		return either.pool()
	}
	var kept *Pool
	for _, a := range first.free {
		v := p.countRead(a)
		if len(rest) > 0 {
			v = p.besideRest(v, t, rest, &kept)
		}
		if !either.add(v, 1) {
			break
		}
	}
	return p.rewritten(either.pool(), first.rewrite)
}

// besideRest is v, the count of a row read's free alternative, beside rest, the reads after it. kept
// keeps the count of rest for the alternatives that read no name the reads before them didn't: rest
// is then counted after the same reads of names, so it counts the same. Counting it again for each
// alternative doubles the work at each read of the format. After any other alternative it is counted
// again, since it may read that name.
func (p poolCount) besideRest(v Pool, t *tree.Table, rest []rowRead, kept **Pool) Pool {
	line := p.sequence(v)
	switch {
	case len(line.next.names) > len(p.names):
		line.add(line.next.countRowReads(t, rest))
		return line.all
	case *kept == nil:
		counted := p.countRowReads(t, rest)
		*kept = &counted
	}
	line.add(**kept)
	return line.all
}

// countRows counts each row of t a read can reach, as what reads print of its cells side by side:
// each read of a template cell draws afresh. A draw never reaches a row of weight 0. The rows are
// counted in order, so every load returns the doubt of the first row that has one. Where the run
// fixes the row, the reads print from that one row, and every row of a table a run wrote counts
// alike, so the first stands for it.
func (p poolCount) countRows(t *tree.Table, reads []rowRead) Pool {
	if p.fixes(t) {
		p.readFixed = true
		v := p.countRow(t, 0, reads)
		v.texts = textList{}
		return v
	}
	if p.descent.first.how == givenRow && !t.RunWrote() {
		return p.countRowsUnder(t, reads)
	}
	rows := p.mixture()
	weight, bounds := p.rowOdds(t)
	rows.bounds = bounds
	counted := p.rowsCounted(t, reads, weight)
	for row := range t.Rows().Len() {
		w, counts := counted(row)
		if counts && !rows.add(p.countRow(t, row, reads), w) {
			break
		}
	}
	return rows.pool()
}

// rowsCounted tells of each row of t whether countRows counts it, and what it then weighs: a row
// of weight 0 isn't counted. In a table a run wrote, many rows may hold the same text, and a read
// finds only the texts the rows hold. So rows that differ in no column listed in reads count
// once: as the first of them, with their weights added.
func (p poolCount) rowsCounted(t *tree.Table, reads []rowRead, weight func(row int) float64) func(row int) (float64, bool) {
	reached := func(row int) bool { return p.pinned || t.Rows().Weight(row) != 0 }
	if !t.RunWrote() {
		return func(row int) (float64, bool) { return weight(row), reached(row) }
	}
	first, together := map[string]int{}, map[int]float64{}
	for row := range t.Rows().Len() {
		if !reached(row) {
			continue
		}
		key := printedCells(t, row, reads)
		at, seen := first[key]
		if !seen {
			at, first[key] = row, row
		}
		together[at] += weight(row)
	}
	return func(row int) (float64, bool) {
		w, isFirst := together[row]
		return w, isFirst
	}
}

// printedCells is the cells of row that reads print, as one string that two rows share only where
// they hold the same text in each: a cell of a TSV holds no tab.
func printedCells(t *tree.Table, row int, reads []rowRead) string {
	var key strings.Builder
	for _, r := range reads {
		for _, c := range r.own {
			key.WriteString(t.Rows().Cell(row, c.Index()))
			key.WriteByte('\t')
		}
	}
	return key.String()
}

func (p poolCount) countRow(t *tree.Table, row int, reads []rowRead) Pool {
	if len(reads) == 1 {
		return p.countCells(t, row, reads[0])
	}
	line := p.sequence(p.one())
	for _, r := range reads {
		line.add(line.next.countCells(t, row, r))
	}
	if !line.all.fresh {
		line.all.Repeats = repeatsJoined
	}
	return line.all
}

// countCells counts r in row: a draw of one of its alternatives, a cell or a free read.
func (p poolCount) countCells(t *tree.Table, row int, r rowRead) Pool {
	either := p.mixture()
	for _, c := range r.own {
		if !either.add(p.countCell(t, row, c), 1) {
			return either.pool()
		}
	}
	for _, a := range r.free {
		if !either.add(p.countRead(a), 1) {
			break
		}
	}
	return either.pool()
}

// countCell counts the cell of c in row: one value where it holds fixed text, and as many as it
// prints where it holds a template.
func (p poolCount) countCell(t *tree.Table, row int, c *tree.TableColumn) Pool {
	if cell := t.CellTemplate(row, c.Index()); cell != nil {
		return p.count(cell)
	}
	return p.text(t.Rows().Cell(row, c.Index()))
}

// countRowsUnder is countRows where p's descent starts from a given row: it counts only the rows
// under that row, since a node is counted once for each row a name can hold.
func (p poolCount) countRowsUnder(t *tree.Table, reads []rowRead) Pool {
	rows := p.mixture()
	at, weights := p.rowsUnder(t.Rows(), p.descent)
	for i, row := range at {
		if !rows.add(p.countRow(t, row, reads), weights[i]) {
			break
		}
	}
	return rows.pool()
}
