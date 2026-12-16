package elcy_test

import (
	"regexp"
	"testing"

	elcy "github.com/larvit/fejkdata/data/el_CY"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/moduletest"
)

func TestCypriotNamesWeighByRankAndTheRarerOnesShareTheLast(t *testing.T) {
	first, last := moduletest.NameCounts(t, elcy.FS, "first-name"), moduletest.NameCounts(t, elcy.FS, "last-name")
	for _, c := range []struct {
		what  string
		names map[string]int
		want  map[string]int
	}{
		{"girls", first["f"], map[string]int{"Μαρία": 100000, "Ελένη": 70711, "Ανδρούλα": 57735, "Γεωργία": 50000, "Χριστιάνα": 11180, "Αθανασία": 11180}},
		{"boys", first["m"], map[string]int{"Ανδρέας": 100000, "Γεώργιος": 70711, "Κωνσταντίνος": 57735, "Χρίστος": 50000, "Φίλιππος": 11180, "Αβραάμ": 11180}},
		{"last names of women", last["f"], map[string]int{"Γεωργίου": 100000, "Ιωάννου": 70711, "Παπαδοπούλου": 37796, "Χριστοδουλίδου": 17961, "Φωτίου": 11180}},
		{"last names of men", last["m"], map[string]int{"Γεωργίου": 100000, "Ιωάννου": 70711, "Παπαδόπουλος": 37796, "Χριστοδουλίδης": 17961, "Φωτίου": 11180}},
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

func TestCypriotNamesAreGreek(t *testing.T) {
	first, last := moduletest.NameCounts(t, elcy.FS, "first-name"), moduletest.LastNameCounts(t, elcy.FS)
	for sex, names := range first {
		for name := range names {
			if !greek.MatchString(name) {
				t.Errorf("first-name.tsv has %q of sex %q, which is not written in Greek letters", name, sex)
			}
		}
	}
	for name := range last {
		if !greek.MatchString(name) {
			t.Errorf("last-name.tsv has %q, which is not written in Greek letters", name)
		}
	}
}

func TestCypriotPersonBearsALastNameOfItsSex(t *testing.T) {
	last := moduletest.NameCounts(t, elcy.FS, "last-name")
	bySex := map[string]string{"γυναίκα": "f", "άνδρας": "m"}
	module.EachPerson(t, func(p moduletest.DrawnPerson) {
		if last[bySex[p.Sex]][p.Last] == 0 {
			t.Fatalf("%q: %q is not a last name shipped for the sex %q", p.Raw, p.Last, p.Sex)
		}
	})
}

func TestCypriotWomenBearTheFeminineFormOfALastName(t *testing.T) {
	last := moduletest.NameCounts(t, elcy.FS, "last-name")
	for _, c := range []struct{ sex, name string }{{"f", "Παπαδοπούλου"}, {"m", "Παπαδόπουλος"}, {"f", "Χριστοδουλίδου"}, {"m", "Χριστοδουλίδης"}, {"f", "Γεωργίου"}, {"m", "Γεωργίου"}} {
		if last[c.sex][c.name] == 0 {
			t.Errorf("last-name.tsv has no %q of sex %q", c.name, c.sex)
		}
	}
	for _, c := range []struct{ sex, name string }{{"f", "Παπαδόπουλος"}, {"m", "Παπαδοπούλου"}, {"f", "Χριστοδουλίδης"}, {"m", "Χριστοδουλίδου"}} {
		if last[c.sex][c.name] != 0 {
			t.Errorf("last-name.tsv has %q of sex %q", c.name, c.sex)
		}
	}
}

var tenDigits = regexp.MustCompile(`^[0-9]{10}$`)

func TestCypriotIdentityCardNumberIsTenDigitsAndVaries(t *testing.T) {
	f := module.Generator(t)
	seen := fejktest.TallyDraws(2000, func() string { return fejktest.Fake(t, f, "el_CY.identity-card-number") })
	for got := range seen {
		if !tenDigits.MatchString(got) {
			t.Fatalf("el_CY.identity-card-number = %q, want ten digits", got)
		}
	}
	if len(seen) < 1990 {
		t.Errorf("2000 draws gave %d distinct numbers, want almost all of them", len(seen))
	}
}

var greek = regexp.MustCompile(`^\p{Greek}+$`)
