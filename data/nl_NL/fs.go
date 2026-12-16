// Package nlnl is fejkdata's nl_NL locale module, whose categories are nl_NL.*.
//
// title holds the titles written before a Dutch name, in lower case as Taaladvies writes them: dr., bc., ing., drs.,
// mr. and ir., which Rijksoverheid lists as written before the name, and prof., which the higher education act (WHW)
// lets a professor use. Their shares are estimates, as no count of holders was found. Valid while no one publishes one.
package nlnl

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
