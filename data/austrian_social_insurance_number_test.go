package data_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/larvit/fejkdata/internal/fejktest"
)

const austrianSocialInsuranceNumberDraws = 20000

func eachAustrianSocialInsuranceNumber(t *testing.T, check func(got string)) {
	t.Helper()
	f := shipped(t)
	fejktest.EachDraw(austrianSocialInsuranceNumberDraws, func() string { return fejktest.Fake(t, f, "de_AT.social-insurance-number") }, check)
}

func TestAustrianSocialInsuranceNumberIsTenDigitsWithAValidCheckDigit(t *testing.T) {
	eachAustrianSocialInsuranceNumber(t, func(got string) {
		if !fejktest.ValidSocialInsuranceNumber(got) {
			t.Fatalf("%q is not a valid social insurance number", got)
		}
	})
}

// The number ends in the birth date as day, month and two digits of the year, so its century is not
// read from it: the draw is of someone born in the 100 years up to the test's day, and a date that
// exists in one of the two centuries that span them is what the test checks.
func TestAustrianSocialInsuranceNumberEndsInADateOfSomeoneBornInTheLastHundredYears(t *testing.T) {
	eachAustrianSocialInsuranceNumber(t, func(got string) {
		day, _ := strconv.Atoi(got[4:6])
		month, _ := strconv.Atoi(got[6:8])
		yy, _ := strconv.Atoi(got[8:])
		for _, year := range []int{1900 + yy, 2000 + yy} {
			born := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
			if born.Day() == day && born.Month() == time.Month(month) && !born.After(fejktest.TestDay) && !born.Before(fejktest.TestDay.AddDate(-100, 0, 0)) {
				return
			}
		}
		t.Fatalf("%q ends in a date of nobody born in the 100 years up to %s", got, fejktest.TestDay.Format("2006-01-02"))
	})
}

// Eurostat's table demo_pjan, the population on 1 January 2025: 9,195,525 people aged 0 to 99, of
// whom 1,580,505 were under 18, 5,757,031 were 18 to 64 and 1,857,989 were 65 to 99. A born call
// counts an age as the difference of two calendar years, so the test does. The two digits of the
// year leave the century of someone born in 1926 to 1999 or in 2000 to 2025 open, so the test reads
// the one that puts the person within 100 years.
func TestAustrianSocialInsuranceNumberFollowsTheAgeBandsOfEurostatsPopulation(t *testing.T) {
	bands := map[string]int{}
	eachAustrianSocialInsuranceNumber(t, func(got string) {
		yy, _ := strconv.Atoi(got[8:])
		year := 1900 + yy
		if fejktest.TestDay.Year()-year > 99 {
			year += 100
		}
		age := fejktest.TestDay.Year() - year
		switch {
		case age < 18:
			bands["under 18"]++
		case age < 65:
			bands["18 to 64"]++
		default:
			bands["65 to 99"]++
		}
	})
	for band, want := range map[string]float64{"under 18": 17.19, "18 to 64": 62.60, "65 to 99": 20.21} {
		t.Run(band, func(t *testing.T) {
			if share := 100 * float64(bands[band]) / austrianSocialInsuranceNumberDraws; share < want-1.5 || share > want+1.5 {
				t.Errorf("%s were %.1f%% of the numbers, want %.2f%% by Eurostat's population", band, share, want)
			}
		})
	}
}
