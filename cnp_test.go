package fejkdata

import (
	"fmt"
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

// Per python-stdnum's ro.cnp, 1630615123457 is valid and 1630615123458 is not. The check digit is
// the first twelve digits weighted 2, 7, 9, 1, 4, 6, 3, 5, 8, 2, 7 and 9, added up, modulo 11, with
// 10 written as 1: 1630615123457's sum of 216 gives 7, and 1800101211421's sum of 131 gives 10.
func TestValidCNPAppliesTheWeightsAndWritesTenAsOne(t *testing.T) {
	for number, want := range map[string]bool{
		"1630615123457": true, "1800101211421": true,
		"1630615123458": false, "1800101211420": false, "163061512345": false, "16306151234570": false, "163061512345a": false,
		"0630615123455": false, "1631315123457": false,
	} {
		if got := fejktest.ValidCNP(number); got != want {
			t.Errorf("ValidCNP(%q) = %v, want %v", number, got, want)
		}
	}
}

const cnpTemplate = `{"format":"{cnp(sex,d)}","d":"%s","sex":"%s"}`

func cnpOf(t *testing.T, f *Generator, date, sex string) string {
	t.Helper()
	return mustRender(t, f, fmt.Sprintf(cnpTemplate, date, sex))
}

// The first digit is 1 for a man and 2 for a woman born in the 1900s, 3 and 4 in the 1800s, and 5
// and 6 in the 2000s. The date follows as YYMMDD.
func TestBuiltinCnpStartsWithTheSexAndCenturyDigitAndTheDate(t *testing.T) {
	f := emptyGenerator(23)
	for _, c := range []struct{ date, sex, want string }{
		{"19630615", "1", "1630615"}, {"19630615", "2", "2630615"},
		{"18000101", "1", "3000101"}, {"18991231", "2", "4991231"},
		{"20000101", "1", "5000101"}, {"20991231", "2", "6991231"},
	} {
		for range 50 {
			if got := cnpOf(t, f, c.date, c.sex); got[:7] != c.want || !fejktest.ValidCNP(got) {
				t.Fatalf("date %s, sex %s: %q, want a valid CNP starting %s", c.date, c.sex, got, c.want)
			}
		}
	}
}

// The county code is one of 01 to 46, 51 and 52, and the serial number 001 to 999.
func TestBuiltinCnpDrawsEveryCountyAndASerialFrom001(t *testing.T) {
	f := emptyGenerator(24)
	counties := map[string]bool{}
	for range 4000 {
		got := cnpOf(t, f, "19680528", "1")
		counties[got[7:9]] = true
		if got[9:12] == "000" {
			t.Fatalf("%q has the serial number 000", got)
		}
	}
	for code := 1; code <= 52; code++ {
		want := code <= 46 || code >= 51
		if counties[fmt.Sprintf("%02d", code)] != want {
			t.Errorf("county %02d drawn: %v, want %v", code, !want, want)
		}
	}
	if len(counties) != 48 {
		t.Errorf("4000 numbers drew %d county codes, want 48", len(counties))
	}
}
