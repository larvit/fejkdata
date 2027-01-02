package render

import (
	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
	"github.com/larvit/fejkdata/internal/invariant"
)

// Walk draws steps from root, starting from the rows pins holds, and returns the node they
// reach with the rows it renders in.
func Walk(s *drawstate.State, root tree.Node, steps []tree.PathStep, pins *tree.Pins) (tree.Node, *tree.Pins) {
	return drawFresh(s, root, steps, pins)
}

// Pinned renders n once, in the rows pins holds.
func Pinned(s *drawstate.State, n tree.Node, pins *tree.Pins) string {
	var fakes rewordFakes
	return rendered(s, n, renderEnv{frames: freshFrames(scopeAround(n)), fakes: &fakes}.at(n, pins))
}

// Once renders n once, outside any row.
func Once(s *drawstate.State, n tree.Node) string {
	var fakes rewordFakes
	return rendered(s, n, renderEnv{fakes: &fakes})
}

// rendered renders n into a string of its own.
func rendered(s *drawstate.State, n tree.Node, env renderEnv) string {
	start := len(s.Text)
	text := render(s, n, env).owned(s, start).text
	release(s)
	return text
}

// keptText is the most memory s.Text keeps from one render to the next, so a generator that once
// renders a large text doesn't hold that much memory for the rest of its life.
const keptText = 64 << 10

// release drops s.Text where a render grew it past keptText and nothing is left in it.
func release(s *drawstate.State) {
	if len(s.Text) == 0 && cap(s.Text) > keptText {
		s.Text = nil
	}
}

// render renders n. It returns a string where it has one already, such as a table's cell, and
// otherwise writes the text to s.Text. Take a child this switch renders from a Rendered method
// of tree/renderedge.go, or tree.RenderEdges doesn't list it and the fences miss it.
func render(s *drawstate.State, n tree.Node, env renderEnv) readValue {
	switch n := n.(type) {
	case *tree.Choice:
		return render(s, drawItem(s, n), env)
	case *tree.NullItem:
		return readValue{}
	case *tree.Table:
		env.row = Row{Table: n, Index: env.drawRowOf(s, n)}
		return expand(s, n.RenderedFormat(), env)
	case *tree.TableRow:
		return expand(s, n.RenderedFormat(), env)
	case *tree.TableColumn:
		return renderColumn(s, n, env)
	case *tree.Template:
		return renderTemplate(s, n, env)
	default:
		panic(invariant.Broken("uncompiled node %T", n))
	}
}

// renderColumn renders column c of the row env holds for c's table.
func renderColumn(s *drawstate.State, c *tree.TableColumn, env renderEnv) readValue {
	row := env.rowOf(c.Table())
	if cell := c.RenderedCell(row); cell != nil {
		return render(s, cell, env)
	}
	return readValue{text: c.Table().Rows().Cell(row, c.Index())}
}

// renderTemplate renders t, inside the name scope t opens where it binds names of its own.
func renderTemplate(s *drawstate.State, t *tree.Template, env renderEnv) readValue {
	if t.Repeat() != 1 {
		return renderRepeat(s, t, env)
	}
	if lit, fixed := t.FixedText(); fixed {
		return readValue{text: lit}
	}
	return expand(s, t, env.inScopeOf(t))
}

// renderRepeat renders each iteration of t inside the name scopes rendering t, where a name bound
// outside t keeps its pick, and a name t binds takes a fresh pick.
func renderRepeat(s *drawstate.State, t *tree.Template, env renderEnv) readValue {
	own := t.OwnScope()
	for i := 0; i < t.Repeat(); i++ {
		if i > 0 {
			s.Text = append(s.Text, t.Separator()...)
		}
		iteration := env
		if own != nil {
			iteration.frames = env.frames.with(own)
		}
		expand(s, t, iteration)
	}
	return readValue{written: true}
}

func drawItem(s *drawstate.State, c *tree.Choice) tree.Node {
	if c.Cum() == nil {
		return c.RenderedItem(s.IntN(len(c.Items())))
	}
	return c.RenderedItem(s.Weighted(c.Cum()))
}

