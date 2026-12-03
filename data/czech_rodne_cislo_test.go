package data_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/larvit/fejkdata/internal/fejktest"
)

const czechRodneCisloDraws = 20000

func eachCzechRodneCislo(t *testing.T, check func(got string)) {
	t.Helper()
	f := shipped(t)
	fejktest.EachDraw(czechRodneCisloDraws, func() string { return fejktest.Fake(t, f, "cs_CZ.rodne-cislo") }, check)
}

func TestCzechRodneCisloIsAValidNumberWithASlashAfterItsDate(t *testing.T) {
	eachCzechRodneCislo(t, func(got string) {
		if !fejktest.ValidRodneCislo(got) {
			t.Fatalf("%q is not a valid rodné číslo", got)
		}
	})
}

// A number of nine digits is of a birth before 1954, and one of ten digits is of 1954 or later, so
// the test reads the century from the length, as python-stdnum's cz.rc does, and takes the month
// without the 50 that marks a woman.
func czechRodneCisloBirth(t *testing.T, got string) (born time.Time, woman bool) {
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

func TestCzechRodneCisloIsOfSomeoneBornInTheLastHundredYearsNotAfterToday(t *testing.T) {
	eachCzechRodneCislo(t, func(got string) { czechRodneCisloBirth(t, got) })
}

// Eurostat's table demo_pjan, the population on 1 January 2025: 10,908,523 people aged 0 to 99, of
// whom 2,070,933 were under 18, 6,582,680 were 18 to 64 and 2,254,910 were 65 to 99. `born` draws
// by birth year, so an age here is the difference of years.
func TestCzechRodneCisloFollowsTheAgeBandsOfEurostatsPopulation(t *testing.T) {
	bands := map[string]int{}
	eachCzechRodneCislo(t, func(got string) {
		born, _ := czechRodneCisloBirth(t, got)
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
	for band, want := range map[string]float64{"under 18": 18.98, "18 to 64": 60.35, "65 to 99": 20.67} {
		t.Run(band, func(t *testing.T) {
			if share := 100 * float64(bands[band]) / czechRodneCisloDraws; share < want-1.5 || share > want+1.5 {
				t.Errorf("%s were %.1f%% of the numbers, want %.2f%% by Eurostat's population", band, share, want)
			}
		})
	}
}

func TestCzechRodneCisloAgreesWithABoundSex(t *testing.T) {
	f := shipped(t)
	seen := map[string]bool{}
	fejktest.EachDraw(500, func() string {
		return fejktest.FakeTemplate(t, f, "{/cs_CZ.sex as s}{s.code}|{/cs_CZ.rodne-cislo.birth as b}{rodnecislo(s.sex-digit.digit,b)}")
	}, func(got string) {
		sex, number, _ := strings.Cut(got, "|")
		seen[sex] = true
		if _, woman := czechRodneCisloBirth(t, number); woman != (sex == "f") || !fejktest.ValidRodneCislo(number) {
			t.Fatalf("%q: want a valid number whose month has 50 added for a woman only", got)
		}
	})
	if !seen["m"] || !seen["f"] {
		t.Errorf("500 numbers drew the sexes %v, want both", seen)
	}
}
