package fejkdata

import (
	"fmt"
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

// 160595-515 is the National Register's example 160595-519 with the check digit its own weights give.
func TestValidPTalAppliesTheWeightsAndTheCenturyOfTheSerial(t *testing.T) {
	for number, want := range map[string]bool{
		"160595-515": true, "010100-003": true,
		"160595-519": false, "160595515": false, "160595-51": false, "160595-5150": false,
		"16059a-515": false, "310295-000": false, "290200-016": false, "290200-504": true,
		"011395-007": false, "010095-018": false,
	} {
		if got := fejktest.ValidPTal(number); got != want {
			t.Errorf("ValidPTal(%q) = %v, want %v", number, got, want)
		}
	}
}

const pTalTemplate = `{"format":"{ptal(sex,d)}","d":"%s","sex":"%s"}`

func pTalOf(t *testing.T, f *Generator, date, sex string) string {
	t.Helper()
	return mustRender(t, f, fmt.Sprintf(pTalTemplate, date, sex))
}

// The last digit is odd for a man, sex digit 1, and even for a woman, sex digit 2, and the serial
// starts at 00 for the 1900s and at 50 for the 1800s and 2000s.
func TestBuiltinPTalStartsWithItsDateAndEndsInTheParityOfItsSex(t *testing.T) {
	f := emptyGenerator(25)
	for _, c := range []struct {
		date, want string
		first      int
	}{
		{"18000101", "010100", 50}, {"18991231", "311299", 50}, {"19000101", "010100", 0},
		{"19950516", "160595", 0}, {"19991231", "311299", 0}, {"20000101", "010100", 50},
		{"20240229", "290224", 50}, {"20991231", "311299", 50},
	} {
		for sex, parity := range map[string]int{"1": 1, "2": 0} {
			t.Run(c.date+" "+sex, func(t *testing.T) {
				for range 200 {
					got := pTalOf(t, f, c.date, sex)
					if !fejktest.ValidPTal(got) || got[:6] != c.want || int(got[9]-'0')%2 != parity {
						t.Fatalf("ptal for %s and %s = %q, want a valid number starting with %s, whose last digit has parity %d", c.date, sex, got, c.want, parity)
					}
					if serial := int(got[7]-'0')*10 + int(got[8]-'0'); serial < c.first || serial >= c.first+50 {
						t.Fatalf("ptal for %s = %q, want a serial of %02d to %02d", c.date, got, c.first, c.first+49)
					}
				}
			})
		}
	}
}

func TestBuiltinPTalDrawsEverySerialThatLeavesACheckDigitOfItsSex(t *testing.T) {
	f := emptyGenerator(26)
	for sex, parity := range map[string]int{"1": 1, "2": 0} {
		t.Run(sex, func(t *testing.T) {
			want := map[string]bool{}
			for serial := range 50 {
				for check := parity; check < 10; check += 2 {
					if number := fmt.Sprintf("160595-%02d%d", serial, check); fejktest.ValidPTal(number) {
						want[number] = true
					}
				}
			}
			seen := map[string]bool{}
			for range 2000 {
				seen[pTalOf(t, f, "19950516", sex)] = true
			}
			if len(want) == 0 || fmt.Sprint(seen) != fmt.Sprint(want) {
				t.Errorf("2000 draws printed %v, want each of %v", seen, want)
			}
		})
	}
}

func TestBuiltinPTalPrintsNothingForABornDayOutsideTheYearsItWrites(t *testing.T) {
	got := mustRender(t, emptyGenerator(27), `{"format":"{ptal(sex,d)}","d":"{born(300,300,'20060102')}","sex":"1"}`)
	if got != "" {
		t.Errorf("ptal of a day 300 years back = %q, want nothing", got)
	}
}
