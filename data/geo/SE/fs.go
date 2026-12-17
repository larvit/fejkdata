// Package geose is fejkdata's Swedish places module, whose categories are geo.SE.*.
//
// Its street rows carry no postal code, unlike every other country's: address draws a street and a
// postal code apart inside one postort, so it can print a code the street never runs under. No
// open source pairs a Swedish street with its postnummer across the country.
// docs/research/research-geo-se.md lists files that do for single cities. Lantmäteriet's address
// data covers the country under personal-data terms, and the maintainer ruled out applying for it,
// expecting to be referred to third-party services whose licences the project can't take. Item
// 01a2849b-6c75-7224-b7a0-1d597121d3e7 measures whether OpenStreetMap's addresses can pair the
// two.
package geose

import (
	"embed"
	"io/fs"
)

// FS holds the module's categories and its manifest.
//
//go:embed *.json *.tsv .fejkdata.json
var FS embed.FS

// Modules returns FS, which reads no other module, to pass to fejkdata.WithDataFS.
func Modules() []fs.FS { return []fs.FS{FS} }
