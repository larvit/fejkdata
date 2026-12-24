package tree

// RowMove is what one step of a path does to the row the path stands on. A render draws by it, and
// the count of a unique column weighs a row by it, so the two read one rule.
type RowMove uint8

const (
	NoMove        RowMove = iota // into a field, a column or the row's own node
	SelectsRow                   // to the row a selector names
	DrawsRow                     // to a row drawn over the whole table, inside the ancestor rows a name's pick holds
	DrawsRowUnder                // to a row drawn under the row the path stepped down from
	KeepsRow                     // a draw of a table whose row a selector or a step up has pinned: it returns that row
	StepsUp                      // to the parent row
	StepsDown                    // to a table below, whose row a later step picks
	// StepsDownAfresh is the first StepsDown after a StepsUp. The rows below the row stepped up to
	// no longer hold, so the path doesn't come back to the row it left.
	StepsDownAfresh
)

// RowWalk tells the RowMove of each step of a path, taken in the path's order. The zero RowWalk is
// at the path's start.
type RowWalk struct {
	last    StepKind
	climbed bool // a step up was taken, and no step down since
}

func (w *RowWalk) Take(st PathStep) RowMove {
	last := w.last
	w.last = st.Kind
	switch st.Kind {
	case StepSelect:
		return SelectsRow
	case StepDraw:
		return drawAfter(last)
	case StepParent:
		w.climbed = true
		return StepsUp
	case StepChild:
		return w.stepDown()
	}
	return NoMove
}

func drawAfter(last StepKind) RowMove {
	switch last {
	case StepChild:
		return DrawsRowUnder
	case StepSelect, StepParent:
		return KeepsRow
	}
	return DrawsRow
}

func (w *RowWalk) stepDown() RowMove {
	if !w.climbed {
		return StepsDown
	}
	w.climbed = false
	return StepsDownAfresh
}

// RowPick is a step that picks a row or keeps one, with the steps down that lead to its table: Move
// is never NoMove, StepsDown or StepsDownAfresh.
type RowPick struct {
	Move   RowMove
	At     int   // the step's level
	Table  *Rows // the table drawn from, or the table stepped up from; nil for SelectsRow
	Row    int   // SelectsRow: the row
	Down   int   // the generations stepped down to the pick's table, 0 where no step down leads to it
	DownAt int   // the level of the first of those steps down
	Afresh bool  // one of those steps is StepsDownAfresh
}

// Draws is whether p's step is a draw, one that keeps its row included.
func (p RowPick) Draws() bool {
	return p.Move == DrawsRow || p.Move == DrawsRowUnder || p.Move == KeepsRow
}

// StepsUp is whether p's step goes to the parent row.
func (p RowPick) StepsUp() bool { return p.Move == StepsUp }

// RowPicks is the row picks of steps, in their order.
func RowPicks(steps []PathStep) []RowPick {
	picks := make([]RowPick, 0, len(steps))
	var walk RowWalk
	var next RowPick
	for _, st := range steps {
		switch move := walk.Take(st); move {
		case NoMove:
		case StepsDown, StepsDownAfresh:
			if next.Down == 0 {
				next.DownAt = st.At
			}
			next.Down += st.Down
			next.Afresh = next.Afresh || move == StepsDownAfresh
		default:
			next.Move, next.At, next.Table, next.Row = move, st.At, st.From, st.Row
			picks, next = append(picks, next), RowPick{}
		}
	}
	return picks
}
