package roro_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/larvit/fejkdata/internal/fejktest"
)

const romanianCNPDraws = 20000

func eachRomanianCNP(t *testing.T, check func(got string)) {
	t.Helper()
	f := module.Generator(t)
	fejktest.EachDraw(romanianCNPDraws, func() string { return fejktest.Fake(t, f, "ro_RO.cnp") }, check)
}

func TestRomanianCNPIsThirteenDigitsWithAValidDateAndCheckDigit(t *testing.T) {
	eachRomanianCNP(t, func(got string) {
		if !fejktest.ValidCNP(got) {
			t.Fatalf("%q is not a valid CNP", got)
		}
	})
}

func romanianCNPBirth(got string) time.Time {
	century := map[byte]int{'1': 1900, '2': 1900, '3': 1800, '4': 1800, '5': 2000, '6': 2000}[got[0]]
	yy, _ := strconv.Atoi(got[1:3])
	mm, _ := strconv.Atoi(got[3:5])
	dd, _ := strconv.Atoi(got[5:7])
	return time.Date(century+yy, time.Month(mm), dd, 0, 0, 0, 0, time.UTC)
}

func TestRomanianCNPIsOfSomeoneBornInTheLastHundredYearsNotAfterToday(t *testing.T) {
	eachRomanianCNP(t, func(got string) {
		born := romanianCNPBirth(got)
		if born.After(fejktest.TestDay) || born.Before(fejktest.TestDay.AddDate(-100, 0, 0)) {
			t.Fatalf("%q is of someone born %s, want a day in the 100 years up to %s", got, born.Format("2006-01-02"), fejktest.TestDay.Format("2006-01-02"))
		}
	})
}

// Eurostat's table demo_pjan, the population on 1 January 2025: 19,040,358 people aged 0 to 99, of
// whom 3,610,644 were under 18, 11,570,353 were 18 to 64 and 3,859,361 were 65 to 99.
func TestRomanianCNPFollowsTheAgeBandsOfEurostatsPopulation(t *testing.T) {
	bands := map[string]int{}
	eachRomanianCNP(t, func(got string) {
		born := romanianCNPBirth(got)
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
	for band, want := range map[string]float64{"under 18": 18.96, "18 to 64": 60.77, "65 to 99": 20.27} {
		t.Run(band, func(t *testing.T) {
			if share := 100 * float64(bands[band]) / romanianCNPDraws; share < want-1.5 || share > want+1.5 {
				t.Errorf("%s were %.1f%% of the numbers, want %.2f%% by Eurostat's population", band, share, want)
			}
		})
	}
}

func TestRomanianCNPAgreesWithABoundSex(t *testing.T) {
	f := module.Generator(t)
	seen := map[string]bool{}
	fejktest.EachDraw(500, func() string {
		return fejktest.FakeTemplate(t, f, "{/ro_RO.sex as s}{s.code}|{/ro_RO.cnp.birth as b}{cnp(s.sex-digit.digit,b)}")
	}, func(got string) {
		sex, number, _ := strings.Cut(got, "|")
		seen[sex] = true
		if want := map[string]int{"m": 1, "f": 0}[sex]; len(number) != 13 || int(number[0]-'0')%2 != want || !fejktest.ValidCNP(number) {
			t.Fatalf("%q: want a valid CNP whose first digit is odd for a man and even for a woman", got)
		}
	})
	if !seen["m"] || !seen["f"] {
		t.Errorf("500 numbers drew the sexes %v, want both", seen)
	}
}
