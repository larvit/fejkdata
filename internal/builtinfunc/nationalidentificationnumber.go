package builtinfunc

import (
	"fmt"

	"github.com/larvit/fejkdata/internal/drawstate"
)

// nationalIdentificationNumberPrep draws a Luxembourg national identification number. Luxembourg's tax
// administration lays it out as the birth date, YYYYMMDD, three digits and two check digits. This call
// draws the three digits evenly. OECD's sheet on Luxembourg's tax identification numbers makes the
// check digits the Luhn digit and the Verhoeff digit, each over the first 11.
func nationalIdentificationNumberPrep([]string, parsed) Call {
	return func(s *drawstate.State, _ string, operands []string) string {
		d, ok := IDDate(operands[0])
		if !ok {
			return ""
		}
		digits := fmt.Sprintf("%s%03d", d.Format(IDDateLayout), s.IntN(1000))
		return fmt.Sprintf("%s%d%d", digits, luhnCheck(digits), verhoeffCheck(digits))
	}
}

// The tables of the Verhoeff algorithm: verhoeffD multiplies in the dihedral group D5,
// verhoeffP permutes a digit by its place, and verhoeffInverse inverts in D5.
var (
	verhoeffD = [10][10]int{
		{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, {1, 2, 3, 4, 0, 6, 7, 8, 9, 5}, {2, 3, 4, 0, 1, 7, 8, 9, 5, 6},
		{3, 4, 0, 1, 2, 8, 9, 5, 6, 7}, {4, 0, 1, 2, 3, 9, 5, 6, 7, 8}, {5, 9, 8, 7, 6, 0, 4, 3, 2, 1},
		{6, 5, 9, 8, 7, 1, 0, 4, 3, 2}, {7, 6, 5, 9, 8, 2, 1, 0, 4, 3}, {8, 7, 6, 5, 9, 3, 2, 1, 0, 4},
		{9, 8, 7, 6, 5, 4, 3, 2, 1, 0},
	}
	verhoeffP = [8][10]int{
		{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, {1, 5, 7, 6, 2, 8, 3, 0, 9, 4}, {5, 8, 0, 3, 7, 9, 6, 1, 4, 2},
		{8, 9, 1, 6, 0, 4, 3, 5, 2, 7}, {9, 4, 5, 3, 1, 2, 6, 8, 7, 0}, {4, 2, 8, 6, 5, 7, 3, 9, 0, 1},
		{2, 7, 9, 3, 8, 0, 6, 4, 1, 5}, {7, 0, 4, 6, 9, 1, 3, 2, 5, 8},
	}
	verhoeffInverse = [10]int{0, 4, 3, 2, 1, 5, 6, 7, 8, 9}
)

// verhoeffCheck is the Verhoeff check digit of s, which holds only the digits 0 to 9.
func verhoeffCheck(s string) int {
	c := 0
	for i := range len(s) {
		c = verhoeffD[c][verhoeffP[(i+1)%8][s[len(s)-1-i]-'0']]
	}
	return verhoeffInverse[c]
}
