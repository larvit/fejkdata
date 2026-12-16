package elgr_test

import (
	"regexp"
	"testing"

	elgr "github.com/larvit/fejkdata/data/el_GR"
	"github.com/larvit/fejkdata/internal/moduletest"
)

func TestGreekNamesWeighByRankAndTheRarerOnesShareTheLast(t *testing.T) {
	first, last := moduletest.NameCounts(t, elgr.FS, "first-name"), moduletest.NameCounts(t, elgr.FS, "last-name")
	for _, c := range []struct {
		what  string
		names map[string]int
		want  map[string]int
	}{
		{"girls", first["f"], map[string]int{"Μαρία": 100000, "Ελένη": 70711, "Αικατερίνη": 57735, "Βασιλική": 50000, "Άρτεμις": 11180, "Αγάθη": 11180}},
		{"boys", first["m"], map[string]int{"Γεώργιος": 100000, "Ιωάννης": 70711, "Κωνσταντίνος": 57735, "Δημήτριος": 50000, "Φώτιος": 11180, "Αβραάμ": 11180}},
		{"last names of women", last["f"], map[string]int{"Παπαδοπούλου": 100000, "Παπαδάκη": 70711, "Βασιλείου": 57735, "Πανταζή": 11180, "Αβραμίδου": 11180}},
		{"last names of men", last["m"], map[string]int{"Παπαδόπουλος": 100000, "Παπαδάκης": 70711, "Βασιλείου": 57735, "Πανταζής": 11180, "Αβραμίδης": 11180}},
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

func TestGreekNamesAreGreek(t *testing.T) {
	first, last := moduletest.NameCounts(t, elgr.FS, "first-name"), moduletest.LastNameCounts(t, elgr.FS)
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

func TestGreekPersonBearsALastNameOfItsSex(t *testing.T) {
	last := moduletest.NameCounts(t, elgr.FS, "last-name")
	bySex := map[string]string{"γυναίκα": "f", "άνδρας": "m"}
	module.EachPerson(t, func(p moduletest.DrawnPerson) {
		if last[bySex[p.Sex]][p.Last] == 0 {
			t.Fatalf("%q: %q is not a last name shipped for the sex %q", p.Raw, p.Last, p.Sex)
		}
	})
}

func TestGreekWomenBearTheFeminineFormOfALastName(t *testing.T) {
	last := moduletest.NameCounts(t, elgr.FS, "last-name")
	for _, c := range []struct{ sex, name string }{
		{"f", "Παπαδοπούλου"}, {"m", "Παπαδόπουλος"}, {"f", "Παπαδάκη"}, {"m", "Παπαδάκης"}, {"f", "Μακρή"}, {"m", "Μακρής"},
		{"f", "Παππά"}, {"m", "Παππάς"}, {"f", "Βλάχου"}, {"m", "Βλάχος"}, {"f", "Μιχαηλίδου"}, {"m", "Μιχαηλίδης"}, {"f", "Γεωργίου"}, {"m", "Γεωργίου"},
	} {
		if last[c.sex][c.name] == 0 {
			t.Errorf("last-name.tsv has no %q of sex %q", c.name, c.sex)
		}
	}
	for _, c := range []struct{ sex, name string }{{"f", "Παπαδόπουλος"}, {"m", "Παπαδοπούλου"}, {"f", "Παππάς"}, {"m", "Παππά"}, {"f", "Μακρής"}, {"m", "Μακρή"}} {
		if last[c.sex][c.name] != 0 {
			t.Errorf("last-name.tsv has %q of sex %q", c.name, c.sex)
		}
	}
}

var greek = regexp.MustCompile(`^\p{Greek}+$`)
