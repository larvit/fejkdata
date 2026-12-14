package load

import (
	"fmt"
	"strings"

	"github.com/larvit/fejkdata/internal/builtinfunc"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
)

func addDaysLayout(d tree.Read, l *tree.LoadFinds) (string, error) {
	layout, why := dateLayout(d.Leaves(), l, map[tree.Node]bool{})
	switch {
	case why != "":
		return "", fmt.Errorf("%s is not proven a date: %s; read a field whose format is one date(from,to,'layout') or born(min,max,'layout')", d.Spelling(), why)
	case !builtinfunc.ReadsBack(layout):
		return "", fmt.Errorf("%s prints in '%s', which does not read back as the day it printed; give it a layout with a four-digit year, a month and a day, such as '2006-01-02'", d.Spelling(), layout)
	}
	return layout, nil
}

// dateLayout is the one layout every render of nodes prints a date in, or why no proof holds.
func dateLayout(nodes []tree.Node, l *tree.LoadFinds, seen map[tree.Node]bool) (layout, why string) {
	for _, n := range nodes {
		got, w := nodeDateLayout(n, l, seen)
		switch {
		case w != "":
			return "", w
		case layout != "" && got != layout:
			return "", fmt.Sprintf("it prints in two layouts, '%s' and '%s'; give both one layout", layout, got)
		}
		layout = got
	}
	return layout, ""
}

func nodeDateLayout(n tree.Node, l *tree.LoadFinds, seen map[tree.Node]bool) (string, string) {
	if seen[n] {
		return "", "it reads itself"
	}
	seen[n] = true
	defer delete(seen, n)
	switch n := n.(type) {
	case *tree.Choice:
		return dateLayout(n.Items(), l, seen)
	case *tree.Template:
		return templateDateLayout(n, l, seen)
	case *tree.TableColumn:
		if field := n.WrittenBy(); field != nil {
			return writtenDateLayout(field, l, seen)
		}
	}
	return "", "it renders a table cell or a null"
}

// writtenDateLayout is the layout in which field rendered dates into the rows a run's child
// reads. Such a row holds a tab or a line break as a space, so a layout with one doesn't read back.
func writtenDateLayout(field tree.Node, l *tree.LoadFinds, seen map[tree.Node]bool) (string, string) {
	layout, why := nodeDateLayout(field, l, seen)
	if why == "" && strings.ContainsAny(layout, "\t\r\n") {
		return "", fmt.Sprintf("its layout %q has a tab or a line break, which a row read through /dataset turns into a space; write a space in the layout instead", layout)
	}
	return layout, why
}

// templateDateLayout is the layout of the one date call t prints, directly or through a read.
func templateDateLayout(t *tree.Template, l *tree.LoadFinds, seen map[tree.Node]bool) (string, string) {
	o, alone := SoleOp(t, l.Compiled)
	if !alone {
		return "", fmt.Sprintf("it renders %q", t.Format())
	}
	if layout, isDate := builtinfunc.DateLayout(o.Token().Fn, o.Token().Args); isDate {
		return layout, ""
	}
	switch {
	case o.Token().Fn == builtinfunc.AddDaysName:
		return "", fmt.Sprintf("it renders {%s}; add both offsets in one adddays", o.Token().Body)
	case o.Token().Kind == grammar.PathRead:
		return dateLayout(o.AlternativeLeaves(), l, seen)
	}
	return "", fmt.Sprintf("it renders %q", t.Format())
}

// SoleOp is the one op t renders once, with no text beside it; false where t renders anything else.
// compiled is LoadFinds.Compiled while a load runs, Template.Compiled once it has finished.
func SoleOp(t *tree.Template, compiled func(*tree.Template) tree.FormatOps) (tree.Op, bool) {
	ops := compiled(t).Ops()
	if t.Repeat() != 1 || len(t.Tokens()) != 1 || len(ops) != 1 {
		return tree.Op{}, false
	}
	return ops[0], true
}
