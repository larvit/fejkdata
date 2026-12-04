// Package huhu is fejkdata's hu_HU locale module, whose categories are hu_HU.*.
//
// Hungarian writes the family name first, so person is `{prefix}{last} {first}`, and `dr.` stands
// before the last name.
package huhu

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
