package frlu_test

import (
	"regexp"
	"testing"
)

var luxembourgFixed = regexp.MustCompile(`^(2[67]) \d\d \d\d \d\d$`)

func luxembourgFixedPhone(*testing.T) func(n string) bool { return luxembourgFixed.MatchString }

// ILR's E.164 number ranges in use in Luxembourg, May 2026.
func TestShippedLuxembourgPhonesDrawEveryRangeTheNumberingPlanAllots(t *testing.T) {
	mobile := regexp.MustCompile(`^(621|65[156]|661|671|681|69[12]) \d{3} \d{3}$`)
	module.DrawsPhonePrefixes(t, "phone-mobile", mobile, "621 651 655 656 661 671 681 691 692")
	module.DrawsPhonePrefixes(t, "phone-fixed", luxembourgFixed, "26 27")
}
