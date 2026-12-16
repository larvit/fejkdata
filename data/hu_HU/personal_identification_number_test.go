package huhu_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/larvit/fejkdata/internal/fejktest"
)

const hungarianPersonalIdentificationNumberDraws = 20000

func eachHungarianPersonalIdentificationNumber(t *testing.T, check func(got string)) {
	t.Helper()
	f := module.Generator(t)
	fejktest.EachDraw(hungarianPersonalIdentificationNumberDraws, func() string {
		return fejktest.Fake(t, f, "hu_HU.personal-identification-number")
	}, check)
}

func TestHungarianPersonalIdentificationNumberIsElevenDigitsWithAValidDateAndCheckDigit(t *testing.T) {
	eachHungarianPersonalIdentificationNumber(t, func(got string) {
		if !fejktest.ValidPersonalIdentificationNumber(got) {
			t.Fatalf("%q is not a valid personal identification number", got)
		}
	})
}

// The first digit says the century: 1 and 2 for 1900 to 1999, 3 and 4 for 2000 on, as someone born
// in the last hundred years has no other. It is odd for a man and even for a woman.
func hungarianPersonalIdentificationNumberBirth(t *testing.T, got string) (born time.Time, woman bool) {
	t.Helper()
	g, _ := strconv.Atoi(got[:1])
	yy, _ := strconv.Atoi(got[1:3])
	month, _ := strconv.Atoi(got[3:5])
	day, _ := strconv.Atoi(got[5:7])
	year := 1900 + yy
	if g > 2 {
		year += 100
	}
	born = time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if born.Day() != day || born.After(fejktest.TestDay) || born.Before(fejktest.TestDay.AddDate(-100, 0, 0)) {
		t.Fatalf("%q starts with a date of nobody born in the 100 years up to %s", got, fejktest.TestDay.Format("2006-01-02"))
	}
	return born, g%2 == 0
}

func TestHungarianPersonalIdentificationNumberIsOfSomeoneBornInTheLastHundredYearsNotAfterToday(t *testing.T) {
	eachHungarianPersonalIdentificationNumber(t, func(got string) { hungarianPersonalIdentificationNumberBirth(t, got) })
}

// Eurostat's table demo_pjan, the population on 1 January 2025: 9,538,405 people aged 0 to 99, of
// whom 1,661,281 were under 18, 5,887,221 were 18 to 64 and 1,989,903 were 65 to 99. `born` draws
// by birth year, so an age here is the difference of years.
func TestHungarianPersonalIdentificationNumberFollowsTheAgeBandsOfEurostatsPopulation(t *testing.T) {
	bands := map[string]int{}
	eachHungarianPersonalIdentificationNumber(t, func(got string) {
		born, _ := hungarianPersonalIdentificationNumberBirth(t, got)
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
	for band, want := range map[string]float64{"under 18": 17.42, "18 to 64": 61.72, "65 to 99": 20.86} {
		t.Run(band, func(t *testing.T) {
			if share := 100 * float64(bands[band]) / hungarianPersonalIdentificationNumberDraws; share < want-1.5 || share > want+1.5 {
				t.Errorf("%s were %.1f%% of the numbers, want %.2f%% by Eurostat's population", band, share, want)
			}
		})
	}
}

func TestHungarianPersonalIdentificationNumberAgreesWithABoundSex(t *testing.T) {
	f := module.Generator(t)
	seen := map[string]bool{}
	fejktest.EachDraw(500, func() string {
		return fejktest.FakeTemplate(t, f, "{/hu_HU.sex as s}{s.code}|{/hu_HU.personal-identification-number.birth as b}{personalidentificationnumber(s.sex-digit.digit,b)}")
	}, func(got string) {
		sex, number, _ := strings.Cut(got, "|")
		seen[sex] = true
		if _, woman := hungarianPersonalIdentificationNumberBirth(t, number); woman != (sex == "f") || !fejktest.ValidPersonalIdentificationNumber(number) {
			t.Fatalf("%q: want a valid number whose first digit is even for a woman only", got)
		}
	})
	if !seen["m"] || !seen["f"] {
		t.Errorf("500 numbers drew the sexes %v, want both", seen)
	}
}
