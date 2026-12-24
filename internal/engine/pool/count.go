package pool

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/larvit/fejkdata/internal/builtinfunc"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
	"github.com/larvit/fejkdata/internal/invariant"
)

// poolCount counts nodes, each node once: two columns may read one category. A read of a parent
// row is counted by the values it can reach, as any other read is: the count is an upper bound,
// and a run that asks for too many of them stops at the row it cannot make different.
//
// A poolCount is how one read reaches the node it counts, and what the count depends on beside the
// node. It is passed by value: p.of returns the poolCount that a read is counted with. A count
// returns, in its Pool, the reads of names it made, and p.after returns the poolCount for the
// parts printed next, which holds those reads. What the reads of one count share is the weighing, which every copy points to.
type poolCount struct {
	*weighing
	// pinned is set where the read counted pins its row through a selector or "..", its own or
	// its name's bind, and so may print a row of weight 0, which a draw never does.
	pinned  bool
	descent descent   // how a weighing's read draws its row under a parent row
	given   *given    // the picks of names the count takes as given, innermost first; nil for none
	names   nameReads // the reads of names a render makes before what is counted
}

// pooled is a node as a read reaches it: drawn over its table or under a parent row, or pinned.
type pooled struct {
	n       tree.Node
	pinned  bool
	descent descent
}

func newPoolCount(lengths LengthBounds) poolCount {
	w := &weighing{memo: map[pooled]Pool{}, inside: map[tree.Node]bool{}, weigh: lengths != nil, lengths: lengths, recorded: map[pooled]nameReads{}}
	w.startPhase()
	return poolCount{weighing: w}
}

func (p poolCount) one() Pool {
	if !p.weigh {
		return Pool{Paths: 1}
	}
	return Pool{Paths: 1, odds: certain}
}

// text is the pool of a node that always prints text.
func (p poolCount) text(text string) Pool {
	v := p.one()
	if p.weigh {
		v.texts = textList{known: true, texts: []weighedText{{text: text, odds: 1}}}
	}
	return v
}

func (p poolCount) mixture() mixture { return mixture{weigh: p.weigh, listWork: &p.listWork} }

// count is the count of n as this read reaches it. It counts n alone where the weighing keeps no
// count of it, and then weighs that count against the names read before (weighing.recall).
func (p poolCount) count(n tree.Node) Pool {
	key := pooled{n, p.pinned, p.descent}
	v, done := p.memoOf(key)[key]
	if !done {
		if p.inside[n] {
			return Pool{Doubt: "it reads itself"}
		}
		v = p.countAlone(key, n)
	}
	return p.recall(key, v)
}

// of is the count of read a: pinned where a pins its row, and drawn where it draws it, under a
// parent row where a steps down to it. A name's bind pins no row by itself: {/weighed as k} draws
// its row, and {/picked[Beta] as k} pins one through its selector, a step of every read of k.
func (p poolCount) of(a tree.Read) poolCount {
	picks := tree.RowPicks(a.Steps())
	p.pinned = slices.ContainsFunc(picks, func(r tree.RowPick) bool {
		return r.Move == tree.SelectsRow || r.Move == tree.StepsUp
	})
	p.descent = descent{}
	if p.weigh {
		p.descent = descentOf(picks)
	}
	return p
}

func (p poolCount) countNode(n tree.Node) Pool {
	switch n := n.(type) {
	case *tree.Choice:
		return p.sum(drawnItems(n))
	case *tree.Template:
		return p.countTemplate(n)
	case *tree.TableColumn:
		return p.countColumn(n)
	case *tree.Table:
		return p.countTable(n)
	case *tree.TableRow:
		return p.countTable(n.Table())
	case *tree.NullItem:
		return p.text("")
	}
	panic(invariant.Broken("countNode has no case for node %T", n))
}

// drawnItems is the items of c a draw can pick, those whose weight is above 0, with their
// weights. The weights are nil where c draws its items evenly.
func drawnItems(c *tree.Choice) (items []tree.Node, weights []float64) {
	if c.Cum() == nil {
		return c.Items(), nil
	}
	before := 0.0
	for i, item := range c.Items() {
		if w := c.Cum()[i] - before; w > 0 {
			items, weights = append(items, item), append(weights, w)
		}
		before = c.Cum()[i]
	}
	return items, weights
}

// sum counts a draw of one of nodes, each by its weight, or evenly where weights is nil.
func (p poolCount) sum(nodes []tree.Node, weights []float64) Pool {
	if len(nodes) == 0 {
		return Pool{Doubt: "it reads a path the load resolves only in a run"}
	}
	m := p.mixture()
	for i, n := range nodes {
		if !m.add(p.count(n), weightOf(weights, i)) {
			break
		}
	}
	return m.pool()
}

func weightOf(weights []float64, i int) float64 {
	if weights == nil {
		return 1
	}
	return weights[i]
}

