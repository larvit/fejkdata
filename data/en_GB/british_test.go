package engb_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	engb "github.com/larvit/fejkdata/data/en_GB"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/moduletest"
)

// The sums of the counts that the ONS's tables 1 and 2 of "Baby names in England and Wales: from 1996"
// publish for each name over the years 1996 to 2025.
var onsFirstNameCounts = map[string]map[string]int{
	"f": {"Olivia": 125491, "Emily": 122568, "Jessica": 105392, "Amelia": 96967, "Anne-Marie": 399, "Alex": 3134},
	"m": {"Jack": 190333, "Thomas": 162238, "Oliver": 160351, "Muhammad": 78180, "Rhys": 24524, "John-Paul": 476, "Alex": 32972},
}

// The Number column of the NRS's table "All Surnames for 2025", with a capital letter after a leading Mc or O'.
var nrsLastNameCounts = map[string]int{"Smith": 1827, "Brown": 1248, "Wilson": 1205, "Taylor": 751, "Macdonald": 700, "Jones": 382, "McDonald": 496, "O'Brien": 123}

// The roots of the numbers Ofcom recommends for TV and radio drama, as Ofcom writes them, each followed by three digits.
var (
	britishDramaFixedRoots = []string{
		"0113 496 0", "0114 496 0", "0115 496 0", "0116 496 0", "0117 496 0", "0118 496 0", "0121 496 0", "0131 496 0",
		"0141 496 0", "0151 496 0", "0161 496 0", "020 7946 0", "0191 498 0", "028 9649 6", "029 2018 0", "01632 960",
	}
	britishDramaMobileRoots = []string{"07700 900"}
)

// The prefixes HMRC's National Insurance Manual, NIM39110, says are not to be used, except TN, which employers and the DWP used for temporary numbers.
var neverUsedNINOPrefixes = []string{"BG", "GB", "KN", "NK", "NT", "ZZ"}

func britishFixedPhone(*testing.T) func(n string) bool {
	return func(n string) bool { return !strings.HasPrefix(n, "07") }
}

func TestBritishFirstNamesAreTheONSsCountsOfTheYearsItPublishes(t *testing.T) {
	first := moduletest.NameCounts(t, engb.FS, "first-name")
	if len(first) != 2 {
		t.Fatalf("first-name.tsv holds sexes %v, want f and m", first)
	}
	for sex, names := range onsFirstNameCounts {
		for name, want := range names {
			t.Run(sex+"/"+name, func(t *testing.T) {
				if got := first[sex][name]; got != want {
					t.Errorf("%q of sex %q weighs %d, want the ONS's %d", name, sex, got, want)
				}
			})
		}
	}
	if len(first["f"]) < 23900 || len(first["m"]) < 18000 {
		t.Errorf("first-name.tsv holds %d girls' and %d boys' names, want nearly the ONS's 24,007 and 18,084", len(first["f"]), len(first["m"]))
	}
}

func TestBritishFirstNamesLeaveOutANameTheNamePatternRefuses(t *testing.T) {
	first := moduletest.NameCounts(t, engb.FS, "first-name")
	for _, name := range []string{"A.J.", "J.", "T.J.", "Md.", "A"} {
		if got := first["m"][name]; got != 0 {
			t.Errorf("%q weighs %d, want no row", name, got)
		}
	}
}

func TestBritishLastNamesAreTheNRSsCountsOf2025(t *testing.T) {
	last := moduletest.LastNameCounts(t, engb.FS)
	for name, want := range nrsLastNameCounts {
		t.Run(name, func(t *testing.T) {
			if got := last[name]; got != want {
				t.Errorf("%q weighs %d, want the NRS's %d", name, got, want)
			}
		})
	}
	if len(last) < 2050 {
		t.Errorf("last-name.tsv holds %d names, want nearly the 2,071 of the NRS's table", len(last))
	}
}

func TestBritishLastNameUnderItsKeyReadsItsCount(t *testing.T) {
	if got := fejktest.FakeTemplate(t, module.Generator(t), "{/en_GB.last-name[Smith].count}"); got != "1827" {
		t.Errorf("Smith has the count %q, want the NRS's 1827", got)
	}
}

func TestBritishTitlesAreTheOnesBritishEnglishWritesWithoutAPeriod(t *testing.T) {
	f := module.Generator(t, fejkdata.WithSeed(4))
	seen := fejktest.TallyDraws(4000, func() string { return fejktest.FakeTemplate(t, f, "{/en_GB.title}") })
	for _, title := range []string{"Mr", "Mrs", "Miss", "Ms", "Dr"} {
		if seen[title] == 0 {
			t.Errorf("4000 titles never drew %q", title)
		}
	}
	if len(seen) != 5 {
		t.Errorf("titles drew %v, want only Mr, Mrs, Miss, Ms and Dr", seen)
	}
}

func TestShippedBritishPhoneLiesInARangeOfcomKeepsForDrama(t *testing.T) {
	roots := map[string]bool{}
	for _, r := range append(append([]string{}, britishDramaFixedRoots...), britishDramaMobileRoots...) {
		roots[r] = true
	}
	digits := regexp.MustCompile(`^\d{3}$`)
	module.EachPhone(t, func(n string) {
		if len(n) < 3 || !roots[n[:len(n)-3]] || !digits.MatchString(n[len(n)-3:]) {
			t.Fatalf("phone %q is not a root Ofcom keeps for drama and three digits", n)
		}
	})
}

func TestShippedBritishPhoneTablesHoldEveryDramaRange(t *testing.T) {
	for kind, want := range map[string][]string{"fixed": britishDramaFixedRoots, "mobile": britishDramaMobileRoots} {
		t.Run(kind, func(t *testing.T) {
			f := module.Generator(t, fejkdata.WithSeed(3))
			seen := fejktest.TallyDraws(3000, func() string {
				n := fejktest.Fake(t, f, "en_GB.phone-"+kind)
				return n[:len(n)-3]
			})
			for _, root := range want {
				if seen[root] == 0 {
					t.Errorf("3000 phone-%s numbers never drew the root %q", kind, root)
				}
			}
			if len(seen) != len(want) {
				t.Errorf("phone-%s drew the roots %v, want only Ofcom's %q", kind, seen, want)
			}
		})
	}
}

func TestBritishNationalInsuranceNumberTakesAPrefixHMRCNeverUses(t *testing.T) {
	shape := regexp.MustCompile(`^(` + strings.Join(neverUsedNINOPrefixes, "|") + `) \d{2} \d{2} \d{2} [A-D]$`)
	f := module.Generator(t, fejkdata.WithSeed(6))
	seen := fejktest.TallyDraws(3000, func() string { return fejktest.Fake(t, f, "en_GB.national-insurance-number") })
	prefixes, suffixes := map[string]bool{}, map[string]bool{}
	for n := range seen {
		if !shape.MatchString(n) {
			t.Fatalf("%q is not a never-used prefix, three pairs of digits and a suffix from A to D, spaced as HMRC writes it", n)
		}
		prefixes[n[:2]], suffixes[n[len(n)-1:]] = true, true
	}
	if len(prefixes) != len(neverUsedNINOPrefixes) || len(suffixes) != 4 {
		t.Errorf("3000 numbers drew the prefixes %v and the suffixes %v, want all %d prefixes and A to D", prefixes, suffixes, len(neverUsedNINOPrefixes))
	}
}

func TestTitleAgreesWithSex(t *testing.T) { module.EnglishTitleAgreesWithSex(t) }

func TestSexIsSelectable(t *testing.T) { module.EnglishSexIsSelectable(t) }
