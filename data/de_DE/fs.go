// Package dede is fejkdata's de_DE locale module, whose categories are de_DE.*; its address reads
// geo.DE, which package geode holds.
//
// de_DE.company is written by hand: its names and name shapes are a language model's recall, and
// DATA-LICENSES.md holds the counts that weigh its legal forms.
// Destatis' table doesn't split a group, so the forms of a group share its count evenly: KG and
// OHG, and GmbH, UG (haftungsbeschränkt) and AG. That draws an AG as often as a GmbH, which the
// real counts don't; a finer Destatis table would replace the split. A sole proprietor's name has
// no abbreviation. The names read de_DE's names and geo.DE.locality. Valid while no open bulk file
// of German company names exists: one would replace the recalled names and shapes.
//
// de_DE.email writes Müller as muller, not mueller, since slugify folds ü to u for every locale.
// The locale's own words hold no ae, oe or ue spelling, so a local part never mixes the two.
//
// steuer-id draws a leading zero, so no drawn number is a person's: the Federal Central Tax
// Office's (BZSt) "Erzeugung von Identifikationsnummern" says an Identifikationsnummer has none,
// and ELSTER's "Prüfung der Steuer- und Steueridentifikationsnummer" allows one only for a test
// number. The check digit and the other rules are the same for a test number. Valid while the BZSt
// doesn't issue any number with a leading zero.
package dede

import (
	"embed"
	"io/fs"

	geode "github.com/larvit/fejkdata/data/geo/DE"
)

// FS holds the locale alone, its categories and its manifest; pass Modules unless your own
// data stands in for geo.DE.
//
//go:embed *.json *.tsv .fejkdata.json
var FS embed.FS

// Modules returns FS and every module it reads, to pass to fejkdata.WithDataFS.
func Modules() []fs.FS { return append([]fs.FS{FS}, geode.Modules()...) }
