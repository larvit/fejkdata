package moduletest

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/fejktest"
)

func hasPhone(l Locale) bool { return l.Phone != nil }

func hasPhoneAreaTables(l Locale) bool { return hasPhone(l) && l.Phone.AreaTables != nil }

func drawsSubscribersOfATable(l Locale) bool { return len(l.PhoneTables.Subscriber) > 0 }

func holdsADigitsColumn(l Locale) bool { return len(l.PhoneTables.Digits) > 0 }

func weighsPhoneLengths(l Locale) bool { return len(l.PhoneTables.LengthChoice) > 0 }

func drawsItsPhonesSubscriber(l Locale) bool { return hasPhone(l) && l.Phone.OwnSubscriber }

func (m Module) EachPhone(t *testing.T, check func(n string)) {
	t.Helper()
	f := m.Generator(t, fejkdata.WithSeed(11))
	fejktest.EachDraw(30000, func() string { return fejktest.Fake(t, f, m.Namespace+".phone") }, check)
}

func digitShape(number string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return '9'
		}
		return r
	}, number)
}

var e164 = regexp.MustCompile(`\A\+[1-9]\d{1,14}\z`)

// subscriberLengths returns how many digits each subscriber cell of a table draws, by the cell's text.
func (m Module) subscriberLengths(t *testing.T, table string, rows []map[string]string) map[string]map[int]bool {
	t.Helper()
	f, lengths := m.Generator(t, fejkdata.WithSeed(3)), map[string]map[int]bool{}
	for _, row := range rows {
		if lengths[row["subscriber"]] != nil {
			continue
		}
		drawn := map[int]bool{}
		fejktest.EachDraw(400, func() string {
			return fejktest.Fake(t, f, m.Namespace+"."+table+"["+row["area"]+"].subscriber")
		}, func(s string) { drawn[len(fejktest.DigitsOnly(s))] = true })
		lengths[row["subscriber"]] = drawn
	}
	return lengths
}

var lengthSelector = regexp.MustCompile(`phone-subscriber-length\[([^\]]+)\]`)

