package load

import "github.com/larvit/fejkdata/internal/engine/tree"

// placeFreshReads places, in the slots of each name l binds, every fresh read the name's pick
// keeps (tree.PickSlots.Place). It walks what a pick of the name renders, as render does: from the
// leaf of each read through the name, and from the start of a target with no tail, which a record
// renders where a column prints the name whole (tree.RecordColumn.BoundWhole).
func placeFreshReads(ts []TemplateSite, l *tree.LoadFinds) {
	reads := ReadsOfNames(ts, l.Compiled)
	l.EachBinding(func(b *tree.NameBinding, found *tree.BindingFinds) {
		w := pickWalk{compiled: l.Compiled, found: found, seen: map[pickSite]bool{}}
		if len(found.Target().Tail()) == 0 {
			w.render(found.Target().Start(), 0)
		}
		for _, r := range reads[b] {
			w.renderLeaves(r, r.Slots())
		}
	})
}

// pickWalk is one name's walk of placeFreshReads: what the load found for the name, and the sites
// visited.
type pickWalk struct {
	compiled func(*tree.Template) tree.FormatOps
	found    *tree.BindingFinds
	seen     map[pickSite]bool
}

// pickSite is a node rendering at a slot of the pick.
type pickSite struct {
	n  tree.Node
	at int
}

// renderLeaves walks each leaf of r, which the pick renders at the slot of r's last level.
func (w *pickWalk) renderLeaves(r *tree.Read, slots []int) {
	for _, leaf := range r.Leaves() {
		w.render(leaf, tree.LeafSlot(slots))
	}
}

// render places the fresh reads the pick keeps as it renders n at slot at. A template's kept reads
// render their leaves at their own slots. Any other node renders its children at its own slot, as
// package render does: they are its edges in tree.RenderEdges.
func (w *pickWalk) render(n tree.Node, at int) {
	if w.seen[pickSite{n, at}] {
		return
	}
	w.seen[pickSite{n, at}] = true
	t, isTemplate := n.(*tree.Template)
	if !isTemplate {
		for _, e := range tree.RenderEdges(n) {
			w.render(e.To, at)
		}
		return
	}
	ops := w.compiled(t).Ops()
	for i := range ops {
		for _, a := range ops[i].AllReads() {
			if _, kept := tree.LandsInPick(w.found.Addressed(), w.found.Slots().Key(at), *a); kept {
				w.renderLeaves(a, w.found.Slots().Place(at, *a))
			}
		}
	}
}
