package builtinfunc

import (
	"fmt"

	"github.com/larvit/fejkdata/internal/drawstate"
)

// isikukoodWeights are the two series of weights python-stdnum's ee.ik gives the first ten digits:
// the check digit is the sum with the first, modulo 11, or where that is 10, the sum with the
// second, modulo 11, or where that is 10 too, 0.
var isikukoodWeights = [2][10]int{{1, 2, 3, 4, 5, 6, 7, 8, 9, 1}, {3, 4, 5, 6, 7, 8, 9, 1, 2, 3}}

// isikukoodPrep also draws asmenskodas, a Lithuanian personal code, which python-stdnum's lt.asmens
// takes from ee.ik: the same century digits, serial number and check digit. asmenskodas keeps its
// own name, since each name says whose code it prints. Neither EVS 585 nor LST 1185-91, the
// standards of the two codes, is public, so python-stdnum stands in for both. The first digit names
// the century of the date after it, so the builtin takes the date as an operand and prints the
// whole code, where hetu and cpr complete one after its date; it prints no code for a year outside
// 1800 to 2099, which the load can't refuse where the day counts from today, a date it doesn't
// see. No source states which serial numbers either register gives, so the serial number is drawn
// evenly from 001 to 999. Two forms of an asmens kodas are not drawn, since no source says what a
// valid one is: a 0 for an unknown birth month or day, and a code starting with 9, which the
// Lithuanian Wikipedia says has no check digit and python-stdnum checks all the same.
func isikukoodPrep([]string, parsed) Call {
	return func(s *drawstate.State, _ []byte, operands []string) string {
		sex, date := operands[0], operands[1]
		first, ok := isikukoodFirstDigit(date, provenDigit("isikukood", sex))
		if !ok {
			return ""
		}
		digits := fmt.Sprintf("%c%s%03d", first, date[2:], 1+s.IntN(999))
		return digits + string(isikukoodCheck(digits))
	}
}

// isikukoodFirstDigit is the first digit of the code of someone of the given sex, 1 for a man and 2
// for a woman, born on date, written YYYYMMDD: it names the century as well, 1 and 2 for the 1800s
// up to 5 and 6 for the 2000s. It is not ok for a date outside those centuries or that does not
// exist.
func isikukoodFirstDigit(date string, sex byte) (first byte, ok bool) {
	d, ok := IDDate(date)
	if !ok {
		return 0, false
	}
	return byte(int(sex) + 2*((d.Year()-1800)/100)), true
}

// isikukoodCheck is the check digit of the first ten digits of a code.
func isikukoodCheck(digits string) byte {
	check := 0
	for _, weights := range isikukoodWeights {
		check = 0
		for i, w := range weights {
			check += w * int(digits[i]-'0')
		}
		if check %= 11; check != 10 {
			break
		}
	}
	return byte('0' + check%10)
}
