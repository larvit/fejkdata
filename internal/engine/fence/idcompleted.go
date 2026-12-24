package fence

import (
	"fmt"

	"github.com/larvit/fejkdata/internal/builtinfunc"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
)

// checkIDCompleted refuses the id call ops[i] where the text before it, which ops[:i] print and the
// call completes, is not proven to be what builtinfunc.Completes says the call needs, such as the
// digits before a cpr, fnr or hetu call. A render hands a call the text of its own template alone, so
// the proof starts from that template's ops.
func checkIDCompleted(ops []tree.Op, i int) error {
	if ops[i].Token().Kind != grammar.BuiltinCall {
		return nil
	}
	c, before, seen := builtinfunc.Completes(ops[i].Token().Fn), ops[:i], map[any]bool{}
	if c.DateLayout != "" {
		p := textProof{seen: seen, proven: map[tree.Node]bool{}, layout: c.DateLayout, completed: true}
		if why := p.textEnd(before, "no text holding a digit comes before it"); why != "" {
			return fmt.Errorf("the text before the call is not proven a date written %s: %s; write one such as 280568, or read a field whose format is {born(min,max,'%[1]s')} or {date(from,to,'%[1]s')}", c.DateLayout, why)
		}
	}
	if n := (digitProof{seen: seen, done: map[tree.Node]int{}}).ops(before); n < c.Digits {
		return fmt.Errorf("the text before the call is not proven to hold %d digits, only %d; write them as fixed text, {digits(n)} or {int(min,max)}, here or in the fields that text reads", c.Digits, n)
	}
	if c.NIR {
		return checkNIRCompleted(before, seen)
	}
	return nil
}

// checkNIRCompleted refuses text not proven to end in the thirteen letters and digits a nir() call
// completes, with any punctuation aside.
func checkNIRCompleted(before []tree.Op, seen map[any]bool) error {
	for _, shape := range (shapeProof{seen: seen, done: map[tree.Node][]string{}}).ops(before) {
		if why := builtinfunc.NIRUnproven(shape); why != "" {
			return fmt.Errorf("the text before the call is not proven to end in the thirteen characters a NIR's key completes: %s; write the sex, the year and month of birth, the place and the order number as fixed text, {digits(n)}, {int(min,max)} from 0 up between numbers of one length, or {born(min,max,'0601')}, here or in the fields that text reads", why)
		}
	}
	return nil
}
