package cscz_test

import (
	"regexp"
	"testing"

	cscz "github.com/larvit/fejkdata/data/cs_CZ"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var czechLetters = regexp.MustCompile(`^[A-ZÁČĎÉĚÍŇÓŘŠŤÚŮÝŽa-záčďéěíňóřšťúůýž]+$`)

func TestCzechNamesWeighByRankAndTheRarerOnesShareTheLast(t *testing.T) {
	first, last := moduletest.NameCounts(t, cscz.FS, "first-name"), moduletest.NameCounts(t, cscz.FS, "last-name")
	for _, c := range []struct {
		what  string
		names map[string]int
		want  map[string]int
	}{
		{"girls", first["f"], map[string]int{"Marie": 100000, "Jana": 70711, "Eva": 57735, "Hana": 50000, "Agáta": 11180, "Zlata": 11180}},
		{"boys", first["m"], map[string]int{"Jiří": 100000, "Jan": 70711, "Petr": 57735, "Josef": 50000, "Albín": 11180, "Vilém": 11180}},
		{"last names of women", last["f"], map[string]int{"Nováková": 100000, "Svobodová": 70711, "Novotná": 57735, "Dvořáková": 50000, "Bartoňová": 11180, "Dohnalová": 11180}},
		{"last names of men", last["m"], map[string]int{"Novák": 100000, "Svoboda": 70711, "Novotný": 57735, "Dvořák": 50000, "Bartoň": 11180, "Dohnal": 11180}},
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

func TestCzechNamesAreWrittenInCzechLetters(t *testing.T) {
	first, last := moduletest.NameCounts(t, cscz.FS, "first-name"), moduletest.LastNameCounts(t, cscz.FS)
	for sex, names := range first {
		for name := range names {
			if !czechLetters.MatchString(name) {
				t.Errorf("first-name.tsv has %q of sex %q, which is not written in Czech letters", name, sex)
			}
		}
	}
	for name := range last {
		if !czechLetters.MatchString(name) {
			t.Errorf("last-name.tsv has %q, which is not written in Czech letters", name)
		}
	}
}

func TestCzechPersonBearsALastNameOfItsSex(t *testing.T) {
	last := moduletest.NameCounts(t, cscz.FS, "last-name")
	bySex := map[string]string{"žena": "f", "muž": "m"}
	module.EachPerson(t, func(p moduletest.DrawnPerson) {
		if last[bySex[p.Sex]][p.Last] == 0 {
			t.Fatalf("%q: %q is not a last name shipped for the sex %q", p.Raw, p.Last, p.Sex)
		}
	})
}

func TestCzechWomenBearTheFeminineFormOfALastName(t *testing.T) {
	last := moduletest.NameCounts(t, cscz.FS, "last-name")
	for _, c := range []struct{ sex, name string }{{"f", "Nováková"}, {"m", "Novák"}, {"f", "Novotná"}, {"m", "Novotný"}, {"f", "Němcová"}, {"f", "Krejčí"}, {"m", "Krejčí"}} {
		if last[c.sex][c.name] == 0 {
			t.Errorf("last-name.tsv has no %q of sex %q", c.name, c.sex)
		}
	}
	for _, c := range []struct{ sex, name string }{{"f", "Novák"}, {"m", "Nováková"}, {"f", "Novotný"}, {"m", "Novotná"}, {"f", "Němec"}} {
		if last[c.sex][c.name] != 0 {
			t.Errorf("last-name.tsv has %q of sex %q", c.name, c.sex)
		}
	}
}
