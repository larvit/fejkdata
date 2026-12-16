package data_test

import (
	"encoding/json"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/fejktest"
)

func hasPhone(l shippedLocale) bool { return l.phone != nil }

func hasPhoneAreaTables(l shippedLocale) bool { return hasPhone(l) && l.phone.areaTables != nil }

func eachPhone(t *testing.T, locale string, check func(n string)) {
	t.Helper()
	f := shipped(t, fejkdata.WithSeed(11))
	fejktest.EachDraw(30000, func() string { return fejktest.Fake(t, f, locale+".phone") }, check)
}

func TestLocalePhoneIsMobileTenTimesAsOftenAsFixed(t *testing.T) {
	t.Parallel()
	eachLocale(t, hasPhone, func(t *testing.T, l shippedLocale) {
		isFixed := l.phone.fixed(t)
		var fixed int
		eachPhone(t, l.name, func(n string) {
			if isFixed(n) {
				fixed++
			}
		})
		if fixed < 2580 || fixed > 2880 {
			t.Fatalf("30000 phones drew %d fixed, want about an eleventh, 2727 give or take 150", fixed)
		}
	})
}

func TestLocalePhoneAreaNdcIsItsCodeWithoutTheTrunkZero(t *testing.T) {
	eachLocale(t, hasPhoneAreaTables, func(t *testing.T, l shippedLocale) {
		for _, table := range l.phone.areaTables {
			t.Run(table, func(t *testing.T) {
				for _, row := range fejktest.TSVRows(t, l.name+"/"+table+".tsv") {
					if !strings.HasPrefix(row["area"], "0") || row["ndc"] != row["area"][1:] {
						t.Errorf("%s area %q has ndc %q, want the code without the trunk 0", table, row["area"], row["ndc"])
					}
				}
			})
		}
	})
}

func TestLocalePhoneInternationalIsItsCallingCodeAndItsNationalForm(t *testing.T) {
	t.Parallel()
	eachLocale(t, hasPhone, func(t *testing.T, l shippedLocale) {
		for _, path := range []string{"phone", "phone-mobile", "phone-fixed"} {
			t.Run(path, func(t *testing.T) {
				f := shipped(t, fejkdata.WithSeed(5))
				fejktest.EachDraw(300, fejktest.DrawTemplate(t, f, "{/"+l.name+"."+path+" as p}{p}|{p.national}|{p.international}"), func(got string) {
					parts := strings.Split(got, "|")
					if len(parts) != 3 || parts[0] != parts[1] {
						t.Fatalf("%q: want the national form twice, then the international one", got)
					}
					if parts[2] != l.phone.callingCode+" "+strings.TrimPrefix(parts[0], l.phone.trunkPrefix) {
						t.Fatalf("%q: want %s and the national form behind it, without its trunk prefix %q", got, l.phone.callingCode, l.phone.trunkPrefix)
					}
				})
			})
		}
	})
}

func TestLocalePhoneMobileAndFixedDrawOnlyTheirOwnKind(t *testing.T) {
	t.Parallel()
	eachLocale(t, hasPhone, func(t *testing.T, l shippedLocale) {
		t.Parallel()
		isFixed := l.phone.fixed(t)
		shapes := map[string]bool{}
		fp := shipped(t, fejkdata.WithSeed(12))
		fejktest.EachDraw(150000, func() string { return fejktest.Fake(t, fp, l.name+".phone") }, func(n string) { shapes[digitShape(n)] = true })
		f := shipped(t, fejkdata.WithSeed(11))
		for path, wantFixed := range map[string]bool{"phone-mobile": false, "phone-fixed": true} {
			fejktest.EachDraw(3000, func() string { return fejktest.Fake(t, f, l.name+"."+path) }, func(n string) {
				if isFixed(n) != wantFixed {
					t.Fatalf("%s.%s drew %q, which is fixed: %v, want %v", l.name, path, n, isFixed(n), wantFixed)
				}
				if !shapes[digitShape(n)] {
					t.Fatalf("%s.%s drew %q, whose grouping and length %q %s.phone never draws", l.name, path, n, digitShape(n), l.name)
				}
			})
		}
	})
}

