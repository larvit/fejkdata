package moduletest

import (
	"fmt"
	"io/fs"
	"slices"

	"github.com/larvit/fejkdata/internal/engine/tree"
)

// sharedCategory is a category with shared tests: the field that runs them, and whether a locale sets it.
type sharedCategory struct {
	field string
	set   func(l Locale) bool
}

var (
	byWords    = sharedCategory{"Words", hasWords}
	byCalendar = sharedCategory{"Months and Weekdays", hasCalendar}
	byEveryday = sharedCategory{"Everyday", hasEveryday}
	byNames    = sharedCategory{"Names", hasNames}
	byPerson   = sharedCategory{"Person", hasPerson}
)

var sharedCategories = map[string]sharedCategory{
	"word": byWords, "sentence": byWords, "paragraph": byWords,
	"month": byCalendar, "weekday": byCalendar,
	"price": byEveryday, "time": byEveryday, "url": byEveryday, "username": byEveryday, "color": byEveryday,
	"first-name": byNames, "last-name": byNames,
	"person": byPerson, "sex": byPerson, "title": byPerson,
	"address": {"Address", hasAddress},
	"company": {"Company", hasCompany},
	"date":    {"DateLayout", hasDate},
	"email":   {"EmailFold", hasEmail},
	"phone":   {"Phone", hasPhone},
}

// fieldMistakes returns each field that l lacks, and each that has nothing to check, so that no shared
// test panics on a field left out, or passes without reading it.
func (l Locale) fieldMistakes() []string {
	var mistakes []string
	for _, category := range tree.SortedNames(sharedCategories) {
		mistakes = append(mistakes, l.coverageMistakes(category, sharedCategories[category])...)
	}
	for _, category := range l.TestedElsewhere {
		if _, shared := sharedCategories[category]; !shared {
			mistakes = append(mistakes, fmt.Sprintf("TestedElsewhere names %s, which no shared test covers", category))
		}
	}
	return slices.Concat(mistakes, l.wordMistakes(), l.unsetParts())
}

func (l Locale) coverageMistakes(category string, shared sharedCategory) []string {
	type coverage struct{ ships, set, elsewhere bool }
	switch (coverage{ships(category)(l), shared.set(l), slices.Contains(l.TestedElsewhere, category)}) {
	case coverage{ships: true}:
		return []string{fmt.Sprintf("the locale ships %s: set %s, or name %s in TestedElsewhere if the locale's own tests cover it", category, shared.field, category)}
	case coverage{set: true}, coverage{elsewhere: true}, coverage{set: true, elsewhere: true}:
		return []string{fmt.Sprintf("%s or TestedElsewhere covers %s, which the locale doesn't ship", shared.field, category)}
	case coverage{ships: true, set: true, elsewhere: true}:
		return []string{fmt.Sprintf("both %s and TestedElsewhere cover %s", shared.field, category)}
	}
	return nil
}

func (l Locale) wordMistakes() []string {
	if l.Words == nil {
		return nil
	}
	var mistakes []string
	for _, part := range partsOfSpeech {
		table, set := l.Words[part]
		_, err := fs.Stat(l.FS, "word-"+part+".tsv")
		switch {
		case set != (err == nil):
			mistakes = append(mistakes, fmt.Sprintf("the locale ships word-%s.tsv: %v, and Words sets %s: %v", part, err == nil, part, set))
		case set && (table.Spelled == nil || len(table.Holds) == 0):
			mistakes = append(mistakes, fmt.Sprintf("Words' %s needs both Spelled and Holds", part))
		}
	}
	return mistakes
}

// unsetParts returns each field unset inside a field that is set, and each that a category needs beside its own.
func (l Locale) unsetParts() []string {
	var mistakes []string
	for _, part := range []struct {
		unset   bool
		mistake string
	}{
		{hasCompany(l) && l.Company.Name == nil, "Company needs Name"},
		{hasEveryday(l) && l.Everyday.lacksAField(), "Everyday needs Price, Time, URL, Username and Colors"},
		{hasNames(l) && len(l.Names.OfOneSex) == 0, "Names needs OfOneSex"},
		{hasPhone(l) && l.Phone.Fixed == nil, "Phone needs Fixed"},
		{lacksACallingCode(l), "the locale ships phone-mobile: set CallingCode"},
		{lacksAUsernameFold(l), "the locale ships username: set EmailFold or UsernameNames"},
	} {
		if part.unset {
			mistakes = append(mistakes, part.mistake)
		}
	}
	return mistakes
}

func (e Everyday) lacksAField() bool {
	return slices.Contains([]string{e.Price, e.Time, e.URL, e.Username}, "") || len(e.Colors) == 0
}

func lacksACallingCode(l Locale) bool { return ships("phone-mobile")(l) && l.CallingCode == "" }

func lacksAUsernameFold(l Locale) bool {
	return ships("username")(l) && l.EmailFold == nil && l.UsernameNames == nil
}
