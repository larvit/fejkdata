package enie_test

import (
	"testing"

	"github.com/larvit/fejkdata"
	enie "github.com/larvit/fejkdata/data/en_IE"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/moduletest"
)

// The sums of the counts that the Central Statistics Office's tables VSA50 and VSA60 publish
// for each name over the years 1964 to 2025.
var csoFirstNameCounts = map[string]map[string]int{
	"f": {"Mary": 42871, "Emily": 14203, "Grace": 13627, "Aadhya": 21, "Alex": 853, "Siobhán": 42},
	"m": {"John": 73225, "Jack": 24391, "James": 51701, "Aahan": 3, "Alex": 8901, "Seán": 1998},
}

func TestIrishFirstNamesAreTheCSOsCountsOfTheYearsItPublishes(t *testing.T) {
	first := moduletest.NameCounts(t, enie.FS, "first-name")
	if len(first) != 2 {
		t.Fatalf("first-name.tsv holds sexes %v, want f and m", first)
	}
	for sex, names := range csoFirstNameCounts {
		for name, want := range names {
			t.Run(sex+"/"+name, func(t *testing.T) {
				if got := first[sex][name]; got != want {
					t.Errorf("%q of sex %q weighs %d, want the CSO's %d", name, sex, got, want)
				}
			})
		}
	}
}

func TestIrishFirstNamesLeaveOutANameTheNamePatternRefuses(t *testing.T) {
	first := moduletest.NameCounts(t, enie.FS, "first-name")
	for _, c := range []struct{ sex, name string }{{"m", "A J"}, {"m", "A.J."}, {"m", "T.J."}} {
		if got := first[c.sex][c.name]; got != 0 {
			t.Errorf("%q of sex %q weighs %d, want no row", c.name, c.sex, got)
		}
	}
	for _, c := range []struct{ sex, name string }{{"m", "John Paul"}, {"f", "Anne-Marie"}} {
		if first[c.sex][c.name] == 0 {
			t.Errorf("first-name.tsv has no %q of sex %q, which the name pattern admits", c.name, c.sex)
		}
	}
}

// The sums of the counts of table VSA110, the surnames of the babies in Ireland in 2023, 2024 and 2025,
// which the CSO publishes where a surname has 10 or more babies in a year.
func TestIrishLastNamesAreTheCSOsCountsOfTheThreeYearsItPublishes(t *testing.T) {
	last := moduletest.LastNameCounts(t, enie.FS)
	for name, want := range map[string]int{"Murphy": 1717, "Kelly": 1409, "O'Brien": 1100, "Byrne": 1058, "Ryan": 1048} {
		t.Run(name, func(t *testing.T) {
			if got := last[name]; got != want {
				t.Errorf("%q weighs %d, want the CSO's %d", name, got, want)
			}
		})
	}
	if len(last) < 880 {
		t.Errorf("last-name.tsv holds %d names, want nearly the 908 of the CSO's table", len(last))
	}
}

func TestIrishFirstNamesFollowTheirCounts(t *testing.T) {
	f := module.Generator(t, fejkdata.WithSeed(5))
	seen := fejktest.TallyDraws(20000, func() string { return fejktest.FakeTemplate(t, f, "{/en_IE.sex[f].first-name}") })
	if seen["Mary"] < 2*seen["Emily"] || seen["Emily"] == 0 {
		t.Errorf("Mary and Emily drawn %d and %d times in 20000, want Mary about 3 times Emily, as 42871 is to 14203", seen["Mary"], seen["Emily"])
	}
}

func TestIrishLastNameUnderItsKeyReadsItsCount(t *testing.T) {
	f := module.Generator(t)
	if got := fejktest.FakeTemplate(t, f, "{/en_IE.last-name[Murphy].count}"); got != "1717" {
		t.Errorf("Murphy has the count %q, want the CSO's 1717", got)
	}
}

func TestTitleAgreesWithSex(t *testing.T) { module.EnglishTitleAgreesWithSex(t) }

func TestSexIsSelectable(t *testing.T) { module.EnglishSexIsSelectable(t) }
