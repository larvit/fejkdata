package render

import (
	"strings"

	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/invariant"
)

// readUnder reads a, a read of t, once per pick where env.part's pick keeps it, inside the rows of
// that part, and is false where no pick keeps it. The load placed the reads a pick keeps
// (tree.PickSlots.Place).
func readUnder(s *drawstate.State, t *tree.Template, env renderEnv, a tree.Read) (readValue, bool) {
	if env.part.pick == nil {
		return readValue{}, false
	}
	p := env.part.pick
	slots, kept := p.named.Slots().Placed(env.part.slot, a)
	if !kept {
		return readValue{}, false
	}
	if d := p.level(tree.LeafSlot(slots)); d.read {
		return d.value, true
	}
	leaf, pins := p.draw(s, t.StartOf(a.Head(), t.Refs()), a.Steps(), slots, env.part.pins)
	return p.renderAt(s, leaf, pins, tree.LeafSlot(slots), env), true
}

// namedPick is one draw of a name: what it drew at each level a read of it passes, and the table
// rows those draws pinned.
//
// Its life runs in this order:
//  1. It is created with its frame, by openFrames.with, and holds no draw yet.
//  2. It draws on the first read of the name.
//  3. Each read keeps its value at its level, so a later read of that level prints the same value.
//  4. It ends with its frame, when the render that opened the frame returns. A frame in
//     another pick's entered ends with that pick.
type namedPick struct {
	named *tree.NameBinding
	// levels is what the pick drew at each level, indexed by the level's slot (tree.PickSlots);
	// nil before the first read.
	levels []levelDraw
	pins   tree.Pins
	// entered is the frames of the other category this pick renders, by the innermost scope a
	// read lands inside (framesFrom).
	entered map[*tree.NameScope]openFrames
	// drawn is what a where or a unique clause drew, nil before the first read.
	drawn []string
}

// levelDraw is what a named pick keeps of one level.
type levelDraw struct {
	// variant is the variant the level's choice was drawn as, so every path under it reads one
	// variant; nil before that draw.
	variant tree.Node
	// value is what the read landing on this level produced, once the flag read is set, so the
	// same read written twice reads one value.
	value readValue
	read  bool
	// steppedDown is the rows drawn by the step down at this level after a "..", nil before it.
	steppedDown *tree.Pins
}

// level is what p keeps of the level numbered slot.
func (p *namedPick) level(slot int) *levelDraw {
	if p.levels == nil {
		p.levels = make([]levelDraw, p.named.Slots().Len())
	}
	return &p.levels[slot]
}

// variantOf is the variant of c that the pick reads at this level, drawn now where none was.
func (d *levelDraw) variantOf(s *drawstate.State, c *tree.Choice) tree.Node {
	if d.variant == nil {
		d.variant = drawThroughChoices(s, c)
	}
	return d.variant
}

// stepDownPins is the pins a path steps down into at this level after stepping up to t, drawn
// once, so every path of the pick stepping down here reads one draw.
func (d *levelDraw) stepDownPins(pins *tree.Pins, t *tree.Rows) *tree.Pins {
	if d.steppedDown == nil {
		d.steppedDown = pins.Above(t)
	}
	return d.steppedDown
}

// pickFrame is one render of a name scope: a pick per binding, each drawn on its first read.
type pickFrame struct {
	scope *tree.NameScope
	picks []namedPick
}

// scopeAround is the innermost name scope whose frame a read landing on n opens. A
// repeated template that owns its scope opens that scope's frame itself, once per iteration, so
// for it this is the scope around the repeat.
func scopeAround(n tree.Node) *tree.NameScope {
	switch n := n.(type) {
	case *tree.Template:
		if n.Repeat() > 1 && n.NameScope() != nil && n.NameScope().Owner() == n {
			return n.NameScope().Up()
		}
		return n.NameScope()
	case *tree.Choice:
		return n.NameScope()
	}
	return nil
}

// framesFrom is the frames p keeps for the scopes from scope out that bind a name. p makes a
// frame on the first call reaching its scope, so reads through p read one pick of each name.
func (p *namedPick) framesFrom(scope *tree.NameScope) openFrames {
	scope = namingScope(scope)
	if scope == nil {
		return nil
	}
	fs, ok := p.entered[scope]
	if !ok {
		fs = p.framesFrom(scope.Up()).with(scope)
		if p.entered == nil {
			p.entered = map[*tree.NameScope]openFrames{}
		}
		p.entered[scope] = fs
	}
	return fs
}

// readName reads a from the pick of its name, held in the frame of the name's scope. Its value
// always holds its text, copied out of s.Text, so a caller may read the field text.
func readName(s *drawstate.State, env renderEnv, a tree.Read) readValue {
	f := env.frames.of(a.Named().Scope())
	if f == nil {
		panic(invariant.Broken("name %q is read where no frame of its scope renders", a.Named().Name()))
	}
	p := &f.picks[a.Named().Index()]
	if d := p.level(a.LeafSlot()); d.read {
		return d.value
	}
	if v := a.Named().Values(); v != nil {
		return p.readValues(s, env, v, a.Member())
	}
	return p.readPath(s, env, a)
}

// readValues reads member of the values p draws once, or all of them joined where member is 0.
func (p *namedPick) readValues(s *drawstate.State, env renderEnv, v *tree.ValueDraw, member int) readValue {
	if p.drawn == nil {
		p.drawn = drawValues(v, s, env)
	}
	if member > 0 {
		return readValue{text: p.drawn[member-1]}
	}
	return readValue{text: strings.Join(p.drawn, v.Sep())}
}

// readPath draws a's path under p and renders its leaf. The path starts at the name's target, so it
// draws inside p's own rows, while a read inside a part of p draws inside that part's (readUnder).
// A read of a field stays in the category, and renders in the frames the reader holds. A read of
// another category renders in the frames p keeps for it, so every read through p sees one pick of
// each name that category binds: {a.street} and {a.postal-code} in sv_SE.address read one pick of
// the name l that geo.SE.address binds.
func (p *namedPick) readPath(s *drawstate.State, env renderEnv, a tree.Read) readValue {
	leaf, pins := p.draw(s, a.Named().Target().Start(), a.Steps(), a.Slots(), &p.pins)
	if !a.Named().BindsField() {
		env.frames = p.framesFrom(scopeAround(leaf))
	}
	return p.renderAt(s, leaf, pins, a.LeafSlot(), env)
}

// draw draws the path from start under p, inside the rows pins holds, and returns the leaf and the
// pins its row is in. slots holds the slot of each level of the path, and p keeps the variant drawn
// at each.
func (p *namedPick) draw(s *drawstate.State, start tree.Node, steps []tree.PathStep, slots []int, pins *tree.Pins) (tree.Node, *tree.Pins) {
	leaf, pins := drawAcrossTables(s, start, steps, pins, &keptDraws{pick: p, levels: slots})
	if c, isChoice := leaf.(*tree.Choice); isChoice {
		leaf = p.level(tree.LeafSlot(slots)).variantOf(s, c)
	}
	return leaf, pins
}

// renderAt renders leaf, drawn at the level numbered slot into pins, as part of p, and keeps what
// it rendered.
func (p *namedPick) renderAt(s *drawstate.State, leaf tree.Node, pins *tree.Pins, slot int, env renderEnv) readValue {
	env = env.at(leaf, pins)
	env.part = pickPart{pick: p, slot: slot, pins: pins}
	d := p.level(slot)
	start := len(s.Text)
	d.value, d.read = renderLeaf(s, leaf, env).owned(s, start), true
	return d.value
}
