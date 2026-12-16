package plpl_test

import (
	"strings"
	"testing"

	plpl "github.com/larvit/fejkdata/data/pl_PL"
	"github.com/larvit/fejkdata/internal/moduletest"
)

// The counts are the PESEL register's on 20 January 2026, read from dane.gov.pl's "Lista imion"
// (first names, the field "imię pierwsze") and "Nazwiska" (last names) datasets.
func TestPolishNamesWeighByTheRegistersCounts(t *testing.T) {
	first, last := moduletest.NameCounts(t, plpl.FS, "first-name"), moduletest.NameCounts(t, plpl.FS, "last-name")
	for _, c := range []struct {
		what  string
		names map[string]int
		want  map[string]int
	}{
		{"girls", first["f"], map[string]int{"Anna": 1063756, "Katarzyna": 602474, "Małgorzata": 572067, "Maria": 566902, "Ana Maria": 54}},
		{"boys", first["m"], map[string]int{"Piotr": 682516, "Krzysztof": 631898, "Tomasz": 533217, "Andrzej": 513749, "Juan Carlos": 187}},
		{"last names of women", last["f"], map[string]int{"Nowak": 99738, "Kowalska": 67308, "Wiśniewska": 54177, "Wójcik": 48568, "Kowalski": 535, "O'Neill": 103}},
		{"last names of men", last["m"], map[string]int{"Nowak": 98387, "Kowalski": 66589, "Wiśniewski": 53079, "Wójcik": 47734, "Zmuda Trzebiatowski": 248}},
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

func TestPolishNamesKeepNoPlaceholderAndNoNameUnderItsFloor(t *testing.T) {
	for file, floor := range map[string]int{"first-name": 5, "last-name": 100} {
		t.Run(file, func(t *testing.T) {
			for sex, names := range moduletest.NameCounts(t, plpl.FS, file) {
				for name, n := range names {
					if n < floor {
						t.Errorf("%q of sex %q is borne by %d, want at least %d", name, sex, n, floor)
					}
					if name == strings.ToUpper(name) {
						t.Errorf("%q of sex %q is written in capitals", name, sex)
					}
				}
			}
		})
	}
	for _, names := range moduletest.NameCounts(t, plpl.FS, "first-name") {
		for _, placeholder := range []string{"Brak", "Brak Danych", "Brak Imienia"} {
			if _, ok := names[placeholder]; ok {
				t.Errorf("first-name.tsv holds %q, which the register writes for no first name", placeholder)
			}
		}
	}
}

func TestPolishPersonBearsALastNameOfItsSex(t *testing.T) {
	last := moduletest.NameCounts(t, plpl.FS, "last-name")
	bySex := map[string]string{"kobieta": "f", "mężczyzna": "m"}
	module.EachPerson(t, func(p moduletest.DrawnPerson) {
		if last[bySex[p.Sex]][p.Last] == 0 {
			t.Fatalf("%q: %q is not a last name shipped for the sex %q", p.Raw, p.Last, p.Sex)
		}
	})
}
