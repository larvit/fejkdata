package data_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/larvit/fejkdata/internal/fejktest"
)

const rodneCisloDraws = 20000

// Eurostat's table demo_pjan, the population on 1 January 2025, as shares of the people aged 0 to 99
// who were under 18, 18 to 64 and 65 to 99: of Czechia's 10,908,523, 2,070,933, 6,582,680 and
// 2,254,910, and of Slovakia's 5,418,172, 1,025,875, 3,374,851 and 1,017,446.
var rodneCisloLocales = []struct {
	name   string
	shares map[string]float64
}{
	{"cs_CZ", map[string]float64{"under 18": 18.98, "18 to 64": 60.35, "65 to 99": 20.67}},
	{"sk_SK", map[string]float64{"under 18": 18.93, "18 to 64": 62.29, "65 to 99": 18.78}},
}

func eachRodneCislo(t *testing.T, locale string, check func(got string)) {
	t.Helper()
	f := shipped(t)
	fejktest.EachDraw(rodneCisloDraws, func() string { return fejktest.Fake(t, f, locale+".rodne-cislo") }, check)
}

func TestRodneCisloIsAValidNumberWithASlashAfterItsDate(t *testing.T) {
	for _, l := range rodneCisloLocales {
		t.Run(l.name, func(t *testing.T) {
			eachRodneCislo(t, l.name, func(got string) {
				if !fejktest.ValidRodneCislo(got) {
					t.Fatalf("%q is not a valid rodné číslo", got)
				}
			})
		})
	}
}

// A number of nine digits is of a birth before 1954, and one of ten digits is of 1954 or later, so
// the test reads the century from the length, as python-stdnum's cz.rc does, and takes the month
// without the 50 that marks a woman.
func rodneCisloBirth(t *testing.T, got string) (born time.Time, woman bool) {
	t.Helper()
	yy, _ := strconv.Atoi(got[:2])
	month, _ := strconv.Atoi(got[2:4])
	day, _ := strconv.Atoi(got[4:6])
	year := 1900 + yy
	if len(got) == 11 && yy < 54 {
		year += 100
	}
	born = time.Date(year, time.Month(month%50), day, 0, 0, 0, 0, time.UTC)
	if born.After(fejktest.TestDay) || born.Before(fejktest.TestDay.AddDate(-100, 0, 0)) {
		t.Fatalf("%q starts with a date of nobody born in the 100 years up to %s", got, fejktest.TestDay.Format("2006-01-02"))
	}
	return born, month > 50
}

func TestRodneCisloIsOfSomeoneBornInTheLastHundredYearsNotAfterToday(t *testing.T) {
	for _, l := range rodneCisloLocales {
		t.Run(l.name, func(t *testing.T) {
			eachRodneCislo(t, l.name, func(got string) { rodneCisloBirth(t, got) })
		})
	}
}

// `born` draws by birth year, so an age here is the difference of years.
func TestRodneCisloFollowsTheAgeBandsOfEurostatsPopulation(t *testing.T) {
	for _, l := range rodneCisloLocales {
		t.Run(l.name, func(t *testing.T) {
			bands := map[string]int{}
			eachRodneCislo(t, l.name, func(got string) {
				born, _ := rodneCisloBirth(t, got)
				age := fejktest.TestDay.Year() - born.Year()
				switch {
				case age < 18:
					bands["under 18"]++
				case age < 65:
					bands["18 to 64"]++
				default:
					bands["65 to 99"]++
				}
			})
			for band, want := range l.shares {
				if share := 100 * float64(bands[band]) / rodneCisloDraws; share < want-1.5 || share > want+1.5 {
					t.Errorf("%s were %.1f%% of the numbers, want %.2f%% by Eurostat's population", band, share, want)
				}
			}
		})
	}
}

func TestRodneCisloAgreesWithABoundSex(t *testing.T) {
	f := shipped(t)
	for _, l := range rodneCisloLocales {
		t.Run(l.name, func(t *testing.T) {
			template := "{/" + l.name + ".sex as s}{s.code}|{/" + l.name + ".rodne-cislo.birth as b}{rodnecislo(s.sex-digit.digit,b)}"
			seen := map[string]bool{}
			fejktest.EachDraw(500, func() string { return fejktest.FakeTemplate(t, f, template) }, func(got string) {
				sex, number, _ := strings.Cut(got, "|")
				seen[sex] = true
				if _, woman := rodneCisloBirth(t, number); woman != (sex == "f") || !fejktest.ValidRodneCislo(number) {
					t.Fatalf("%q: want a valid number whose month has 50 added for a woman only", got)
				}
			})
			if !seen["m"] || !seen["f"] {
				t.Errorf("500 numbers drew the sexes %v, want both", seen)
			}
		})
	}
}
