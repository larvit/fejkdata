package runplan

import (
	"fmt"
	"math"
)

// countInAll returns entries with each Count as the records the run writes of that template in all.
// An entry with a Per comes with Count as its records per row of the template Per names, so its
// count in all is that many times its parent's count in all. countInAll stores the count per row
// in p.each, and its error says why the run can't follow a Per.
func (p *Plan) countInAll(entries []Entry) ([]Entry, error) {
	named := map[string]Entry{}
	for _, e := range entries {
		named[e.Name] = e
	}
	for _, e := range entries {
		if err := p.perRefusal(e, named); err != nil {
			return nil, err
		}
	}
	inAll := make([]Entry, len(entries))
	for i, e := range entries {
		inAll[i] = e
		if e.Per != "" {
			p.each[e.Name], p.per[e.Name] = e.Count, e.Per
		}
		total, err := inAllOf(e, named)
		if err != nil {
			return nil, err
		}
		inAll[i].Count = total
	}
	return inAll, nil
}

// inAllOf is e's count times the count of each template up its chain of Pers, which perRefusal
// left without a cycle.
func inAllOf(e Entry, named map[string]Entry) (int, error) {
	total := e.Count
	for child := e; child.Per != ""; child = named[child.Per] {
		parents := named[child.Per].Count
		if parents > 0 && total > math.MaxInt/parents {
			return 0, fmt.Errorf("%s, more in all than a count can hold", given(e))
		}
		total *= parents
	}
	return total, nil
}

// given opens each error about e's Per.
func given(e Entry) string {
	return fmt.Sprintf("%s is given %d records per row of %s", e.Name, e.Count, e.Per)
}

// perRefusal is why the run can't give e its count per row of the template its Per names, nil
// where it can or e has no Per. A cycle of Pers is refused here as a cycle of reads, since a
// template draws a row of the one its Per names.
func (p Plan) perRefusal(e Entry, named map[string]Entry) error {
	parent, isNamed := named[e.Per]
	switch {
	case e.Per == "":
		return nil
	case e.Per == e.Name:
		return fmt.Errorf("%s, itself; a template counts per row of another", given(e))
	case !isNamed:
		return fmt.Errorf("%s, and the run doesn't name %s", given(e), e.Per)
	case !p.drawn[e.Category][e.Per]:
		return fmt.Errorf("%s, and reads no row of %s without a where clause or a unique draw; read one, as {/dataset.%s as p} does", given(e), e.Per, e.Per)
	}
	return p.parentCycle(e, parent)
}
