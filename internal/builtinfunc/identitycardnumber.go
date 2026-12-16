package builtinfunc

import (
	"fmt"

	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/invariant"
)

// identityCardLetters holds, per island, the letters that the FAQ of Identità's Identity Cards Unit
// (https://identita.gov.mt/identity-cards-unit/faqs/) gives a birth registered in the 1800s, in the
// 1900s and after 2000. It gives none to the year 2000, which takes the one of its century.
var identityCardLetters = map[string]string{"Malta": "BML", "Gozo": "ZGH"}

// identityCardNumberPrep prints five digits of a birth registration number, the last two digits of
// the year the birth was registered in, which it takes as the year of birth, and the letter. The
// FAQ states no range for the registration number, so it draws any from 1 to 99999.
func identityCardNumberPrep([]string, parsed) Call {
	return func(s *drawstate.State, _ []byte, operands []string) string {
		letters, proven := identityCardLetters[operands[0]]
		if !proven {
			panic(invariant.Broken("identitycardnumber's operand %q is not the island the load proved", operands[0]))
		}
		d, ok := IDDate(operands[1])
		if !ok {
			return ""
		}
		return fmt.Sprintf("%05d%02d%c", 1+s.IntN(99999), d.Year()%100, letters[(d.Year()-1800)/100])
	}
}
