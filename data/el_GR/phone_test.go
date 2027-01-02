package elgr_test

import (
	"regexp"
	"testing"
)

var greekFixed = regexp.MustCompile(`^(?:(21)\d \d{3} \d{4}|(231|241|251|261|271|281)\d \d{6})$`)

func greekFixedPhone(*testing.T) func(n string) bool { return greekFixed.MatchString }

// The National Numbering Plan, ministerial decision 26634/924/2007.
func TestShippedGreekPhonesDrawEveryRangeTheNumberingPlanAllots(t *testing.T) {
	mobile := regexp.MustCompile(`^(69[01345789]) \d{3} \d{4}$`)
	module.DrawsPhonePrefixes(t, "phone-mobile", mobile, "690 691 693 694 695 697 698 699")
	module.DrawsPhonePrefixes(t, "phone-fixed", greekFixed, "21 231 241 251 261 271 281")
}