func TestLocalePhoneWithItsOwnSubscriberDrawsOnlyAShapeItsMobileOrFixedDraws(t *testing.T) {
	t.Parallel()
	for _, locale := range []string{"da_DK", "nb_NO"} {
		t.Run(locale, func(t *testing.T) {
			shapes := map[string]bool{}
			f := shipped(t, fejkdata.WithSeed(13))
			for _, path := range []string{"phone-mobile", "phone-fixed"} {
				fejktest.EachDraw(30000, func() string { return fejktest.Fake(t, f, locale+"."+path) }, func(n string) { shapes[digitShape(n)] = true })
			}
			eachPhone(t, locale, func(n string) {
				if !shapes[digitShape(n)] {
					t.Fatalf("%s.phone drew %q, whose grouping and length %q neither %s.phone-mobile nor %s.phone-fixed draws", locale, n, digitShape(n), locale, locale)
				}
			})
		})
	}
}

func digitShape(number string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return '9'
		}
		return r
	}, number)
}

func TestNynorskPhoneMobileAndFixedAreBokmalsOwn(t *testing.T) {
	isFixed := norwegianFixedPhone(t)
	f := shipped(t, fejkdata.WithSeed(11))
	for path, wantFixed := range map[string]bool{"phone-mobile": false, "phone-fixed": true} {
		fejktest.EachDraw(500, fejktest.DrawTemplate(t, f, "{/nn_NO."+path+" as p}{p}|{p.international}"), func(got string) {
			national, international, _ := strings.Cut(got, "|")
			if isFixed(national) != wantFixed || international != "+47 "+national {
				t.Fatalf("nn_NO.%s drew %q, want a Norwegian number that is fixed: %v and its +47 form", path, got, wantFixed)
			}
		})
	}
}

// The territory whose calling code a locale's numbers open with.
var phoneTerritories = map[string]string{
	"da_DK": "DK", "de_DE": "DE", "en_GB": "GB", "en_US": "US", "et_EE": "EE", "fi_FI": "FI",
	"fr_FR": "FR", "lt_LT": "LT", "lv_LV": "LV", "nb_NO": "NO", "nn_NO": "NO", "sv_SE": "SE",
}

var e164 = regexp.MustCompile(`\A\+[1-9]\d{1,14}\z`)

func eachPhoneKind(t *testing.T, test func(t *testing.T, locale, path string)) {
	t.Helper()
	eachLocale(t, ships(t, "phone-mobile"), func(t *testing.T, l shippedLocale) {
		for _, path := range []string{"phone-mobile", "phone-fixed"} {
			t.Run(path, func(t *testing.T) { test(t, l.name, path) })
		}
	})
}

func TestLocalePhoneE164IsItsInternationalFormWithoutSpacesAndItsNationalNumberBehindTheCallingCode(t *testing.T) {
	t.Parallel()
	eachPhoneKind(t, func(t *testing.T, locale, path string) {
		territory, ok := phoneTerritories[locale]
		if !ok {
			t.Fatalf("%s ships phone-mobile, and phoneTerritories names no territory for it", locale)
		}
		f := shipped(t, fejkdata.WithSeed(7))
		callingCode := "+" + fejktest.Fake(t, f, "misc.territory["+territory+"].calling-code")
		fejktest.EachDraw(2000, fejktest.DrawTemplate(t, f, "{/"+locale+"."+path+" as p}{p}|{p.international}|{p.e164}|{p.national-number}"), func(got string) {
			parts := strings.Split(got, "|")
			if len(parts) != 4 {
				t.Fatalf("%q: want the national form, the international one, e164 and national-number", got)
			}
			national, international, number, nationalNumber := parts[0], parts[1], parts[2], parts[3]
			if number != strings.ReplaceAll(international, " ", "") || !e164.MatchString(number) {
				t.Fatalf("%q: want e164 to be the international form without its spaces, a + and at most 15 digits", got)
			}
			if nationalNumber == "" || nationalNumber != fejktest.DigitsOnly(nationalNumber) || number != callingCode+nationalNumber {
				t.Fatalf("%q: want national-number to be digits, and e164 to be %s and those digits", got, callingCode)
			}
			if !strings.HasSuffix(fejktest.DigitsOnly(national), nationalNumber) {
				t.Fatalf("%q: want the national form to end in the digits of national-number", got)
			}
		})
	})
}

