package fejkdata

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/larvit/fejkdata/internal/fejktest"
)

// Per python-stdnum's cz.rc, 710319/2745 is valid and 710319/2746 is not, 991231/123 is valid as a
// nine-digit number of 1899, and a nine-digit number of 1959 or a date that doesn't exist is not.
// A ten-digit number of 53 is of 2053, so 29 February is valid for 00, and not for a nine-digit 00.
func TestValidRodneCislo(t *testing.T) {
	for number, want := range map[string]bool{
		"710319/2745": true, "715319/2740": true, "991231/123": true, "000229/1234": true,
		"530101/0011": true, "541231/0013": true, "240229/999": true, "800101/001": true,
		"710319/2746": false, "110349/2745": false, "590312/123": false, "710319/274": false,
		"000229/123": false, "7103192745": false, "710319 2745": false, "710319/27455": false,
		"710319/274a": false, "7103192/745": false, "": false,
	} {
		if got := fejktest.ValidRodneCislo(number); got != want {
			t.Errorf("ValidRodneCislo(%q) = %v, want %v", number, got, want)
		}
	}
}

const rodneCisloTemplate = `{"format":"{rodnecislo(sex,d)}","d":"%s","sex":"%s"}`

func rodneCisloOf(t *testing.T, f *Generator, date, sex string) string {
	t.Helper()
	return mustRender(t, f, fmt.Sprintf(rodneCisloTemplate, date, sex))
}

// The number starts with the date as YYMMDD, with 50 added to the month of a woman, then a slash.
// A birth before 1954 has a three-digit serial and no check digit, and one from 1954 on has a
// fourth digit, as python-stdnum's cz.rc reads it.
func TestBuiltinRodneCisloStartsWithTheDateAndAddsFiftyToAWomansMonth(t *testing.T) {
	f := emptyGenerator(41)
	for _, c := range []struct {
		date, man, woman string
		length           int
	}{
		{"18800101", "800101/", "805101/", 10}, {"18991231", "991231/", "996231/", 10},
		{"19000101", "000101/", "005101/", 10}, {"19530228", "530228/", "535228/", 10},
		{"19540101", "540101/", "545101/", 11}, {"19680528", "680528/", "685528/", 11},
		{"19991231", "991231/", "996231/", 11}, {"20000229", "000229/", "005229/", 11},
		{"20260115", "260115/", "265115/", 11}, {"20531231", "531231/", "536231/", 11},
	} {
		for sex, want := range map[string]string{"1": c.man, "2": c.woman} {
			t.Run(c.date+" "+sex, func(t *testing.T) {
				got := rodneCisloOf(t, f, c.date, sex)
				if len(got) != c.length || got[:7] != want || !fejktest.ValidRodneCislo(got) {
					t.Errorf("rodnecislo for %s and %s = %q, want a valid number of %d characters starting with %s", c.date, sex, got, c.length, want)
				}
			})
		}
	}
}

// A ten-digit number is valid for a checker that reads the check digit as the first nine digits
// modulo 11 with 10 written as 0, and for one that wants the whole number divisible by 11. They
// differ where the remainder is 10, so the call never draws a serial that gives it.
func TestBuiltinRodneCisloNeverDrawsASerialWhoseRemainderIsTen(t *testing.T) {
	f := emptyGenerator(42)
	for range 3000 {
		got := rodneCisloOf(t, f, "19680528", "1")
		if n, _ := strconv.Atoi(got[:6] + got[7:]); n%11 != 0 {
			t.Fatalf("rodnecislo = %q, want a ten-digit number divisible by 11", got)
		}
	}
}

func TestBuiltinRodneCisloDrawsItsSerialEvenly(t *testing.T) {
	t.Parallel()
	for date, least := range map[string]int{"19680528": 880, "19300101": 950} {
		f := emptyGenerator(43)
		draw := drawOf(t, f, fmt.Sprintf(rodneCisloTemplate, date, "1"))
		seen := map[string]bool{}
		for range 20000 {
			seen[draw()[7:10]] = true
		}
		if len(seen) < least {
			t.Errorf("20000 numbers of %s drew %d of the 1000 serials, want at least %d", date, len(seen), least)
		}
	}
}

func TestBuiltinRodneCisloPrintsNoNumberForABornDayAfter2053(t *testing.T) {
	f := engineOn(13, time.Date(2150, time.June, 1, 0, 0, 0, 0, time.UTC))
	if got := mustRender(t, f, `{"format":"{rodnecislo(sex,date)}","date":"{born(0,10,'20060102')}","sex":"1"}`); got != "" {
		t.Errorf("rodnecislo for someone born after 2053 = %q, want nothing", got)
	}
}

func TestBuiltinRodneCisloPrintsNoNumberForABornDayBefore1880(t *testing.T) {
	f := engineOn(14, time.Date(1885, time.June, 1, 0, 0, 0, 0, time.UTC))
	if got := mustRender(t, f, `{"format":"{rodnecislo(sex,date)}","date":"{born(10,20,'20060102')}","sex":"1"}`); got != "" {
		t.Errorf("rodnecislo for someone born before 1880 = %q, want nothing", got)
	}
}
