// Package engb is fejkdata's en_GB locale module, whose categories are en_GB.*.
//
// title holds `Dr`, `Miss`, `Mr`, `Mrs` and `Ms`, without a period as British English writes them,
// with en_US's shares. It has no source. It leaves out `Mx` and `Prof`, which en_US carries.
//
// phone-fixed-prefix and phone-mobile-prefix hold the geographic and mobile ranges Ofcom keeps for
// drama, so none rings a real phone. They leave out its freephone, premium and UK-wide ranges,
// which are neither fixed nor mobile numbers. phone draws a mobile number 10 times in 11, as
// fr_FR's does.
//
// national-insurance-number draws the prefixes HMRC's manual NIM39110 says are not to be used, so
// none is a real person's. It leaves out TN, which employers and the DWP once wrote as a temporary
// number. The listing marks the numbers `valid`, as it marks the other ids drawn from a series
// their issuer never issues, such as fi_FI's henkilötunnus 900 to 999, though the npm package
// stdnum, which applies HMRC's prefix rules, refuses them.
package engb

import (
	"embed"
	"io/fs"
)

// FS holds the locale's categories and its manifest.
//
//go:embed *.json *.tsv .fejkdata.json
var FS embed.FS

// Modules returns FS, which reads no other module, to pass to fejkdata.WithDataFS.
func Modules() []fs.FS { return []fs.FS{FS} }
