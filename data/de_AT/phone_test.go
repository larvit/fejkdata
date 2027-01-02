package deat_test

import (
	"regexp"
	"testing"
)

var austrianFixed = regexp.MustCompile(`^0(?:(1) [2-9]\d{6}|(316|463|512|662|732|2236|2252|5572|7242) [2-9]\d{5})$`)

func austrianFixedPhone(*testing.T) func(n string) bool { return austrianFixed.MatchString }

// KEM-V 2009, sections 50 and 61.
func TestShippedAustrianPhonesDrawEveryRangeTheNumberingPlanAllots(t *testing.T) {
	mobile := regexp.MustCompile(`^0(?:(65)[0-3579]|(66)[013-9]|(6[7-9])\d) \d{7}$`)
	module.DrawsPhonePrefixes(t, "phone-mobile", mobile, "65 66 67 68 69")
	module.DrawsPhonePrefixes(t, "phone-fixed", austrianFixed, "1 316 463 512 662 732 2236 2252 5572 7242")
}
