package fejkdata

import (
	"fmt"
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

// The two valid numbers were worked out by hand, apart from this code. 1893120105732 ends in 3, the
// Luhn digit of 18931201057, and 2, the Verhoeff digit of 18931201057 from Wikipedia's Verhoeff
// tables. 2000022900011 is the same for 29 February 2000. Each false number breaks one rule: a Luhn
// or Verhoeff digit, the length, a letter, or a day that doesn't exist, 31 November 1893 or 29
// February 1900.
func TestValidNationalIdentificationNumberChecksTheDateTheLuhnAndTheVerhoeffDigit(t *testing.T) {
	for number, want := range map[string]bool{
		"1893120105732": true,
		"1893120105742": false, "1893120105733": false, "189312010573": false, "18931201057320": false,
		"189312010573a": false, "1893113105789": false, "1900022900043": false, "2000022900011": true,
	} {
		if got := fejktest.ValidNationalIdentificationNumber(number); got != want {
			t.Errorf("ValidNationalIdentificationNumber(%q) = %v, want %v", number, got, want)
		}
	}
}

func nationalIdentificationNumberOf(t *testing.T, f *Generator, date string) string {
	t.Helper()
	return mustRender(t, f, fmt.Sprintf(`{"format":"{nationalidentificationnumber(d)}","d":"%s"}`, date))
}

// The number is the date as YYYYMMDD and a serial of three digits, as Luxembourg's tax
// administration lays it out, then the Luhn digit and the Verhoeff digit, each over the first 11
// digits, as OECD's sheet on Luxembourg's tax identification numbers states.
func TestBuiltinNationalIdentificationNumberStartsWithTheDateAndIsValid(t *testing.T) {
	f := emptyGenerator(31)
	for _, date := range []string{"18000101", "18931201", "19000228", "19680528", "20000229", "20991231"} {
		t.Run(date, func(t *testing.T) {
			got := nationalIdentificationNumberOf(t, f, date)
			if len(got) != 13 || got[:8] != date || !fejktest.ValidNationalIdentificationNumber(got) {
				t.Errorf("nationalidentificationnumber for %s = %q, want a valid one starting %s", date, got, date)
			}
		})
	}
}

func TestBuiltinNationalIdentificationNumberDrawsItsThreeDigitSerialEvenly(t *testing.T) {
	t.Parallel()
	f := emptyGenerator(32)
	seen := map[string]bool{}
	for range 20000 {
		seen[nationalIdentificationNumberOf(t, f, "19680528")[8:11]] = true
	}
	if len(seen) < 950 {
		t.Errorf("20000 numbers drew %d of the 1000 serials, want nearly all", len(seen))
	}
}
