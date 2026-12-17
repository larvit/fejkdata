package fofo_test

import (
	"strings"
	"testing"
	"time"

	"github.com/larvit/fejkdata/internal/fejktest"
)

const pTalDraws = 20000

func eachPTal(t *testing.T, check func(got string)) {
	t.Helper()
	f := module.Generator(t)
	fejktest.EachDraw(pTalDraws, func() string { return fejktest.Fake(t, f, "fo_FO.ptal") }, func(got string) {
		if !fejktest.ValidPTal(got) {
			t.Fatalf("%q is not a valid P-tal", got)
		}
		check(got)
	})
}

func pTalBirth(got string) time.Time {
	d, _ := time.Parse("020106", got[:6])
	year := 1900 + d.Year()%100
	if got[7] >= '5' {
		year += 100
	}
	return time.Date(year, d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
}

func TestFaroesePTalIsOfSomeoneBornInTheLastHundredYearsNotAfterToday(t *testing.T) {
	eachPTal(t, func(got string) {
		born := pTalBirth(got)
		if born.After(fejktest.TestDay) || born.Before(fejktest.TestDay.AddDate(-100, 0, 0)) {
			t.Fatalf("%q is of someone born %s, want a day in the 100 years up to %s", got, born.Format("2006-01-02"), fejktest.TestDay.Format("2006-01-02"))
		}
	})
}

// Statistics Faroe Islands' table of the population on 1 January 2024 by sex and five-year age
// band: 14,766 people aged 0 to 19, 29,699 aged 20 to 64 and 10,000 aged 65 to 99. A born call
// counts an age as the difference of two calendar years, so the test does.
func TestFaroesePTalFollowsTheAgeBandsOfTheFaroesePopulation(t *testing.T) {
	bands := map[string]int{}
	eachPTal(t, func(got string) {
		switch age := fejktest.TestDay.Year() - pTalBirth(got).Year(); {
		case age < 20:
			bands["under 20"]++
		case age < 65:
			bands["20 to 64"]++
		default:
			bands["65 to 99"]++
		}
	})
	for band, want := range map[string]float64{"under 20": 27.11, "20 to 64": 54.53, "65 to 99": 18.36} {
		t.Run(band, func(t *testing.T) {
			if share := 100 * float64(bands[band]) / pTalDraws; share < want-1.5 || share > want+1.5 {
				t.Errorf("%s were %.1f%% of the P-tal, want %.2f%% by the Faroese population", band, share, want)
			}
		})
	}
}

// Statistics Faroe Islands counts 26,189 women and 28,386 men, so 47.99% of the P-tal end evenly.
func TestFaroesePTalDrawsEachSexByItsPopulation(t *testing.T) {
	even := 0
	eachPTal(t, func(got string) {
		if (got[9]-'0')%2 == 0 {
			even++
		}
	})
	if share := 100 * float64(even) / pTalDraws; share < 46.5 || share > 49.5 {
		t.Errorf("%.1f%% of the P-tal ended evenly, a woman's, want 47.99%%", share)
	}
}

// The sex digit a template reads off a picked sex gives a P-tal of that sex.
func TestFaroeseSexDigitMakesTheLastDigitOddForAManAndEvenForAWoman(t *testing.T) {
	f := module.Generator(t)
	const tmpl = `{/fo_FO.sex as s}{s.code} {/fo_FO.ptal.birth as b}{ptal(s.sex-digit.digit,b)}`
	seen := map[string]bool{}
	fejktest.EachDraw(200, func() string { return fejktest.FakeTemplate(t, f, tmpl) }, func(got string) {
		code, number, _ := strings.Cut(got, " ")
		seen[code] = true
		if (number[len(number)-1]-'0')%2 != map[string]byte{"f": 0, "m": 1}[code] {
			t.Fatalf("%q has a last digit of the other sex", got)
		}
	})
	if !seen["f"] || !seen["m"] {
		t.Errorf("200 draws picked the sexes %v, want both", seen)
	}
}
