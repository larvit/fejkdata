package builtinfunc

import (
	"fmt"
	"strings"
	"time"

	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/invariant"
)

const dayLayout = "2006-01-02"

// maxAge caps born's ages: read in year 1000, the lowest New takes, it still prints year 1 or later.
const maxAge = 999

// quotedLayout reports whether an arg carries the single quotes a layout is written in.
func quotedLayout(a string) bool {
	return len(a) >= 2 && a[0] == '\'' && a[len(a)-1] == '\''
}

// layoutArg is the Go layout a quoted arg holds, refused when unquoted: a layout may hold the comma
// that separates arguments, a bare 2006-01-02 reads like a third date, and double quotes could be
// meant to print. Goal 5.6. Valid while a layout is Go's reference time, which reads like a date.
func layoutArg(a string) (string, error) {
	if !quotedLayout(a) {
		bare := strings.Trim(a, `'"`)
		if strings.HasPrefix(a, `"`) || strings.HasSuffix(a, `"`) {
			return "", fmt.Errorf("layout %s is double-quoted; write '%s'", a, bare)
		}
		return "", fmt.Errorf("layout %s is not quoted; write '%s'", a, bare)
	}
	return a[1 : len(a)-1], nil
}

// layoutOf is layoutArg for an arg a check already validated.
func layoutOf(a string) string {
	layout, err := layoutArg(a)
	if err != nil {
		panic(invariant.Broken("builtin arg %q reached prep unvalidated: %v", a, err))
	}
	return layout
}

// layoutArity checks a call ending in a layout takes n args, naming the quoted
// layout where an unquoted one split into more.
func layoutArity(name string, n int, a []string) error {
	if len(a) == n {
		return nil
	}
	hint := ""
	if len(a) > n && !holdsQuotedLayout(a[n-1:]) {
		hint = fmt.Sprintf("; a layout holding a comma is quoted: '%s'", strings.Trim(strings.Join(a[n-1:], ", "), `'"`))
	}
	return fmt.Errorf("%s takes %d argument%s, got %d%s", name, n, plural(n), len(a), hint)
}

// holdsQuotedLayout reports whether the surplus args already carry a quoted layout,
// which no comma split apart.
func holdsQuotedLayout(a []string) bool {
	for _, arg := range a {
		if quotedLayout(arg) {
			return true
		}
	}
	return false
}
func dateArgs(a []string) error {
	if err := layoutArity("date", 3, a); err != nil {
		return err
	}
	if _, _, err := dayBounds(a); err != nil {
		return err
	}
	_, err := layoutArg(a[2])
	return err
}
func bornArgs(a []string) (parsed, error) {
	if err := layoutArity("born", 3, a); err != nil {
		return parsed{}, err
	}
	lo, err := intArg(a[0])
	if err != nil {
		return parsed{}, fmt.Errorf("born(min,max,layout): min %w", err)
	}
	hi, err := intArg(a[1])
	if err != nil {
		return parsed{}, fmt.Errorf("born(min,max,layout): max %w", err)
	}
	if err := bornAges(lo, hi); err != nil {
		return parsed{}, err
	}
	if _, err = layoutArg(a[2]); err != nil {
		return parsed{}, err
	}
	return parsed{ints: []int{lo, hi}}, nil
}
func bornAges(lo, hi int) error {
	switch {
	case lo < 0:
		return fmt.Errorf("born(min,max,layout): min %d is negative", lo)
	case lo > hi:
		return fmt.Errorf("born(min,max,layout): min %d > max %d", lo, hi)
	case hi > maxAge:
		return fmt.Errorf("born(min,max,layout): max %d exceeds the maximum %d", hi, maxAge)
	}
	return nil
}
func timeArg(a []string) error {
	if err := layoutArity("time", 1, a); err != nil {
		return err
	}
	layout, err := layoutArg(a[0])
	if err == nil && namesADateField(layout) {
		return fmt.Errorf("time(layout): '%s' names a date field, and time draws no date; write date(from,to,layout)", layout)
	}
	return err
}

// namesADateField reports a layout that prints two instants differing in their date alone apart.
func namesADateField(layout string) bool {
	day, nextYear := time.Date(2001, 2, 3, 4, 5, 6, 0, time.UTC), time.Date(2010, 11, 12, 4, 5, 6, 0, time.UTC)
	return day.Format(layout) != nextYear.Format(layout)
}

// datePrep draws a second in [from 00:00:00, to 23:59:59] UTC; the span is counted
// in seconds, since a Duration overflows past 292 years.
func datePrep(a []string, _ parsed) Call {
	from, to, err := dayBounds(a)
	if err != nil {
		panic(invariant.Broken("builtin args %q reached prep unvalidated: %v", a[:2], err))
	}
	layout := layoutOf(a[2])
	return func(s *drawstate.State, _ []byte, _ []string) string {
		start := from.on(s.Today()).Unix()
		span := int(to.on(s.Today()).Unix()-start) + 86400
		return time.Unix(start+int64(s.IntN(span)), 0).UTC().Format(layout)
	}
}

// bornPrep draws a second in the calendar years in which someone turns min to max, counted from the
// year of today, and no later than today. It counts an age in calendar years, whether or not the
// birthday has passed, because folkbokföringslagen 18 § swaps a personnummer's hyphen for a plus the
// year a person turns 100. Valid while no builtin needs a part of the date finer than the year to count an age.
func bornPrep(a []string, p parsed) Call {
	lo, hi, layout := p.ints[0], p.ints[1], layoutOf(a[2])
	return func(s *drawstate.State, _ []byte, _ []string) string {
		today := s.Today()
		start := time.Date(today.Year()-hi, 1, 1, 0, 0, 0, 0, time.UTC).Unix()
		end := min(time.Date(today.Year()-lo, 12, 31, 0, 0, 0, 0, time.UTC).Unix(), today.Unix())
		return time.Unix(start+int64(s.IntN(int(end-start)+86400)), 0).UTC().Format(layout)
	}
}
func timePrep(a []string, _ parsed) Call {
	layout := layoutOf(a[0])
	return func(s *drawstate.State, _ []byte, _ []string) string {
		return time.Unix(int64(s.IntN(86400)), 0).UTC().Format(layout)
	}
}
