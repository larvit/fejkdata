package names

import (
	"fmt"
	"slices"

	"github.com/larvit/fejkdata/internal/engine/tree"
)

// refuseDrawnApart refuses a read of a name where what it renders reads a field through a name
// bound to that field and another read of the name shares a draw with it. Each name keeps its own
// pick: where n binds a category whose format is {w as r}{r}, {n} prints r's draw of w and {n.w}
// n's; a field that only reads fields of a template that isn't a choice, or a constant, shares none.
// It refuses the read where a read it renders meets all four of these:
//   - it reads through a name other than the read's own
//   - that name binds a field, not a reference
//   - the field lies below the start of the read's own name, so the two picks hold one node
//   - another read of the read's own name shares a draw with it (sharedDraw)
//
// A reader of {n} {n.w} expects one pick (goal 5.3), but each name keeps its own pick, so the two
// could differ, and goal 5.6 has it refused. Having {n.w} read r's pick would make two names share
// draws. Valid while each name keeps its own pick.
func refuseDrawnApart(nr nameRead) error {
	outer := nr.read.Named()
	for _, r := range nr.routes {
		inner := r.a.Named()
		if r.a.Kind() != tree.NamedRead || !inner.BindsField() || inner == outer { // RefuseReadsInsideFields refused a name's own read inside its field
			continue
		}
		target := inner.Target()
		above, inside := nr.names.pathTo(outer.Target().Start(), target.Start())
		if !inside {
			continue
		}
		if by, shares := sharedDraw(nr.pick, target, above); shares {
			return fmt.Errorf("{%s} reads field %q through name %q, a pick of its own, so {%s} would read another draw; drop {%s} to keep one pick, or write {%s} for a second draw",
				nr.read.Spelling(), inner.Ref(), inner.Name(), by, by, secondDraw(outer, by))
		}
	}
	return nil
}

// sharedDraw reports whether a read of one name shares, with a second name bound to target, a draw
// that could differ, and returns that read. Parameter above is target's path under the first name's
// pick. It walks target's path from its start, a level at a time. At a level that no read of the
// first name addresses, it shares no draw. At an innerLevel it steps down, or ends the walk if a
// read lands there and a draw lies below. At any other level it shares a draw, unless the level is
// a constantLeaf.
func sharedDraw(pick pickReads, target tree.NameTarget, above []string) (by string, shares bool) {
	for w := walkFrom(target.Start(), target.Tail()); ; w.step() {
		key := tree.KeyOf(slices.Concat(above, w.walked()))
		by, addressed := pick.addresser(key)
		if !addressed {
			// No deeper level is addressed either: tree.Read.Addressed gives a read
			// every level from the binding's down to its own.
			return "", false
		}
		if kind := w.kind(); kind != innerLevel {
			return by, kind != constantLeaf
		}
		// A read landing here renders every level below, addressed or not.
		if lander, lands := pick.landingOn(key); lands && w.drawsBelow() {
			return lander, true
		}
	}
}
