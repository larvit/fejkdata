package grammar

import (
	"fmt"
	"slices"
	"strings"
)

// SplitPath splits a dotted path into segments. A selector, [key or name] after a table's
// name, is a segment of its own with its brackets kept, and so is each "..". A dot inside a
// selector belongs to the key or name, as in city[St. Louis].
func SplitPath(path string) ([]string, error) {
	segs := make([]string, 0, strings.Count(path, ".")+2*strings.Count(path, "[")+1)
	start, open := 0, -1
	for i := 0; i < len(path); i++ {
		switch path[i] {
		case '[':
			if err := checkOpen(path, i, start, open); err != nil {
				return nil, err
			}
			segs = append(segs, path[start:i])
			start, open = i, i
		case ']':
			if err := checkClose(path, i, open); err != nil {
				return nil, err
			}
			segs = append(segs, path[start:i+1])
			open = -1
			segs, i = stepUpAt(segs, path, i+1)
			start = i + 1
		case '.':
			segs, start, i = splitAtDot(segs, path, start, i, open)
		}
	}
	return withLastSegment(segs, path, start, open)
}

// splitAtDot ends the segment at the dot at i, unless a selector is open and the dot belongs to it.
// It returns the segments, the start of the next segment and the index of the last dot consumed.
func splitAtDot(segs []string, path string, start, i, open int) ([]string, int, int) {
	if open >= 0 {
		return segs, start, i
	}
	segs, i = stepUpAt(append(segs, path[start:i]), path, i)
	return segs, i + 1, i
}

// withLastSegment appends path[start:], the last segment, unless it is empty and follows a "..". It
// refuses a path whose selector, opened at index open, never closes.
func withLastSegment(segs []string, path string, start, open int) ([]string, error) {
	if open >= 0 {
		return nil, fmt.Errorf(`%q opens a selector with "[" and never closes it with "]"`, path)
	}
	if start < len(path) || start == len(path) && (len(segs) == 0 || segs[len(segs)-1] != "..") {
		return append(segs, path[start:]), nil
	}
	return segs, nil
}

// stepUpAt appends a ".." segment where the dot at i is the first of two, returning the
// index of the last dot it consumed.
func stepUpAt(segs []string, path string, i int) ([]string, int) {
	if i+1 < len(path) && path[i+1] == '.' {
		return append(segs, ".."), i + 1
	}
	return segs, i
}

// checkOpen refuses a "[" at i that opens no selector: one inside a selector, or one
// following no name.
func checkOpen(path string, i, start, open int) error {
	switch {
	case open >= 0:
		return fmt.Errorf(`%q holds a "[" inside a selector, which no key or name may`, path)
	case i == 0:
		return fmt.Errorf(`%q starts with "["; a path starts with a name, and a selector follows a table's name`, path)
	case i == start:
		return fmt.Errorf(`%q: a selector follows its table's name; write %s`, path, path[:i-1]+path[i:])
	}
	return nil
}

// checkClose refuses a "]" at i that closes no selector, closes an empty one, or is
// followed by anything but a dot or the end.
func checkClose(path string, i, open int) error {
	switch {
	case open < 0:
		return fmt.Errorf(`%q holds a "]" that closes no "["`, path)
	case i == open+1:
		return fmt.Errorf("%q holds an empty selector; a selector names a row by key or name", path)
	case i+1 < len(path) && path[i+1] != '.':
		return fmt.Errorf(`%q: a "]" ends its selector, so a dot or the end must follow it`, path)
	}
	return nil
}

// indexOutside is the first c in s outside a [selector], or -1.
func indexOutside(s string, c byte) int {
	return scanner{}.find(s, func(i int) bool { return s[i] == c })
}

// cutOutside cuts s around the first sep outside a [selector].
func cutOutside(s, sep string) (before, after string, found bool) {
	i := scanner{}.find(s, func(i int) bool { return strings.HasPrefix(s[i:], sep) })
	if i < 0 {
		return s, "", false
	}
	return s[:i], s[i+len(sep):], true
}

func splitOutside(s string, c byte) []string {
	var parts []string
	for {
		i := indexOutside(s, c)
		if i < 0 {
			return append(parts, s)
		}
		parts, s = append(parts, s[:i]), s[i+1:]
	}
}

func IsSelector(seg string) bool { return strings.HasPrefix(seg, "[") }

func HasSelector(segs []string) bool {
	for _, s := range segs {
		if IsSelector(s) {
			return true
		}
	}
	return false
}

func SelectorOf(seg string) string { return seg[1 : len(seg)-1] }

// inSelector is what a selector may not contain: the path grammar reserves brackets and
// braces, a bar splits a token into arms, and a quote opens a JSON value.
const inSelector = `[]{}"|`

// UnspellableInSelector is the first character of s a selector cannot spell, "" where there is none.
func UnspellableInSelector(s string) string {
	if i := strings.IndexAny(s, inSelector); i >= 0 {
		return s[i : i+1]
	}
	return ""
}

// IdentifierSegments is the segments of a path that are identifiers, its selectors and ".." left out.
func IdentifierSegments(segs []string) []string {
	out := segs[:0:0]
	for _, s := range segs {
		if !IsSelector(s) && s != ".." {
			out = append(out, s)
		}
	}
	return out
}

// JoinSegments spells segments as a path: a selector attaches to the name before it, and
// so do a ".." and the name after it.
func JoinSegments(segs []string) string {
	var b strings.Builder
	for i, s := range segs {
		if b.Len() > 0 && !IsSelector(s) && s != ".." && segs[i-1] != ".." {
			b.WriteByte('.')
		}
		b.WriteString(s)
	}
	return b.String()
}

// CheckSegments refuses a path with an empty segment, such as "a." or "a...b".
func CheckSegments(segs []string) error {
	if slices.Contains(segs, "") {
		return fmt.Errorf("path has an empty segment")
	}
	return nil
}
