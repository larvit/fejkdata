package data_test

import (
	"strings"
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

func eachGreenlandicCpr(t *testing.T, check func(got string)) {
	t.Helper()
	f := shipped(t)
	fejktest.EachDraw(danishCprDraws, func() string { return fejktest.Fake(t, f, "kl_GL.cpr") }, check)
}

func TestGreenlandicCprIsDdmmyyAndFourDigitsWithAValidCheckDigit(t *testing.T) {
	eachGreenlandicCpr(t, func(got string) {
		if len(got) != 11 || got[6] != '-' || !fejktest.ValidCpr(got) {
			t.Fatalf("%q is not ddmmyy-ssss with a valid check digit", got)
		}
	})
}

func TestGreenlandicCprIsBornOnADayOfTheCalendarNotAfterTodayAndAged0To99(t *testing.T) {
	eachGreenlandicCpr(t, func(got string) {
		b := birthOfDanishCpr(got)
		if b.born.Day() != b.day || int(b.born.Month()) != b.mon || b.born.After(fejktest.TestDay) || b.age < 0 || b.age > 99 {
			t.Fatalf("%q is born on %s, aged %d, want a day of the calendar not after %s, aged 0 to 99", got, b.born.Format("2006-01-02"), b.age, fejktest.TestDay.Format("2006-01-02"))
		}
	})
}

func TestGreenlandicCprDrawsAgeBandsAsDanishCprDoes(t *testing.T) {
	bands := map[string]int{}
	eachGreenlandicCpr(t, func(got string) { bands[danishAgeBand(got)]++ })
	for band, want := range map[string]float64{"under 18": 18.85, "18 to 64": 60.06, "65 to 99": 21.09} {
		t.Run(band, func(t *testing.T) {
			if share := 100 * float64(bands[band]) / danishCprDraws; share < want-1.5 || share > want+1.5 {
				t.Errorf("%s were %.1f%% of the numbers, want %.2f%%", band, share, want)
			}
		})
	}
}

func eachGreenlandicCprWithASex(t *testing.T, check func(got string)) {
	t.Helper()
	f := shipped(t)
	fejktest.EachDraw(500, func() string {
		got, err := f.FakeTemplate("{/kl_GL.sex as s}{s.name}|{/kl_GL.cpr.birth}-{cpr(s.individ.digit)}")
		if err != nil {
			t.Fatal(err)
		}
		return got
	}, check)
}

func TestGreenlandicCprAgreesWithABoundSexAndDrawsBoth(t *testing.T) {
	seen := map[string]bool{}
	eachGreenlandicCprWithASex(t, func(got string) {
		sex, number, _ := strings.Cut(got, "|")
		if odd := (number[10]-'0')%2 == 1; !fejktest.ValidCpr(number) || odd != (sex == "angut") {
			t.Fatalf("%q: want a valid number, odd for an angut and even for an arnaq", got)
		}
		seen[sex] = true
	})
	if len(seen) != 2 {
		t.Errorf("500 draws gave the sexes %v, want both", seen)
	}
}
