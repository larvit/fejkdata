// Package elcy is fejkdata's el_CY locale module, whose categories are el_CY.*.
//
// title holds `Δρ.` alone. The sites that publish Cyprus's rule on titles before a name refused the
// project's requests, so the rule wasn't read, and the word and its weight are ours, until it is
// read. `κ.` and `κα` are left out: they are forms of address, which no rule found gives as a
// name's prefix.
package elcy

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
