package moduletest

import (
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Locale is what ProveLocale expects of a locale. A field runs the shared tests of its categories
// for the locale; sharedCategories maps each category to its field.
type Locale struct {
	Module
	// Its word tables by part of speech.
	Words map[string]WordTable
	// The fewest nouns its word-noun holds; zero means 20,000, the least any other locale's source gives.
	FewestNouns int
	Months      []string
	Weekdays    []string
	Everyday    *Everyday
	Names       *Names
	// Whether its name tables come from a source that counts each name's bearers.
	CountedBearers bool
	Person         *Person
	Company        *Company
	// Whether a company name may open with its legal form, as well as end in it.
	CompanyFormOpens bool
	// Go's layout of the locale's date: "2.1.2006" pads neither the day nor the month.
	DateLayout string
	// The fold from its names to its emails' ASCII.
	EmailFold *strings.Replacer
	// The names its usernames hold, or nil for its own tables folded by EmailFold.
	UsernameNames *NameTables
	// Whether to write a million unique usernames, rather than only load such a run.
	MillionUsernames bool
	// The shares of its URLs and of its emails at example.com, example.org or example.net, or 0 for a share no test reads.
	ReservedURLs, ReservedEmails float64
	Phone                        *Phone
	PhoneTables                  PhoneTables
	// What its international phone numbers open with, such as "+45".
	CallingCode string
	Address     *Address
	// The shared categories it ships whose tests live outside the shared ones, so no field is set for them.
	TestedElsewhere []string

	categories []string
}

type WordTable struct {
	// The column holding the word's form, or "" where the table has none.
	Form    string
	Spelled *regexp.Regexp
	// Words of its source, each with its form.
	Holds map[string]string
	// Words it drops for being on LDNOOBW's list, or for a form that is.
	RudeWords []string
	// Forms and variants that its source doesn't list as headwords of the part.
	NotHeadwords []string
}

// Everyday holds the pattern each category's draws match, and colours its color draws.
type Everyday struct {
	Price    string
	Time     string
	URL      string
	Username string
	Colors   []string
}

type Names struct {
	// First names borne by one sex alone, each with that sex, and first names borne by both.
	OfOneSex    map[string]string
	OfBothSexes []string
	// Whether a last name's form tells its bearer's sex.
	LastNamesOfOneSex bool
}

type Person struct {
	SexWords map[string]string
	Titles   []string
	// Whether the last name is written before the first.
	LastNameFirst bool
}

// Company is a company's legal forms: the one whose names carry no abbreviation, where the country has one, and those whose names carry their own.
type Company struct {
	Name   *regexp.Regexp
	Bare   LegalForm
	Marked []LegalForm
}

// LegalForm is a legal form a company draws: the code its country's register counts it under, the last step of
// its path under company, the abbreviation a name of it carries, "" for the form that prints none, and
// its units: the source's count, or its even share of the group the source counts it in.
type LegalForm struct {
	Code         string
	Path         string
	Abbreviation string
	Units        int
}

type Phone struct {
	// What its national form opens with and its international form drops, or "".
	TrunkPrefix string
	// Returns whether a national number is a fixed line's.
	Fixed func(t *testing.T) func(national string) bool
	// Its tables of area codes, each with the code in area and the code without its trunk 0 in ndc.
	AreaTables []string
	// Whether phone draws a subscriber of its own, rather than phone-mobile's or phone-fixed's number.
	OwnSubscriber bool
}

// PhoneTables names the tables a locale draws its phone numbers from.
type PhoneTables struct {
	// Each of phone-fixed and phone-mobile that draws its area code from a table holding a subscriber, with that table.
	Subscriber map[string]string
	// The tables with a spaced code and its digits-only twin.
	Digits []string
	// Each table whose rows a choice picks by the length of their subscriber numbers, with the category holding the choice.
	LengthChoice map[string]string
}

type Address struct {
	// The country's geo module.
	Country fs.FS
	// Whether the address prints its region's abbreviation, not its name.
	RegionAbbreviated bool
	// The locality drawn most, or "" where the address prints its country's record whole, whose own tests check it.
	Largest string
}

const (
	slug = `[a-z0-9]+(-[a-z0-9]+)*`
	// URLPath matches the path of a locale's URL: up to two segments.
	URLPath = `(/` + slug + `){0,2}`
)

var (
	LowerWord       = regexp.MustCompile(`^\p{Ll}+$`)
	CapitalisedWord = regexp.MustCompile(`^\p{Lu}\p{Ll}+$`)
	AsciiWord       = regexp.MustCompile(`^[a-z]+$`)
	LatinFolds      = strings.NewReplacer("æ", "ae", "ø", "o", "å", "a")
	TrunkAreaTables = []string{"phone-fixed-prefix", "phone-mobile-prefix"}
)

type localeTest struct {
	name string
	has  func(l Locale) bool
	test func(t *testing.T, l Locale)
}

var localeTests = slices.Concat(addressTests, companyTests, dateTests, emailTests, everydayTests, personTests, phoneTests, uniqueTests, wordTests)

func ships(category string) func(l Locale) bool {
	return func(l Locale) bool { return slices.Contains(l.categories, category) }
}

// ProveLocale runs Prove, and each shared test that l has the field or ships the category for.
func ProveLocale(t *testing.T, l Locale) {
	l.drawEachCategory(t)
	l.categories = l.Module.categories(t)
	t.Run("CoversEachSharedCategoryTheModuleShipsOnce", l.coversEachSharedCategoryOnce)
	for _, shared := range localeTests {
		if shared.has(l) {
			t.Run(shared.name, func(t *testing.T) { shared.test(t, l) })
		}
	}
}

// Each category the shared tests cover, with the check that a locale's entry runs those tests.
var sharedCategories = map[string]func(l Locale) bool{
	"word": hasWords, "sentence": hasWords, "paragraph": hasWords,
	"month": hasCalendar, "weekday": hasCalendar,
	"price": hasEveryday, "time": hasEveryday, "url": hasEveryday, "username": hasEveryday, "color": hasEveryday,
	"first-name": hasNames, "last-name": hasNames,
	"person": hasPerson, "sex": hasPerson, "title": hasPerson,
	"company": hasCompany,
	"date":    hasDate,
	"email":   hasEmail,
	"phone":   hasPhone,
}

func (l Locale) coversEachSharedCategoryOnce(t *testing.T) {
	covered := slices.Clone(l.TestedElsewhere)
	for category, has := range sharedCategories {
		if has(l) {
			covered = append(covered, category)
		}
	}
	slices.Sort(covered)
	heldByOtherTestsAlone := func(category string) bool { return sharedCategories[category] == nil }
	if want := slices.DeleteFunc(slices.Clone(l.categories), heldByOtherTestsAlone); !slices.Equal(covered, want) {
		t.Errorf("fields and TestedElsewhere cover %q, want each shared category the module ships, once: %q", covered, want)
	}
}
