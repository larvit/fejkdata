package data_test

import (
	"errors"
	"testing"
)

var errPoolBigEnough = errors.New("the run passed the load's count of the pool")

type refusingWriter struct{}

func (refusingWriter) Write([]byte) (int, error) { return 0, errPoolBigEnough }

// TestLocaleEmailPoolHoldsAMillionRowsUnique asks for a million rows of the locale's email as a unique column, which the
// load admits only where the column counts two million values. It reads the count and nothing else: the first byte the
// run writes ends it.
func TestLocaleEmailPoolHoldsAMillionRowsUnique(t *testing.T) {
	eachLocale(t, ships(t, "email"), func(t *testing.T, l shippedLocale) {
		err := shipped(t).Write(refusingWriter{}, `{"columns":{"n":{"format":"{/`+l.name+`.email}","unique":true}},"repeat":1000000,"output":"csv"}`)
		if !errors.Is(err, errPoolBigEnough) {
			t.Errorf("a million unique rows of %s.email: %v, want the count to be at least 2 million", l.name, err)
		}
	})
}
