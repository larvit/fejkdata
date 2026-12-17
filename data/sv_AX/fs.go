// Package svax is fejkdata's sv_AX locale module, whose categories are sv_AX.*. Its mobile numbers,
// henkilotunnus and fixed numbers' subscriber digits come from fi_FI, in package fifi. A fixed number
// adds Åland's area code, 018, to those digits.
//
// title holds `dr` and `prof`, weighing 3 and 1; the choice and the weights are ours. It has no
// source.
//
// A fixed number is under area code 018, Åland's, with a subscriber number of 5 to 7 digits
// opening with 2 to 8, as Traficom's regulation on numbering 32 V/2025 gives for the area. A mobile
// number is Finland's: the regulation gives a mobile network a code of its own, not an area code.
package svax

import (
	"embed"
	"io/fs"

	fifi "github.com/larvit/fejkdata/data/fi_FI"
)

// FS holds the locale alone, its categories and its manifest; pass Modules unless your own
// data stands in for fi_FI.
//
//go:embed *.json *.tsv .fejkdata.json
var FS embed.FS

// Modules returns FS and every module it reads, to pass to fejkdata.WithDataFS.
func Modules() []fs.FS { return append([]fs.FS{FS}, fifi.Modules()...) }
