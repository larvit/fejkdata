package bgbg_test

import (
	"regexp"
	"testing"

	bgbg "github.com/larvit/fejkdata/data/bg_BG"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var cyrillic = regexp.MustCompile(`^[\p{Cyrillic}-]+$`)

func TestBulgarianNamesWeighByRankAndTheRarerOnesShareTheLast(t *testing.T) {
	first, last := moduletest.NameCounts(t, bgbg.FS, "first-name"), moduletest.NameCounts(t, bgbg.FS, "last-name")
	for _, c := range []struct {
		what  string
		names map[string]int
		want  map[string]int
	}{
		{"girls", first["f"], map[string]int{"Мария": 100000, "Иванка": 70711, "Елена": 57735, "Йорданка": 50000, "Цветелина": 11180, "Аделина": 11180, "Ясена": 11180}},
		{"boys", first["m"], map[string]int{"Георги": 100000, "Иван": 70711, "Димитър": 57735, "Николай": 50000, "Пешо": 11180, "Адриан": 11180, "Янко": 11180}},
		{"last names of women", last["f"], map[string]int{"Иванова": 100000, "Георгиева": 70711, "Димитрова": 57735, "Петрова": 50000, "Караджова": 11180, "Аврамова": 11180}},
		{"last names of men", last["m"], map[string]int{"Иванов": 100000, "Георгиев": 70711, "Димитров": 57735, "Петров": 50000, "Караджов": 11180, "Аврамов": 11180}},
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

func TestBulgarianNamesAreCyrillic(t *testing.T) {
	first, last := moduletest.NameCounts(t, bgbg.FS, "first-name"), moduletest.LastNameCounts(t, bgbg.FS)
	for sex, names := range first {
		for name := range names {
			if !cyrillic.MatchString(name) {
				t.Errorf("first-name.tsv has %q of sex %q, which is not written in Cyrillic letters", name, sex)
			}
		}
	}
	for name := range last {
		if !cyrillic.MatchString(name) {
			t.Errorf("last-name.tsv has %q, which is not written in Cyrillic letters", name)
		}
	}
}

func TestBulgarianPersonBearsALastNameOfItsSex(t *testing.T) {
	last := moduletest.NameCounts(t, bgbg.FS, "last-name")
	bySex := map[string]string{"жена": "f", "мъж": "m"}
	module.EachPerson(t, func(p moduletest.DrawnPerson) {
		if last[bySex[p.Sex]][p.Last] == 0 {
			t.Fatalf("%q: %q is not a last name shipped for the sex %q", p.Raw, p.Last, p.Sex)
		}
	})
}

func TestBulgarianWomenBearTheFeminineFormOfALastName(t *testing.T) {
	last := moduletest.NameCounts(t, bgbg.FS, "last-name")
	for _, c := range []struct{ sex, name string }{{"f", "Иванова"}, {"m", "Иванов"}, {"f", "Орешарска"}, {"m", "Орешарски"}, {"f", "Стоева"}} {
		if last[c.sex][c.name] == 0 {
			t.Errorf("last-name.tsv has no %q of sex %q", c.name, c.sex)
		}
	}
	for _, c := range []struct{ sex, name string }{{"f", "Иванов"}, {"m", "Иванова"}, {"f", "Орешарски"}, {"m", "Орешарска"}} {
		if last[c.sex][c.name] != 0 {
			t.Errorf("last-name.tsv has %q of sex %q", c.name, c.sex)
		}
	}
}
