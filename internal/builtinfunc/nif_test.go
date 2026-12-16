package builtinfunc

import "testing"

func TestNifCompletesNumbersByPythonStdnumsRule(t *testing.T) {
	for payload, want := range map[string]string{
		"50196484":      "3",
		"99999999":      "0",
		"10000000":      "2",
		"10000010":      "0",
		"PT 501 964 84": "3",
		"123":           "6",
		"950196484":     "3",
	} {
		if got := derived("nif", payload); got != want {
			t.Errorf("nif() after %q = %q, want %q", payload, got, want)
		}
	}
}
