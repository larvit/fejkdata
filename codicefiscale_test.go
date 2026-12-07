package fejkdata

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/larvit/fejkdata/internal/fejktest"
)

// The codes and their check letters follow python-stdnum's it.codicefiscale: its own examples
// RCCMNL83S18D969H and CNTCHR83T41D969D, and 29 February, which exists in 1924 and 2000 but not
// in 1923.
func TestValidCodiceFiscaleChecksTheLetterAndTheDate(t *testing.T) {
	for code, want := range map[string]bool{
		"RCCMNL83S18D969H": true, "CNTCHR83T41D969D": true, "RSSMRA24B29H501G": true, "RSSMRA00B29H501Y": true,
		"RCCMNL83S18D969A": false, "RCCMNL83S18D969": false, "RCCMNL83S18D969HH": false, "rccmnl83s18d969h": false,
		"RSSMRA23B29H501F": false, "RSSMRA85A32H501H": false, "RSSMRA85A72H501L": false,
		"RSSMRA85F10H501N": false, "RSSMRA85A10H50AC": false,
	} {
		if got := fejktest.ValidCodiceFiscale(code); got != want {
			t.Errorf("ValidCodiceFiscale(%q) = %v, want %v", code, got, want)
		}
	}
}

const codiceFiscaleTemplate = `{"format":"{codicefiscale(sex,d)}","d":"%s","sex":"%s"}`

func codiceFiscaleOf(t *testing.T, f *Generator, date, sex string) string {
	t.Helper()
	return mustRender(t, f, fmt.Sprintf(codiceFiscaleTemplate, date, sex))
}

// After six letters, the code writes the year as two digits, the month as a letter, A for January
// to T for December, and the day, plus 40 for a woman, as python-stdnum's get_birth_date and
// get_gender read them.
func TestBuiltinCodiceFiscaleWritesTheDateAndTheSexAfterSixLetters(t *testing.T) {
	f := emptyGenerator(41)
	for _, c := range []struct{ date, man, woman string }{
		{"19330924", "33P24", "33P64"}, {"19680528", "68E28", "68E68"}, {"19850101", "85A01", "85A41"},
		{"19991231", "99T31", "99T71"}, {"20000229", "00B29", "00B69"}, {"20240715", "24L15", "24L55"},
		{"19510312", "51C12", "51C52"}, {"19620430", "62D30", "62D70"}, {"19730603", "73H03", "73H43"},
		{"19840819", "84M19", "84M59"}, {"19951009", "95R09", "95R49"}, {"20061130", "06S30", "06S70"},
	} {
		for sex, want := range map[string]string{"1": c.man, "2": c.woman} {
			t.Run(c.date+" "+sex, func(t *testing.T) {
				if got := codiceFiscaleOf(t, f, c.date, sex); len(got) != 16 || got[6:11] != want || !fejktest.ValidCodiceFiscale(got) {
					t.Errorf("codicefiscale for %s and %s = %q, want a valid code whose characters 7 to 11 are %s", c.date, sex, got, want)
				}
			})
		}
	}
}

// The name letters are consonants, the commonest shape of the part a surname or a name writes.
// The place is a code the Agenzia delle Entrate gives a comune: a letter, A to I, L or M, and
// three digits from 001, up to 999, or up to 438 under M.
func TestBuiltinCodiceFiscaleDrawsConsonantsAndAComunesCodeEvenly(t *testing.T) {
	f := emptyGenerator(42)
	const draws = 20000
	consonants, letters := map[byte]bool{}, map[byte]int{}
	for range draws {
		got := codiceFiscaleOf(t, f, "19680528", "1")
		for i := range 6 {
			if !strings.ContainsRune("BCDFGHJKLMNPQRSTVWXYZ", rune(got[i])) {
				t.Fatalf("%q: want six consonants first", got)
			}
			consonants[got[i]] = true
		}
		place := got[11:15]
		if n, err := strconv.Atoi(place[1:]); err != nil || !strings.ContainsRune("ABCDEFGHILM", rune(place[0])) || n < 1 || (place[0] == 'M' && n > 438) {
			t.Fatalf("%q: place %s is no comune's code", got, place)
		}
		letters[place[0]]++
	}
	if len(consonants) != 21 {
		t.Errorf("%d codes drew %d of the 21 consonants", draws, len(consonants))
	}
	if share := 100 * float64(letters['M']) / draws; share < 3.2 || share > 5.2 {
		t.Errorf("places under M were %.1f%% of the codes, want 4.2%%, 438 of the 10428 codes", share)
	}
	if len(letters) != 11 {
		t.Errorf("%d codes drew the place letters %v, want all 11", draws, letters)
	}
}

func TestBuiltinCodiceFiscalePrintsNoCodeForABornDayAfter2099(t *testing.T) {
	f := engineOn(12, time.Date(2150, time.June, 1, 0, 0, 0, 0, time.UTC))
	if got := mustRender(t, f, `{"format":"{codicefiscale(sex,date)}","date":"{born(0,10,'20060102')}","sex":"1"}`); got != "" {
		t.Errorf("codicefiscale for someone born after 2099 = %q, want nothing", got)
	}
}
