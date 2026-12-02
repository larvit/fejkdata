package builtinfunc

import (
	"fmt"
	"time"

	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/invariant"
)

// kennitalaWeights are the weights Registers Iceland's formula gives the first eight digits of a
// kennitala. The check digit is 11 less their weighted sum modulo 11, and 0 where that is 11.
var kennitalaWeights = [8]int{3, 2, 7, 6, 5, 4, 3, 2}

// kennitalaSyntheticDigits are the seventh and eighth digits that Registers Iceland's synthetic data
// (https://www.skra.is/gogn/gervigogn-thjodskrar/) marks each kennitala with, where Registers
// Iceland gives a real person the digits from 20 up.
var kennitalaSyntheticDigits = [2]string{"14", "15"}

func kennitalaPrep([]string, parsed) Call {
	return func(s *drawstate.State, _ string, operands []string) string {
		d, ok := IDDate(operands[0])
		if !ok {
			return ""
		}
		return kennitalaOf(d, s.IntN(len(kennitalaSyntheticDigits)))
	}
}

// kennitalaCenturies holds the last digit of a kennitala for each of the 1800s, the 1900s and the 2000s.
const kennitalaCenturies = "890"

// kennitalaOf is the kennitala of someone born on d: the date as day, month and two digits of the
// year, one of kennitalaSyntheticDigits, the check digit, and the digit of the century. Where the
// first pair of digits leaves a check digit of 10, which is none, it takes the other pair, since the
// two pairs' sums differ by 2 modulo 11, so the other leaves 8 or 1, never 10.
func kennitalaOf(d time.Time, first int) string {
	century := string(kennitalaCenturies[(d.Year()-1800)/100])
	for i := range kennitalaSyntheticDigits {
		digits := d.Format("020106") + kennitalaSyntheticDigits[(first+i)%len(kennitalaSyntheticDigits)]
		if check := kennitalaCheck(digits); check < 10 {
			return digits + fmt.Sprint(check) + century
		}
	}
	panic(invariant.Broken("no check digit for a kennitala of %s", d.Format("2006-01-02")))
}

// kennitalaCheck is the check digit of the first eight digits of a kennitala, 10 where it has none.
func kennitalaCheck(digits string) int {
	sum := 0
	for i, w := range kennitalaWeights {
		sum += w * int(digits[i]-'0')
	}
	return (11 - sum%11) % 11
}
