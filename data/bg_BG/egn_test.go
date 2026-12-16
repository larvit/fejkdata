package bgbg_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/larvit/fejkdata/internal/fejktest"
)

const bulgarianEGNDraws = 20000

func eachBulgarianEGN(t *testing.T, check func(got string)) {
	t.Helper()
	f := module.Generator(t)
	fejktest.EachDraw(bulgarianEGNDraws, func() string { return fejktest.Fake(t, f, "bg_BG.egn") }, check)
}

func TestBulgarianEGNIsTenDigitsWithAValidDateAndCheckDigit(t *testing.T) {
	eachBulgarianEGN(t, func(got string) {
		if !fejktest.ValidEGN(got) {
			t.Fatalf("%q is not a valid EGN", got)
		}
	})
}

func bulgarianEGNBirth(got string) time.Time {
	yy, _ := strconv.Atoi(got[:2])
	mm, _ := strconv.Atoi(got[2:4])
	dd, _ := strconv.Atoi(got[4:6])
	year := 1900
	switch {
	case mm > 40:
		year, mm = 2000, mm-40
	case mm > 20:
		year, mm = 1800, mm-20
	}
	return time.Date(year+yy, time.Month(mm), dd, 0, 0, 0, 0, time.UTC)
}

func TestBulgarianEGNIsOfSomeoneBornInTheLastHundredYearsNotAfterToday(t *testing.T) {
	eachBulgarianEGN(t, func(got string) {
		born := bulgarianEGNBirth(got)
		if born.After(fejktest.TestDay) || born.Before(fejktest.TestDay.AddDate(-100, 0, 0)) {
			t.Fatalf("%q is of someone born %s, want a day in the 100 years up to %s", got, born.Format("2006-01-02"), fejktest.TestDay.Format("2006-01-02"))
		}
	})
}

// Eurostat's table demo_pjan, the population on 1 January 2025: 6,436,921 people aged 0 to 99, of
// whom 1,103,110 were under 18, 3,790,005 were 18 to 64 and 1,543,806 were 65 to 99.
func TestBulgarianEGNFollowsTheAgeBandsOfEurostatsPopulation(t *testing.T) {
	bands := map[string]int{}
	eachBulgarianEGN(t, func(got string) {
		born := bulgarianEGNBirth(got)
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
	for band, want := range map[string]float64{"under 18": 17.14, "18 to 64": 58.88, "65 to 99": 23.98} {
		t.Run(band, func(t *testing.T) {
			if share := 100 * float64(bands[band]) / bulgarianEGNDraws; share < want-1.5 || share > want+1.5 {
				t.Errorf("%s were %.1f%% of the numbers, want %.2f%% by Eurostat's population", band, share, want)
			}
		})
	}
}

func TestBulgarianEGNAgreesWithABoundSex(t *testing.T) {
	f := module.Generator(t)
	seen := map[string]bool{}
	fejktest.EachDraw(500, func() string {
		return fejktest.FakeTemplate(t, f, "{/bg_BG.sex as s}{s.code}|{/bg_BG.egn.birth as b}{egn(s.sex-digit.digit,b)}")
	}, func(got string) {
		sex, number, _ := strings.Cut(got, "|")
		seen[sex] = true
		if want := map[string]int{"m": 0, "f": 1}[sex]; len(number) != 10 || int(number[8]-'0')%2 != want || !fejktest.ValidEGN(number) {
			t.Fatalf("%q: want a valid EGN whose ninth digit is even for a man and odd for a woman", got)
		}
	})
	if !seen["m"] || !seen["f"] {
		t.Errorf("500 numbers drew the sexes %v, want both", seen)
	}
}
