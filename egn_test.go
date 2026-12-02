package fejkdata

import (
	"fmt"
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

// Per python-stdnum's bg.egn, 7523169263 and 8032056031 are valid, in the 1800s by their months 23
// and 32, and so is 7542011030 in the 2000s by its month 42. The check digit is the first nine
// digits weighted 2, 4, 8, 5, 10, 9, 7, 3 and 6, added up, modulo 11: 234 gives 3, 155 gives 1 and
// 110 gives 0. 8501010006 is valid in the 1900s, since its sum of 50 gives 6. Wikipedia's second example, 1547121580, is valid in the 2000s; its first, 7901050018, adds up to 106, not the 140 it states, so it is not.
func TestValidEGNAppliesTheWeightsAndTheCenturyOfTheMonth(t *testing.T) {
	for number, want := range map[string]bool{
		"7523169263": true, "8032056031": true, "7542011030": true, "8501010006": true, "1547121580": true,
		"7523169262": false, "7901050018": false, "8501010007": false, "752316926": false, "75231692630": false, "752316926a": false,
		"8500010007": false, "8513010006": false, "8533010006": false, "8553010006": false, "8560010006": false,
		"8502300006": false, "8502310006": false, "8520010006": false,
	} {
		if got := fejktest.ValidEGN(number); got != want {
			t.Errorf("ValidEGN(%q) = %v, want %v", number, got, want)
		}
	}
}

const egnTemplate = `{"format":"{egn(sex,d)}","d":"%s","sex":"%s"}`

func egnOf(t *testing.T, f *Generator, date, sex string) string {
	t.Helper()
	return mustRender(t, f, fmt.Sprintf(egnTemplate, date, sex))
}

// The date is year, month and day of two digits each, the month raised by 20 for the 1800s and by
// 40 for the 2000s, as Wikipedia's page on national identification numbers writes them. The ninth
// digit is even for a man and odd for a woman.
func TestBuiltinEgnStartsWithTheDateOfItsCenturyAndEndsInTheParityOfItsSex(t *testing.T) {
	f := emptyGenerator(21)
	for _, c := range []struct{ date, want string }{
		{"18000101", "002101"}, {"18991231", "993231"}, {"19000101", "000101"},
		{"19330924", "330924"}, {"19991231", "991231"}, {"20000101", "004101"},
		{"20240229", "244229"}, {"20991231", "995231"},
	} {
		for sex, parity := range map[string]int{"1": 0, "2": 1} {
			t.Run(c.date+" "+sex, func(t *testing.T) {
				got := egnOf(t, f, c.date, sex)
				if len(got) != 10 || got[:6] != c.want || int(got[8]-'0')%2 != parity || !fejktest.ValidEGN(got) {
					t.Errorf("egn for %s and %s = %q, want a valid number starting with %s, whose ninth digit has parity %d", c.date, sex, got, c.want, parity)
				}
			})
		}
	}
}

func TestBuiltinEgnDrawsTheTwoDigitsBeforeTheSexDigitEvenly(t *testing.T) {
	f := emptyGenerator(22)
	seen := map[string]bool{}
	for range 2000 {
		seen[egnOf(t, f, "19680528", "1")[6:8]] = true
	}
	if len(seen) < 95 {
		t.Errorf("2000 numbers drew %d of the 100 pairs of digits before the sex digit, want nearly all", len(seen))
	}
}
