package data_test

import (
	"regexp"
	"testing"
)

var italianLetters = regexp.MustCompile(`^[A-Za-zÀÈÉÌÒÙàèéìòù']+$`)

func TestItalianNamesWeighByRankAndTheRarerOnesShareTheLast(t *testing.T) {
	first, last := nameCounts(t, "it_IT", "first-name"), nameCounts(t, "it_IT", "last-name")[""]
	for _, c := range []struct {
		what  string
		names map[string]int
		want  map[string]int
	}{
		{"girls", first["f"], map[string]int{"Maria": 100000, "Anna": 70711, "Giulia": 57735, "Francesca": 50000, "Adele": 11180, "Zoe": 11180}},
		{"boys", first["m"], map[string]int{"Giuseppe": 100000, "Giovanni": 70711, "Antonio": 57735, "Mario": 50000, "Achille": 11180, "Oscar": 11180}},
		{"last names", last, map[string]int{"Rossi": 100000, "Russo": 70711, "Ferrari": 57735, "Esposito": 50000, "Adami": 11180, "Soldati": 11180, "D'Angelo": 11180}},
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

func TestItalianNamesAreWrittenInItalianLetters(t *testing.T) {
	first, last := nameCounts(t, "it_IT", "first-name"), lastNameCounts(t, "it_IT")
	for sex, names := range first {
		for name := range names {
			if !italianLetters.MatchString(name) {
				t.Errorf("first-name.tsv has %q of sex %q, which is not written in Italian letters", name, sex)
			}
		}
	}
	for name := range last {
		if !italianLetters.MatchString(name) {
			t.Errorf("last-name.tsv has %q, which is not written in Italian letters", name)
		}
	}
}

func TestItalianLastNamesAreTheSameForBothSexes(t *testing.T) {
	if sexes := nameCounts(t, "it_IT", "last-name"); len(sexes) != 1 || sexes[""] == nil {
		t.Errorf("last-name.tsv has names under the sexes %v, want one table with no sex", sexes)
	}
}
