package fejkdata

import (
	"fmt"
	"regexp"
	"testing"
)

func identityCardNumberOf(t *testing.T, f *Generator, island, date string) string {
	t.Helper()
	return mustRender(t, f, fmt.Sprintf(`{"format":"{identitycardnumber(i,d)}","i":"%s","d":"%s"}`, island, date))
}

// The number is five digits of the birth registration, the last two digits of the year it was
// registered in and a letter for island and century, as the FAQ of Identità's Identity Cards Unit
// lays it out. The FAQ gives no letter to the year 2000, which takes the one of its century.
func TestBuiltinIdentityCardNumberWritesTheYearAndTheLetterOfIslandAndCentury(t *testing.T) {
	f := emptyGenerator(33)
	for _, c := range []struct{ island, date, end string }{
		{"Malta", "18000101", "00B"}, {"Malta", "18991231", "99B"},
		{"Malta", "19000101", "00M"}, {"Malta", "19991231", "99M"},
		{"Malta", "20000101", "00L"}, {"Malta", "20991231", "99L"},
		{"Gozo", "18680528", "68Z"}, {"Gozo", "19680528", "68G"}, {"Gozo", "20260528", "26H"},
	} {
		t.Run(c.island+" "+c.date, func(t *testing.T) {
			want := regexp.MustCompile(`^\d{5}` + c.end + `$`)
			if got := identityCardNumberOf(t, f, c.island, c.date); !want.MatchString(got) {
				t.Errorf("identitycardnumber on %s for %s = %q, want five digits and %s", c.island, c.date, got, c.end)
			}
		})
	}
}

func TestBuiltinIdentityCardNumberDrawsItsFiveDigitRegistrationNumberEvenly(t *testing.T) {
	f := emptyGenerator(34)
	leading := map[byte]int{}
	for range 20000 {
		got := identityCardNumberOf(t, f, "Malta", "19680528")
		if got[:5] == "00000" {
			t.Fatalf("%q has the registration number 0", got)
		}
		leading[got[0]]++
	}
	for d := byte('0'); d <= '9'; d++ {
		if n := leading[d]; n < 1800 || n > 2200 {
			t.Errorf("%d of 20000 registration numbers start with %c, want about 2000", n, d)
		}
	}
}
