package elgr_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/larvit/fejkdata/internal/fejktest"
)

const greekAMKADraws = 20000

func eachGreekAMKA(t *testing.T, check func(got string)) {
	t.Helper()
	f := module.Generator(t)
	fejktest.EachDraw(greekAMKADraws, func() string { return fejktest.Fake(t, f, "el_GR.amka") }, check)
}

func TestGreekAMKAIsElevenDigitsWithAValidDateAndLuhnDigit(t *testing.T) {
	eachGreekAMKA(t, func(got string) {
		if !fejktest.ValidAMKA(got) {
			t.Fatalf("%q is not a valid AMKA", got)
		}
	})
}

// The number holds two digits of the year, so the test takes the century that puts the calendar age
// at 99 or under, and accepts the number where the date exists, within the 100 years up to the
// test's day.
func greekAMKABirth(t *testing.T, got string) time.Time {
	t.Helper()
	day, _ := strconv.Atoi(got[:2])
	month, _ := strconv.Atoi(got[2:4])
	yy, _ := strconv.Atoi(got[4:6])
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

func TestGreekAMKAIsOfSomeoneBornInTheLastHundredYearsNotAfterToday(t *testing.T) {
	eachGreekAMKA(t, func(got string) { greekAMKABirth(t, got) })
}

// Eurostat's table demo_pjan, the population on 1 January 2025: 10,367,866 people aged 0 to 99, of
// whom 1,667,140 were under 18, 6,244,535 were 18 to 64 and 2,456,191 were 65 to 99. `born` draws
// by birth year, so an age here is the difference of years.
func TestGreekAMKAFollowsTheAgeBandsOfEurostatsPopulation(t *testing.T) {
	bands := map[string]int{}
	eachGreekAMKA(t, func(got string) {
		born := greekAMKABirth(t, got)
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
	for band, want := range map[string]float64{"under 18": 16.08, "18 to 64": 60.23, "65 to 99": 23.69} {
		t.Run(band, func(t *testing.T) {
			if share := 100 * float64(bands[band]) / greekAMKADraws; share < want-1.5 || share > want+1.5 {
				t.Errorf("%s were %.1f%% of the numbers, want %.2f%% by Eurostat's population", band, share, want)
			}
		})
	}
}

func TestGreekAMKAAgreesWithABoundSex(t *testing.T) {
	f := module.Generator(t)
	seen := map[string]bool{}
	fejktest.EachDraw(500, func() string {
		return fejktest.FakeTemplate(t, f, "{/el_GR.sex as s}{s.code}|{/el_GR.amka.birth as b}{amka(s.sex-digit.digit,b)}")
	}, func(got string) {
		sex, number, _ := strings.Cut(got, "|")
		seen[sex] = true
		if want := map[string]int{"m": 1, "f": 0}[sex]; len(number) != 11 || int(number[9]-'0')%2 != want || !fejktest.ValidAMKA(number) {
			t.Fatalf("%q: want a valid AMKA whose tenth digit is odd for a man and even for a woman", got)
		}
	})
	if !seen["m"] || !seen["f"] {
		t.Errorf("500 numbers drew the sexes %v, want both", seen)
	}
}
