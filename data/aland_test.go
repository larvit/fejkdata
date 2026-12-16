package data_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/fejktest"
)

func alandFixedPhone(*testing.T) func(n string) bool {
	return func(n string) bool { return strings.HasPrefix(n, "018 ") }
}

func TestAlandFixedPhoneIsUnderAreaCode18(t *testing.T) {
	f := shipped(t, fejkdata.WithSeed(1))
	national := regexp.MustCompile(`^018 [2-8][\d ]+$`)
	fejktest.EachDraw(2000, func() string {
		return fejktest.Fake(t, f, "sv_AX.phone-fixed")
	}, func(n string) {
		digits := strings.ReplaceAll(strings.TrimPrefix(n, "018 "), " ", "")
		if !national.MatchString(n) || len(digits) < 5 || len(digits) > 7 {
			t.Fatalf("sv_AX.phone-fixed = %q, want 018 and a subscriber of 5 to 7 digits opening with 2 to 8", n)
		}
	})
}

func TestAlandHenkilotunnusIsOfTheSeriesFinlandNeverIssues(t *testing.T) {
	f := shipped(t, fejkdata.WithSeed(1))
	code := regexp.MustCompile(`^\d{6}[-A]9\d{2}[0-9A-Y]$`)
	fejktest.EachDraw(2000, func() string {
		return fejktest.Fake(t, f, "sv_AX.henkilotunnus")
	}, func(id string) {
		if !code.MatchString(id) {
			t.Fatalf("sv_AX.henkilotunnus = %q, want a Finnish code of an individual number from 900", id)
		}
	})
}
