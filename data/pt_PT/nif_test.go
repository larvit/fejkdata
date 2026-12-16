package ptpt_test

import (
	"regexp"
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

// python-stdnum's pt.nif: the last digit is 11 less the weighted sum mod 11, weights 9 down to 2, and 0 where that is 10 or 11.
func validNIF(number string) bool {
	sum := 0
	for i, d := range number[:8] {
		sum += (9 - i) * int(d-'0')
	}
	return int(number[8]-'0') == (11-sum%11)%11%10
}

func TestPortugueseNIFIsAPersonsValidNumber(t *testing.T) {
	nif := regexp.MustCompile(`^[123][0-9]{8}$`)
	f := module.Generator(t)
	opening := map[byte]int{}
	fejktest.EachDraw(2000, func() string { return fejktest.Fake(t, f, "pt_PT.nif") }, func(got string) {
		if !nif.MatchString(got) || !validNIF(got) {
			t.Fatalf("pt_PT.nif = %q, want nine digits opening with 1, 2 or 3 that pass the check digit", got)
		}
		opening[got[0]]++
	})
	if len(opening) != 3 {
		t.Errorf("pt_PT.nif opened with %v, want each of 1, 2 and 3", opening)
	}
}
