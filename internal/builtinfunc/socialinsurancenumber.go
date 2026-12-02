package builtinfunc

import (
	"fmt"

	"github.com/larvit/fejkdata/internal/drawstate"
)

// socialInsuranceNumberWeights are the weights python-stdnum's at.vnr gives the ten digits of a
// social insurance number; the fourth, the check digit, weighs 0.
var socialInsuranceNumberWeights = [10]int{3, 7, 9, 0, 5, 8, 4, 2, 1, 6}

func socialInsuranceNumberPrep([]string, parsed) Call {
	return func(s *drawstate.State, _ string, operands []string) string {
		d, ok := IDDate(operands[0])
		if !ok {
			return ""
		}
		date := d.Format(IDShortDateLayout)
		for {
			serial := fmt.Sprint(100 + s.IntN(900))
			if check := socialInsuranceNumberCheck(serial + "0" + date); check < 10 {
				return serial + fmt.Sprint(check) + date
			}
		}
	}
}

// socialInsuranceNumberCheck is the check digit of a social insurance number, whose fourth digit it
// ignores: 10 where the sum modulo 11 is 10, which no digit writes. The register then adds 1 to the
// serial, which is 100 to 999; the draw takes another serial.
func socialInsuranceNumberCheck(digits string) int {
	sum := 0
	for i, w := range socialInsuranceNumberWeights {
		sum += w * int(digits[i]-'0')
	}
	return sum % 11
}
