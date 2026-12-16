package builtinfunc

import "testing"

func TestDniCompletesNumbersByTheInteriorMinistrysRule(t *testing.T) {
	for payload, want := range map[string]string{
		"12345678":  "Z",
		"00000000":  "T",
		"00000001":  "R",
		"00000023":  "T",
		"99999999":  "R",
		"1234-5678": "Z",
		"912345678": "Z",
		"123":       "P",
	} {
		if got := derived("dni", payload); got != want {
			t.Errorf("dni() after %q = %q, want %q", payload, got, want)
		}
	}
}
