package builtinfunc

import (
	"fmt"
	"time"

	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/invariant"
)

// kennitalaWeights are the weights Registers Iceland's formula gives the first eight digits of a
// kennitala: the check digit is 11 less their weighted sum modulo 11, and 0 where that sum is 0.
var kennitalaWeights = [8]int{3, 2, 7, 6, 5, 4, 3, 2}

// kennitalaSyntheticDigits are the seventh and eighth digits that Registers Iceland's synthetic data
// (https://www.skra.is/gogn/gervigogn-thjodskrar/) marks each kennitala with, where a real
// person's are 20 to 99.
var kennitalaSyntheticDigits = [2]string{"14", "15"}

func kennitalaPrep([]string, parsed) Call {
	return func(s *drawstate.State, _ string, operands []string) string {
		d, ok := IDDate(operands[0])
		if !ok || d.Year() < 1900 {
			return ""
		}
		return kennitalaOf(d, s.IntN(len(kennitalaSyntheticDigits)))
	}
}

// kennitalaOf is the kennitala of someone born on d, a day of 1900 to 2099: the date as day, month
// and two digits of the year, one of kennitalaSyntheticDigits, the check digit, and 9 for the 1900s
// or 0 for the 2000s. A check digit of 10 is none, so it takes the other of the two pairs of digits,
// whose sum differs by 2 modulo 11 and so is never 1 too.
func kennitalaOf(d time.Time, first int) string {
	century := "9"
	if d.Year() >= 2000 {
		century = "0"
	}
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
