package plpl_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/larvit/fejkdata/internal/fejktest"
)

const polishPESELDraws = 20000

func eachPolishPESEL(t *testing.T, check func(got string)) {
	t.Helper()
	f := module.Generator(t)
	fejktest.EachDraw(polishPESELDraws, func() string { return fejktest.Fake(t, f, "pl_PL.pesel") }, check)
}

func TestPolishPESELIsElevenDigitsWithAValidDateAndCheckDigit(t *testing.T) {
	eachPolishPESEL(t, func(got string) {
		if !fejktest.ValidPESEL(got) {
			t.Fatalf("%q is not a valid PESEL", got)
		}
	})
}

func polishPESELBirth(got string) time.Time {
	yy, _ := strconv.Atoi(got[:2])
	mm, _ := strconv.Atoi(got[2:4])
	dd, _ := strconv.Atoi(got[4:6])
	year := 1900
	switch {
	case mm > 80:
		year, mm = 1800, mm-80
	case mm > 20:
		year, mm = 2000, mm-20
	}
	return time.Date(year+yy, time.Month(mm), dd, 0, 0, 0, 0, time.UTC)
}

func TestPolishPESELIsOfSomeoneBornInTheLastHundredYearsNotAfterToday(t *testing.T) {
	eachPolishPESEL(t, func(got string) {
		born := polishPESELBirth(got)
		if born.After(fejktest.TestDay) || born.Before(fejktest.TestDay.AddDate(-100, 0, 0)) {
			t.Fatalf("%q is of someone born %s, want a day in the 100 years up to %s", got, born.Format("2006-01-02"), fejktest.TestDay.Format("2006-01-02"))
		}
	})
}

// Eurostat's table demo_pjan, the population on 1 January 2025: 36,488,827 people aged 0 to 99, of
// whom 6,584,469 were under 18, 22,245,983 were 18 to 64 and 7,658,375 were 65 to 99.
func TestPolishPESELFollowsTheAgeBandsOfEurostatsPopulation(t *testing.T) {
	bands := map[string]int{}
	eachPolishPESEL(t, func(got string) {
		born := polishPESELBirth(got)
		age := fejktest.TestDay.Year() - born.Year()
		if born.AddDate(age, 0, 0).After(fejktest.TestDay) {
			age--
		}
		switch {
		case age < 18:
			bands["under 18"]++
		case age < 65:
			bands["18 to 64"]++
		default:
			bands["65 to 99"]++
		}
	})
	for band, want := range map[string]float64{"under 18": 18.05, "18 to 64": 60.97, "65 to 99": 20.99} {
		t.Run(band, func(t *testing.T) {
			if share := 100 * float64(bands[band]) / polishPESELDraws; share < want-1.5 || share > want+1.5 {
				t.Errorf("%s were %.1f%% of the numbers, want %.2f%% by Eurostat's population", band, share, want)
			}
		})
	}
}

func TestPolishPESELAgreesWithABoundSex(t *testing.T) {
	f := module.Generator(t)
	seen := map[string]bool{}
	fejktest.EachDraw(500, func() string {
		return fejktest.FakeTemplate(t, f, "{/pl_PL.sex as s}{s.code}|{/pl_PL.pesel.birth as b}{pesel(s.sex-digit.digit,b)}")
	}, func(got string) {
		sex, number, _ := strings.Cut(got, "|")
		seen[sex] = true
		if want := map[string]int{"m": 1, "f": 0}[sex]; len(number) != 11 || int(number[9]-'0')%2 != want || !fejktest.ValidPESEL(number) {
			t.Fatalf("%q: want a valid PESEL whose tenth digit is odd for a man and even for a woman", got)
		}
	})
	if !seen["m"] || !seen["f"] {
		t.Errorf("500 numbers drew the sexes %v, want both", seen)
	}
}
