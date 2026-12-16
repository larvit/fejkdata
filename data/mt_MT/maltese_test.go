package mtmt_test

import (
	"regexp"
	"testing"

	mtmt "github.com/larvit/fejkdata/data/mt_MT"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var malteseLetters = regexp.MustCompile(`^[A-ZĊĠĦŻa-zċġħż]+$`)

func TestMalteseNamesWeighByRankAndTheRarerOnesShareTheLast(t *testing.T) {
	first, last := moduletest.NameCounts(t, mtmt.FS, "first-name"), moduletest.NameCounts(t, mtmt.FS, "last-name")[""]
	for _, c := range []struct {
		what  string
		names map[string]int
		want  map[string]int
	}{
		{"girls", first["f"], map[string]int{"Maria": 100000, "Josephine": 70711, "Mary": 57735, "Carmen": 50000, "Marija": 11180, "Ġorġina": 11180, "Pia": 11180}},
		{"boys", first["m"], map[string]int{"Joseph": 100000, "Mario": 70711, "John": 57735, "Paul": 50000, "Duncan": 11180, "Ġwann": 11180, "Ċensu": 11180}},
		{"last names", last, map[string]int{"Borg": 100000, "Camilleri": 70711, "Vella": 57735, "Farrugia": 50000, "Tanti": 11180, "Testa": 11180, "Xerri": 11180}},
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

func TestMalteseNamesAreWrittenInMalteseLetters(t *testing.T) {
	first, last := moduletest.NameCounts(t, mtmt.FS, "first-name"), moduletest.LastNameCounts(t, mtmt.FS)
	for sex, names := range first {
		for name := range names {
			if !malteseLetters.MatchString(name) {
				t.Errorf("first-name.tsv has %q of sex %q, which is not written in Maltese letters", name, sex)
			}
		}
	}
	for name := range last {
		if !malteseLetters.MatchString(name) {
			t.Errorf("last-name.tsv has %q, which is not written in Maltese letters", name)
		}
	}
}

func TestMalteseLastNamesAreTheSameForBothSexes(t *testing.T) {
	if sexes := moduletest.NameCounts(t, mtmt.FS, "last-name"); len(sexes) != 1 || sexes[""] == nil {
		t.Errorf("last-name.tsv has names under the sexes %v, want one table with no sex", sexes)
	}
}
