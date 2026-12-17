package builtinfunc

import (
	"fmt"

	"github.com/larvit/fejkdata/internal/drawstate"
)

// cnpWeights are the weights python-stdnum's ro.cnp gives the first twelve digits of a CNP: the
// check digit is their weighted sum, modulo 11, with 10 written as 1.
var cnpWeights = [12]int{2, 7, 9, 1, 4, 6, 3, 5, 8, 2, 7, 9}

// cnpCounties is the county codes: 01 to 40, 39 of Romania's 41 counties and Bucharest; 41 to 46,
// Bucharest's six sectors; and 51 and 52, Călărași and Giurgiu. Each is drawn evenly, as no open source
// read says how many numbers each county gives out.
var cnpCounties = append(countyCodes(1, 46), 51, 52)

func countyCodes(first, last int) []int {
	var codes []int
	for c := first; c <= last; c++ {
		codes = append(codes, c)
	}
	return codes
}

func cnpPrep([]string, parsed) Call {
	return func(s *drawstate.State, _ []byte, operands []string) string {
		sex, date := provenDigit("cnp", operands[0]), operands[1]
		d, ok := IDDate(date)
		if !ok {
			return ""
		}
		digits := fmt.Sprintf("%d%02d%02d%02d%02d%03d", cnpSexDigit(sex, d.Year()), d.Year()%100, int(d.Month()), d.Day(), cnpCounties[s.IntN(len(cnpCounties))], 1+s.IntN(999))
		return digits + string(cnpCheck(digits))
	}
}

// cnpSexDigit is the first digit of a CNP: 1 for a man and 2 for a woman born in the 1900s, 3 and
// 4 in the 1800s, and 5 and 6 in the 2000s.
func cnpSexDigit(sex byte, year int) int {
	return int(sex-'0') + map[int]int{18: 2, 19: 0, 20: 4}[year/100]
}

// cnpCheck is the check digit of the first twelve digits of a CNP.
func cnpCheck(digits string) byte {
	sum := 0
	for i, w := range cnpWeights {
		sum += w * int(digits[i]-'0')
	}
	if check := sum % 11; check < 10 {
		return byte('0' + check)
	}
	return '1'
}
