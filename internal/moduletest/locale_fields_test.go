package moduletest

import (
	"slices"
	"testing"
	"testing/fstest"
)

func TestFieldMistakesNamesEachFieldLeftOutOrWithNothingToCheck(t *testing.T) {
	twoWordTables := Module{FS: fstest.MapFS{"word-noun.tsv": {}, "word-verb.tsv": {}}}
	noun := WordTable{Spelled: LowerWord, Holds: map[string]string{"hus": ""}}
	for name, c := range map[string]struct {
		locale Locale
		want   []string
	}{
		"nothing shipped, nothing set": {Locale{}, nil},
		"shared categories without their field": {Locale{categories: []string{"first-name", "sentence"}}, []string{
			"the locale ships first-name: set Names, or name first-name in TestedElsewhere if the locale's own tests cover it",
			"the locale ships sentence: set Words, or name sentence in TestedElsewhere if the locale's own tests cover it",
		}},
		"a category tested elsewhere": {Locale{categories: []string{"email"}, TestedElsewhere: []string{"email"}}, nil},
		"categories not shipped": {Locale{DateLayout: "2006", TestedElsewhere: []string{"email"}}, []string{
			"DateLayout or TestedElsewhere covers date, which the locale doesn't ship",
			"EmailFold or TestedElsewhere covers email, which the locale doesn't ship",
		}},
		"categories covered twice": {Locale{categories: []string{"date", "email"}, DateLayout: "2006", EmailFold: LatinFolds, TestedElsewhere: []string{"date", "email"}}, []string{
			"both DateLayout and TestedElsewhere cover date",
			"both EmailFold and TestedElsewhere cover email",
		}},
		"names of no shared category": {Locale{TestedElsewhere: []string{"emial", "iban"}}, []string{
			"TestedElsewhere names emial, which no shared test covers",
			"TestedElsewhere names iban, which no shared test covers",
		}},
		"word tables left out or half set": {Locale{
			Module: twoWordTables, categories: []string{"paragraph", "sentence", "word"},
			Words: map[string]WordTable{"noun": {Spelled: LowerWord}, "adj": noun},
		}, []string{
			"Words' noun needs both Spelled and Holds",
			"the locale ships word-verb.tsv: true, and Words sets verb: false",
			"the locale ships word-adj.tsv: false, and Words sets adj: true",
		}},
		"fields half set": {Locale{
			categories: []string{"color", "company", "first-name", "last-name", "phone", "phone-mobile", "price", "time", "url", "username"},
			Company:    &Company{}, Everyday: &Everyday{Price: "x"}, Names: &Names{}, Phone: &Phone{},
		}, []string{
			"Company needs Name",
			"Everyday needs Price, Time, URL, Username and Colors",
			"Names needs OfOneSex",
			"Phone needs Fixed",
			"the locale ships phone-mobile: set CallingCode",
			"the locale ships username: set EmailFold or UsernameNames",
		}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := c.locale.fieldMistakes(); !slices.Equal(got, c.want) {
				t.Errorf("fieldMistakes() = %q, want %q", got, c.want)
			}
		})
	}
}
