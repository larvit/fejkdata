package frlu_test

import (
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	frlu "github.com/larvit/fejkdata/data/fr_LU"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/moduletest"
)

// The register's list of the names most given in 2020 is one order; a sex's names rank among that sex's, and a name of rank r weighs 100000 over the square root of r.
func TestLuxembourgishFirstNamesWeighByTheirRankInTheRegistersList(t *testing.T) {
	first := moduletest.NameCounts(t, frlu.FS, "first-name")
	if len(first) != 2 {
		t.Fatalf("first-name.tsv holds sexes %v, want f and m", first)
	}
	for _, c := range []struct {
		sex, name string
		want      int
	}{
		{"m", "Gabriel", 100000}, {"m", "Liam", 70711}, {"m", "Louis", 57735}, {"m", "Noé", 16440}, {"m", "Bryan", 14286},
		{"f", "Emma", 100000}, {"f", "Mia", 70711}, {"f", "Sophie", 57735}, {"f", "Chloé", 20851}, {"f", "Ayla", 13608},
	} {
		t.Run(c.sex+"/"+c.name, func(t *testing.T) {
			if got := first[c.sex][c.name]; got != c.want {
				t.Errorf("%q of sex %q weighs %d, want %d", c.name, c.sex, got, c.want)
			}
		})
	}
}

func TestLuxembourgishFirstNameBorneByBothSexesHasARowUnderEach(t *testing.T) {
	first := moduletest.NameCounts(t, frlu.FS, "first-name")
	if first["m"]["Lou"] == 0 || first["f"]["Lou"] == 0 {
		t.Errorf("Lou weighs %d under m and %d under f, want a row under each", first["m"]["Lou"], first["f"]["Lou"])
	}
}

func TestLuxembourgishRecalledFirstNamesWeighLessThanTheLastRankedOneAndTheRarerOnesShareAWeight(t *testing.T) {
	first := moduletest.NameCounts(t, frlu.FS, "first-name")
	lastRanked := map[string]int{"m": 14286, "f": 13608}
	for _, c := range []struct{ sex, name string }{{"m", "Marc"}, {"m", "Jean"}, {"f", "Nathalie"}, {"f", "Isabelle"}} {
		if n := first[c.sex][c.name]; n == 0 || n >= lastRanked[c.sex] {
			t.Errorf("%q of sex %q weighs %d, want a recalled weight below the last published one, %d", c.name, c.sex, n, lastRanked[c.sex])
		}
	}
	for sex, names := range first {
		lowest := 100000
		for _, n := range names {
			lowest = min(lowest, n)
		}
		shared := 0
		for _, n := range names {
			if n == lowest {
				shared++
			}
		}
		if shared < 20 {
			t.Errorf("%d first names of sex %q weigh the lowest weight %d, want the rarer ones to share it", shared, sex, lowest)
		}
	}
}

// A last name is a language model's recall: the commoner ones are ranked and weigh 100000 over the square root of the rank.
func TestLuxembourgishLastNamesWeighByRankAndTheRarerOnesShareTheLastRanksWeight(t *testing.T) {
	last := moduletest.LastNameCounts(t, frlu.FS)
	for name, want := range map[string]int{"Schmit": 100000, "Muller": 70711, "Weber": 57735, "Hoffmann": 50000} {
		t.Run(name, func(t *testing.T) {
			if got := last[name]; got != want {
				t.Errorf("%q weighs %d, want %d", name, got, want)
			}
		})
	}
	for _, name := range []string{"Silva", "Ferreira", "Martin"} {
		if last[name] == 0 {
			t.Errorf("last-name.tsv has no %q, a name the country's French and Portuguese speakers bear", name)
		}
	}
	lowest, shared := 100000, 0
	for _, n := range last {
		lowest = min(lowest, n)
	}
	for _, n := range last {
		if n == lowest {
			shared++
		}
	}
	if shared < 10 {
		t.Errorf("%d last names weigh the lowest weight %d, want the rarer ones to share it", shared, lowest)
	}
}

func TestLuxembourgishFirstNamesFollowTheirWeights(t *testing.T) {
	f := module.Generator(t, fejkdata.WithSeed(5))
	seen := fejktest.TallyDraws(20000, func() string { return fejktest.FakeTemplate(t, f, "{/fr_LU.sex[f].first-name}") })
	if seen["Emma"] < seen["Sophie"] || seen["Sophie"] == 0 {
		t.Errorf("Emma and Sophie drawn %d and %d times in 20000, want Emma more often, as 100000 is to 57735", seen["Emma"], seen["Sophie"])
	}
}

// TestLuxembourgishTitleAgreesWithSex pins that one person's title and sex agree, and that the everyday titles are reachable.
func TestLuxembourgishTitleAgreesWithSex(t *testing.T) {
	f := module.Generator(t, fejkdata.WithSeed(4))
	drawn := fejktest.DrawsInTurn(4000, func() string { return fejktest.FakeTemplate(t, f, `{/fr_LU.person as p}{p.prefix}|{p.sex}`) })
	seen := map[string]map[string]bool{}
	for _, got := range drawn {
		title, sex, _ := strings.Cut(got, "|")
		title = strings.TrimSpace(title)
		if sex != "femme" && sex != "homme" {
			t.Fatalf("%q: the sex is not femme or homme", got)
		}
		if title == "M." && sex != "homme" || title == "Mme" && sex != "femme" {
			t.Fatalf("%q: the title contradicts the sex", got)
		}
		if seen[title] == nil {
			seen[title] = map[string]bool{}
		}
		seen[title][sex] = true
	}
	for _, want := range []string{"", "M.", "Mme"} {
		if seen[want] == nil {
			t.Errorf("fr_LU.person.prefix never drew %q in 4000 draws", want)
		}
	}
	if !seen["Dr"]["femme"] || !seen["Dr"]["homme"] {
		t.Errorf("Dr was drawn for the sexes %v, want both", seen["Dr"])
	}
}

func TestLuxembourgishSexIsSelectable(t *testing.T) {
	f := module.Generator(t)
	for tmpl, want := range map[string]string{"{/fr_LU.sex[f]}": "femme", "{/fr_LU.sex[m]}": "homme", "{/fr_LU.sex[f].title[Mme]}": "Mme", "{/fr_LU.sex[m].title[M.]}": "M."} {
		if got := fejktest.FakeTemplate(t, f, tmpl); got != want {
			t.Errorf("FakeTemplate(%q) = %q, want %q", tmpl, got, want)
		}
	}
}
