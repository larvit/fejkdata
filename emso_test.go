package fejkdata

import (
	"fmt"
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

// Per python-stdnum's si.emso, 0101006500006 is valid. The check digit is the first twelve digits
// weighted 7, 6, 5, 4, 3, 2, 7, 6, 5, 4, 3 and 2, added up, modulo 11: a remainder of 0 gives 0,
// and any other the difference from 11. 1505985505002's sum of 185 leaves 9, which gives 2, and a
// remainder of 1, as of 010199050002, gives no number. A year of 800 or more is in the 1000s and
// any other in the 2000s, so 29 February is a day of 000, the year 2000, and of neither 800, the
// year 1800, nor 001.
func TestValidEMSOAppliesTheWeightsAndRefusesARemainderOfOne(t *testing.T) {
	for number, want := range map[string]bool{
		"0101006500006": true, "1505985505002": true,
		"0101006500007": false, "1505985505003": false, "0101990500020": false, "0101990500021": false,
		"010100650000": false, "01010065000060": false, "010100650000a": false, "3101006500006": false,
		"2902800500002": false, "2902000500004": true, "2902001500008": false,
	} {
		if got := fejktest.ValidEMSO(number); got != want {
			t.Errorf("ValidEMSO(%q) = %v, want %v", number, got, want)
		}
	}
}

const emsoTemplate = `{"format":"{emso(sex,d)}","d":"%s","sex":"%s"}`

func emsoOf(t *testing.T, f *Generator, date, sex string) string {
	t.Helper()
	return mustRender(t, f, fmt.Sprintf(emsoTemplate, date, sex))
}

// The date is written DDMMYYY, the year by its last three digits, then the register 50, and the
// serial is 000 to 499 for a man and 500 to 999 for a woman.
func TestBuiltinEmsoStartsWithTheDateAndTheRegisterAndSplitsTheSerialBySex(t *testing.T) {
	f := emptyGenerator(25)
	for _, c := range []struct {
		date, sex, want string
		lo, hi          string
	}{
		{"19850515", "1", "150598550", "000", "499"},
		{"19850515", "2", "150598550", "500", "999"},
		{"20060101", "1", "010100650", "000", "499"},
		{"18991231", "2", "311289950", "500", "999"},
	} {
		for range 500 {
			got := emsoOf(t, f, c.date, c.sex)
			if len(got) != 13 || got[:9] != c.want || got[9:12] < c.lo || got[9:12] > c.hi || !fejktest.ValidEMSO(got) {
				t.Fatalf("date %s, sex %s: %q, want a valid EMŠO starting %s with a serial %s to %s", c.date, c.sex, got, c.want, c.lo, c.hi)
			}
		}
	}
}
