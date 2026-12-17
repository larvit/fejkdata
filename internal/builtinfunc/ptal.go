package builtinfunc

import (
	"fmt"
	"strconv"
	"time"

	"github.com/larvit/fejkdata/internal/drawstate"
)

// pTalPrep takes the sex digit and the date as operands and prints a whole P-tal, written DDMMYY-SSC.
// It prints no number for a day outside 1800 to 2099, which the load can't refuse where the day counts
// from today, a date it doesn't see.
//
// The National Register's FAQ, archived in 2011
// (https://web.archive.org/web/20110924171819/http://www.us.fo/Default.aspx?ID=11885), gives the
// layout, the serials SS from 00 in the 1900s and from 50 in the 1800s and 2000s, the weights
// 32765432, and a check digit C that is odd for a man and even for a woman. Its example 160595-519
// fails its own weights. The Ministry's draft order "Kunngerð um P-tøl" of 29 February 2024 says the
// check is modulus 11, and Schedule 1 of løgtingslóg nr. 41/2007 um fólkayvirlit, in force, names the
// check digit. That settles that a P-tal carries one, so the draw doesn't wait for the tax office
// (TAKS) or the National Register to confirm it. Neither the draft nor the Act gives weights, so those
// rest on the FAQ. Valid while no rule drops the check digit.
//
// The serial is drawn evenly, as no source says which one a register assigns, and drawn again where
// the check digit would be 10 or of the other sex, as no source says what is issued then.
func pTalPrep([]string, parsed) Call {
	return func(s *drawstate.State, _ []byte, operands []string) string {
		sex := provenDigit("ptal", operands[0])
		d, ok := IDDate(operands[1])
		if !ok {
			return ""
		}
		return pTalOf(s, d, int(sex-'0')%2)
	}
}

// pTalOf draws the P-tal of someone born on d whose check digit has the given parity. Any fifty
// serials in a row give every check digit, so the draw ends.
func pTalOf(s *drawstate.State, d time.Time, parity int) string {
	first := 50
	if d.Year()/100 == 19 {
		first = 0
	}
	date := d.Format(IDShortDateLayout)
	for {
		serial := fmt.Sprintf("%02d", first+s.IntN(50))
		if check := mod11Check32765432(date + serial); check < 10 && check%2 == parity {
			return date + "-" + serial + strconv.Itoa(check)
		}
	}
}