// expand writes t's text to s.Text.
func expand(s *drawstate.State, t *tree.Template, env renderEnv) readValue {
	start := len(s.Text)
	ops := t.Compiled().Ops()
	for i := range ops {
		o := &ops[i]
		switch tok := o.Token(); {
		case tok.Kind == grammar.LiteralRun:
			s.Text = append(s.Text, tok.Lit...)
		case tok.Kind == grammar.NameBind: // its draw prints where the name is read
		case o.Draw() != nil:
			text := drawToken(s, t, env, o.Draw(), start)
			s.Text = append(s.Text, text...)
		case tok.Kind == grammar.PathRead:
			readField(s, t, env, o.Alternatives()[s.IntN(len(o.Alternatives()))]).appendTo(s)
		case tok.Kind == grammar.BuiltinCall:
			operands := readOperands(s, t, env, o)
			text := o.Call()(s, s.Text[start:], operands) // s.Text[start:] is the output so far
			s.Text = append(s.Text, text...)
		}
	}
	return readValue{written: true}
}

// readOperands renders each operand of o's call.
func readOperands(s *drawstate.State, t *tree.Template, env renderEnv, o *tree.Op) []string {
	if len(o.Operands()) == 0 {
		return nil
	}
	operands := make([]string, len(o.Operands()))
	for j, a := range o.Operands() {
		start := len(s.Text)
		operands[j] = readField(s, t, env, a).owned(s, start).text
	}
	return operands
}

// readField renders one read of a token. A read is kept in a name's pick when it reads the name, or
// a level that a read of the name being rendered addresses; every other read draws afresh, so
// {word} {word} draws twice and {p.a} {p.b} reads two draws of p.
func readField(s *drawstate.State, t *tree.Template, env renderEnv, a tree.Read) readValue {
	if a.Kind() == tree.NamedRead {
		return readName(s, env, a)
	}
	if v, kept := readUnder(s, t, env, a); kept {
		return v
	}
	if grammar.IsRef(a.Head()) {
		return readReference(s, t, env, a)
	}
	return readSibling(s, t, env, a)
}

// readSibling draws afresh a read of a field of t's own category.
func readSibling(s *drawstate.State, t *tree.Template, env renderEnv, a tree.Read) readValue {
	// A fresh read leaves the pick, and that is what makes every {…} draw afresh (goal 5.2): no
	// read below this one finds a value the pick kept. Left in the pick, a read nested in this one
	// would be looked up at env.part.slot and share a value with another node placed there.
	env.part = pickPart{}
	leaf := drawSibling(s, t.StartOf(a.Head(), t.Refs()), a.Steps())
	return renderLeaf(s, leaf, env)
}

// readReference draws afresh a read of another category, in frames of its own and in no pick.
func readReference(s *drawstate.State, t *tree.Template, env renderEnv, a tree.Read) readValue {
	var pins tree.Pins
	leaf, leafPins := drawFresh(s, t.StartOf(a.Head(), t.Refs()), a.Steps(), &pins)
	env.frames, env.part = freshFrames(scopeAround(leaf)), pickPart{}
	return renderLeaf(s, leaf, env.at(leaf, leafPins))
}

// renderLeaf draws and renders what a read lands on: null on a null item, or on a column that only
// reads one reference or name whose read drew null.
func renderLeaf(s *drawstate.State, n tree.Node, env renderEnv) readValue {
	n = drawThroughChoices(s, n)
	switch leaf := n.(type) {
	case *tree.NullItem:
		return readValue{null: true}
	case *tree.Template:
		if r, reads := readColumnItem(s, leaf, env); reads {
			return r
		}
	}
	return render(s, n, env)
}

// drawThroughChoices draws a choice's variant. Nested choices unwrap too: a draw is one value,
// not another set to draw from.
func drawThroughChoices(s *drawstate.State, n tree.Node) tree.Node {
	for c, ok := n.(*tree.Choice); ok; c, ok = n.(*tree.Choice) {
		n = drawItem(s, c)
	}
	return n
}
