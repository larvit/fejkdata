package data_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/fejktest"
)

// The locales whose title holds only Dr, under both sexes, and Mr, Mrs, Ms and Miss; en_US also holds Mx and Prof.
var englishTitleLocales = []string{"en_GB", "en_IE"}

// TestEnglishTitleAgreesWithSex pins that one person's title and sex agree, and that the everyday titles are reachable.
func TestEnglishTitleAgreesWithSex(t *testing.T) {
	for _, locale := range englishTitleLocales {
		t.Run(locale, func(t *testing.T) {
			f := shipped(t, fejkdata.WithSeed(4))
			drawn := fejktest.DrawsInTurn(4000, func() string { return fejktest.FakeTemplate(t, f, "{/"+locale+".person as p}{p.prefix}|{p.sex}") })
			seen := map[string]map[string]bool{}
			for _, got := range drawn {
				title, sex, _ := strings.Cut(got, "|")
				title = strings.TrimSpace(title)
				if sex != "female" && sex != "male" {
					t.Fatalf("%q: the sex is not female or male", got)
				}
				if title == "Mr" && sex != "male" || (title == "Miss" || title == "Mrs" || title == "Ms") && sex != "female" {
					t.Fatalf("%q: the title contradicts the sex", got)
				}
				if seen[title] == nil {
					seen[title] = map[string]bool{}
				}
				seen[title][sex] = true
			}
			for _, want := range []string{"", "Mr", "Mrs", "Ms", "Miss"} {
				if seen[want] == nil {
					t.Errorf("%s.person.prefix never drew %q in 4000 draws", locale, want)
				}
			}
			if !seen["Dr"]["female"] || !seen["Dr"]["male"] {
				t.Errorf("Dr was drawn for the sexes %v, want both", seen["Dr"])
			}
		})
	}
}

func TestEnglishSexIsSelectable(t *testing.T) {
	f := shipped(t)
	for _, locale := range englishTitleLocales {
		for format, want := range map[string]string{"{/%s.sex[f]}": "female", "{/%s.sex[m]}": "male", "{/%s.sex[f].title[Mrs]}": "Mrs", "{/%s.sex[m].title[Mr]}": "Mr"} {
			tmpl := fmt.Sprintf(format, locale)
			if got := fejktest.FakeTemplate(t, f, tmpl); got != want {
				t.Errorf("FakeTemplate(%q) = %q, want %q", tmpl, got, want)
			}
		}
	}
}
