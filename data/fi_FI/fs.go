// Package fifi is fejkdata's fi_FI locale module, whose categories are fi_FI.*; its address reads
// geo.FI, which package geofi holds.
//
// fi_FI.company is written by hand: its names and name shapes are a language model's recall, and
// DATA-LICENSES.md holds the counts that weigh its legal forms.
// Statistics Finland's table doesn't split its 51,401 units of other forms, so none of them is
// drawn. A sole trader's name (tmi) has no abbreviation. The names don't read a place; a place from
// geo.FI and a trade word may become a name's shape, as da_DK.company has. Valid while no open bulk
// file of Finnish company names exists: one would replace the recalled names and shapes.
//
// henkilotunnus draws the individual numbers 900 to 999, 50 of each parity, so no drawn code is one
// DVV has issued: DVV's page "Personal identity code" says it issues 002 to 899, and the test
// table linked from its "Reform of personal identity code" holds hypothetical codes with 902 to
// 904. The Vero API's FAQ on testing calls a code whose ending starts with 9 synthetic, so a
// checker may refuse it. Valid while DVV issues no number from 900.
//
// henkilotunnus-issued draws 002 to 899, for a fixture whose checker refuses the synthetic endings.
// Such a code may be a living person's, so henkilotunnus stays the default, for goal 3.3. A panel
// of readers picked henkilotunnus-issued over -real, -valid and .issued. The path doesn't name the
// unissued series, as sv_SE.personnummer doesn't name Skatteverket's.
//
// The date is two bands, born 0 to 64 and 65 to 99, drawn evenly within a band and weighted by
// Statistics Finland's population aged 65 or over at the end of 2025.
//
// henkilotunnus-invalid holds two codes broken by hand, each with a breaks column naming the
// fault: one with a wrong check character, one a character short. Each keeps the unissued
// individual number 992, so neither is a person's. A panel of readers picked the spelling: an
// invalid path beside its valid one.
package fifi

import (
	"embed"
	"io/fs"

	geofi "github.com/larvit/fejkdata/data/geo/FI"
)

// FS holds the locale alone, its categories and its manifest; pass Modules unless your own
// data stands in for geo.FI.
//
//go:embed *.json *.tsv .fejkdata.json
var FS embed.FS

// Modules returns FS and every module it reads, to pass to fejkdata.WithDataFS.
func Modules() []fs.FS { return append([]fs.FS{FS}, geofi.Modules()...) }
