package fence

import (
	"strings"

	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
)

// nameTexts is the texts a read of a name can print, each once, with the odds of it. It isn't
// listed where the load can't tell them all.
type nameTexts struct {
	texts  []nameText
	listed bool
}

// single is whether the read always prints one text.
func (t nameTexts) single() bool { return t.listed && len(t.texts) == 1 }

type nameText struct {
	text string
	odds float64
}

// maxTextNodes bounds the nodes that listing the texts of one read goes through.
const maxTextNodes = 1 << 16

// textsOf lists the texts a, a read of a name, can print under the picks given. The texts of a name
// bound to a filtered draw are those of the path it draws from, so their odds aren't a draw's.
func (p poolCount) textsOf(a tree.Read) nameTexts {
	if a.ReadsJoined() {
		return nameTexts{}
	}
	l := textList{p: p, at: map[string]int{}, left: maxTextNodes}
	if values := a.Named().Values(); values != nil {
		return l.ofValues(values)
	}
	read := newNameRead(a)
	g := p.given.of(read)
	l.p = p.ofGiven(a, g)
	leaves, odds := g.leaves(a, read)
	return l.result(l.addNodes(leaves, odds, 1))
}

// textList is a listing under way. Its poolCount says how the read picks the rows its texts are in.
type textList struct {
	p     poolCount
	texts []nameText
	at    map[string]int // where each text is in texts
	left  int            // the nodes it may still go through
}

func (l *textList) result(listed bool) nameTexts {
	if !listed || len(l.texts) == 0 {
		return nameTexts{}
	}
	return nameTexts{l.texts, true}
}

func (l *textList) ofValues(d *tree.ValueDraw) nameTexts {
	x := d.Index()
	if d.MayFallBack() || len(x.Texts()) > l.left {
		return nameTexts{}
	}
	for i, text := range x.Texts() {
		l.add(text, x.Odds(i))
	}
	return l.result(true)
}

func (l *textList) add(text string, odds float64) {
	at, seen := l.at[text]
	if !seen {
		at = len(l.texts)
		l.at[text] = at
		l.texts = append(l.texts, nameText{text: text})
	}
	l.texts[at].odds += odds
}

// addNodes adds the texts of a draw of one of nodes, each by its weight, or evenly where weights is
// nil. odds is the odds of the draw. Like each method that adds, it returns false where the texts
// can't be listed.
func (l *textList) addNodes(nodes []tree.Node, weights []float64, odds float64) bool {
	total := 0.0
	for i := range nodes {
		total += weightOf(weights, i)
	}
	for i, n := range nodes {
		if !l.addNode(n, odds*weightOf(weights, i)/total) {
			return false
		}
	}
	return len(nodes) > 0
}

func (l *textList) addNode(n tree.Node, odds float64) bool {
	if l.left--; l.left < 0 {
		return false
	}
	switch n := n.(type) {
	case *tree.Choice:
		items, weights := drawnItems(n)
		return l.addNodes(items, weights, odds)
	case *tree.NullItem:
		l.add("", odds)
		return true
	case *tree.Template:
		return l.addTemplate(n, odds)
	}
	return l.addOfTable(n, odds)
}

// addOfTable adds the texts of n, a table, its row or its column.
func (l *textList) addOfTable(n tree.Node, odds float64) bool {
	switch n := n.(type) {
	case *tree.Table:
		return l.addNode(n.FormatTemplate(), odds)
	case *tree.TableColumn:
		return l.addColumn(n, odds)
	case *tree.TableRow:
		return l.addNode(n.Table().FormatTemplate(), odds)
	}
	return false
}

// addTemplate adds the texts of t where it prints one text, or one read of a path and nothing else.
func (l *textList) addTemplate(t *tree.Template, odds float64) bool {
	ops := t.Compiled().Ops()
	switch {
	case t.Repeat() == 0:
		l.add("", odds)
		return true
	case t.Repeat() > 1:
		return false
	case len(ops) == 1 && ops[0].Token().Kind == grammar.PathRead:
		return l.addPath(formatOf(t), &ops[0], odds)
	}
	var text strings.Builder
	for _, o := range ops {
		if o.Token().Kind != grammar.LiteralRun {
			return false
		}
		text.WriteString(o.Token().Lit)
	}
	l.add(text.String(), odds)
	return true
}

// addPath adds the texts o reads by path. In the format of table, a read of the table's own column
// prints from the row the listing is in.
func (l *textList) addPath(table *tree.Table, o *tree.Op, odds float64) bool {
	reads := o.Alternatives()
	if o.Draw() != nil {
		return false
	}
	for _, a := range reads {
		if !l.addRead(table, a, odds/float64(len(reads))) {
			return false
		}
	}
	return len(reads) > 0
}

func (l *textList) addRead(table *tree.Table, a tree.Read, odds float64) bool {
	if a.Kind() == tree.NamedRead || a.ReadsJoined() {
		return false
	}
	if c := tableColumn(table, a); c != nil {
		return l.addColumn(c, odds)
	}
	outer := l.p
	defer func() { l.p = outer }()
	l.p = outer.of(a)
	return l.addNodes(a.Leaves(), a.LeafOdds(), odds)
}

func tableColumn(table *tree.Table, a tree.Read) *tree.TableColumn {
	if table == nil {
		return nil
	}
	return ownColumn(table, a)
}

// addColumn adds the texts of c's cells. The load doesn't know the row a run fixes, nor how often a
// read lands on each row where it can only bound that.
func (l *textList) addColumn(c *tree.TableColumn, odds float64) bool {
	t := c.Table()
	if l.p.fixes(t) {
		l.p.readFixed = true
		return false
	}
	rows, weights, weighed := l.rows(t)
	if !weighed || len(rows) > l.left {
		return false
	}
	total := 0.0
	for _, w := range weights {
		total += w
	}
	for i, row := range rows {
		if !l.addCell(c, row, odds*weights[i]/total) {
			return false
		}
	}
	return len(rows) > 0
}

// rows is the rows of t the read can reach, with their weights.
func (l *textList) rows(t *tree.Table) (rows []int, weights []float64, weighed bool) {
	if l.p.descent.first.how == givenRow && !t.RunWrote() {
		rows, weights = l.p.rowsUnder(t.Rows(), l.p.descent)
		return rows, weights, true
	}
	weight, bounds := l.p.rowOdds(t)
	for row := range t.Rows().Len() {
		if w := weight(row); w > 0 {
			rows, weights = append(rows, row), append(weights, w)
		}
	}
	return rows, weights, !bounds
}

func (l *textList) addCell(c *tree.TableColumn, row int, odds float64) bool {
	if cell := c.Table().CellTemplate(row, c.Index()); cell != nil {
		return l.addNode(cell, odds)
	}
	if l.left--; l.left < 0 {
		return false
	}
	l.add(c.Table().Rows().Cell(row, c.Index()), odds)
	return true
}
