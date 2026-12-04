// Package elgr is fejkdata's el_GR locale module, whose categories are el_GR.*.
//
// title holds `Δρ.` alone, as el_CY's does. A web search found no rule on titles before a name in
// Greece, so the word and its weight are ours, until such a rule is found.
package elgr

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
