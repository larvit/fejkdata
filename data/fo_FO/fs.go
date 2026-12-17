// Package fofo is fejkdata's fo_FO locale module, whose categories are fo_FO.*.
//
// ptal draws valid P-tals, which may be a living person's: neither the National Register's FAQ nor
// the draft order that {ptal(x,d)} cites gives a test series or an unassigned range. It departs from
// goal 4.2 until todo.md's item 01a2849b-6c75-7224-b7a0-1d4190c512e2 ships. sex-digit holds the
// digit {ptal(x,d)} reads, 1 for a man and 2 for a woman. The age bands weigh Statistics Faroe
// Islands' population of 1 January 2024. Valid while no source publishes a test series or unassigned
// range.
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
