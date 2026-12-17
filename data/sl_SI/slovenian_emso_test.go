package slsi_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/larvit/fejkdata/internal/fejktest"
)

const slovenianEMSODraws = 20000

func eachSlovenianEMSO(t *testing.T, check func(got string)) {
	t.Helper()
	f := module.Generator(t)
	fejktest.EachDraw(slovenianEMSODraws, func() string { return fejktest.Fake(t, f, "sl_SI.emso") }, check)
}

func TestSlovenianEMSOIsThirteenDigitsWithAValidDateAndCheckDigit(t *testing.T) {
	eachSlovenianEMSO(t, func(got string) {
		if !fejktest.ValidEMSO(got) || got[7:9] != "50" {
			t.Fatalf("%q is not a valid EMŠO of register 50", got)
		}
	})
}

func slovenianEMSOBirth(got string) time.Time {
	day, _ := strconv.Atoi(got[:2])
	month, _ := strconv.Atoi(got[2:4])
	year, _ := strconv.Atoi(got[4:7])
	if year >= 800 {
		year += 1000
	} else {
		year += 2000
	}
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
}

func TestSlovenianEMSOIsOfSomeoneBornInTheLastHundredYearsNotAfterToday(t *testing.T) {
	eachSlovenianEMSO(t, func(got string) {
		born := slovenianEMSOBirth(got)
		if born.After(fejktest.TestDay) || born.Before(fejktest.TestDay.AddDate(-100, 0, 0)) {
			t.Fatalf("%q is of someone born %s, want a day in the 100 years up to %s", got, born.Format("2006-01-02"), fejktest.TestDay.Format("2006-01-02"))
		}
	})
}

// Eurostat's table demo_pjan, the population on 1 January 2025: 2,130,462 people aged 0 to 99, of
// whom 376,735 were under 18, 1,282,315 were 18 to 64 and 471,412 were 65 to 99.
func TestSlovenianEMSOFollowsTheAgeBandsOfEurostatsPopulation(t *testing.T) {
	bands := map[string]int{}
	eachSlovenianEMSO(t, func(got string) {
		born := slovenianEMSOBirth(got)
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
	for band, want := range map[string]float64{"under 18": 17.68, "18 to 64": 60.19, "65 to 99": 22.13} {
		t.Run(band, func(t *testing.T) {
			if share := 100 * float64(bands[band]) / slovenianEMSODraws; share < want-1.5 || share > want+1.5 {
				t.Errorf("%s were %.1f%% of the numbers, want %.2f%% by Eurostat's population", band, share, want)
			}
		})
	}
}

func TestSlovenianEMSOAgreesWithABoundSex(t *testing.T) {
	f := module.Generator(t)
	seen := map[string]bool{}
	fejktest.EachDraw(500, func() string {
		return fejktest.FakeTemplate(t, f, "{/sl_SI.sex as s}{s.code}|{/sl_SI.emso.birth as b}{emso(s.sex-digit.digit,b)}")
	}, func(got string) {
		sex, number, _ := strings.Cut(got, "|")
		seen[sex] = true
		if len(number) != 13 || !fejktest.ValidEMSO(number) {
			t.Fatalf("%q: want a valid EMŠO", got)
		}
		if serial, _ := strconv.Atoi(number[9:12]); (serial < 500) != (sex == "m") {
			t.Fatalf("%q: want a serial under 500 for a man and from 500 for a woman", got)
		}
	})
	if !seen["m"] || !seen["f"] {
		t.Errorf("500 numbers drew the sexes %v, want both", seen)
	}
}
