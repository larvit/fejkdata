// Package plpl is fejkdata's pl_PL locale module, whose categories are pl_PL.*.
//
// title holds `mgr`, `mgr inż.`, `inż.`, `lic.`, `dr` and `prof.`, the Polish titles written before a
// name. They have no source, their weights are ours, and person draws a title for about one person
// in 21.
package plpl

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
