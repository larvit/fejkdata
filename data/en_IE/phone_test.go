package enie_test

import (
	"regexp"
	"testing"
)

var irishFixed = regexp.MustCompile(`^0(20) \d{3} \d{4}$`)

func irishFixedPhone(*testing.T) func(n string) bool { return irishFixed.MatchString }

// ComReg's Numbering Conditions of Use, which keep these ranges for drama.
func TestShippedIrishPhonesDrawEveryRangeTheNumberingPlanAllots(t *testing.T) {
	mobile := regexp.MustCompile(`^0(89) 011 0\d{3}$`)
	module.DrawsPhonePrefixes(t, "phone-mobile", mobile, "89")
	module.DrawsPhonePrefixes(t, "phone-fixed", irishFixed, "20")
}
