package tree

import (
	"slices"
	"testing"
)

func TestRowPicksOfAPath(t *testing.T) {
	area, zone := new(Rows), new(Rows)
	for name, c := range map[string]struct {
		steps []PathStep
		want  []RowPick
	}{
		"a drawn row's column": {
			[]PathStep{{Kind: StepField}, {Kind: StepDraw, At: 1, From: area}, {Kind: StepColumn, At: 1}},
			[]RowPick{{Move: DrawsRow, At: 1, Table: area}},
		},
		"a step up and back down leaves the row it came from": {
			[]PathStep{{Kind: StepDraw, From: zone}, {Kind: StepParent, From: zone}, {Kind: StepDraw, At: 1, From: area}, {Kind: StepChild, At: 1, Down: 1}, {Kind: StepDraw, At: 2, From: zone}},
			[]RowPick{
				{Move: DrawsRow, Table: zone},
				{Move: StepsUp, Table: zone},
				{Move: KeepsRow, At: 1, Table: area},
				{Move: DrawsRowUnder, At: 2, Table: zone, Down: 1, DownAt: 1, Afresh: true},
			},
		},
		"two steps down to a selector add up": {
			[]PathStep{{Kind: StepChild, Down: 1}, {Kind: StepChild, At: 1, Down: 2}, {Kind: StepSelect, At: 2, Row: 7}},
			[]RowPick{{Move: SelectsRow, At: 2, Row: 7, Down: 3}},
		},
		"only the first step down after a step up is afresh": {
			[]PathStep{{Kind: StepSelect, Row: 1}, {Kind: StepParent, From: zone}, {Kind: StepChild, Down: 1}, {Kind: StepDraw, At: 1, From: area}, {Kind: StepChild, At: 1, Down: 1}, {Kind: StepDraw, At: 2, From: zone}},
			[]RowPick{
				{Move: SelectsRow, Row: 1},
				{Move: StepsUp, Table: zone},
				{Move: DrawsRowUnder, At: 1, Table: area, Down: 1, Afresh: true},
				{Move: DrawsRowUnder, At: 2, Table: zone, Down: 1, DownAt: 1},
			},
		},
	} {
		if got := RowPicks(c.steps); !slices.Equal(got, c.want) {
			t.Errorf("%s: RowPicks = %+v, want %+v", name, got, c.want)
		}
	}
}

func TestOnlyAStepToTheParentRowStepsUp(t *testing.T) {
	for move, want := range map[RowMove]bool{StepsUp: true, StepsDown: false, DrawsRow: false} {
		if got := (RowPick{Move: move}).StepsUp(); got != want {
			t.Errorf("move %d: StepsUp is %t, want %t", move, got, want)
		}
	}
}
