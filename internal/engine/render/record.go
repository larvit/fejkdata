package render

import (
	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/engine/tree"
)

// Record draws each column of t once, in name order, as one render, so the columns read one
// pick of each name. It calls emit with each column's index in t.Columns(), its text and whether
// it drew null; a table's columns read row. The columns written to s.Text share one string.
func Record(s *drawstate.State, t *tree.Template, row Row, emit func(i int, text string, null bool)) {
	var fakes rewordFakes
	env := renderEnv{fakes: &fakes, row: row}.inScopeOf(t)
	start := len(s.Text)
	s.Ends = s.Ends[:0]
	for _, i := range t.ColumnDrawOrder() {
		c := t.Columns()[i]
		var v readValue
		if c.BoundWhole() != nil {
			v = readName(s, env, tree.NewRead("", "", nil, wholeLevels, nil, nil).ThroughName(c.BoundWhole(), 0, wholeSlots))
		} else {
			v = renderLeaf(s, c.Field(), env)
		}
		if v.written {
			s.Ends = append(s.Ends, i, len(s.Text))
			continue
		}
		emit(i, v.text, v.null)
	}
	emitWritten(s, start, emit)
}

// emitWritten emits each column s.Ends names, as its part of one string of what Record wrote to
// s.Text from start, and takes that text back off s.Text.
func emitWritten(s *drawstate.State, start int, emit func(i int, text string, null bool)) {
	if len(s.Ends) == 0 {
		return
	}
	text := string(s.Text[start:])
	from := 0
	for k := 0; k < len(s.Ends); k += 2 {
		end := s.Ends[k+1] - start
		emit(s.Ends[k], text[from:end], false)
		from = end
	}
	s.Text = s.Text[:start]
}

// wholeLevels is the levels of a read of a whole name, as load compiles {n}.
var wholeLevels = tree.NamedLevels(nil)

// wholeSlots is the slots of wholeLevels in any name's pick: slot 0 numbers the key "".
var wholeSlots = []int{0}
