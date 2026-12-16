package enie_test

import (
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

func TestIrishPPSNumberIsAValidNumberOfTheFormatForAnIndividual(t *testing.T) {
	f := module.Generator(t)
	fejktest.EachDraw(2000, func() string { return fejktest.Fake(t, f, "en_IE.pps-number") }, func(got string) {
		if len(got) != 9 || got[8] != 'A' || !fejktest.ValidPPS(got) {
			t.Fatalf("en_IE.pps-number = %q, want seven digits, a check letter and an A that python-stdnum's ie.pps accepts", got)
		}
	})
}
