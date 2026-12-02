package fejkdata

import (
	"fmt"
	"testing"
	"time"

	"github.com/larvit/fejkdata/internal/fejktest"
)

// 1237010180 is python-stdnum's at.vnr example and 2237010180 is the same with a wrong check digit.
// 1050010180 has check digit 0 and 9909010180 starts with 9. 3036010180 has a sum of 10 modulo 11,
// which no digit writes, and 0237010180 starts with 0.
func TestValidSocialInsuranceNumberChecksTheFirstDigitAndTheCheckDigit(t *testing.T) {
	for number, want := range map[string]bool{
		"1237010180": true, "1050010180": true, "9909010180": true, "1003000000": true,
		"2237010180": false, "1238010180": false, "0237010180": false, "3036010180": false, "1000000000": false,
		"123701018": false, "12370101800": false, "123701018a": false, "": false,
	} {
		if got := fejktest.ValidSocialInsuranceNumber(number); got != want {
			t.Errorf("ValidSocialInsuranceNumber(%q) = %v, want %v", number, got, want)
		}
	}
}

func socialInsuranceNumberOf(t *testing.T, f *Generator, date string) string {
	t.Helper()
	return mustRender(t, f, fmt.Sprintf(`{"format":"{socialinsurancenumber(d)}","d":"%s"}`, date))
}

// A number is a serial of three digits, the check digit, then the date as day, month and two digits
// of the year.
func TestBuiltinSocialInsuranceNumberEndsWithTheDateAsDayMonthAndTwoDigitsOfTheYear(t *testing.T) {
	f := emptyGenerator(41)
	for _, c := range []struct{ date, want string }{
		{"18000101", "010100"}, {"18991231", "311299"}, {"19000101", "010100"}, {"19680528", "280568"},
		{"20000229", "290200"}, {"20260115", "150126"}, {"20991231", "311299"},
	} {
		t.Run(c.date, func(t *testing.T) {
			got := socialInsuranceNumberOf(t, f, c.date)
			if len(got) != 10 || got[4:] != c.want || !fejktest.ValidSocialInsuranceNumber(got) {
				t.Errorf("socialinsurancenumber for %s = %q, want a valid one ending %s", c.date, got, c.want)
			}
		})
	}
}

// The serial is 100 to 999, which Wikipedia's article on the Sozialversicherungsnummer takes from the
// Hauptverband der österreichischen Sozialversicherungsträger. Where its sum gives 10 modulo 11, which
// no digit writes, the register adds 1 to the serial, so the draw takes another serial.
func TestBuiltinSocialInsuranceNumberDrawsASerialFrom100To999WithACheckDigit(t *testing.T) {
	serials, checks, firsts := map[string]bool{}, map[byte]bool{}, map[byte]bool{}
	for seed := range uint64(6000) {
		got := socialInsuranceNumberOf(t, emptyGenerator(seed), "19680528")
		if !fejktest.ValidSocialInsuranceNumber(got) {
			t.Fatalf("seed %d: %q, want a valid number", seed, got)
		}
		serials[got[:3]] = true
		firsts[got[0]] = true
		checks[got[3]] = true
	}
	if len(firsts) != 9 || len(checks) != 10 || len(serials) < 500 {
		t.Errorf("6000 numbers drew %d first digits, %d check digits and %d serials, want 9, 10 and over 500", len(firsts), len(checks), len(serials))
	}
}

func TestBuiltinSocialInsuranceNumberTakesTheDateAndNotTheYearFromToday(t *testing.T) {
	for _, today := range []time.Time{time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC), time.Date(2150, 6, 1, 0, 0, 0, 0, time.UTC)} {
		f := engineOn(43, today)
		if got := socialInsuranceNumberOf(t, f, "19741231"); got[4:] != "311274" {
			t.Errorf("socialinsurancenumber on %s = %q, want one ending 311274", today.Format("2006-01-02"), got)
		}
	}
}

func TestBuiltinSocialInsuranceNumberReadsTheDateOfABornCall(t *testing.T) {
	f := emptyGenerator(44)
	for range 200 {
		got := mustRender(t, f, `{"format":"{socialinsurancenumber(d)}","d":"{born(0,99,'20060102')}"}`)
		if !fejktest.ValidSocialInsuranceNumber(got) {
			t.Fatalf("socialinsurancenumber over born(0,99) = %q, want a valid one", got)
		}
	}
}

func TestBuiltinSocialInsuranceNumberPrintsNoneForABornDayAfter2099(t *testing.T) {
	f := engineOn(45, time.Date(2150, time.June, 1, 0, 0, 0, 0, time.UTC))
	if got := mustRender(t, f, `{"format":"{socialinsurancenumber(date)}","date":"{born(0,10,'20060102')}"}`); got != "" {
		t.Errorf("socialinsurancenumber for someone born after 2099 = %q, want nothing", got)
	}
}
