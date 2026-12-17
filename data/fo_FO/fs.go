// Package fofo is fejkdata's fo_FO locale module, whose categories are fo_FO.*.
//
// title holds `dr.` and `prof.`, weighing 3 and 1; the choice and the weights are ours. It has no
// source.
package fofo

import (
	"embed"
	"io/fs"
)

// FS holds the locale alone, its categories and its manifest.
//
//go:embed *.json *.tsv .fejkdata.json
var FS embed.FS

// Modules returns FS, which reads no other module, to pass to fejkdata.WithDataFS.
func Modules() []fs.FS { return []fs.FS{FS} }
