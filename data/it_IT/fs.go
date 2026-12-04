// Package itit is fejkdata's it_IT locale module, whose categories are it_IT.*.
//
// title is a table under sex: Italian writes a doctor and a professor in the feminine, `Dott.ssa`
// and `Prof.ssa`, and `Avv.`, `Arch.` and `Ing.` for both sexes. One `Dott.` for both was rejected,
// since `Dott. Maria Rossi` reads wrong to an Italian reader. The words and weights are ours, and
// person draws a title for about one person in 21.
package itit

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
