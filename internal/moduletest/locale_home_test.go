package moduletest

import (
	"slices"
	"testing"
)

func TestASharedTestRunsInEveryLocaleUnlessEachIsToRunOnce(t *testing.T) {
	const email, million = "EmailFillsAUniqueColumn", "UsernameUniqueRunOfAMillionRows"
	for _, c := range []struct {
		once                  bool
		changed, locale, test string
		want                  bool
	}{
		{false, "", "sv_SE", email, true},
		{true, "", "fi_FI", email, true},
		{true, "", "sv_SE", email, false},
		{true, "sv_SE\nfr_FR\n", "fr_FR", email, true},
		{true, "sv_SE", "en_US", email, false},
		{true, "", "da_DK", million, true},
		{true, "", "fi_FI", million, false},
		{true, "lt_LT", "lt_LT", million, true},
	} {
		if got := runsShared(c.once, c.changed, c.locale, c.test); got != c.want {
			t.Errorf("runsShared(%v, %q, %q, %q) = %v, want %v", c.once, c.changed, c.locale, c.test, got, c.want)
		}
	}
}

func TestHomeMistakesNamesEachSharedTestItsHomeDoesNotRun(t *testing.T) {
	sv := Locale{Module: Module{Namespace: "sv_SE"}}
	want := []string{"mutate runs EmailKeepsItsMixOfReservedAndRegistrableDomainsByDefault only in sv_SE, and that locale doesn't run the test: name a locale that does in sharedHomes, internal/moduletest/shared_homes.go"}
	if got := sv.homeMistakes(); !slices.Equal(got, want) {
		t.Errorf("without ReservedEmails: %q, want %q", got, want)
	}
	sv.ReservedEmails = 0.5
	if got := sv.homeMistakes(); got != nil {
		t.Errorf("with ReservedEmails: %q, want none", got)
	}
	other := Locale{Module: Module{Namespace: "de_DE"}}
	if got := other.homeMistakes(); got != nil {
		t.Errorf("a locale that is no test's home: %q, want none", got)
	}
}

func TestASharedTestThatReadsOnlyWhatATableSetsRunsOnlyWhereOneSetsIt(t *testing.T) {
	bare := Locale{Words: map[string]WordTable{"noun": {}}}
	set := Locale{Words: map[string]WordTable{"noun": {Form: "definite", RudeWords: []string{"a"}, NotHeadwords: []string{"b"}}}}
	for _, name := range []string{
		"BoundWordReadsItsOwnForm",
		"WordFormPathsDrawAFormOfTheirPartOfSpeech",
		"WordTableWithAFormHoldsItsColumnAndWordJSONReadsIt",
		"WordTablesDropTheRudeWordsListed",
		"WordTablesHoldFormsOfLettersAlone",
		"WordTablesHoldOnlyTheirSourcesHeadwords",
	} {
		at := slices.IndexFunc(wordTests, func(shared localeTest) bool { return shared.name == name })
		if wordTests[at].has(bare) || !wordTests[at].has(set) {
			t.Errorf("%s runs on a locale without what it reads, or not on one with it", name)
		}
	}
}
