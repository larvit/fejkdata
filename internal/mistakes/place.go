package mistakes

import (
	"errors"
	"fmt"
	"strings"
)

// Place is where in the data or a template a mistake is.
type Place struct {
	Root   string // a category's path, or what an error calls an inline template or a struct
	File   string // the category's file, where an error names that in place of Root
	Within string // what follows Root in an error's text, such as ".street, line 3"
}

func (p Place) String() string {
	if p.File != "" {
		return p.File + p.Within
	}
	return p.Root + p.Within
}

// Field is the place of the field name in p, or p itself where name is "".
func (p Place) Field(name string) Place {
	switch {
	case name == "":
		return p
	case p == Place{}:
		return Place{Root: name}
	}
	p.Within += "." + name
	return p
}

// Line is the place of a line of the rows file of the table at p.
func (p Place) Line(n int) Place {
	p.Within += fmt.Sprintf(", line %d", n)
	return p
}

// Rendering is the place of what p renders through the edge named edge, as a reference cycle lists it.
func (p Place) Rendering(edge string) Place {
	p.Within += " -> " + edge
	return p
}

// Errorf is a mistake at p. Its text is p followed by the formatted text, which brings its own
// separator, as in p.Errorf(": %w", err).
func (p Place) Errorf(format string, args ...any) error {
	return &PlacedError{Place: p, rest: fmt.Errorf(format, args...)}
}

// ErrorAfter is a mistake at p whose text is lead followed by p.
func (p Place) ErrorAfter(lead string) error {
	return &PlacedError{Place: p, lead: lead, rest: errors.New("")}
}

// Prefix puts p and ": " before each mistake err joins, as the function Prefix does a label.
func (p Place) Prefix(err error) error {
	return prefixEach(err, func(err error) error { return p.Errorf(": %w", err) })
}

// PlacedError is a mistake that carries its place, so a caller asks for the place rather than
// searching the text.
type PlacedError struct {
	Place Place
	lead  string
	rest  error
}

func (e *PlacedError) Error() string { return e.lead + e.Place.String() + e.rest.Error() }

func (e *PlacedError) Unwrap() error { return e.rest }

// In reports whether is holds for the place of any mistake in err.
func In(err error, is func(Place) bool) bool {
	if placed, ok := err.(*PlacedError); ok && is(placed.Place) {
		return true
	}
	for _, inner := range wrapped(err) {
		if In(inner, is) {
			return true
		}
	}
	return false
}

// Spell is err's text with each place in it spelled by spell. Words that only look like a place,
// such as those of a template the text quotes, stay as they are.
func Spell(err error, spell func(Place) string) string {
	if placed, ok := err.(*PlacedError); ok {
		return placed.lead + spell(placed.Place) + Spell(placed.rest, spell)
	}
	text, spelled := err.Error(), ""
	for _, inner := range wrapped(err) {
		before, after, found := strings.Cut(text, inner.Error())
		if !found {
			continue
		}
		spelled += before + Spell(inner, spell)
		text = after
	}
	return spelled + text
}

// wrapped is the errors err wraps directly.
func wrapped(err error) []error {
	switch e := err.(type) {
	case interface{ Unwrap() []error }:
		return e.Unwrap()
	case interface{ Unwrap() error }:
		if inner := e.Unwrap(); inner != nil {
			return []error{inner}
		}
	}
	return nil
}
