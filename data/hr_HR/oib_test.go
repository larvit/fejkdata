package hrhr_test

import (
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

func TestCroatianOIBIsAValidNumber(t *testing.T) {
	f := module.Generator(t)
	fejktest.EachDraw(2000, func() string { return fejktest.Fake(t, f, "hr_HR.oib") }, func(got string) {
		if !fejktest.ValidOIB(got) {
			t.Fatalf("hr_HR.oib = %q, want eleven digits with the control digit of ISO 7064 MOD 11,10", got)
		}
	})
}
