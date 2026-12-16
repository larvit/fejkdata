package builtinfunc

import (
	"fmt"

	"github.com/larvit/fejkdata/internal/drawstate"
)

// peselWeights are the weights gov.pl's page "Czym jest numer PESEL" gives the first ten digits:
// the check digit is 10 minus the last digit of their weighted sum, taken modulo 10. The three
// digits before the sex digit draw evenly, as no published source says which a register assigns.
var peselWeights = [10]int{1, 3, 7, 9, 1, 3, 7, 9, 1, 3}

func peselPrep([]string, parsed) Call {
	return func(s *drawstate.State, _ []byte, operands []string) string {
		sex, date := provenDigit("pesel", operands[0]), operands[1]
		d, ok := IDDate(date)
		if !ok {
			return ""
		}
		digits := fmt.Sprintf("%02d%02d%02d%03d%d", d.Year()%100, int(d.Month())+peselMonthOffset(d.Year()), d.Day(), s.IntN(1000), 2*s.IntN(5)+int(sex-'0')%2)
		return digits + string(peselCheck(digits))
	}
}

// peselMonthOffset is what the register adds to the month of a birth in the given year, so that
// the century shows: 80 for the 1800s, 0 for the 1900s and 20 for the 2000s.
func peselMonthOffset(year int) int {
	return map[int]int{18: 80, 19: 0, 20: 20}[year/100]
}

// peselCheck is the check digit of the first ten digits of a PESEL.
func peselCheck(digits string) byte {
	sum := 0
	for i, w := range peselWeights {
		sum += w * int(digits[i]-'0')
	}
	return byte('0' + (10-sum%10)%10)
}
