package fejkdata

import (
	"fmt"
	"testing"
	"time"

	"github.com/larvit/fejkdata/internal/fejktest"
)

// Per python-stdnum's gr.amka, 01013099997 is valid and 01013099999 is not: the Luhn sum of the
// first is 50. The date reads 1900 plus its two-digit year or, where that day does not exist, 2000
// plus it: 29 February 1924 exists, and so does 29 February 2000 though 29 February 1900 does not,
// but 29 February 1930 and 2030 do not.
func TestValidAMKAChecksTheLuhnDigitAndTheDate(t *testing.T) {
	for number, want := range map[string]bool{
		"01013099997": true, "29022499999": true, "29020099999": true,
		"01013099999": false, "0101309999": false, "010130999977": false, "0101309999a": false,
		"29023099996": false, "00133099994": false, "01133099992": false, "32133099997": false,
	} {
		if got := fejktest.ValidAMKA(number); got != want {
			t.Errorf("ValidAMKA(%q) = %v, want %v", number, got, want)
		}
	}
}

const amkaTemplate = `{"format":"{amka(sex,d)}","d":"%s","sex":"%s"}`

func amkaOf(t *testing.T, f *Generator, date, sex string) string {
	t.Helper()
	return mustRender(t, f, fmt.Sprintf(amkaTemplate, date, sex))
}

// The number starts with the date as DDMMYY, as python-stdnum's gr.amka reads it, and its tenth
// digit is odd for a man and even for a woman, as its get_gender reads it.
func TestBuiltinAmkaStartsWithTheDateAndHasTheParityOfItsSexInTheTenthDigit(t *testing.T) {
	f := emptyGenerator(31)
	for _, c := range []struct{ date, want string }{
		{"19000101", "010100"}, {"19330924", "240933"}, {"19680528", "280568"},
		{"19991231", "311299"}, {"20000101", "010100"}, {"20240229", "290224"},
	} {
		for sex, parity := range map[string]int{"1": 1, "2": 0} {
			t.Run(c.date+" "+sex, func(t *testing.T) {
				got := amkaOf(t, f, c.date, sex)
				if len(got) != 11 || got[:6] != c.want || int(got[9]-'0')%2 != parity || !fejktest.ValidAMKA(got) {
					t.Errorf("amka for %s and %s = %q, want a valid number starting with %s, whose tenth digit has parity %d", c.date, sex, got, c.want, parity)
				}
			})
		}
	}
}

func TestBuiltinAmkaDrawsItsThreeDigitSerialEvenly(t *testing.T) {
	f := emptyGenerator(32)
	seen := map[string]bool{}
	for range 20000 {
		seen[amkaOf(t, f, "19680528", "1")[6:9]] = true
	}
	if len(seen) < 950 {
		t.Errorf("20000 numbers drew %d of the 1000 serials, want nearly all", len(seen))
	}
}

func TestBuiltinAmkaPrintsNoNumberForABornDayAfter2099(t *testing.T) {
	f := engineOn(12, time.Date(2150, time.June, 1, 0, 0, 0, 0, time.UTC))
	if got := mustRender(t, f, `{"format":"{amka(sex,date)}","date":"{born(0,10,'20060102')}","sex":"1"}`); got != "" {
		t.Errorf("amka for someone born after 2099 = %q, want nothing", got)
	}
}
