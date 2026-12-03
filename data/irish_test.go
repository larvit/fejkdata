package data_test

import (
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/fejktest"
)

// The sums of the counts that the Central Statistics Office's tables VSA50 and VSA60 publish
// for each name over the years 1964 to 2025.
var csoFirstNameCounts = map[string]map[string]int{
	"f": {"Mary": 42871, "Emily": 14203, "Grace": 13627, "Aadhya": 21, "Alex": 853, "Siobhán": 42},
	"m": {"John": 73225, "Jack": 24391, "James": 51701, "Aahan": 3, "Alex": 8901, "Seán": 1998},
}

func TestIrishFirstNamesAreTheCSOsCountsOfTheYearsItPublishes(t *testing.T) {
	first := nameCounts(t, "en_IE", "first-name")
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
	first := nameCounts(t, "en_IE", "first-name")
	for _, c := range []struct{ sex, name string }{{"m", "A J"}, {"m", "A.J."}, {"m", "T.J."}, {"m", "Mary"}} {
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

// The sums of the counts of table VSA110, the surnames of the babies registered in 2023, 2024 and 2025,
// which the CSO publishes where a surname has 10 or more babies in a year.
func TestIrishLastNamesAreTheCSOsCountsOfTheThreeYearsItPublishes(t *testing.T) {
	last := lastNameCounts(t, "en_IE")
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
	f := shipped(t, fejkdata.WithSeed(5))
	seen := fejktest.TallyDraws(20000, func() string { return fejktest.FakeTemplate(t, f, "{/en_IE.sex[f].first-name}") })
	if seen["Mary"] < 2*seen["Emily"] || seen["Emily"] == 0 {
		t.Errorf("Mary and Emily drawn %d and %d times in 20000, want Mary about 3 times Emily, as 42871 is to 14203", seen["Mary"], seen["Emily"])
	}
}

func TestIrishLastNameUnderItsKeyReadsItsCount(t *testing.T) {
	f := shipped(t)
	if got := fejktest.FakeTemplate(t, f, "{/en_IE.last-name[Murphy].count}"); got != "1717" {
		t.Errorf("Murphy has the count %q, want the CSO's 1717", got)
	}
}

// TestIrishTitleAgreesWithSex pins that one person's title and sex agree, and that the everyday titles are reachable.
func TestIrishTitleAgreesWithSex(t *testing.T) {
	f := shipped(t, fejkdata.WithSeed(4))
	drawn := fejktest.DrawsInTurn(4000, func() string { return fejktest.FakeTemplate(t, f, `{/en_IE.person as p}{p.prefix}|{p.sex}`) })
	seen := map[string]map[string]bool{}
	for _, got := range drawn {
		title, sex, _ := strings.Cut(got, "|")
		title = strings.TrimSpace(title)
		if sex != "female" && sex != "male" {
			t.Fatalf("%q: the sex is not female or male", got)
		}
		if title == "Mr" && sex != "male" || (title == "Miss" || title == "Mrs" || title == "Ms") && sex != "female" {
			t.Fatalf("%q: the title contradicts the sex", got)
		}
		if seen[title] == nil {
			seen[title] = map[string]bool{}
		}
		seen[title][sex] = true
	}
	for _, want := range []string{"", "Mr", "Mrs", "Ms", "Miss"} {
		if seen[want] == nil {
			t.Errorf("en_IE.person.prefix never drew %q in 4000 draws", want)
		}
	}
	if !seen["Dr"]["female"] || !seen["Dr"]["male"] {
		t.Errorf("Dr was drawn for the sexes %v, want both", seen["Dr"])
	}
}

func TestIrishSexIsSelectable(t *testing.T) {
	f := shipped(t)
	for tmpl, want := range map[string]string{"{/en_IE.sex[f]}": "female", "{/en_IE.sex[m]}": "male", "{/en_IE.sex[f].title[Mrs]}": "Mrs", "{/en_IE.sex[m].title[Mr]}": "Mr"} {
		if got := fejktest.FakeTemplate(t, f, tmpl); got != want {
			t.Errorf("FakeTemplate(%q) = %q, want %q", tmpl, got, want)
		}
	}
}
