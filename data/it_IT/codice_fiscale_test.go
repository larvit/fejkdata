package itit_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/larvit/fejkdata/internal/fejktest"
)

const italianCodiceFiscaleDraws = 20000

func eachItalianCodiceFiscale(t *testing.T, check func(got string)) {
	t.Helper()
	f := module.Generator(t)
	fejktest.EachDraw(italianCodiceFiscaleDraws, func() string { return fejktest.Fake(t, f, "it_IT.codice-fiscale") }, check)
}

func TestItalianCodiceFiscaleIsValid(t *testing.T) {
	eachItalianCodiceFiscale(t, func(got string) {
		if !fejktest.ValidCodiceFiscale(got) {
			t.Fatalf("%q is not a valid codice fiscale", got)
		}
	})
}

// The code holds two digits of the year, so the test takes the century that puts the calendar age
// at 99 or under, and accepts the code where the date exists, within the 100 years up to the test's
// day.
func italianCodiceFiscaleBirth(t *testing.T, got string) time.Time {
	t.Helper()
	yy, _ := strconv.Atoi(got[6:8])
	month := time.Month(strings.IndexByte("ABCDEHLMPRST", got[8]) + 1)
	day, _ := strconv.Atoi(got[9:11])
	day %= 40
	year := 1900 + yy
	if fejktest.TestDay.Year()-year > 99 {
		year += 100
	}
	born := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	if born.Day() != day || born.Month() != month || born.After(fejktest.TestDay) || born.Before(fejktest.TestDay.AddDate(-100, 0, 0)) {
		t.Fatalf("%q holds a birth day outside the 100 years up to %s", got, fejktest.TestDay.Format("2006-01-02"))
	}
	return born
}

func TestItalianCodiceFiscaleIsOfSomeoneBornInTheLastHundredYearsNotAfterToday(t *testing.T) {
	eachItalianCodiceFiscale(t, func(got string) { italianCodiceFiscaleBirth(t, got) })
}

// Eurostat's table demo_pjan, the population on 1 January 2025: 58,920,812 people aged 0 to 99, of
// whom 8,766,002 were under 18, 35,597,595 were 18 to 64 and 14,557,215 were 65 to 99. `born` draws
// by birth year, so an age here is the difference of years.
func TestItalianCodiceFiscaleFollowsTheAgeBandsOfEurostatsPopulation(t *testing.T) {
	bands := map[string]int{}
	eachItalianCodiceFiscale(t, func(got string) {
		born := italianCodiceFiscaleBirth(t, got)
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
	for band, want := range map[string]float64{"under 18": 14.88, "18 to 64": 60.42, "65 to 99": 24.71} {
		t.Run(band, func(t *testing.T) {
			if share := 100 * float64(bands[band]) / italianCodiceFiscaleDraws; share < want-1.5 || share > want+1.5 {
				t.Errorf("%s were %.1f%% of the codes, want %.2f%% by Eurostat's population", band, share, want)
			}
		})
	}
}

func TestItalianCodiceFiscaleAgreesWithABoundSex(t *testing.T) {
	f := module.Generator(t)
	seen := map[string]bool{}
	fejktest.EachDraw(500, func() string {
		return fejktest.FakeTemplate(t, f, "{/it_IT.sex as s}{s.code}|{/it_IT.codice-fiscale.birth as b}{codicefiscale(s.sex-digit.digit,b)}")
	}, func(got string) {
		sex, code, _ := strings.Cut(got, "|")
		seen[sex] = true
		if !fejktest.ValidCodiceFiscale(code) || (code[9] >= '4') != (sex == "f") {
			t.Fatalf("%q: want a valid codice fiscale whose day is 40 more for a woman", got)
		}
	})
	if !seen["m"] || !seen["f"] {
		t.Errorf("500 codes drew the sexes %v, want both", seen)
	}
}
