package moduletest

import (
	"strings"
	"testing"
	"time"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/fejktest"
)

func hasDate(l Locale) bool { return l.DateLayout != "" }

func padsItsDay(l Locale) bool {
	return strings.Contains(time.Date(1999, time.November, 5, 0, 0, 0, 0, time.UTC).Format(l.DateLayout), "05")
}

func writesItsDayUnpadded(l Locale) bool { return hasDate(l) && !padsItsDay(l) }

func (m Module) eachDate(t *testing.T, check func(got string)) {
	t.Helper()
	f := m.Generator(t, fejkdata.WithSeed(3))
	fejktest.EachDraw(500, func() string { return fejktest.Fake(t, f, m.Namespace+".date") }, check)
}

var dateTests = []localeTest{
	{"DateIsWrittenInItsLayoutFrom1970To2029", hasDate, func(t *testing.T, l Locale) {
		l.eachDate(t, func(got string) {
			d, err := time.Parse(l.DateLayout, got)
			if err != nil || d.Format(l.DateLayout) != got || d.Year() < 1970 || d.Year() > 2029 {
				t.Fatalf("date %q is not %s in 1970 to 2029: %v", got, l.DateLayout, err)
			}
		})
	}},
	{"DateSpans1970To2029", hasDate, func(t *testing.T, l Locale) {
		years := map[int]bool{}
		l.eachDate(t, func(got string) {
			d, _ := time.Parse(l.DateLayout, got)
			years[d.Year()] = true
		})
		if !years[1970] || !years[2029] {
			t.Errorf("500 dates drew the years %v, want 1970 and 2029 among them", years)
		}
	}},
	{"DatesWithoutPaddingIncludeADayOfOneDigit", writesItsDayUnpadded, func(t *testing.T, l Locale) {
		short := false
		l.eachDate(t, func(got string) {
			d, err := time.Parse(l.DateLayout, got)
			short = short || err == nil && d.Day() < 10 && d.Format(l.DateLayout) == got
		})
		if !short {
			t.Error("500 dates held no day of one digit, want one")
		}
	}},
}
