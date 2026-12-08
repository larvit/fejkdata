package runplan

import (
	"fmt"
	"math"
)

// countInAll returns emits with each Count as the records the run writes of that template in all.
// An emit with a Per comes with Count as its records per row of the template Per names, so its
// count in all is that many times its parent's count in all. countInAll stores the count per row
// in p.each, and its error says why the run can't follow a Per.
func (p *Plan) countInAll(emits []Emit) ([]Emit, error) {
	named := map[string]Emit{}
	for _, e := range emits {
		named[e.Template] = e
	}
	for _, e := range emits {
		if err := p.perRefusal(e, named); err != nil {
			return nil, err
		}
	}
	inAll := make([]Emit, len(emits))
	for i, e := range emits {
		inAll[i] = e
		if e.Per != "" {
			p.each[e.Template], p.per[e.Template] = e.Count, e.Per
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
func inAllOf(e Emit, named map[string]Emit) (int, error) {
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
func given(e Emit) string {
	return fmt.Sprintf("%s is given %d records per row of %s", e.Template, e.Count, e.Per)
}

// perRefusal is why the run can't give e its count per row of the template its Per names, nil
// where it can or e has no Per. A cycle of Pers is refused here as a cycle of reads, since a
// template draws a row of the one its Per names.
func (p Plan) perRefusal(e Emit, named map[string]Emit) error {
	parent, isNamed := named[e.Per]
	switch {
	case e.Per == "":
		return nil
	case e.Per == e.Template:
		return fmt.Errorf("%s, itself; a template counts per row of another", given(e))
	case !isNamed:
		return fmt.Errorf("%s, and the run doesn't name %s", given(e), e.Per)
	case !p.drawn[e.Template][e.Per]:
		return fmt.Errorf("%s, and reads no row of %s without a where clause or a distinct draw; read one, as {/run.%s as p} does", given(e), e.Per, e.Per)
	}
	return p.parentCycle(e, parent)
}