// countTemplate counts what t's ops print side by side. A repeat of 0 prints one text, the empty
// one. A repeat of a seq prints a new value each time, and weighs as its first iteration, which
// holds as much of a draw in its likeliest values as the whole text, or more. A table's format
// prints its row's columns from one row, so the ops that read them are counted together. The texts
// stay listed where one op alone prints a draw, beside literal text and ops that print one text.
func (p poolCount) countTemplate(t *tree.Template) Pool {
	if t.Repeat() == 0 {
		return p.text("")
	}
	table, reads, others := formatReads(t)
	v, printed, fixed := p.countOpsBeside(p.countRowReads(table, reads), others)
	if pre, suf, single := besideOneOp(t, fixed); single && p.weigh {
		v = p.surrounded(v, printed, pre, suf)
	}
	if t.Repeat() == 1 || v.endless() {
		return v
	}
	return Pool{Doubt: fmt.Sprintf("%q carries a repeat, which composes text rather than one value", t.Format()), reads: v.reads}
}

// countOpsBeside counts what ops print beside v. fixed holds the text of each op that always prints
// the same one, by the op's body. printed is the texts of the last of the others that prints, or v's where none does.
func (p poolCount) countOpsBeside(v Pool, ops []tree.Op) (all Pool, printed textList, fixed map[string]string) {
	printed, fixed = v.texts, map[string]string{}
	line := p.sequence(v)
	for _, o := range ops {
		part := line.next.countOp(o)
		line.add(part)
		tok := o.Token()
		if tok.Kind == grammar.NameBind {
			continue
		}
		if text, always := part.always(); always {
			fixed[tok.Body] = text
			continue
		}
		printed = part.texts
	}
	return line.all, printed, fixed
}

// besideOneOp is the text t's format prints before and after its one op that prints a draw: literal
// text, and the texts of the fixed ops. A format with no such op is all pre. single is false where
// several ops print a draw.
func besideOneOp(t *tree.Template, fixed map[string]string) (pre, suf string, single bool) {
	var before, after strings.Builder
	drawn := 0
	for _, o := range t.Compiled().Ops() {
		tok := o.Token()
		if tok.Kind == grammar.NameBind {
			continue
		}
		text, always := fixed[tok.Body]
		if tok.Kind == grammar.LiteralRun {
			text, always = tok.Lit, true
		}
		switch {
		case !always:
			drawn++
		case drawn == 0:
			before.WriteString(text)
		default:
			after.WriteString(text)
		}
	}
	return before.String(), after.String(), drawn <= 1
}

// countOp counts what o prints. A name's bind prints nothing: its draw prints where the name is read.
func (p poolCount) countOp(o tree.Op) Pool {
	tok := o.Token()
	switch {
	case tok.Kind == grammar.LiteralRun || tok.Kind == grammar.NameBind:
		return p.one()
	case tok.Kind == grammar.BuiltinCall:
		return p.countCall(o)
	case o.JoinsMembers():
		return Pool{Doubt: fmt.Sprintf("{%s} prints several members joined", tok.Body)}
	}
	if draw, filtered := o.Draw().(*tree.ValueDraw); filtered {
		return p.countFiltered(draw, 1)
	}
	return p.sumReads(o.Alternatives())
}

// sumReads counts a draw of one of reads, each as likely as the others.
func (p poolCount) sumReads(reads []tree.Read) Pool {
	m := p.mixture()
	for _, a := range reads {
		if !m.add(p.countRead(a), 1) {
			break
		}
	}
	return m.pool()
}

// countRead counts what a prints: what its leaves print, or what the name it reads holds.
func (p poolCount) countRead(a tree.Read) Pool {
	switch {
	case a.ReadsJoined():
		return Pool{Doubt: fmt.Sprintf("{%s} prints several members joined", a.Spelling())}
	case a.Kind() == tree.NamedRead:
		return p.countNamed(a)
	}
	return p.countLeaves(a)
}

// countLeaves counts what a's leaves print: a draw of one of them, each by the odds a draw lands
// on it.
func (p poolCount) countLeaves(a tree.Read) Pool {
	return p.of(a).sum(a.Leaves(), a.LeafOdds())
}

// countNamed counts a read of a name: what the name's filtered draw prints, where it binds one, and
// what a's leaves print otherwise. A read that an earlier read of the name covers weighs as
// certain.
func (p poolCount) countNamed(a tree.Read) Pool {
	read := newNameRead(a)
	g := p.given.of(read)
	again := p.weighsCertain(read)
	p = p.after(nameReads{read})
	var v Pool
	if values := a.Named().Values(); values != nil {
		v = p.countFiltered(values, max(1, a.Member()))
	} else {
		v = p.ofGiven(a, g).sum(g.leaves(a, read))
	}
	if again && v.Doubt == "" {
		v = v.asCertain()
	}
	if p.weigh {
		v.reads = nameReads{read}.and(v.reads)
	}
	return v
}

// countCall counts a builtin call: a seq never repeats, a transform prints at most one text per
// value of its operand, and any other call draws from a range the load does not list.
func (p poolCount) countCall(o tree.Op) Pool {
	tok := o.Token()
	switch {
	case tok.Fn == "seq":
		return Pool{Paths: math.Inf(1), fresh: true, texts: textList{known: true}}
	case !builtinfunc.IsTransform(tok.Fn):
		return Pool{Doubt: fmt.Sprintf("{%s} computes or draws its value from a range, not from listed values", tok.Body)}
	}
	return p.rewritten(p.countRead(o.Operands()[0]), builtinfunc.Transform(tok.Fn, tok.Args))
}
