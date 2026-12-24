package render

import (
	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/invariant"
)

// pickRow pins the row of t that move picks. A move that picks none, or keeps the row pinned, doesn't
// draw anything.
func pickRow(t *tree.Table, s *drawstate.State, st tree.PathStep, move tree.RowMove, pins *tree.Pins) {
	switch move {
	case tree.SelectsRow:
		pinSelected(t, st, pins)
	case tree.DrawsRow, tree.DrawsRowUnder:
		t.Rows().DrawIn(s, pins)
	}
}

// landOn is the node st leads to from t.
func landOn(t *tree.Table, st tree.PathStep) tree.Node {
	switch st.Kind {
	case tree.StepSelect, tree.StepDraw:
		return t
	case tree.StepRow:
		return t.RowNode()
	case tree.StepColumn:
		return t.FormatTemplate().Fields()[st.Name]
	case tree.StepChild:
		return t.Descendant(st.Name)
	case tree.StepParent:
		return t.Rows().Parent().Owner()
	}
	panic(invariant.Broken("landOn has no case for step kind %d", st.Kind))
}

func pinSelected(t *tree.Table, st tree.PathStep, pins *tree.Pins) {
	if err := pins.PinRow(t.Rows(), st.Row); err != nil {
		panic(invariant.Broken("%s[%s]: %v", t.Rows().Segment(), st.Name, err))
	}
}
