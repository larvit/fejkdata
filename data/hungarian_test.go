package data_test

import (
	"regexp"
	"strings"
	"testing"
)

var hungarianLetters = regexp.MustCompile(`^[A-ZÁÉÍÓÖŐÚÜŰa-záéíóöőúüű]+$`)

func TestHungarianFirstNamesKeepTheirPublishedCountsAndRankOnFromThem(t *testing.T) {
	first := nameCounts(t, "hu_HU", "first-name")
	for _, c := range []struct {
		what  string
		names map[string]int
		want  map[string]int
	}{
		{"girls", first["f"], map[string]int{"Hanna": 743, "Luca": 730, "Zsófia": 337, "Zora": 207, "Katalin": 202, "Éva": 199, "Mária": 195}},
		{"boys", first["m"], map[string]int{"Dominik": 1267, "Olivér": 984, "István": 223, "Kevin": 215, "János": 210, "József": 206, "Sándor": 202}},
	} {
		t.Run(c.what, func(t *testing.T) {
			for name, want := range c.want {
				if got := c.names[name]; got != want {
					t.Errorf("%q weighs %d, want %d", name, got, want)
				}
			}
		})
	}
}

func TestHungarianRarerFirstNamesShareTheLastRanksWeight(t *testing.T) {
	first := nameCounts(t, "hu_HU", "first-name")
	for sex, c := range map[string]struct {
		last  int
		names []string
	}{
		"f": {115, []string{"Piroska", "Rozália"}},
		"m": {119, []string{"Kázmér", "Oszkár"}},
	} {
		for _, name := range c.names {
			if got := first[sex][name]; got != c.last {
				t.Errorf("%q of sex %q weighs %d, want the last rank's %d", name, sex, got, c.last)
			}
		}
	}
}

func TestHungarianLastNamesWeighByRankAndTheRarerOnesShareTheLast(t *testing.T) {
	last := nameCounts(t, "hu_HU", "last-name")[""]
	for name, want := range map[string]int{"Nagy": 100000, "Kovács": 70711, "Tóth": 57735, "Szabó": 50000, "Pál": 11180, "Lakatos": 11180} {
		if got := last[name]; got != want {
			t.Errorf("%q weighs %d, want %d", name, got, want)
		}
	}
}

func TestHungarianNamesAreWrittenInHungarianLetters(t *testing.T) {
	first, last := nameCounts(t, "hu_HU", "first-name"), lastNameCounts(t, "hu_HU")
	for sex, names := range first {
		for name := range names {
			if !hungarianLetters.MatchString(name) {
				t.Errorf("first-name.tsv has %q of sex %q, which is not written in Hungarian letters", name, sex)
			}
		}
	}
	for name := range last {
		if !hungarianLetters.MatchString(name) {
			t.Errorf("last-name.tsv has %q, which is not written in Hungarian letters", name)
		}
	}
}

func TestHungarianLastNamesAreTheSameForBothSexes(t *testing.T) {
	if sexes := nameCounts(t, "hu_HU", "last-name"); len(sexes) != 1 || sexes[""] == nil {
		t.Errorf("last-name.tsv has names under the sexes %v, want one table with no sex", sexes)
	}
}

func TestHungarianPersonWritesTheLastNameBeforeTheFirst(t *testing.T) {
	eachPerson(t, "hu_HU", func(p drawnPerson) {
		if want := p.prefix + p.last + " " + p.first; p.whole != want {
			t.Fatalf("%q: want %q, the title, the last name and the first name", p.raw, want)
		}
	})
}

func TestHungarianTitleIsWrittenBeforeTheLastName(t *testing.T) {
	titled := 0
	eachPerson(t, "hu_HU", func(p drawnPerson) {
		if p.prefix != "" {
			titled++
			if p.prefix != "dr. " || !strings.HasPrefix(p.whole, "dr. "+p.last) {
				t.Fatalf("%q: the title is %q, want \"dr. \" before the last name", p.raw, p.prefix)
			}
		}
	})
	if titled == 0 {
		t.Error("no person of 2000 bore a title")
	}
}
