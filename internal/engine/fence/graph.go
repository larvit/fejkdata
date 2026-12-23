package fence

import (
	"github.com/larvit/fejkdata/internal/engine/load"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/mistakes"
)

// RenderCounts holds, per node, the renders its costliest path down multiplies to, its own
// repeat included; RepeatCheck fills it as it reads it.
type RenderCounts map[tree.Node]int

func (m RenderCounts) renderCount(n tree.Node) int {
	if r, done := m[n]; done {
		return r
	}
	r := 1
	for _, e := range tree.RenderEdges(n) {
		if c := m.renderCount(e.To); c > r {
			r = c
		}
	}
	if t, ok := n.(*tree.Template); ok {
		r *= t.Repeat()
	}
	m[n] = r
	return r
}

// RepeatCheck bounds the renders a repeat multiplies to along any root-to-leaf
// path, so nested repeats cannot build what one repeat may not.
// docs/decisions.md#the-repeat-cap-bounds-renders-not-bytes
func RepeatCheck(at mistakes.Place, n tree.Node, mem RenderCounts) error {
	if t, ok := n.(*tree.Template); ok && t.Repeat() > 1 && mem.renderCount(n) > load.MaxRepeat {
		return at.Errorf(": repeat %d multiplies to %d renders along one path, above the maximum %d", t.Repeat(), mem.renderCount(n), load.MaxRepeat)
	}
	return nil
}

// checkNoCycles rejects a reference cycle: a node whose rendering can reach itself
// — directly, mutually, or through a chain — never terminates, so it must fail at
// New rather than stack-overflow at render. It is a depth-first walk of the render
// graph (tree.RenderEdges). Every node is a root: a field its parent's format never
// renders is still reachable by dot path, so a cycle in one would otherwise reach
// render and be fatal there.
func checkNoCycles(s NodeSet) error {
	const (
		grey  = 1
		black = 2
	)
	inSet := map[tree.Node]bool{}
	_ = s(func(_ mistakes.Place, n tree.Node) error {
		inSet[n] = true
		if t, isTable := n.(*tree.Table); isTable {
			inSet[t.RowNode()] = true // a selector lands on it, and Contained lists it nowhere
		}
		return nil
	})
	color := map[tree.Node]int{}
	var visit func(n tree.Node, at mistakes.Place) error
	visit = func(n tree.Node, at mistakes.Place) error {
		if !inSet[n] {
			return nil // loaded before these nodes and proven then, so it never reaches back into it
		}
		switch color[n] {
		case grey:
			return at.ErrorAfter("reference cycle: ")
		case black:
			return nil
		}
		color[n] = grey
		for _, e := range tree.RenderEdges(n) {
			if err := visit(e.To, at.Rendering(e.Label)); err != nil {
				return err
			}
		}
		color[n] = black
		return nil
	}
	return s(func(at mistakes.Place, n tree.Node) error { return visit(n, at) })
}
