package isis_test

import (
	"regexp"
	"testing"
)

var icelandicFixed = regexp.MustCompile(`^(?:(41)[0-24-69]|(42)[0-6]|(43)[0-8]|(44)[0-24589]|(45)[0-68]|(4[67])[0-8]|(48)[0-36-8]|(51)\d|(52)[02578]|(53)[0-579]|(54)[03-7]|(5[56])\d|(57)[0-2578]|(58)[0-35-9]|(59)[014589]) \d{4}$`)

func icelandicFixedPhone(*testing.T) func(n string) bool { return icelandicFixed.MatchString }

// Fjarskiptastofa's numbering rules 960/2023 and its list of allocated numbers.
func TestShippedIcelandicPhonesDrawEveryRangeTheNumberingPlanAllots(t *testing.T) {
	mobile := regexp.MustCompile(`^(?:(61)[1-8]|(62)[0-6]|(63)[02]|(64)[4679]|(65)[0159]|(66)[0-69]|(67)0|(68)[06-8]|(69)\d|(7[6-8])\d|(79)[0-3]|(82)[0-5]|(8[3-6])\d|(88)[238]|(89)[2-9]) \d{4}$`)
	module.DrawsPhonePrefixes(t, "phone-mobile", mobile, "61 62 63 64 65 66 67 68 69 76 77 78 79 82 83 84 85 86 88 89")
	module.DrawsPhonePrefixes(t, "phone-fixed", icelandicFixed, "41 42 43 44 45 46 47 48 51 52 53 54 55 56 57 58 59")
}
