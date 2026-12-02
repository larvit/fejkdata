package fejkdata

import (
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

func TestValidOIBAcceptsPublishedNumbers(t *testing.T) {
	for _, id := range []string{"12345678903", "33392005961", "69435151530"} {
		if !fejktest.ValidOIB(id) {
			t.Errorf("%s has the control digit of ISO 7064 MOD 11,10, want it valid", id)
		}
	}
}

func TestValidOIBRefusesWhatTheRuleForbids(t *testing.T) {
	for name, id := range map[string]string{
		"a wrong control digit": "12345678901",
		"ten digits":            "1234567890",
		"twelve digits":         "123456789031",
		"a letter":              "1234567890x",
	} {
		t.Run(name, func(t *testing.T) {
			if fejktest.ValidOIB(id) {
				t.Errorf("%s breaks the rule for an OIB, want it refused", id)
			}
		})
	}
}

func oibs(t *testing.T, seed uint64, n int) []string {
	t.Helper()
	f := emptyGenerator(seed)
	return fejktest.DrawsInTurn(n, func() string { return mustRender(t, f, `{"format":"{oib()}"}`) })
}

func TestBuiltinOIBDrawsAValidNumber(t *testing.T) {
	for _, got := range oibs(t, 1, 5000) {
		if !fejktest.ValidOIB(got) {
			t.Fatalf("oib() = %q, want eleven digits with the control digit of ISO 7064 MOD 11,10", got)
		}
	}
}

func TestBuiltinOIBDrawsEveryDigitAtEveryPosition(t *testing.T) {
	var seen [11]map[byte]bool
	for i := range seen {
		seen[i] = map[byte]bool{}
	}
	for _, got := range oibs(t, 2, 2000) {
		for i := range seen {
			seen[i][got[i]] = true
		}
	}
	for i, digits := range seen {
		if len(digits) != 10 {
			t.Errorf("oib() drew %d different digits at position %d in 2000, want all ten", len(digits), i+1)
		}
	}
}

func TestBuiltinOIBRepeatsWithItsSeed(t *testing.T) {
	a, b := oibs(t, 4, 50), oibs(t, 4, 50)
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("oib() drew %q then %q from one seed, want the same number", a[i], b[i])
		}
	}
}
