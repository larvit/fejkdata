package render

import (
	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/engine/tree"
)

// Record draws each column of t once, in name order, as one render, so the columns read one
// pick of each name. It calls emit with each column's index in t.Columns(), its text and whether
// it drew null; a table's columns read row.
//
// Where hidden is set, Record then draws t's "hidden" fields in name order, as the columns after
// the written ones. They come last so that a written column draws the same value either way.
func Record(s *drawstate.State, t *tree.Template, row Row, hidden bool, emit func(i int, text string, null bool)) {
	var fakes rewordFakes
	env := renderEnv{fakes: &fakes, row: row}.inScopeOf(t)
	start := len(s.Text)
	s.Columns = s.Columns[:0]
	for _, i := range t.ColumnDrawOrder() {
		drawColumn(s, env, t.Columns()[i], i, emit)
	}
	if hidden {
		for k, c := range t.HiddenColumns() {
			drawColumn(s, env, c, len(t.Columns())+k, emit)
		}
	}
	emitWritten(s, start, emit)
	release(s)
}

// drawColumn draws c as column i: it emits a value that is no part of s.Text, and notes in
// s.Columns where any other ends, for emitWritten.
func drawColumn(s *drawstate.State, env renderEnv, c tree.RecordColumn, i int, emit func(i int, text string, null bool)) {
	var v readValue
	if c.BoundWhole() != nil {
		v = readName(s, env, tree.NewRead("", "", nil, wholeLevels, nil, nil).ThroughName(c.BoundWhole(), 0, wholeSlots))
	} else {
		v = renderLeaf(s, c.Field(), env)
	}
	if v.written {
		s.Columns = append(s.Columns, i, len(s.Text))
		return
	}
	emit(i, v.text, v.null)
}

// emitWritten copies what Record wrote to s.Text from start into one string, and emits each
// column s.Columns names as its part of that string. It then takes the text back off s.Text.
// One string, not one per column, makes a row cost one allocation for its text, and a caller
// that keeps one column keeps the whole row, as the public Column's doc warns. This holds while
// callers mostly write a row out and drop it, as the CLI and the record writers do.
func emitWritten(s *drawstate.State, start int, emit func(i int, text string, null bool)) {
	if len(s.Columns) == 0 {
		return
	}
	text := string(s.Text[start:])
	from := 0
	for k := 0; k < len(s.Columns); k += 2 {
		end := s.Columns[k+1] - start
		emit(s.Columns[k], text[from:end], false)
		from = end
	}
	s.Text = s.Text[:start]
}

// wholeLevels is the levels of a read of a whole name, as load compiles {n}.
var wholeLevels = tree.NamedLevels(nil)

// wholeSlots is the slots of wholeLevels in any name's pick: slot 0 numbers the key "".
var wholeSlots = []int{0}
