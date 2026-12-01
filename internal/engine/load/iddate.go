package load

import (
	"fmt"

	"github.com/larvit/fejkdata/internal/builtinfunc"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
)

// checkIDDates refuses an id call whose date operand is not proven a day the call can use: fixed
// text naming one, or a date call printing in builtinfunc.IDDateLayout, read directly, through a
// nested template or from a table column.
func checkIDDates(o tree.Op, l *tree.LoadFinds) error {
	if o.Token().Kind != grammar.BuiltinCall {
		return nil
	}
	for i, need := range builtinfunc.Needs(o.Token().Fn) {
		if need != builtinfunc.NeedsDate {
			continue
		}
		d := o.Operands()[i]
		if why := readIDDate(d, l, map[tree.Node]bool{}); why != "" {
			return fmt.Errorf("%s is not proven a date written %s: %s; write one such as 19680528, or read a field whose format is {born(min,max,'%[2]s')} or {date(from,to,'%[2]s')}", d.Spelling(), builtinfunc.IDDateLayout, why)
		}
	}
	return nil
}

// readIDDate proves a, which prints one value or its where clause's fallback, unless it reads a
// distinct draw's members joined.
func readIDDate(a tree.Read, l *tree.LoadFinds, seen map[tree.Node]bool) string {
	if a.ReadsJoined() {
		return fmt.Sprintf("{%s} joins several values", a.Spelling())
	}
	if why := fallbackIDDate(a, l, seen); why != "" {
		return why
	}
	return idDates(a.Leaves(), l, seen)
}

// fallbackIDDate proves what a prints in place of a value, where it reads a name whose where clause
// may leave none: the clause's fallback, or an empty string where it names none.
func fallbackIDDate(a tree.Read, l *tree.LoadFinds, seen map[tree.Node]bool) string {
	if a.Kind() != tree.NamedRead {
		return ""
	}
	v := l.Binding(a.Named()).Values()
	if v == nil || !v.MayFallBack() {
		return ""
	}
	if r := v.Fallback().Read(); r != nil {
		return readIDDate(*r, l, seen)
	}
	return fixedIDDate(v.Fallback().Text())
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
	if seen[n] {
		return "it reads itself"
	}
	seen[n] = true
	defer delete(seen, n)
	switch n := n.(type) {
	case *tree.Choice:
		return idDates(n.Items(), l, seen)
	case *tree.Template:
		return templateIDDate(n, l, seen)
	case *tree.TableColumn:
		return columnIDDate(n, l, seen)
	}
	return "it renders a table's row or a null"
}

// templateIDDate proves a template that renders one date: fixed text, a date call, or a read of one.
func templateIDDate(t *tree.Template, l *tree.LoadFinds, seen map[tree.Node]bool) string {
	if text, fixed := t.FixedText(); fixed && t.Repeat() == 1 {
		return fixedIDDate(text)
	}
	o, alone := soleOp(t, l)
	switch {
	case !alone:
	case readsOneValue(o.Token()):
		return readIDDates(o.Alternatives(), l, seen)
	case o.Token().Kind == grammar.BuiltinCall:
		return dateCallIDDate(o.Token())
	}
	return fmt.Sprintf("it renders %q", t.Format())
}

func readIDDates(reads []tree.Read, l *tree.LoadFinds, seen map[tree.Node]bool) string {
	for _, a := range reads {
		if why := readIDDate(a, l, seen); why != "" {
			return why
		}
	}
	return ""
}

// readsOneValue says whether tok is a path read printing a value as it stands: a where clause may
// print a fallback in its place, and a distinct draw joins several.
func readsOneValue(tok grammar.Token) bool {
	return tok.Kind == grammar.PathRead && tok.Where == nil && tok.Distinct == nil
}

func dateCallIDDate(tok grammar.Token) string {
	layout, isDate := builtinfunc.DateLayout(tok.Fn, tok.Args)
	switch {
	case !isDate:
		return fmt.Sprintf("it renders {%s}", tok.Body)
	case layout != builtinfunc.IDDateLayout:
		return fmt.Sprintf("it prints in '%s'", layout)
	case !builtinfunc.DrawsOnlyIDDates(tok.Fn, tok.Args):
		return fmt.Sprintf("{%s} may draw a day outside 1800 to 2099", tok.Body)
	}
	return ""
}

// columnIDDate proves a table column over every cell it may render.
func columnIDDate(c *tree.TableColumn, l *tree.LoadFinds, seen map[tree.Node]bool) string {
	for r := 0; r < c.Table().Rows().Len(); r++ {
		why := ""
		if cell := c.Table().CellTemplate(r, c.Index()); cell != nil {
			why = idDate(cell, l, seen)
		} else {
			why = fixedIDDate(c.Table().Rows().Cell(r, c.Index()))
		}
		if why != "" {
			return why
		}
	}
	return ""
}

func fixedIDDate(text string) string {
	if _, ok := builtinfunc.IDDate(text); !ok {
		return fmt.Sprintf("%q is no day of 1800 to 2099 written %s", text, builtinfunc.IDDateLayout)
	}
	return ""
}