// Each phone-mobile and phone-fixed that draws its area code from a table holding a subscriber, with that table.
var phoneSubscriberTables = []struct{ locale, path, table string }{
	{"de_DE", "phone-fixed", "phone-fixed-prefix"},
	{"de_DE", "phone-mobile", "phone-mobile-prefix"},
	{"en_GB", "phone-fixed", "phone-fixed-prefix"},
	{"en_GB", "phone-mobile", "phone-mobile-prefix"},
	{"fi_FI", "phone-fixed", "phone-fixed-prefix"},
	{"fi_FI", "phone-mobile", "phone-mobile-prefix"},
	{"fr_FR", "phone-fixed", "phone-fixed-prefix"},
	{"fr_FR", "phone-mobile", "phone-mobile-prefix"},
	{"lt_LT", "phone-fixed", "phone-fixed-prefix"},
	{"lt_LT", "phone-mobile", "phone-mobile-prefix"},
	{"sv_SE", "phone-fixed", "phone-area"},
}

// How many digits each subscriber cell of a table draws, by the cell's text.
func subscriberLengths(t *testing.T, f *fejkdata.Generator, locale, table string, rows []map[string]string) map[string]map[int]bool {
	t.Helper()
	lengths := map[string]map[int]bool{}
	for _, row := range rows {
		if lengths[row["subscriber"]] != nil {
			continue
		}
		drawn := map[int]bool{}
		fejktest.EachDraw(400, func() string {
			return fejktest.Fake(t, f, locale+"."+table+"["+row["area"]+"].subscriber")
		}, func(s string) { drawn[len(fejktest.DigitsOnly(s))] = true })
		lengths[row["subscriber"]] = drawn
	}
	return lengths
}

func TestLocalePhoneNationalNumberIsAnAreaCodeOfItsTableAndASubscriberOfThatCodesLength(t *testing.T) {
	t.Parallel()
	for _, l := range phoneSubscriberTables {
		t.Run(l.locale+"."+l.path, func(t *testing.T) {
			rows := fejktest.TSVRows(t, l.locale+"/"+l.table+".tsv")
			f := shipped(t, fejkdata.WithSeed(3))
			lengths := subscriberLengths(t, f, l.locale, l.table, rows)
			byCode := map[string]map[int]bool{}
			for _, row := range rows {
				if row["ndc"] == "" || row["subscriber"] == "" {
					t.Fatalf("%s holds a row without an ndc or a subscriber: %v", l.table, row)
				}
				byCode[fejktest.DigitsOnly(row["ndc"])] = lengths[row["subscriber"]]
			}
			fejktest.EachDraw(3000, func() string { return fejktest.Fake(t, f, l.locale+"."+l.path+".national-number") }, func(n string) {
				for i := 1; i < len(n); i++ {
					if byCode[n[:i]][len(n)-i] {
						return
					}
				}
				t.Fatalf("national-number %q opens with no code of %s that takes a subscriber of the digits behind it", n, l.table)
			})
		})
	}
}

