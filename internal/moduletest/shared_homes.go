package moduletest

import (
	"fmt"
	"slices"
	"strings"
)

// sharedOnce is set by mutate so that a shared test runs in one locale only, since otherwise each
// mutant waits for it in every locale. It lists the folders under data/ that the branch changed, and
// each of those locales also runs every shared test it has.
const sharedOnce = "FEJKDATA_SHARED_TESTS_ONCE"

// sharedHomes names the locale mutate runs a shared test in, where that isn't fi_FI. fi_FI is the
// default since it runs more shared tests than any other locale.
var sharedHomes = map[string]string{
	"EmailKeepsItsMixOfReservedAndRegistrableDomainsByDefault":      "sv_SE",
	"PhoneDigitsColumnIsItsColumnWithoutSpaces":                     "da_DK",
	"PhoneWithItsOwnSubscriberDrawsOnlyAShapeItsMobileOrFixedDraws": "da_DK",
	"UsernameUniqueRunOfAMillionRows":                               "da_DK",
	"UsernamesBearALastNameOfTheFirstNamesGender":                   "lt_LT",
	"BoundWordReadsItsOwnForm":                                      "da_DK",
	"WordFormPathsDrawAFormOfTheirPartOfSpeech":                     "da_DK",
	"WordTableWithAFormHoldsItsColumnAndWordJSONReadsIt":            "da_DK",
	"WordTablesHoldFormsOfLettersAlone":                             "da_DK",
	"WordTablesHoldOnlyTheirSourcesHeadwords":                       "da_DK",
	"WordTablesHoldTheirSourcesWordsAndForms":                       "da_DK",
}

func homeOf(test string) string {
	if home, ok := sharedHomes[test]; ok {
		return home
	}
	return "fi_FI"
}

func runsShared(once bool, changed, locale, test string) bool {
	return !once || locale == homeOf(test) || slices.Contains(strings.Fields(changed), locale)
}

func (l Locale) homeMistakes() []string {
	var mistakes []string
	for _, shared := range localeTests {
		if l.Namespace == homeOf(shared.name) && !shared.has(l) {
			mistakes = append(mistakes, fmt.Sprintf("mutate runs %s only in %s, and that locale doesn't run the test: name a locale that does in sharedHomes, internal/moduletest/shared_homes.go", shared.name, l.Namespace))
		}
	}
	return mistakes
}
