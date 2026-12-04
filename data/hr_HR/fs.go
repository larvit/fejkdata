// Package hrhr is fejkdata's hr_HR locale module, whose categories are hr_HR.*.
//
// title holds `dr. sc.` and `dr. art.`, weighing 9 and 1; the weights are ours. Article 5(2) of the
// Act on Academic and Professional Titles and Academic Degrees (NN 123/23) writes both before a
// name. Its Articles 9 and 10 write `bacc.` and `mag.` after a name, so they are no prefix. The act
// doesn't state `prof.`, and the Agency for Science and Higher Education's list of titles, which
// Article 7(1) names, wasn't read.
package hrhr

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
