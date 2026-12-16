package nlnl_test

import (
	"regexp"
	"strings"
	"testing"

	nlnl "github.com/larvit/fejkdata/data/nl_NL"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/moduletest"
)

func TestDutchNamesWeighByTheCandidatesWhoBearThem(t *testing.T) {
	first, last := moduletest.NameCounts(t, nlnl.FS, "first-name"), moduletest.NameCounts(t, nlnl.FS, "last-name")[""]
	for _, c := range []struct {
		what  string
		names map[string]int
		want  map[string]int
	}{
		{"girls", first["f"], map[string]int{"Monique": 214, "Karin": 205, "Petra": 188}},
		{"boys", first["m"], map[string]int{"Jan": 1759, "Peter": 1052, "Hans": 981}},
		{"last names", last, map[string]int{"de Jong": 464, "de Vries": 403, "Jansen": 325, "Bakker": 286, "van den Berg": 260, "van 't Hof": 13}},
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

func TestDutchNamesBorneByFewerThanFiveCandidatesAreLeftOut(t *testing.T) {
	for _, category := range []string{"first-name", "last-name"} {
		for _, names := range moduletest.NameCounts(t, nlnl.FS, category) {
			for name, count := range names {
				if count < 5 {
					t.Errorf("%s.tsv has %q with %d bearers, want at least 5", category, name, count)
				}
			}
		}
	}
	if _, ok := moduletest.NameCounts(t, nlnl.FS, "last-name")[""]["El Idrissi"]; ok {
		t.Error("last-name.tsv has \"El Idrissi\", which fewer than 5 candidates bear")
	}
}

func TestDutchLastNamesAreTheSameForBothSexes(t *testing.T) {
	if sexes := moduletest.NameCounts(t, nlnl.FS, "last-name"); len(sexes) != 1 || sexes[""] == nil {
		t.Errorf("last-name.tsv has names under the sexes %v, want one table with no sex", sexes)
	}
}

// The elfproef: 9×d1 + 8×d2 + … + 2×d8 − d9 divides by 11.
func passesElfproef(number string) bool {
	sum := 0
	for i, d := range number {
		weight := 9 - i
		if i == 8 {
			weight = -1
		}
		sum += weight * int(d-'0')
	}
	return sum%11 == 0
}

func TestDutchBSNsAreRvIGsTestNumbersAndPassTheElfproef(t *testing.T) {
	bsn := regexp.MustCompile(`^99999[0-9]{4}$`)
	f := module.Generator(t)
	listed := strings.Split(fejktest.FakeTemplate(t, f, "{/nl_NL.bsn unique 906 joined ','}"), ",")
	if len(listed) != 906 {
		t.Fatalf("a unique draw of 906 holds %d numbers", len(listed))
	}
	for _, number := range listed {
		if !bsn.MatchString(number) || !passesElfproef(number) {
			t.Fatalf("nl_NL.bsn drew %q, want nine digits opening with 99999 that pass the elfproef", number)
		}
	}
}
