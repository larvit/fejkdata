package fejkdata

import (
	"fmt"
	"testing"
	"time"

	"github.com/larvit/fejkdata/internal/fejktest"
)

// 1201743399 is Wikipedia's example of a person's kennitala. 4504013150 is a company's, whose day
// holds 40 more, and 1201743398 is the example with the wrong check digit. 1201741428 ends in 8, a
// century no kennitala names, and 2902990920 is 29 February 2099, which doesn't exist.
func TestValidKennitalaChecksTheDateTheCenturyAndTheCheckDigit(t *testing.T) {
	for code, want := range map[string]bool{
		"1201743399": true, "1201741429": true, "1201741509": true, "0101001430": true, "2902001480": true,
		"1201743398": false, "4504013150": false, "3002741429": false, "2902990920": false, "1201741428": false,
		"1201741439": false, "1201743391": false, "120174339": false, "12017433990": false, "1201743a99": false,
	} {
		if got := fejktest.ValidKennitala(code); got != want {
			t.Errorf("ValidKennitala(%q) = %v, want %v", code, got, want)
		}
	}
}

func kennitalaOf(t *testing.T, f *Generator, date string) string {
	t.Helper()
	return mustRender(t, f, fmt.Sprintf(`{"format":"{kennitala(d)}","d":"%s"}`, date))
}

// A kennitala starts with the date as day, month and two digits of the year, then the two digits
// Registers Iceland's synthetic data marks its kennitölur with, 14 or 15, a check digit and 9 for the
// 1900s or 0 for the 2000s.
func TestBuiltinKennitalaStartsWithTheDateAndEndsInTheDigitOfItsCentury(t *testing.T) {
	f := emptyGenerator(31)
	for _, c := range []struct{ date, start, century string }{
		{"19000101", "010100", "9"}, {"19741231", "311274", "9"}, {"19991231", "311299", "9"},
		{"20000229", "290200", "0"}, {"20260115", "150126", "0"}, {"20991231", "311299", "0"},
	} {
		t.Run(c.date, func(t *testing.T) {
			got := kennitalaOf(t, f, c.date)
			if len(got) != 10 || got[:6] != c.start || got[9:] != c.century || !fejktest.ValidKennitala(got) {
				t.Errorf("kennitala for %s = %q, want a valid one starting %s and ending %s", c.date, got, c.start, c.century)
			}
			if got[6:8] != "14" && got[6:8] != "15" {
				t.Errorf("kennitala for %s = %q, want 14 or 15 as its seventh and eighth digits", c.date, got)
			}
		})
	}
}

// The check digit of the first eight digits is 11 less their sum modulo 11, and 0 where that sum is
// 0. Where the sum is 1 the digit would be 10, which no kennitala holds, so the draw takes the other
// of 14 and 15: 130160 would be 10 with 14 and 090160 would be 10 with 15. 120174 gives 2 with 14 and
// 0 with 15, and 010100 gives 3 with 14 and 1 with 15.
func TestBuiltinKennitalaTakesTheSeventhAndEighthDigitsThatGiveACheckDigit(t *testing.T) {
	for _, c := range []struct {
		date string
		want map[string]bool
	}{
		{"19740112", map[string]bool{"1201741429": true, "1201741509": true}},
		{"20000101", map[string]bool{"0101001430": true, "0101001510": true}},
		{"19600113", nil},
		{"19600109", nil},
	} {
		seen := map[string]bool{}
		for seed := range uint64(200) {
			got := kennitalaOf(t, emptyGenerator(seed), c.date)
			if !fejktest.ValidKennitala(got) {
				t.Fatalf("seed %d: kennitala for %s = %q, want a valid one", seed, c.date, got)
			}
			seen[got] = true
		}
		if c.want == nil {
			rr := map[string]bool{}
			for got := range seen {
				rr[got[6:8]] = true
			}
			if want := map[string]string{"19600113": "15", "19600109": "14"}[c.date]; len(rr) != 1 || !rr[want] {
				t.Errorf("200 kennitölur for %s drew the seventh and eighth digits %v, want only %s", c.date, rr, want)
			}
			continue
		}
		if fmt.Sprint(seen) != fmt.Sprint(c.want) {
			t.Errorf("200 kennitölur for %s were %v, want %v", c.date, seen, c.want)
		}
	}
}

func TestBuiltinKennitalaTakesTheCenturyFromTheDateAndNotFromToday(t *testing.T) {
	for _, today := range []time.Time{time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC), time.Date(2150, 6, 1, 0, 0, 0, 0, time.UTC)} {
		f := engineOn(33, today)
		if got := kennitalaOf(t, f, "19741231"); got[:6] != "311274" || got[9:] != "9" {
			t.Errorf("kennitala on %s = %q, want one starting 311274 and ending 9", today.Format("2006-01-02"), got)
		}
	}
}

func TestBuiltinKennitalaReadsTheDateOfABornCall(t *testing.T) {
	f := emptyGenerator(34)
	for range 200 {
		got := mustRender(t, f, `{"format":"{kennitala(d)}","d":"{born(0,99,'20060102')}"}`)
		if !fejktest.ValidKennitala(got) {
			t.Fatalf("kennitala over born(0,99) = %q, want a valid one", got)
		}
	}
}

func TestBuiltinKennitalaPrintsNoneForABornDayBefore1900(t *testing.T) {
	f := emptyGenerator(35)
	if got := mustRender(t, f, `{"format":"{kennitala(date)}","date":"{born(127,130,'20060102')}"}`); got != "" {
		t.Errorf("kennitala for someone born before 1900 = %q, want nothing", got)
	}
}