func TestLocalePhoneDigitsColumnIsItsColumnWithoutSpaces(t *testing.T) {
	for locale, tables := range map[string][]string{
		"da_DK": {"phone-fixed-prefix", "phone-mobile-prefix"},
		"nb_NO": {"phone-fixed-prefix", "phone-mobile-prefix"},
		"en_GB": {"phone-fixed-prefix"},
		"fr_FR": {"phone-fixed-prefix", "phone-mobile-prefix"},
	} {
		for _, table := range tables {
			t.Run(locale+"."+table, func(t *testing.T) {
				for _, row := range fejktest.TSVRows(t, locale+"/"+table+".tsv") {
					spaced, ok := row["ndc"]
					column := "ndc-digits"
					if !ok {
						spaced, column = row["prefix"], "prefix-digits"
					}
					if digits, ok := row[column]; !ok || digits != strings.ReplaceAll(spaced, " ", "") {
						t.Fatalf("%q has %s %q, want it without its spaces", spaced, column, digits)
					}
				}
			})
		}
	}
}

// The tables whose rows a choice picks by the length of their subscriber numbers, and the file holding the choice.
var phoneLengthTables = []struct{ locale, table, choice string }{
	{"fi_FI", "phone-fixed-prefix", "phone-fixed"},
	{"fi_FI", "phone-mobile-prefix", "phone-mobile"},
	{"lt_LT", "phone-fixed-prefix", "phone-fixed"},
	{"sv_SE", "phone-area", "phone-fixed"},
}

func TestLocalePhoneSubscriberLengthIsWhatTheRowsSubscriberDraws(t *testing.T) {
	for _, l := range phoneLengthTables {
		t.Run(l.locale+"."+l.table, func(t *testing.T) {
			rows := fejktest.TSVRows(t, l.locale+"/"+l.table+".tsv")
			lengths := subscriberLengths(t, shipped(t, fejkdata.WithSeed(3)), l.locale, l.table, rows)
			for _, row := range rows {
				shortest, longest, ranged := strings.Cut(row["phone-subscriber-length"], "-")
				if !ranged {
					longest = shortest
				}
				low, _ := strconv.Atoi(shortest)
				high, _ := strconv.Atoi(longest)
				drawn := lengths[row["subscriber"]]
				for n := range drawn {
					if n < low || n > high {
						t.Fatalf("area %s is of length %q, and its subscriber drew %d digits", row["area"], row["phone-subscriber-length"], n)
					}
				}
				if low == 0 || !drawn[low] || !drawn[high] {
					t.Fatalf("area %s is of length %q, and its subscriber never drew both ends of it", row["area"], row["phone-subscriber-length"])
				}
			}
		})
	}
}

var lengthSelector = regexp.MustCompile(`phone-subscriber-length\[([^\]]+)\]`)

func TestLocalePhoneChoiceWeighsEachSubscriberLengthByItsRows(t *testing.T) {
	for _, l := range phoneLengthTables {
		t.Run(l.locale+"."+l.table, func(t *testing.T) {
			rows := map[string]float64{}
			for _, row := range fejktest.TSVRows(t, l.locale+"/"+l.table+".tsv") {
				rows[row["phone-subscriber-length"]]++
			}
			src, err := os.ReadFile(l.locale + "/" + l.choice + ".json")
			if err != nil {
				t.Fatal(err)
			}
			var items []struct {
				Format string
				Weight float64
			}
			if err := json.Unmarshal(src, &items); err != nil {
				t.Fatal(err)
			}
			weights := map[string]float64{}
			for _, item := range items {
				m := lengthSelector.FindStringSubmatch(item.Format)
				if m == nil {
					t.Fatalf("item %q selects no phone-subscriber-length", item.Format)
				}
				weights[m[1]] += item.Weight
			}
			if len(weights) != len(rows) {
				t.Fatalf("the choice weighs %v, and the table's rows count %v", weights, rows)
			}
			for length, n := range rows {
				if weights[length] != n {
					t.Fatalf("length %s weighs %v, want its %v rows, so every area code is drawn as often", length, weights[length], n)
				}
			}
		})
	}
}
