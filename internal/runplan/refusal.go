package runplan

import (
	"fmt"
	"sort"
)

// refusal is why the run can't write e, nil where it can.
func (p Plan) refusal(e Entry, entries []Entry) error {
	if unnamed := sorted(p.unnamed[e.Category]); len(unnamed) > 0 {
		return fmt.Errorf("%s reads %s, which names no entry of the dataset; /dataset.<name> reads the rows this run wrote for the entry <name>, not a category", p.spelledBy[unnamed[0]], unnamed[0])
	}
	if err := p.freshRefusal(e); err != nil {
		return err
	}
	for _, parent := range entries {
		if err := p.parentRefusal(e, parent); err != nil {
			return err
		}
	}
	if p.rows[e.Category][e.Name] {
		return fmt.Errorf("%s reads the rows of %s, its own; a template reads only another's rows", e.Name, e.Name)
	}
	return nil
}

// freshRefusal is why the run can't write e where e draws afresh from another template the run
// writes, nil where it doesn't. Such a draw is a row the run never writes, so an id it prints may
// match no written row, or the wrong one. A draw from e itself is allowed: a category may reference
// itself, and the /dataset form would read e's own rows, which refusal refuses. The error names the
// read's path under /dataset as the fix. drawnFrom holds the category drawn from.
func (p Plan) freshRefusal(e Entry) error {
	for _, read := range sorted(p.fresh[e.Category]) {
		if from := p.drawnFrom[read]; from != e.Category {
			return fmt.Errorf("%s reads %s afresh, though the run writes %s; read its written rows with /dataset.%s", p.spelledBy[read], read, p.written(from), p.writer[from]+read[1+len(from):])
		}
	}
	return nil
}

// written names the category an entry renders, with the entry's name where that is another.
func (p Plan) written(category string) string {
	if name := p.writer[category]; name != category {
		return category + " as " + name
	}
	return category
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
func (p Plan) parentRefusal(e, parent Entry) error {
	switch {
	case parent.Name == e.Name || !p.rows[e.Category][parent.Name]:
		return nil
	case p.rows[parent.Category][e.Name]:
		return p.parentCycle(e, parent)
	case e.Count > 0 && parent.Count == 0:
		return fmt.Errorf("%s reads the rows of %s, whose count is 0; give %s a count above 0, or %s the count 0", e.Name, parent.Name, parent.Name, e.Name)
	}
	return nil
}

// parentCycle is the refusal of e where parent, whose rows e reads, reads the rows of e in turn.
func (p Plan) parentCycle(e, parent Entry) error {
	if !p.rows[parent.Category][e.Name] {
		return nil
	}
	return fmt.Errorf("%s reads the rows of %s, which reads the rows of %s: a cycle, so neither can be written first", e.Name, parent.Name, e.Name)
}

// place appends e to the plan's entries, after each template it needs.
func (p *Plan) place(e Entry, entries []Entry, placed map[string]bool) {
	if placed[e.Name] {
		return
	}
	placed[e.Name] = true
	for _, parent := range entries {
		if p.rows[e.Category][parent.Name] {
			p.place(parent, entries, placed)
		}
	}
	p.Entries = append(p.Entries, e)
}
