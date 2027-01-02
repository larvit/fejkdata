package elcy_test

import (
	"regexp"
	"testing"
)

var cypriotFixed = regexp.MustCompile(`^(2[2-6]) \d{6}$`)

func cypriotFixedPhone(*testing.T) func(n string) bool { return cypriotFixed.MatchString }

// OCECPR's numbering decision KDP 419/2023 and the ranges it told the ITU it had allocated, 7 June 2021.
func TestShippedCypriotPhonesDrawEveryRangeTheNumberingPlanAllots(t *testing.T) {
	mobile := regexp.MustCompile(`^(9[45679]) \d{6}$`)
	module.DrawsPhonePrefixes(t, "phone-mobile", mobile, "94 95 96 97 99")
	module.DrawsPhonePrefixes(t, "phone-fixed", cypriotFixed, "22 23 24 25 26")
}
