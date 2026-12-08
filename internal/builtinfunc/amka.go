package builtinfunc

import (
	"fmt"

	"github.com/larvit/fejkdata/internal/drawstate"
)

// amkaPrep draws a Greek AMKA: the birth date as DDMMYY, three digits it picks, a tenth digit that
// is odd for a man and even for a woman, as python-stdnum's gr.amka reads it, and a Luhn check
// digit. The number holds only the two digits of the year, which python-stdnum reads as 19YY, or as
// 20YY where that day doesn't exist in 19YY.
func amkaPrep([]string, parsed) Call {
	return func(s *drawstate.State, _ []byte, operands []string) string {
		sex := provenDigit("amka", operands[0])
		d, ok := IDDate(operands[1])
		if !ok {
			return ""
		}
		digits := fmt.Sprintf("%s%03d%d", d.Format(IDShortDateLayout), s.IntN(1000), 2*s.IntN(5)+2-int(sex-'0'))
		return digits + string(rune('0'+luhnCheck(digits)))
	}
}
