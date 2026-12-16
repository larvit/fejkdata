package data_test

import (
	"errors"
	"testing"
)

var errPoolBigEnough = errors.New("the load admitted the run")

// refusingWriter fails on its first write, so a run that passes the load's refusal ends at once, and the test reads only the count.
type refusingWriter struct{}

func (refusingWriter) Write([]byte) (int, error) { return 0, errPoolBigEnough }

func wantAMillionUniqueRows(t *testing.T, path string) {
	t.Helper()
	err := shipped(t).Write(refusingWriter{}, `{"columns":{"n":{"format":"{/`+path+`}","unique":true}},"repeat":1000000,"output":"csv"}`)
	if !errors.Is(err, errPoolBigEnough) {
		t.Errorf("a million unique rows of %s: %v, want the load to admit the run", path, err)
	}
}

func TestLocaleEmailPoolHoldsAMillionRowsUnique(t *testing.T) {
	t.Parallel()
	eachLocale(t, ships(t, "email"), func(t *testing.T, l shippedLocale) {
		wantAMillionUniqueRows(t, l.name+".email")
	})
}
