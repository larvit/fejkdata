package fejkdata

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/larvit/fejkdata/internal/fejktest"
)

// Per python-stdnum's be.nn, 85073003328 and 17073003384 are valid numbers, the second of someone
// born in 2017, whose check number has a 2 before the nine digits.
func TestValidNationalRegisterNumberTakesTheCheckNumberWithOrWithoutTheTwo(t *testing.T) {
	for number, want := range map[string]bool{
		"85073003328": true, "17073003384": true, "85073003329": false, "17073003385": false,
		"12345678901": false, "8507300332": false, "850730033280": false, "00000000000": false,
		"85133003328": false, "8507300332a": false,
	} {
		if got := fejktest.ValidNationalRegisterNumber(number); got != want {
			t.Errorf("ValidNationalRegisterNumber(%q) = %v, want %v", number, got, want)
		}
	}
}

const nationalRegisterNumberTemplate = `{"format":"{nationalregisternumber(sex,d)}","d":"%s","sex":"%s"}`

func nationalRegisterNumberOf(t *testing.T, f *Generator, date, sex string) string {
	t.Helper()
	return mustRender(t, f, fmt.Sprintf(nationalRegisterNumberTemplate, date, sex))
}

// The number starts with the date of birth as year, month and day of two digits each, whatever the
// century.
func TestBuiltinNationalRegisterNumberStartsWithTheDateOfBirth(t *testing.T) {
	f := emptyGenerator(11)
	for _, c := range []struct{ date, want string }{
		{"19680528", "680528"}, {"20240229", "240229"}, {"20991231", "991231"}, {"19000101", "000101"},
	} {
		t.Run(c.date, func(t *testing.T) {
			got := nationalRegisterNumberOf(t, f, c.date, "1")
			if len(got) != 11 || got[:6] != c.want || !fejktest.ValidNationalRegisterNumber(got) {
				t.Errorf("nationalregisternumber for %s = %q, want a valid number starting %s", c.date, got, c.want)
			}
		})
	}
}

// The check number is 97 minus the remainder of the first nine digits divided by 97, and for someone
// born from 2000 on 2,000,000,000 is added to those nine digits first.
func TestBuiltinNationalRegisterNumberChecksTheNineDigitsWithATwoFrom2000(t *testing.T) {
	f := emptyGenerator(12)
	for _, c := range []struct {
		date   string
		prefix int
	}{{"19991231", 0}, {"20000101", 2_000_000_000}, {"20240229", 2_000_000_000}, {"19680528", 0}} {
		t.Run(c.date, func(t *testing.T) {
			for range 50 {
				got := nationalRegisterNumberOf(t, f, c.date, "1")
				nine, _ := strconv.Atoi(got[:9])
				if want := fmt.Sprintf("%02d", 97-(c.prefix+nine)%97); got[9:] != want {
					t.Fatalf("nationalregisternumber for %s = %q, want the check number %s", c.date, got, want)
				}
			}
		})
	}
}

// The serial number is odd for a man, from 001 to 997, and even for a woman, from 002 to 998.
func TestBuiltinNationalRegisterNumberDrawsAnOddSerialForAManAndAnEvenOneForAWoman(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		sex           string
		first, last   int
		remainderWant int
	}{{"1", 1, 997, 1}, {"2", 2, 998, 0}} {
		t.Run(c.sex, func(t *testing.T) {
			seen := map[int]bool{}
			lowest, highest := 1000, 0
			for seed := range uint64(6000) {
				got := nationalRegisterNumberOf(t, emptyGenerator(seed), "19680528", c.sex)
				serial, err := strconv.Atoi(got[6:9])
				if err != nil || serial%2 != c.remainderWant || serial < c.first || serial > c.last || !fejktest.ValidNationalRegisterNumber(got) {
					t.Fatalf("seed %d: %q, want a valid number with a serial from %03d to %03d of parity %d", seed, got, c.first, c.last, c.remainderWant)
				}
				seen[serial/100] = true
				lowest, highest = min(lowest, serial), max(highest, serial)
			}
			if len(seen) != 10 || lowest > c.first+10 || highest < c.last-10 {
				t.Errorf("6000 numbers drew serials in the hundreds %v from %d to %d, want every hundred and both ends of %d to %d", seen, lowest, highest, c.first, c.last)
			}
		})
	}
}

// The number holds no century, so someone born in the 1800s gets the digits of the 1900s, which no
// check tells from the digits of someone born in the 1900s.
func TestBuiltinNationalRegisterNumberHoldsNoCenturyForTheEighteenHundreds(t *testing.T) {
	got := nationalRegisterNumberOf(t, emptyGenerator(13), "18990101", "2")
	if got[:6] != "990101" || !fejktest.ValidNationalRegisterNumber(got) {
		t.Errorf("nationalregisternumber for 18990101 = %q, want a valid number starting 990101", got)
	}
}

func TestBuiltinNationalRegisterNumberTakesTheCenturyFromTheDateAndNotFromToday(t *testing.T) {
	for _, today := range []time.Time{time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC), time.Date(2150, 6, 1, 0, 0, 0, 0, time.UTC)} {
		f := engineOn(13, today)
		if got := nationalRegisterNumberOf(t, f, "20000101", "2"); got[:6] != "000101" || !fejktest.ValidNationalRegisterNumber(got) {
			t.Errorf("nationalregisternumber on %s = %q, want a valid one starting 000101", today.Format("2006-01-02"), got)
		}
	}
}

func TestBuiltinNationalRegisterNumberReadsTheDateOfABornCall(t *testing.T) {
	f := emptyGenerator(14)
	for range 200 {
		got := mustRender(t, f, `{"format":"{nationalregisternumber(sex,d)}","d":"{born(0,99,'20060102')}","sex":"2"}`)
		if serial, _ := strconv.Atoi(got[6:9]); !fejktest.ValidNationalRegisterNumber(got) || serial%2 != 0 {
			t.Fatalf("nationalregisternumber over born(0,99) = %q, want a valid number of a woman", got)
		}
	}
}

func TestBuiltinNationalRegisterNumberPrintsNoNumberForABornDayAfter2099(t *testing.T) {
	f := engineOn(12, time.Date(2150, time.June, 1, 0, 0, 0, 0, time.UTC))
	if got := mustRender(t, f, `{"format":"{nationalregisternumber(sex,date)}","date":"{born(0,10,'20060102')}","sex":"1"}`); got != "" {
		t.Errorf("nationalregisternumber for someone born after 2099 = %q, want nothing", got)
	}
}
