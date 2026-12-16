package isis_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/larvit/fejkdata/internal/fejktest"
)

const icelandicKennitalaDraws = 20000

func eachIcelandicKennitala(t *testing.T, check func(got string)) {
	t.Helper()
	f := module.Generator(t)
	fejktest.EachDraw(icelandicKennitalaDraws, func() string { return fejktest.Fake(t, f, "is_IS.kennitala") }, check)
}

func TestIcelandicKennitalaIsTenDigitsWithAValidDateAndCheckDigit(t *testing.T) {
	eachIcelandicKennitala(t, func(got string) {
		if !fejktest.ValidKennitala(got) {
			t.Fatalf("%q is not a valid kennitala", got)
		}
	})
}

// Registers Iceland's synthetic data marks each kennitala with 14 or 15 as its seventh and eighth
// digits, where a real person's are 20 and up.
func TestIcelandicKennitalaHoldsTheDigitsRegistersIcelandMarksSyntheticDataWith(t *testing.T) {
	seen := map[string]bool{}
	eachIcelandicKennitala(t, func(got string) {
		seen[got[6:8]] = true
	})
	if len(seen) != 2 || !seen["14"] || !seen["15"] {
		t.Errorf("%d kennitölur drew the seventh and eighth digits %v, want 14 and 15", icelandicKennitalaDraws, seen)
	}
}

func icelandicKennitalaBirth(got string) time.Time {
	year := 1900 + map[byte]int{'9': 0, '0': 100}[got[9]]
	yy, _ := strconv.Atoi(got[4:6])
	mm, _ := strconv.Atoi(got[2:4])
	dd, _ := strconv.Atoi(got[:2])
	return time.Date(year+yy, time.Month(mm), dd, 0, 0, 0, 0, time.UTC)
}

func TestIcelandicKennitalaIsOfSomeoneBornInTheLastHundredYearsNotAfterToday(t *testing.T) {
	eachIcelandicKennitala(t, func(got string) {
		born := icelandicKennitalaBirth(got)
		if born.After(fejktest.TestDay) || born.Before(fejktest.TestDay.AddDate(-100, 0, 0)) {
			t.Fatalf("%q is of someone born %s, want a day in the 100 years up to %s", got, born.Format("2006-01-02"), fejktest.TestDay.Format("2006-01-02"))
		}
	})
}

// Eurostat's table demo_pjan, the population on 1 January 2025: 389,401 people aged 0 to 99, of
// whom 85,016 were under 18, 242,676 were 18 to 64 and 61,709 were 65 to 99. A born call counts an
// age as the difference of two calendar years, so the test does.
func TestIcelandicKennitalaFollowsTheAgeBandsOfEurostatsPopulation(t *testing.T) {
	bands := map[string]int{}
	eachIcelandicKennitala(t, func(got string) {
		born := icelandicKennitalaBirth(got)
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
	for band, want := range map[string]float64{"under 18": 21.83, "18 to 64": 62.32, "65 to 99": 15.85} {
		t.Run(band, func(t *testing.T) {
			if share := 100 * float64(bands[band]) / icelandicKennitalaDraws; share < want-1.5 || share > want+1.5 {
				t.Errorf("%s were %.1f%% of the kennitölur, want %.2f%% by Eurostat's population", band, share, want)
			}
		})
	}
}
