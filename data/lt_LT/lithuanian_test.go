package ltlt_test

import (
	"testing"

	ltlt "github.com/larvit/fejkdata/data/lt_LT"
	"github.com/larvit/fejkdata/internal/moduletest"
)

func TestLithuanianFirstNamesWeighByThePublishedCount(t *testing.T) {
	first := moduletest.NameCounts(t, ltlt.FS, "first-name")
	for _, c := range []struct {
		sex, name string
		want      int
	}{{"m", "Jonas", 127263}, {"m", "Antanas", 96104}, {"m", "Matas", 13487}, {"f", "Ona", 102245}, {"f", "Marija", 67263}, {"f", "Vida", 15980}} {
		if got := first[c.sex][c.name]; got != c.want {
			t.Errorf("%q of sex %q weighs %d, want %d", c.name, c.sex, got, c.want)
		}
	}
}

func TestLithuanianRecalledFirstNamesWeighByRankBelowTheLastPublishedCount(t *testing.T) {
	first := moduletest.NameCounts(t, ltlt.FS, "first-name")
	for _, c := range []struct {
		sex, name string
		want      int
	}{{"m", "Rokas", 13222}, {"m", "Edmundas", 6743}, {"f", "Gintarė", 15666}, {"f", "Jūratė", 7990}} {
		if got := first[c.sex][c.name]; got != c.want {
			t.Errorf("%q of sex %q weighs %d, want %d", c.name, c.sex, got, c.want)
		}
	}
}

func TestLithuanianNamesKeepTheirLetters(t *testing.T) {
	first, last := moduletest.NameCounts(t, ltlt.FS, "first-name"), moduletest.NameCounts(t, ltlt.FS, "last-name")
	for _, name := range []string{"Stankevičius", "Žukauskas", "Balčiūnas", "Čepulis", "Mažeika", "Šimkus"} {
		if last["m"][name] == 0 {
			t.Errorf("last-name.tsv has no %q of sex m", name)
		}
	}
	for sex, names := range map[string][]string{"f": {"Danutė", "Nijolė", "Aušra"}, "m": {"Kęstutis", "Arūnas", "Žydrūnas"}} {
		for _, name := range names {
			if first[sex][name] == 0 {
				t.Errorf("first-name.tsv has no %q of sex %q", name, sex)
			}
		}
	}
}

func TestLithuanianLastNamesWeighByRankAndTheRarerOnesShareTheLastRanksWeight(t *testing.T) {
	last := moduletest.NameCounts(t, ltlt.FS, "last-name")
	for sex, want := range map[string]map[string]int{
		"m": {"Kazlauskas": 100000, "Petrauskas": 70711, "Jankauskas": 57735, "Stankevičius": 50000, "Vasiliauskas": 44721, "Žemaitis": 10000, "Kowalski": 10000},
		"f": {"Kazlauskaitė": 50000, "Kazlauskienė": 50000, "Petrauskaitė": 35355, "Stankevičiūtė": 25000, "Stankevičienė": 25000, "Žemaitytė": 5000, "Kowalska": 10000},
	} {
		for name, n := range want {
			if got := last[sex][name]; got != n {
				t.Errorf("%q of sex %q weighs %d, want %d", name, sex, got, n)
			}
		}
	}
}

func TestLithuanianWomenBearAFeminineFormOfALastName(t *testing.T) {
	last := moduletest.NameCounts(t, ltlt.FS, "last-name")
	for _, c := range []struct{ sex, name string }{
		{"f", "Kazlauskaitė"}, {"f", "Kazlauskienė"}, {"m", "Kazlauskas"}, {"f", "Butkutė"}, {"f", "Butkienė"}, {"f", "Kairytė"}, {"f", "Jonaitytė"},
		{"f", "Mažeikaitė"}, {"f", "Ivanova"}, {"m", "Ivanov"},
	} {
		if last[c.sex][c.name] == 0 {
			t.Errorf("last-name.tsv has no %q of sex %q", c.name, c.sex)
		}
	}
	for _, c := range []struct{ sex, name string }{{"f", "Kazlauskas"}, {"m", "Kazlauskaitė"}, {"m", "Kazlauskienė"}, {"f", "Ivanov"}} {
		if last[c.sex][c.name] != 0 {
			t.Errorf("last-name.tsv has %q of sex %q", c.name, c.sex)
		}
	}
}

func TestLithuanianPersonBearsALastNameOfItsSex(t *testing.T) {
	last := moduletest.NameCounts(t, ltlt.FS, "last-name")
	bySex := map[string]string{"moteris": "f", "vyras": "m"}
	module.EachPerson(t, func(p moduletest.DrawnPerson) {
		if last[bySex[p.Sex]][p.Last] == 0 {
			t.Fatalf("%q: %q is not a last name shipped for the sex %q", p.Raw, p.Last, p.Sex)
		}
	})
}