var phoneTests = []localeTest{
	{"PhoneIsMobileTenTimesAsOftenAsFixed", hasPhone, func(t *testing.T, l Locale) {
		isFixed := l.Phone.Fixed(t)
		var fixed int
		l.EachPhone(t, func(n string) {
			if isFixed(n) {
				fixed++
			}
		})
		if fixed < 2580 || fixed > 2880 {
			t.Fatalf("30000 phones drew %d fixed, want about an eleventh, 2727 give or take 150", fixed)
		}
	}},
	{"PhoneAreaNdcIsItsCodeWithoutTheTrunkZero", hasPhoneAreaTables, func(t *testing.T, l Locale) {
		for _, table := range l.Phone.AreaTables {
			t.Run(table, func(t *testing.T) {
				for _, row := range fejktest.TSVRows(t, l.FS, table+".tsv") {
					if !strings.HasPrefix(row["area"], "0") || row["ndc"] != row["area"][1:] {
						t.Errorf("%s area %q has ndc %q, want the code without the trunk 0", table, row["area"], row["ndc"])
					}
				}
			})
		}
	}},
	{"PhoneInternationalIsItsCallingCodeAndItsNationalForm", hasPhone, func(t *testing.T, l Locale) {
		for _, path := range []string{"phone", "phone-mobile", "phone-fixed"} {
			t.Run(path, func(t *testing.T) {
				f := l.Generator(t, fejkdata.WithSeed(5))
				fejktest.EachDraw(300, fejktest.DrawTemplate(t, f, "{/"+l.Namespace+"."+path+" as p}{p}|{p.national}|{p.international}"), func(got string) {
					parts := strings.Split(got, "|")
					if len(parts) != 3 || parts[0] != parts[1] {
						t.Fatalf("%q: want the national form twice, then the international one", got)
					}
					if parts[2] != l.CallingCode+" "+strings.TrimPrefix(parts[0], l.Phone.TrunkPrefix) {
						t.Fatalf("%q: want %s and the national form behind it, without its trunk prefix %q", got, l.CallingCode, l.Phone.TrunkPrefix)
					}
				})
			})
		}
	}},
	{"PhoneMobileAndFixedDrawOnlyTheirOwnKind", hasPhone, func(t *testing.T, l Locale) {
		isFixed := l.Phone.Fixed(t)
		shapes := map[string]bool{}
		fp := l.Generator(t, fejkdata.WithSeed(12))
		fejktest.EachDraw(150000, func() string { return fejktest.Fake(t, fp, l.Namespace+".phone") }, func(n string) { shapes[digitShape(n)] = true })
		f := l.Generator(t, fejkdata.WithSeed(11))
		for path, wantFixed := range map[string]bool{"phone-mobile": false, "phone-fixed": true} {
			fejktest.EachDraw(3000, func() string { return fejktest.Fake(t, f, l.Namespace+"."+path) }, func(n string) {
				if isFixed(n) != wantFixed {
					t.Fatalf("%s.%s drew %q, which is fixed: %v, want %v", l.Namespace, path, n, isFixed(n), wantFixed)
				}
				if !shapes[digitShape(n)] {
					t.Fatalf("%s.%s drew %q, whose grouping and length %q %s.phone never draws", l.Namespace, path, n, digitShape(n), l.Namespace)
				}
			})
		}
	}},
	{"PhoneWithItsOwnSubscriberDrawsOnlyAShapeItsMobileOrFixedDraws", drawsItsPhonesSubscriber, func(t *testing.T, l Locale) {
		shapes := map[string]bool{}
		f := l.Generator(t, fejkdata.WithSeed(13))
		for _, path := range []string{"phone-mobile", "phone-fixed"} {
			fejktest.EachDraw(30000, func() string { return fejktest.Fake(t, f, l.Namespace+"."+path) }, func(n string) { shapes[digitShape(n)] = true })
		}
		l.EachPhone(t, func(n string) {
			if !shapes[digitShape(n)] {
				t.Fatalf("%s.phone drew %q, whose grouping and length %q neither phone-mobile nor phone-fixed draws", l.Namespace, n, digitShape(n))
			}
		})
	}},
	{"PhoneE164IsItsInternationalFormWithoutSpacesAndItsNationalNumberBehindTheCallingCode", ships("phone-mobile"), func(t *testing.T, l Locale) {
		for _, path := range []string{"phone-mobile", "phone-fixed"} {
			t.Run(path, func(t *testing.T) {
				f := l.Generator(t, fejkdata.WithSeed(7))
				fejktest.EachDraw(2000, fejktest.DrawTemplate(t, f, "{/"+l.Namespace+"."+path+" as p}{p}|{p.international}|{p.e164}|{p.national-number}"), func(got string) {
					parts := strings.Split(got, "|")
					if len(parts) != 4 {
						t.Fatalf("%q: want the national form, the international one, e164 and national-number", got)
					}
					national, international, number, nationalNumber := parts[0], parts[1], parts[2], parts[3]
					if number != strings.ReplaceAll(international, " ", "") || !e164.MatchString(number) {
						t.Fatalf("%q: want e164 to be the international form without its spaces, a + and at most 15 digits", got)
					}
					if nationalNumber == "" || nationalNumber != fejktest.DigitsOnly(nationalNumber) || number != l.CallingCode+nationalNumber {
						t.Fatalf("%q: want national-number to be digits, and e164 to be %s and those digits", got, l.CallingCode)
					}
					if !strings.HasSuffix(fejktest.DigitsOnly(national), nationalNumber) {
						t.Fatalf("%q: want the national form to end in the digits of national-number", got)
					}
				})
			})
		}
	}},
	{"PhoneNationalNumberIsAnAreaCodeOfItsTableAndASubscriberOfThatCodesLength", drawsSubscribersOfATable, func(t *testing.T, l Locale) {
		for path, table := range l.PhoneTables.Subscriber {
			t.Run(l.Namespace+"."+path, func(t *testing.T) {
				rows := fejktest.TSVRows(t, l.FS, table+".tsv")
				f := l.Generator(t, fejkdata.WithSeed(3))
				lengths := l.subscriberLengths(t, table, rows)
				byCode := map[string]map[int]bool{}
				for _, row := range rows {
					if row["ndc"] == "" || row["subscriber"] == "" {
						t.Fatalf("%s holds a row without an ndc or a subscriber: %v", table, row)
					}
					byCode[fejktest.DigitsOnly(row["ndc"])] = lengths[row["subscriber"]]
				}
				fejktest.EachDraw(3000, func() string { return fejktest.Fake(t, f, l.Namespace+"."+path+".national-number") }, func(n string) {
					for i := 1; i < len(n); i++ {
						if byCode[n[:i]][len(n)-i] {
							return
						}
					}
					t.Fatalf("national-number %q opens with no code of %s that takes a subscriber of the digits behind it", n, table)
				})
			})
		}
	}},
	{"PhoneDigitsColumnIsItsColumnWithoutSpaces", holdsADigitsColumn, func(t *testing.T, l Locale) {
		for _, table := range l.PhoneTables.Digits {
			t.Run(table, func(t *testing.T) {
				for _, row := range fejktest.TSVRows(t, l.FS, table+".tsv") {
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
	}},
	{"PhoneSubscriberLengthIsWhatTheRowsSubscriberDraws", weighsPhoneLengths, func(t *testing.T, l Locale) {
		for table := range l.PhoneTables.LengthChoice {
			t.Run(table, func(t *testing.T) {
				rows := fejktest.TSVRows(t, l.FS, table+".tsv")
				lengths := l.subscriberLengths(t, table, rows)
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
	}},
	{"PhoneChoiceWeighsEachSubscriberLengthByItsRows", weighsPhoneLengths, func(t *testing.T, l Locale) {
		for table, choice := range l.PhoneTables.LengthChoice {
			t.Run(table, func(t *testing.T) {
				rows := map[string]float64{}
				for _, row := range fejktest.TSVRows(t, l.FS, table+".tsv") {
					rows[row["phone-subscriber-length"]]++
				}
				items := ReadJSON[[]struct {
					Format string
					Weight float64
				}](t, l.FS, choice+".json")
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
	}},
}

// DrawsPhonePrefixes fails t unless every draw of the path matches shape and the first group that matched takes
// each of the space-separated prefixes in want, and no other.
func (m Module) DrawsPhonePrefixes(t *testing.T, path string, shape *regexp.Regexp, want string) {
	t.Helper()
	f, drawn := m.Generator(t, fejkdata.WithSeed(19)), map[string]bool{}
	fejktest.EachDraw(30000, func() string { return fejktest.Fake(t, f, m.Namespace+"."+path) }, func(n string) {
		match := shape.FindStringSubmatch(n)
		if match == nil {
			t.Fatalf("%s.%s drew %q, which the numbering plan does not allot as %s", m.Namespace, path, n, shape)
		}
		for _, prefix := range match[1:] {
			if prefix != "" {
				drawn[prefix] = true
				break
			}
		}
	})
	got := make([]string, 0, len(drawn))
	for prefix := range drawn {
		got = append(got, prefix)
	}
	wanted := strings.Fields(want)
	sort.Strings(got)
	sort.Strings(wanted)
	if strings.Join(got, " ") != strings.Join(wanted, " ") {
		t.Errorf("%s.%s drew the prefixes %q, want %q", m.Namespace, path, got, wanted)
	}
}
