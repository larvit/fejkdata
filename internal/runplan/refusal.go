package runplan

import (
	"fmt"
	"sort"
)

// refusal is why the run can't write e, nil where it can.
func (p Plan) refusal(e Emit, emits []Emit) error {
	if unnamed := sorted(p.unnamed[e.Template]); len(unnamed) > 0 {
		return fmt.Errorf("%s reads %s, and the run doesn't name the template those rows belong to", p.spelledBy[unnamed[0]], unnamed[0])
	}
	if err := p.freshRefusal(e); err != nil {
		return err
	}
	for _, parent := range emits {
		if err := p.parentRefusal(e, parent); err != nil {
			return err
		}
	}
	if p.rows[e.Template][e.Template] {
		return fmt.Errorf("%s reads the rows of %s, its own; a template reads only another's rows", e.Template, e.Template)
	}
	return nil
}

// freshRefusal is why the run can't write e where e draws afresh from another template the run
// writes, nil where it doesn't. Such a draw is a row the run never writes, so an id it prints may
// match no written row, or the wrong one. A draw from e itself is allowed: a category may reference
// itself, and the /run form would read e's own rows, which refusal refuses. The error names the
// read's path under /run as the fix.
func (p Plan) freshRefusal(e Emit) error {
	for _, read := range sorted(p.fresh[e.Template]) {
		if from := p.drawnFrom[read]; from != e.Template {
			return fmt.Errorf("%s reads %s afresh, though the run writes %s; read its written rows with /run.%s", p.spelledBy[read], read, from, read[1:])
		}
	}
	return nil
}

func sorted(set map[string]bool) []string {
	var out []string
	for key := range set {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

// parentRefusal is why the run can't write e after parent, nil where it can or where e reads no row of it.
func (p Plan) parentRefusal(e, parent Emit) error {
	switch {
	case parent.Template == e.Template || !p.rows[e.Template][parent.Template]:
		return nil
	case p.rows[parent.Template][e.Template]:
		return p.parentCycle(e, parent)
	case e.Count > 0 && parent.Count == 0:
		return fmt.Errorf("%s reads the rows of %s, whose count is 0; give %s a count above 0, or %s the count 0", e.Template, parent.Template, parent.Template, e.Template)
	}
	return nil
}

// parentCycle is the refusal of e where parent, whose rows e reads, reads the rows of e in turn.
func (p Plan) parentCycle(e, parent Emit) error {
	if !p.rows[parent.Template][e.Template] {
		return nil
	}
	return fmt.Errorf("%s reads the rows of %s, which reads the rows of %s: a cycle, so neither can be written first", e.Template, parent.Template, e.Template)
}

// place appends e to the plan's emits, after each template it needs.
func (p *Plan) place(e Emit, emits []Emit, placed map[string]bool) {
	if placed[e.Template] {
		return
	}
	placed[e.Template] = true
	for _, parent := range emits {
		if p.rows[e.Template][parent.Template] {
			p.place(parent, emits, placed)
		}
	}
	p.Emits = append(p.Emits, e)
}
