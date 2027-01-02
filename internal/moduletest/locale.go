package moduletest

import (
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Locale is what ProveLocale expects of a locale. Setting a field runs the shared tests that need it.
// sharedCategories lists the categories a locale must set a field for, or name in TestedElsewhere.
type Locale struct {
	Module
	// Its word tables by part of speech.
	Words map[string]WordTable
	// The fewest nouns word-noun holds, or 0 for the default of 20,000.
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
	// The shares of its URLs and of its emails at example.com, example.org or example.net, where 0 leaves the check out.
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
	// Whether to check that a username's last name is of its first name's sex. It needs a username, and a sex
	// column in last-name.tsv.
	LastNamesOfOneSex bool
}

type Person struct {
	SexWords map[string]string
	Titles   []string
	// Whether the last name is written before the first.
	LastNameFirst bool
	// Whether the last name is two names of the last-name table with a space between them.
	TwoLastNames bool
}

type Company struct {
	// The pattern every company name matches.
	Name *regexp.Regexp
	// The legal form whose names carry no abbreviation, left out where the country has none.
	Bare LegalForm
	// The legal forms whose names carry one.
	Marked []LegalForm
}

type LegalForm struct {
	// The register's code of the form.
	Code string
	// The last step of the form's path under company.
	Path string
	// What the form's names carry, or "" for the bare form.
	Abbreviation string
	// The source's count, or an even share of the group the source counts it in.
	Units int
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
	// Maps phone-fixed, phone-mobile or both to the table it draws its area code from, where that table has
	// a subscriber column.
	Subscriber map[string]string
	// The tables with a spaced code and its digits-only twin.
	Digits []string
	// Maps a table with a phone-subscriber-length column to the category that picks its rows by that length.
	LengthChoice map[string]string
}

type Address struct {
	// The country's geo module.
	Country fs.FS
	// Whether the address prints its region's abbreviation, not its name.
	RegionAbbreviated bool
	// The locality drawn most. Where it is "", the tests also don't check that an address's street, postal
	// code and locality are of one place, nor that a reference beside a name draws another address.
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

// ProveLocale draws each category, then runs each shared test whose field l sets or whose category the
// module ships. Under sharedOnce it leaves out a shared test whose home is another locale, unless the branch
// changed l's folder under data/.
func ProveLocale(t *testing.T, l Locale) {
	l.categories = l.Module.categories(t)
	if mistakes := append(l.fieldMistakes(), l.homeMistakes()...); mistakes != nil {
		t.Fatalf("the moduletest.Locale in %s's module_test.go:\n%s", l.Namespace, strings.Join(mistakes, "\n"))
	}
	l.drawEachCategory(t)
	changed, once := os.LookupEnv(sharedOnce)
	for _, shared := range localeTests {
		if shared.has(l) && runsShared(once, changed, l.Namespace, shared.name) {
			t.Run(shared.name, func(t *testing.T) { shared.test(t, l) })
		}
	}
}
