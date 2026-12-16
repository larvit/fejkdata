package frlu_test

import (
	"testing"
	"time"

	"github.com/larvit/fejkdata/internal/fejktest"
)

const luxembourgishNationalIdentificationNumberDraws = 20000

func eachLuxembourgishNationalIdentificationNumber(t *testing.T, check func(got string)) {
	t.Helper()
	f := module.Generator(t)
	fejktest.EachDraw(luxembourgishNationalIdentificationNumberDraws, func() string {
		return fejktest.Fake(t, f, "fr_LU.national-identification-number")
	}, check)
}

func TestLuxembourgishNationalIdentificationNumberIsValid(t *testing.T) {
	eachLuxembourgishNationalIdentificationNumber(t, func(got string) {
		if !fejktest.ValidNationalIdentificationNumber(got) {
			t.Fatalf("%q is not a valid national identification number", got)
		}
	})
}

func luxembourgishNationalIdentificationNumberBirth(t *testing.T, got string) time.Time {
	born, err := time.Parse("20060102", got[:8])
	if err != nil {
		t.Fatalf("%q starts with no date: %v", got, err)
	}
	return born
}

func TestLuxembourgishNationalIdentificationNumberIsOfSomeoneBornInTheLastHundredYearsNotAfterToday(t *testing.T) {
	eachLuxembourgishNationalIdentificationNumber(t, func(got string) {
		born := luxembourgishNationalIdentificationNumberBirth(t, got)
		if born.After(fejktest.TestDay) || born.Before(fejktest.TestDay.AddDate(-100, 0, 0)) {
			t.Fatalf("%q is of someone born %s, want a day in the 100 years up to %s", got, born.Format("2006-01-02"), fejktest.TestDay.Format("2006-01-02"))
		}
	})
}

// Eurostat's table demo_pjan, the population on 1 January 2025: 681,860 people aged 0 to 99, of
// whom 128,345 were under 18, 449,739 were 18 to 64 and 103,776 were 65 to 99. A born call counts
// an age as the difference of two calendar years, so the test does.
func TestLuxembourgishNationalIdentificationNumberFollowsTheAgeBandsOfEurostatsPopulation(t *testing.T) {
	bands := map[string]int{}
	eachLuxembourgishNationalIdentificationNumber(t, func(got string) {
		age := fejktest.TestDay.Year() - luxembourgishNationalIdentificationNumberBirth(t, got).Year()
		switch {
		case age < 18:
			bands["under 18"]++
		case age < 65:
			bands["18 to 64"]++
		default:
			bands["65 to 99"]++
		}
	})
	for band, want := range map[string]float64{"under 18": 18.82, "18 to 64": 65.96, "65 to 99": 15.22} {
		t.Run(band, func(t *testing.T) {
			if share := 100 * float64(bands[band]) / luxembourgishNationalIdentificationNumberDraws; share < want-1.5 || share > want+1.5 {
				t.Errorf("%s were %.1f%% of the numbers, want %.2f%% by Eurostat's population", band, share, want)
			}
		})
	}
}
