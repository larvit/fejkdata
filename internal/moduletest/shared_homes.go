package moduletest

import (
	"fmt"
	"slices"
	"strings"
)

// sharedOnce is set by mutate, to run each shared test once rather than in every locale, since each
// mutant otherwise waits for the same tests in each. It holds the folders under data/ that the branch
// changed, which run every shared test they have.
const sharedOnce = "FEJKDATA_SHARED_TESTS_ONCE"

// sharedHomes names the one locale a shared test then runs in, where that isn't fi_FI, which has
// more of them than any other locale.
var sharedHomes = map[string]string{
	"EmailKeepsItsMixOfReservedAndRegistrableDomainsByDefault":      "sv_SE",
	"PhoneDigitsColumnIsItsColumnWithoutSpaces":                     "da_DK",
	"PhoneWithItsOwnSubscriberDrawsOnlyAShapeItsMobileOrFixedDraws": "da_DK",
	"UsernameUniqueRunOfAMillionRows":                               "da_DK",
	"UsernamesBearALastNameOfTheFirstNamesGender":                   "lt_LT",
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
			mistakes = append(mistakes, fmt.Sprintf("%s is the one locale mutate runs %s in, and it doesn't run it", l.Namespace, shared.name))
		}
	}
	return mistakes
}
