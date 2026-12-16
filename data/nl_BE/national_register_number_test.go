package nlbe_test

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/larvit/fejkdata/internal/fejktest"
)

const flemishNationalRegisterNumberDraws = 20000

func eachFlemishNationalRegisterNumber(t *testing.T, check func(got string)) {
	t.Helper()
	f := module.Generator(t)
	fejktest.EachDraw(flemishNationalRegisterNumberDraws, func() string { return fejktest.Fake(t, f, "nl_BE.national-register-number") }, check)
}

func TestFlemishNationalRegisterNumberIsElevenDigitsWithAValidCheckNumber(t *testing.T) {
	eachFlemishNationalRegisterNumber(t, func(got string) {
		if !fejktest.ValidNationalRegisterNumber(got) {
			t.Fatalf("%q is not a valid national register number", got)
		}
	})
}

// The number holds two digits of the year, so the test takes the century that puts the calendar age
// at 99 or under, and accepts the number where the date exists, within the 100 years up to the
// test's day.
func flemishNationalRegisterNumberBirth(t *testing.T, got string) time.Time {
	t.Helper()
	yy, _ := strconv.Atoi(got[:2])
	month, _ := strconv.Atoi(got[2:4])
	day, _ := strconv.Atoi(got[4:6])
	year := 1900 + yy
	if fejktest.TestDay.Year()-year > 99 {
		year += 100
	}
	born := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if born.Day() != day || born.Month() != time.Month(month) || born.After(fejktest.TestDay) || born.Before(fejktest.TestDay.AddDate(-100, 0, 0)) {
		t.Fatalf("%q starts with a date of nobody born in the 100 years up to %s", got, fejktest.TestDay.Format("2006-01-02"))
	}
	return born
}

func TestFlemishNationalRegisterNumberIsOfSomeoneBornInTheLastHundredYearsNotAfterToday(t *testing.T) {
	eachFlemishNationalRegisterNumber(t, func(got string) { flemishNationalRegisterNumberBirth(t, got) })
}

func TestFlemishNationalRegisterNumberHasACheckNumberOverTheNineDigitsWithATwoFrom2000(t *testing.T) {
	eachFlemishNationalRegisterNumber(t, func(got string) {
		prefix := 0
		if flemishNationalRegisterNumberBirth(t, got).Year() >= 2000 {
			prefix = 2_000_000_000
		}
		nine, _ := strconv.Atoi(got[:9])
		if want := fmt.Sprintf("%02d", 97-(prefix+nine)%97); got[9:] != want {
			t.Fatalf("%q has the check number %s, want %s", got, got[9:], want)
		}
	})
}

// Eurostat's table demo_pjan, the population of Belgium on 1 January 2025: 11,880,328 people aged 0
// to 99, of whom 2,332,698 were under 18, 7,145,025 were 18 to 64 and 2,402,605 were 65 to 99. A born
// call counts an age as the difference of two calendar years, so the test does.
func TestFlemishNationalRegisterNumberFollowsTheAgeBandsOfEurostatsPopulation(t *testing.T) {
	bands := map[string]int{}
	eachFlemishNationalRegisterNumber(t, func(got string) {
		switch age := fejktest.TestDay.Year() - flemishNationalRegisterNumberBirth(t, got).Year(); {
		case age < 18:
			bands["under 18"]++
		case age < 65:
			bands["18 to 64"]++
		default:
			bands["65 to 99"]++
		}
	})
	for band, want := range map[string]float64{"under 18": 19.64, "18 to 64": 60.14, "65 to 99": 20.22} {
		t.Run(band, func(t *testing.T) {
			if share := 100 * float64(bands[band]) / flemishNationalRegisterNumberDraws; share < want-1.5 || share > want+1.5 {
				t.Errorf("%s were %.1f%% of the numbers, want %.2f%% by Eurostat's population", band, share, want)
			}
		})
	}
}

func TestFlemishNationalRegisterNumberAgreesWithABoundSex(t *testing.T) {
	f := module.Generator(t)
	seen := map[string]bool{}
	fejktest.EachDraw(500, func() string {
		return fejktest.FakeTemplate(t, f, "{/nl_BE.sex as s}{s.code}|{/nl_BE.national-register-number.birth as b}{nationalregisternumber(s.sex-digit.digit,b)}")
	}, func(got string) {
		sex, number, _ := strings.Cut(got, "|")
		seen[sex] = true
		if want := map[string]int{"m": 1, "f": 0}[sex]; len(number) != 11 || int(number[8]-'0')%2 != want || !fejktest.ValidNationalRegisterNumber(number) {
			t.Fatalf("%q: want a valid national register number with an odd serial for a man and an even one for a woman", got)
		}
	})
	if !seen["m"] || !seen["f"] {
		t.Errorf("500 numbers drew the sexes %v, want both", seen)
	}
}
