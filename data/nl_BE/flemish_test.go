package nlbe_test

import (
	"testing"

	"github.com/larvit/fejkdata"
	nlbe "github.com/larvit/fejkdata/data/nl_BE"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/moduletest"
)

// The sums of the counts that Statbel's open data publishes for the first names of the whole
// population on 1 January 2026, its rows for the municipalities of the Flemish Region added up for the name and sex.
var statbelFirstNameCounts = map[string]map[string]int{
	"f": {"Maria": 70427, "Emma": 12283, "Noah": 8},
	"m": {"Marc": 41488, "Jan": 35881, "Jean": 20869, "Mohamed": 16972, "Noah": 7783, "Liam": 6791},
}

func TestFlemishFirstNamesAreStatbelsCounts(t *testing.T) {
	first := moduletest.NameCounts(t, nlbe.FS, "first-name")
	if len(first) != 2 {
		t.Fatalf("first-name.tsv holds sexes %v, want f and m", first)
	}
	for sex, names := range statbelFirstNameCounts {
		for name, want := range names {
			t.Run(sex+"/"+name, func(t *testing.T) {
				if got := first[sex][name]; got != want {
					t.Errorf("%q of sex %q is borne by %d, want Statbel's %d", name, sex, got, want)
				}
			})
		}
	}
}

func TestFlemishFirstNamesLeaveOutANameOfBrusselsAndWalloniaAlone(t *testing.T) {
	first := moduletest.NameCounts(t, nlbe.FS, "first-name")
	for _, c := range []struct{ sex, name string }{{"m", "Jouma"}, {"m", "Chahine"}, {"m", "Dragos"}} {
		if got := first[c.sex][c.name]; got != 0 {
			t.Errorf("%q of sex %q weighs %d, want no row: no Flemish municipality counts it", c.name, c.sex, got)
		}
	}
}

// The counts of Statbel's table of the 10,000 commonest family names on 1 January 2026, in its
// Flemish Region column.
func TestFlemishLastNamesAreStatbelsCountsForTheFlemishRegion(t *testing.T) {
	last := moduletest.NameCounts(t, nlbe.FS, "last-name")[""]
	for name, want := range map[string]int{"Peeters": 26979, "Janssens": 23938, "De Smet": 11771, "Dubois": 2325, "Vandenberghe": 4936, "Zahir": 105} {
		t.Run(name, func(t *testing.T) {
			if got := last[name]; got != want {
				t.Errorf("%q is borne by %d, want Statbel's %d in the Flemish Region", name, got, want)
			}
		})
	}
	if len(last) < 9900 {
		t.Errorf("last-name.tsv holds %d names, want nearly the 10,028 of the Flemish column", len(last))
	}
}

func TestFlemishFirstNamesFollowTheirCounts(t *testing.T) {
	f := module.Generator(t, fejkdata.WithSeed(5))
	seen := fejktest.TallyDraws(20000, func() string { return fejktest.FakeTemplate(t, f, "{/nl_BE.sex[f].first-name}") })
	if seen["Maria"] < 3*seen["Emma"] || seen["Emma"] == 0 {
		t.Errorf("Maria and Emma drawn %d and %d times in 20000, want Maria about 6 times Emma, as 70427 is to 12283", seen["Maria"], seen["Emma"])
	}
}

func TestFlemishFirstNameUnderItsSexReadsItsCount(t *testing.T) {
	f := module.Generator(t)
	if got := fejktest.FakeTemplate(t, f, "{/nl_BE.sex[m].first-name[Marc].count}"); got != "41488" {
		t.Errorf("Marc under the sex m has the count %q, want Statbel's 41488", got)
	}
}
