package builtinfunc

import (
	"fmt"

	"github.com/larvit/fejkdata/internal/drawstate"
)

// egnWeights are the weights python-stdnum's bg.egn gives the first nine digits of an EGN: the
// check digit is their weighted sum, modulo 11, with 10 written as 0.
var egnWeights = [9]int{2, 4, 8, 5, 10, 9, 7, 3, 6}

func egnPrep([]string, parsed) Call {
	return func(s *drawstate.State, _ []byte, operands []string) string {
		sex, date := provenDigit("egn", operands[0]), operands[1]
		d, ok := IDDate(date)
		if !ok {
			return ""
		}
		digits := fmt.Sprintf("%02d%02d%02d%02d%d", d.Year()%100, int(d.Month())+egnMonthOffset(d.Year()), d.Day(), s.IntN(100), 2*s.IntN(5)+int(sex-'1'))
		return digits + string(egnCheck(digits))
	}
}

// egnMonthOffset is what the register adds to the month of a birth in the given year: 20 for the
// 1800s and 40 for the 2000s, so that the century shows.
func egnMonthOffset(year int) int {
	return map[int]int{18: 20, 19: 0, 20: 40}[year/100]
}

// egnCheck is the check digit of the first nine digits of an EGN.
func egnCheck(digits string) byte {
	sum := 0
	for i, w := range egnWeights {
		sum += w * int(digits[i]-'0')
	}
	return byte('0' + sum%11%10)
}
