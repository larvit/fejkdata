package mtmt_test

import (
	"regexp"
	"strconv"
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

const malteseIdentityCardDraws = 20000

var malteseIdentityCardNumber = regexp.MustCompile(`^(\d{5})(\d\d)([MGLH])$`)

// eachMalteseIdentityCard calls check with each drawn number's island letter and year of birth: a
// year of two digits up to today's is of the 2000s, which write L and H, as the hundred years up to
// today hold no other year with those digits.
func eachMalteseIdentityCard(t *testing.T, check func(got string, letter byte, born int)) {
	t.Helper()
	f := module.Generator(t)
	fejktest.EachDraw(malteseIdentityCardDraws, func() string { return fejktest.Fake(t, f, "mt_MT.identity-card-number") }, func(got string) {
		parts := malteseIdentityCardNumber.FindStringSubmatch(got)
		if parts == nil {
			t.Fatalf("%q is not seven digits and M, G, L or H", got)
		}
		yy, _ := strconv.Atoi(parts[2])
		born := 1900 + yy
		if yy <= fejktest.TestDay.Year()%100 {
			born = 2000 + yy
		}
		check(got, parts[3][0], born)
	})
}

func TestMalteseIdentityCardNumberHoldsTheLetterOfItsCentury(t *testing.T) {
	eachMalteseIdentityCard(t, func(got string, letter byte, born int) {
		if old := letter == 'M' || letter == 'G'; old != (born < 2000) {
			t.Fatalf("%q is of a birth in %d, whose century writes another letter", got, born)
		}
	})
}

// Eurostat's table demo_r_pjanaggr3, the population on 1 January 2025: 532,997 people on the island
// of Malta and 41,253 on Gozo and Comino.
func TestMalteseIdentityCardNumberFollowsTheIslandsOfEurostatsPopulation(t *testing.T) {
	gozo := 0
	eachMalteseIdentityCard(t, func(_ string, letter byte, _ int) {
		if letter == 'G' || letter == 'H' {
			gozo++
		}
	})
	if share := 100 * float64(gozo) / malteseIdentityCardDraws; share < 7.18-0.6 || share > 7.18+0.6 {
		t.Errorf("Gozo's letters were %.1f%% of the numbers, want 7.18%% by Eurostat's population", share)
	}
}

// Eurostat's table demo_pjan, the population on 1 January 2025: 574,176 people aged 0 to 99, of
// whom 83,413 were under 18, 384,928 were 18 to 64 and 105,835 were 65 to 99. A born call counts an
// age as the difference of two calendar years, so the test does.
func TestMalteseIdentityCardNumberFollowsTheAgeBandsOfEurostatsPopulation(t *testing.T) {
	bands := map[string]int{}
	eachMalteseIdentityCard(t, func(got string, _ byte, born int) {
		age := fejktest.TestDay.Year() - born
		switch {
		case age < 0 || age > 99:
			t.Fatalf("%q is of someone %d years old, want 0 to 99", got, age)
		case age < 18:
			bands["under 18"]++
		case age < 65:
			bands["18 to 64"]++
		default:
			bands["65 to 99"]++
		}
	})
	for band, want := range map[string]float64{"under 18": 14.53, "18 to 64": 67.04, "65 to 99": 18.43} {
		t.Run(band, func(t *testing.T) {
			if share := 100 * float64(bands[band]) / malteseIdentityCardDraws; share < want-1.5 || share > want+1.5 {
				t.Errorf("%s were %.1f%% of the numbers, want %.2f%% by Eurostat's population", band, share, want)
			}
		})
	}
}
