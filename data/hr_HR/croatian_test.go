package hrhr_test

import (
	"regexp"
	"testing"

	hrhr "github.com/larvit/fejkdata/data/hr_HR"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var croatianLetters = regexp.MustCompile(`^[A-ZČĆĐŠŽa-zčćđšž]+$`)

func TestCroatianNamesWeighByRankAndTheRarerOnesShareTheLast(t *testing.T) {
	first, last := moduletest.NameCounts(t, hrhr.FS, "first-name"), moduletest.NameCounts(t, hrhr.FS, "last-name")[""]
	for _, c := range []struct {
		what  string
		names map[string]int
		want  map[string]int
	}{
		{"girls", first["f"], map[string]int{"Marija": 100000, "Ana": 70711, "Ivana": 57735, "Katarina": 50000, "Ružica": 11868, "Dubravka": 18257, "Dragana": 11180, "Zrinka": 11180}},
		{"boys", first["m"], map[string]int{"Ivan": 100000, "Marko": 70711, "Josip": 57735, "Stjepan": 50000, "Ivor": 11323, "Šime": 11180, "Zvonko": 11180}},
		{"last names", last, map[string]int{"Horvat": 100000, "Kovačević": 70711, "Babić": 57735, "Marić": 50000, "Delić": 11180, "Županić": 11180}},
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

func TestCroatianNamesAreWrittenInCroatianLetters(t *testing.T) {
	first, last := moduletest.NameCounts(t, hrhr.FS, "first-name"), moduletest.LastNameCounts(t, hrhr.FS)
	for sex, names := range first {
		for name := range names {
			if !croatianLetters.MatchString(name) {
				t.Errorf("first-name.tsv has %q of sex %q, which is not written in Croatian letters", name, sex)
			}
		}
	}
	for name := range last {
		if !croatianLetters.MatchString(name) {
			t.Errorf("last-name.tsv has %q, which is not written in Croatian letters", name)
		}
	}
}

func TestCroatianLastNamesAreTheSameForBothSexes(t *testing.T) {
	if sexes := moduletest.NameCounts(t, hrhr.FS, "last-name"); len(sexes) != 1 || sexes[""] == nil {
		t.Errorf("last-name.tsv has names under the sexes %v, want one table with no sex", sexes)
	}
}
