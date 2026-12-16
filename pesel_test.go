package fejkdata

import (
	"fmt"
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

// 02070803628 is gov.pl's example. The last row's numbers have the right check digit and no such date.
func TestValidPESELAppliesTheWeightsAndTheCenturyOfTheMonth(t *testing.T) {
	for number, want := range map[string]bool{
		"02070803628": true, "44051401359": true, "00810100002": true,
		"02070803627": false, "44051401350": false, "4405140135": false, "440514013590": false, "4405140135a": false,
		"44130100007": false, "44000100001": false, "44053200000": false, "23023000008": false, "00022900003": false,
	} {
		if got := fejktest.ValidPESEL(number); got != want {
			t.Errorf("ValidPESEL(%q) = %v, want %v", number, got, want)
		}
	}
}

const peselTemplate = `{"format":"{pesel(sex,d)}","d":"%s","sex":"%s"}`

func peselOf(t *testing.T, f *Generator, date, sex string) string {
	t.Helper()
	return mustRender(t, f, fmt.Sprintf(peselTemplate, date, sex))
}

// The tenth digit is odd for a man, sex digit 1, and even for a woman, sex digit 2.
func TestBuiltinPeselStartsWithTheDateOfItsCenturyAndEndsInTheParityOfItsSex(t *testing.T) {
	f := emptyGenerator(23)
	for _, c := range []struct{ date, want string }{
		{"18000101", "008101"}, {"18991231", "999231"}, {"19000101", "000101"},
		{"19440514", "440514"}, {"19991231", "991231"}, {"20000101", "002101"},
		{"20240229", "242229"}, {"20991231", "993231"},
	} {
		for sex, parity := range map[string]int{"1": 1, "2": 0} {
			t.Run(c.date+" "+sex, func(t *testing.T) {
				got := peselOf(t, f, c.date, sex)
				if len(got) != 11 || got[:6] != c.want || int(got[9]-'0')%2 != parity || !fejktest.ValidPESEL(got) {
					t.Errorf("pesel for %s and %s = %q, want a valid number starting with %s, whose tenth digit has parity %d", c.date, sex, got, c.want, parity)
				}
			})
		}
	}
}

func TestBuiltinPeselDrawsTheThreeDigitsBeforeTheSexDigitEvenly(t *testing.T) {
	f := emptyGenerator(24)
	seen := map[string]bool{}
	for range 4000 {
		seen[peselOf(t, f, "19680528", "1")[6:9]] = true
	}
	if len(seen) < 950 {
		t.Errorf("4000 numbers drew %d of the 1000 triples of digits before the sex digit, want nearly all", len(seen))
	}
}
