package fejkdata

import (
	"fmt"
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

// Per the Hungarian Wikipedia's page "Személyi azonosító", the check digit is the sum of the first
// ten digits, each times its place from 1 to 10, modulo 11, and a remainder of 10 is never issued.
// For 1000101000 the sum is 1 + 5 + 7 = 13, which is 2 modulo 11, so 10001010002 is valid. The other
// rows are worked out the same way, and 1000101003 has a remainder of 10, so no digit completes it.
func TestValidPersonalIdentificationNumber(t *testing.T) {
	for number, want := range map[string]bool{
		"10001010002": true, "20001010003": true, "30001010004": true,
		"10001010003": false, "1000101000": false, "100010100020": false, "1000101000a": false,
		"50001010006": false, "10013010005": false, "10002300007": false, "10001010030": false, "": false,
	} {
		if got := fejktest.ValidPersonalIdentificationNumber(number); got != want {
			t.Errorf("ValidPersonalIdentificationNumber(%q) = %v, want %v", number, got, want)
		}
	}
}

const personalIdentificationNumberTemplate = `{"format":"{personalidentificationnumber(sex,d)}","d":"%s","sex":"%s"}`

func personalIdentificationNumberOf(t *testing.T, f *Generator, date, sex string) string {
	t.Helper()
	return mustRender(t, f, fmt.Sprintf(personalIdentificationNumberTemplate, date, sex))
}

// The first digit is 1 for a man and 2 for a woman born in 1900 to 1999, and 3 and 4 for one born
// in 1800 to 1899 or 2000 on, and the date follows as YYMMDD.
func TestBuiltinPersonalIdentificationNumberStartsWithTheSexDigitAndTheDate(t *testing.T) {
	f := emptyGenerator(51)
	for _, c := range []struct{ date, man, woman string }{
		{"18000101", "3000101", "4000101"}, {"18991231", "3991231", "4991231"},
		{"19000101", "1000101", "2000101"}, {"19680528", "1680528", "2680528"},
		{"19991231", "1991231", "2991231"}, {"20000229", "3000229", "4000229"},
		{"20260115", "3260115", "4260115"}, {"20991231", "3991231", "4991231"},
	} {
		for sex, want := range map[string]string{"1": c.man, "2": c.woman} {
			t.Run(c.date+" "+sex, func(t *testing.T) {
				got := personalIdentificationNumberOf(t, f, c.date, sex)
				if len(got) != 11 || got[:7] != want || !fejktest.ValidPersonalIdentificationNumber(got) {
					t.Errorf("personalidentificationnumber for %s and %s = %q, want a valid number starting with %s", c.date, sex, got, want)
				}
			})
		}
	}
}

// A remainder of 10 is never issued, so the serials that would give it are never drawn: about one
// in eleven.
func TestBuiltinPersonalIdentificationNumberDrawsItsSerialEvenlyBesideTheOnesThatGiveRemainderTen(t *testing.T) {
	f := emptyGenerator(52)
	seen := map[string]bool{}
	for range 20000 {
		seen[personalIdentificationNumberOf(t, f, "19680528", "1")[7:10]] = true
	}
	if len(seen) < 880 || len(seen) > 940 {
		t.Errorf("20000 numbers drew %d of the 1000 serials, want about 909, the serials that don't give a remainder of 10", len(seen))
	}
}
