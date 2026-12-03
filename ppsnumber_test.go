package fejkdata

import (
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

// These are python-stdnum's examples for ie.pps: 6433435F is valid, with a second letter or with
// none, 6433435E has the wrong check letter, and 6433435OA and 6433435IH are numbers of the 2013
// format, where the second letter A or H goes into the check. 6433435VH breaks that check.
func TestValidPPS(t *testing.T) {
	for number, want := range map[string]bool{
		"6433435F": true, "6433435FT": true, "6433435FW": true, "6433435FX": true,
		"6433435OA": true, "6433435IH": true,
		"6433435E": false, "6433435VH": false, "6433435FA": false, "6433435OB": false,
		"643343F": false, "64334355F": false, "6433435FZ": false, "6433435f": false, "": false,
	} {
		if got := fejktest.ValidPPS(number); got != want {
			t.Errorf("ValidPPS(%q) = %v, want %v", number, got, want)
		}
	}
}

func ppsNumbers(t *testing.T, seed uint64, n int) []string {
	t.Helper()
	f := emptyGenerator(seed)
	return fejktest.DrawsInTurn(n, func() string { return mustRender(t, f, `{"format":"{ppsnumber()}"}`) })
}

// The number is of the 2013 format for an individual: seven digits, the check letter and an A.
func TestBuiltinPPSNumberDrawsAValidNumberOfTheFormatForAnIndividual(t *testing.T) {
	for _, got := range ppsNumbers(t, 1, 5000) {
		if len(got) != 9 || got[8] != 'A' || !fejktest.ValidPPS(got) {
			t.Fatalf("ppsnumber() = %q, want seven digits, a check letter and an A that python-stdnum's ie.pps accepts", got)
		}
	}
}

func TestBuiltinPPSNumberDrawsEveryDigitAtEveryPlaceAndEveryCheckLetter(t *testing.T) {
	var digits [7]map[byte]bool
	for i := range digits {
		digits[i] = map[byte]bool{}
	}
	letters := map[byte]bool{}
	for _, got := range ppsNumbers(t, 2, 4000) {
		for i := range digits {
			digits[i][got[i]] = true
		}
		letters[got[7]] = true
	}
	for i, seen := range digits {
		if len(seen) != 10 {
			t.Errorf("ppsnumber() drew %d different digits at place %d in 4000, want all ten", len(seen), i+1)
		}
	}
	if len(letters) != 23 {
		t.Errorf("ppsnumber() drew %d different check letters in 4000, want all 23", len(letters))
	}
}
