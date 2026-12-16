package builtinfunc

import (
	"fmt"

	"github.com/larvit/fejkdata/internal/drawstate"
)

// emsoWeights are the weights python-stdnum's si.emso gives the first twelve digits of an EMŠO.
var emsoWeights = [12]int{7, 6, 5, 4, 3, 2, 7, 6, 5, 4, 3, 2}

// emsoRegister is the register digits of a number issued in Slovenia, which Uradni list 8/99 and
// 43/24 give as 50. The population register act, ZCRP, as amended in 2024, allows 50 to 59.
const emsoRegister = "50"

func emsoPrep([]string, parsed) Call {
	return func(s *drawstate.State, _ []byte, operands []string) string {
		sex, date := provenDigit("emso", operands[0]), operands[1]
		d, ok := IDDate(date)
		if !ok {
			return ""
		}
		day := fmt.Sprintf("%02d%02d%03d%s", d.Day(), int(d.Month()), d.Year()%1000, emsoRegister)
		for {
			digits := fmt.Sprintf("%s%03d", day, int(sex-'1')*500+s.IntN(500))
			if check, ok := emsoCheck(digits); ok {
				return digits + string(check)
			}
		}
	}
}

// emsoCheck is the check digit of the first twelve digits of an EMŠO, false where their weighted sum
// leaves 1 modulo 11: no digit completes such a serial, so the issuer takes the next.
func emsoCheck(digits string) (byte, bool) {
	sum := 0
	for i, w := range emsoWeights {
		sum += w * int(digits[i]-'0')
	}
	rest := sum % 11
	return byte('0' + (11-rest)%11), rest != 1
}
