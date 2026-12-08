// Package nbno is fejkdata's nb_NO locale module, whose categories are nb_NO.*; its address and
// company read geo.NO, which package geono holds.
//
// fodselsnummer draws Skatteetaten's synthetic series, since Skatteetaten publishes no unassigned
// range of the real one. Its synthetic register adds 80 to the month
// (folkeregisteret-api-dokumentasjon, "Ny versjon av syntetisk folkeregister"), so a checker that
// requires a month of 1 to 12 refuses the number. The check digits, the individ ranges per century
// and the parity of the third individ digit are Skatteetaten's, from its validation page,
// Folkeregisterhandboken § 2-2 and folkeregisterforskriften.
//
// The date is a row of birth-day: 365 days with the month already plus 80, since no layout adds 80
// to a month. 29 February is left out, since the year is drawn apart. individ holds each sex's five
// third individ digits as rows under sex, so a bound sex decides the parity. A D-number, whose day
// is the birthday plus 40, isn't shipped. The path is the ASCII fodselsnummer, which python-stdnum
// spells too and a panel of readers picked. It doesn't name the synthetic series, as
// sv_SE.personnummer doesn't name Skatteverket's.
//
// fodselsnummer-invalid holds two numbers of the synthetic series broken by hand, each with a
// breaks column naming the fault: one with wrong check digits, one a digit short. Each keeps the
// month plus 80, so neither is a person's. A panel of readers picked the spelling: an invalid path
// beside its valid one.
package nbno

import (
	"embed"
	"io/fs"

	geono "github.com/larvit/fejkdata/data/geo/NO"
)

// FS holds the locale alone, its categories and its manifest; pass Modules unless your own
// data stands in for geo.NO.
//
//go:embed *.json *.tsv .fejkdata.json
var FS embed.FS

// Modules returns FS and every module it reads, to pass to fejkdata.WithDataFS.
func Modules() []fs.FS { return append([]fs.FS{FS}, geono.Modules()...) }
