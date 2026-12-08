package builtinfunc

import (
	"fmt"

	"github.com/larvit/fejkdata/internal/drawstate"
)

// personalIdentificationNumberPrep draws a Hungarian személyi azonosító: a digit for the sex and the
// century, the birth date as YYMMDD, a three-digit serial it picks, and the check digit. The first
// digit is 1 for a man and 2 for a woman born in the 1900s, and 3 and 4 for the 1800s and 2000s. It
// draws no serial whose check digit would be 10, which the register never issues.
func personalIdentificationNumberPrep([]string, parsed) Call {
	return func(s *drawstate.State, _ []byte, operands []string) string {
		sex := provenDigit("personalidentificationnumber", operands[0])
		d, ok := IDDate(operands[1])
		if !ok {
			return ""
		}
		first := int(sex - '0')
		if d.Year()/100 != 19 {
			first += 2
		}
		prefix := fmt.Sprintf("%d%02d%02d%02d", first, d.Year()%100, int(d.Month()), d.Day())
		for {
			digits := fmt.Sprintf("%s%03d", prefix, s.IntN(1000))
			if check := personalIdentificationNumberCheck(digits, d.Year() >= 1997); check < 10 {
				return digits + string(rune('0'+check))
			}
		}
	}
}

// personalIdentificationNumberCheck is the sum of the first ten digits, each times its place from 1
// to 10, or from 10 to 1 for a birth from 1997-01-01, modulo 11, which is the check digit unless it
// is 10.
func personalIdentificationNumberCheck(digits string, reversed bool) int {
	sum := 0
	for i := range digits {
		weight := i + 1
		if reversed {
			weight = len(digits) - i
		}
		sum += weight * int(digits[i]-'0')
	}
	return sum % 11
}
