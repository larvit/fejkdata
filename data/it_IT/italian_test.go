package itit_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	itit "github.com/larvit/fejkdata/data/it_IT"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var latinLetters = regexp.MustCompile(`^[A-Za-zÀÈÉÌÒÙàèéìòù']+$`)

func TestItalianNamesWeighByRankAndTheRarerOnesShareTheLast(t *testing.T) {
	first, last := moduletest.NameCounts(t, itit.FS, "first-name"), moduletest.NameCounts(t, itit.FS, "last-name")[""]
	for _, c := range []struct {
		what  string
		names map[string]int
		want  map[string]int
	}{
		{"girls", first["f"], map[string]int{"Maria": 100000, "Anna": 70711, "Giulia": 57735, "Francesca": 50000, "Adele": 11180, "Zoe": 11180}},
		{"boys", first["m"], map[string]int{"Giuseppe": 100000, "Giovanni": 70711, "Antonio": 57735, "Mario": 50000, "Achille": 11180, "Oscar": 11180}},
		{"last names", last, map[string]int{"Rossi": 100000, "Russo": 70711, "Ferrari": 57735, "Esposito": 50000, "Adami": 11180, "Soldati": 11180, "D'Angelo": 11323}},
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

func TestItalianNamesAreWrittenInLatinLetters(t *testing.T) {
	first, last := moduletest.NameCounts(t, itit.FS, "first-name"), moduletest.LastNameCounts(t, itit.FS)
	for sex, names := range first {
		for name := range names {
			if !latinLetters.MatchString(name) {
				t.Errorf("first-name.tsv has %q of sex %q, which is not written in Latin letters", name, sex)
			}
		}
	}
	for name := range last {
		if !latinLetters.MatchString(name) {
			t.Errorf("last-name.tsv has %q, which is not written in Latin letters", name)
		}
	}
}

func TestItalianLastNamesAreTheSameForBothSexes(t *testing.T) {
	if sexes := moduletest.NameCounts(t, itit.FS, "last-name"); len(sexes) != 1 || sexes[""] == nil {
		t.Errorf("last-name.tsv has names under the sexes %v, want one table with no sex", sexes)
	}
}

func TestShippedItalianTitleAgreesWithSex(t *testing.T) {
	f := module.Generator(t, fejkdata.WithSeed(4))
	drawn := fejktest.DrawsInTurn(3000, func() string { return fejktest.FakeTemplate(t, f, `{/it_IT.person as p}{p.prefix}|{p.sex}`) })
	seen := map[string]bool{}
	for _, got := range drawn {
		title, sex, _ := strings.Cut(got, "|")
		title = strings.TrimSpace(title)
		seen[title] = true
		seen[title+"|"+sex] = true
		if title == "Dott." && sex != "uomo" || title == "Prof." && sex != "uomo" || strings.HasSuffix(title, ".ssa") && sex != "donna" {
			t.Fatalf("%q: the title contradicts the sex", got)
		}
	}
	for _, want := range []string{"", "Dott.", "Dott.ssa", "Prof.", "Prof.ssa", "Avv.", "Arch.", "Ing."} {
		if !seen[want] {
			t.Errorf("it_IT.person.prefix never drew %q in 3000 draws", want)
		}
	}
	for _, title := range []string{"Avv.", "Arch.", "Ing."} {
		for _, sex := range []string{"donna", "uomo"} {
			if !seen[title+"|"+sex] {
				t.Errorf("it_IT.person.prefix never drew %q before a person of sex %q in 3000 draws", title, sex)
			}
		}
	}
}

func TestShippedItalianSexIsSelectable(t *testing.T) {
	f := module.Generator(t)
	for sex, want := range map[string]string{"f": "donna", "m": "uomo"} {
		if got, _, err := f.FakeTemplate("{/it_IT.sex[" + sex + "]}"); err != nil || got != want {
			t.Errorf("it_IT.sex[%s] = %q, %v, want %q", sex, got, err, want)
		}
	}
}
