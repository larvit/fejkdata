package load

import (
	"fmt"

	"github.com/larvit/fejkdata/internal/builtinfunc"
	"github.com/larvit/fejkdata/internal/engine/tree"
)

// checkIDDates refuses an id call whose date operand is not proven a day the call can use: fixed
// text naming one, or a date call printing in builtinfunc.IDDateLayout.
func checkIDDates(o tree.Op, l *tree.LoadFinds) error {
	for i, need := range builtinfunc.Needs(o.Token().Fn) {
		if need != builtinfunc.NeedsDate {
			continue
		}
		d := o.Operands()[i]
		if why := idDates(d.Leaves(), l, map[tree.Node]bool{}); why != "" {
			return fmt.Errorf("%s is not proven a date written %s: %s; write one such as 19680528, or read a field whose format is one born(min,max,'%[2]s') or date(from,to,'%[2]s')", d.Spelling(), builtinfunc.IDDateLayout, why)
		}
	}
	return nil
}

func idDates(nodes []tree.Node, l *tree.LoadFinds, seen map[tree.Node]bool) string {
	for _, n := range nodes {
		if why := idDate(n, l, seen); why != "" {
			return why
		}
	}
	return ""
}

func idDate(n tree.Node, l *tree.LoadFinds, seen map[tree.Node]bool) string {
	if c, ok := n.(*tree.Choice); ok {
		return idDates(c.Items(), l, seen)
	}
	if t, ok := n.(*tree.Template); ok && t.Repeat() == 1 {
		if text, fixed := t.FixedText(); fixed {
			return fixedIDDate(text)
		}
	}
	layout, why := nodeDateLayout(n, l, seen)
	if why == "" && layout != builtinfunc.IDDateLayout {
		return fmt.Sprintf("it prints in '%s'", layout)
	}
	return why
}

func fixedIDDate(text string) string {
	if _, ok := builtinfunc.IDDate(text); !ok {
		return fmt.Sprintf("%q is no day of 1800 to 2099 written %s", text, builtinfunc.IDDateLayout)
	}
	return ""
}
