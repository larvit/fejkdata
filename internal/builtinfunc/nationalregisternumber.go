package builtinfunc

import (
	"fmt"
	"strconv"

	"github.com/larvit/fejkdata/internal/drawstate"
)

// nationalRegisterNumberPrep draws a Belgian national register number: the birth date as YYMMDD, a
// serial number and two check digits. Per python-stdnum's be.nn a man's serial is odd, from 001 to
// 997, and a woman's even, from 002 to 998. The number holds no century, so a day in the 1800s
// prints the digits of the 1900s.
func nationalRegisterNumberPrep([]string, parsed) Call {
	return func(s *drawstate.State, _ string, operands []string) string {
		sex := provenDigit("nationalregisternumber", operands[0])
		d, ok := IDDate(operands[1])
		if !ok {
			return ""
		}
		serial := 2*s.IntN(499) + 2 - int(sex)%2
		digits := fmt.Sprintf("%s%03d", d.Format("060102"), serial)
		return digits + nationalRegisterNumberCheck(digits, d.Year() >= 2000)
	}
}

// nationalRegisterNumberCheck is the two check digits of the first nine digits of a number: 97 less
// those digits modulo 97, for someone born from 2000 on with a 2 written before them.
func nationalRegisterNumberCheck(digits string, bornFrom2000 bool) string {
	n, _ := strconv.Atoi(digits)
	if bornFrom2000 {
		n += 2_000_000_000
	}
	return fmt.Sprintf("%02d", 97-n%97)
}
