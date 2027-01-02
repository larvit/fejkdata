package itit_test

import (
	"regexp"
	"testing"
)

var italianFixed = regexp.MustCompile(`^(?:(02) [2-9]\d{3}|(06) [2-57-9]\d{3}|(01[0159]|03[0159]|04[0159]|05[0159]|07[0159]|08[0159]|09[0159]) [2-9]\d\d) \d{4}$`)

func italianFixedPhone(*testing.T) func(n string) bool { return italianFixed.MatchString }

// AGCOM's numbering plan, decision 8/15/CIR, and the area codes it told the ITU in 2012.
func TestShippedItalianPhonesDrawEveryRangeTheNumberingPlanAllots(t *testing.T) {
	mobile := regexp.MustCompile(`^(3[2-9])\d \d{3} \d{4}$`)
	module.DrawsPhonePrefixes(t, "phone-mobile", mobile, "32 33 34 35 36 37 38 39")
	module.DrawsPhonePrefixes(t, "phone-fixed", italianFixed, "02 06 010 011 015 019 030 031 035 039 040 041 045 049 050 051 055 059 070 071 075 079 080 081 085 089 090 091 095 099")
}
