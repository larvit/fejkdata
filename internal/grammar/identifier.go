package grammar

import (
	"fmt"
	"strings"
)

// reservedInIdentifier is what an identifier may not contain: a dot
// separates the segments of a path, '|' the arms of a token, '(' opens a function
// call, braces delimit the token, '/' starts a reference, and brackets and a quote
// open a JSON value. An identifier carrying one is rejected where it is authored.
const reservedInIdentifier = ".|({}/[]\""

var reservedList = strings.Join(strings.Split(reservedInIdentifier, ""), " ")

// CheckIdentifier rejects an identifier that the dot path, {token} and JSON grammars cannot spell,
// or that a struct tag cannot read. An identifier names a folder, category, field, column or bound
// name.
func CheckIdentifier(name string) error {
	if name == "" {
		return fmt.Errorf("%q is empty, which is not a path segment, so List never offers it", name)
	}
	if name == "-" {
		return fmt.Errorf(`%q is reserved: the struct tag fake:"-" leaves a field unfilled, so no tag could read it; rename it`, name)
	}
	if strings.Contains(name, AsWord) {
		return fmt.Errorf("%q contains %q, which a token reads as binding a name; rename it", name, AsWord)
	}
	if err := checkClauseWords(name); err != nil {
		return err
	}
	if i := strings.IndexAny(name, reservedInIdentifier); i >= 0 {
		return fmt.Errorf("%q contains %q; a name may not use %s, which the dot path, {token} and JSON grammars reserve",
			name, name[i:i+1], reservedList)
	}
	return nil
}

// checkClauseWords rejects a name that a token would read as opening a where or unique clause, or as
// the unique clause 0.9.0 spelled distinct.
func checkClauseWords(name string) error {
	for _, w := range [...]struct{ word, opens string }{{whereWord, "a filter"}, {uniqueWord, "a draw of unique values"}} {
		switch {
		case strings.Contains(name, " "+w.word+" "):
			return fmt.Errorf("%q contains %q, which a token reads as opening %s; rename it", name, " "+w.word+" ", w.opens)
		case strings.HasSuffix(name, " "+w.word):
			return fmt.Errorf("%q ends in %q, which a token reads as opening %s; rename it", name, " "+w.word, w.opens)
		}
	}
	if _, _, old := cutDistinctCount(name); old {
		return fmt.Errorf("%q holds \" distinct\" before a count, which a token refuses as the old spelling of \"unique\"; rename it", name)
	}
	return nil
}

// CheckPathIdentifiers rejects a dotted path with a segment no identifier may be.
func CheckPathIdentifiers(path string) error {
	segs, err := SplitPath(path)
	if err != nil {
		return err
	}
	for _, seg := range IdentifierSegments(segs) {
		if err := CheckIdentifier(seg); err != nil {
			return fmt.Errorf("path %w", err)
		}
	}
	return nil
}
