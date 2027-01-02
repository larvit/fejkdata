package nlbe_test

import (
	"regexp"
	"testing"
)

var belgianFixed = regexp.MustCompile(`^0(?:([23]) [2-8]\d\d|(4) [23]\d\d|(9) [2-4]\d\d|(1[0-69]|5\d|6[013-57-9]|71|8[1-79]) \d\d|(80) [2-8]\d) \d\d \d\d$`)

func belgianFixedPhone(*testing.T) func(n string) bool { return belgianFixed.MatchString }

// BIPT's numbering plan: the Royal Decree of 27 April 2007 and the status of PQ codes of 1 December 2026.
func TestShippedBelgianPhonesDrawEveryRangeTheNumberingPlanAllots(t *testing.T) {
	mobile := regexp.MustCompile(`^0(4[79]\d|48[3-9]) \d\d \d\d \d\d$`)
	module.DrawsPhonePrefixes(t, "phone-mobile", mobile, "470 471 472 473 474 475 476 477 478 479 483 484 485 486 487 488 489 490 491 492 493 494 495 496 497 498 499")
	module.DrawsPhonePrefixes(t, "phone-fixed", belgianFixed, "2 3 4 9 10 11 12 13 14 15 16 19 50 51 52 53 54 55 56 57 58 59 60 61 63 64 65 67 68 69 71 80 81 82 83 84 85 86 87 89")
}
