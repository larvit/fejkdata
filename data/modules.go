// Package data lists every module fejkdata ships.
package data

import (
	"io/fs"

	bgbg "github.com/larvit/fejkdata/data/bg_BG"
	cscz "github.com/larvit/fejkdata/data/cs_CZ"
	dadk "github.com/larvit/fejkdata/data/da_DK"
	deat "github.com/larvit/fejkdata/data/de_AT"
	dede "github.com/larvit/fejkdata/data/de_DE"
	elcy "github.com/larvit/fejkdata/data/el_CY"
	elgr "github.com/larvit/fejkdata/data/el_GR"
	engb "github.com/larvit/fejkdata/data/en_GB"
	enie "github.com/larvit/fejkdata/data/en_IE"
	enus "github.com/larvit/fejkdata/data/en_US"
	eses "github.com/larvit/fejkdata/data/es_ES"
	etee "github.com/larvit/fejkdata/data/et_EE"
	fifi "github.com/larvit/fejkdata/data/fi_FI"
	fofo "github.com/larvit/fejkdata/data/fo_FO"
	frfr "github.com/larvit/fejkdata/data/fr_FR"
	frlu "github.com/larvit/fejkdata/data/fr_LU"
	geode "github.com/larvit/fejkdata/data/geo/DE"
	geodk "github.com/larvit/fejkdata/data/geo/DK"
	geoee "github.com/larvit/fejkdata/data/geo/EE"
	geofi "github.com/larvit/fejkdata/data/geo/FI"
	geofr "github.com/larvit/fejkdata/data/geo/FR"
	geolt "github.com/larvit/fejkdata/data/geo/LT"
	geolv "github.com/larvit/fejkdata/data/geo/LV"
	geono "github.com/larvit/fejkdata/data/geo/NO"
	geose "github.com/larvit/fejkdata/data/geo/SE"
	geous "github.com/larvit/fejkdata/data/geo/US"
	hrhr "github.com/larvit/fejkdata/data/hr_HR"
	huhu "github.com/larvit/fejkdata/data/hu_HU"
	isis "github.com/larvit/fejkdata/data/is_IS"
	itit "github.com/larvit/fejkdata/data/it_IT"
	klgl "github.com/larvit/fejkdata/data/kl_GL"
	ltlt "github.com/larvit/fejkdata/data/lt_LT"
	lvlv "github.com/larvit/fejkdata/data/lv_LV"
	"github.com/larvit/fejkdata/data/misc"
	mtmt "github.com/larvit/fejkdata/data/mt_MT"
	nbno "github.com/larvit/fejkdata/data/nb_NO"
	nlbe "github.com/larvit/fejkdata/data/nl_BE"
	nlnl "github.com/larvit/fejkdata/data/nl_NL"
	nnno "github.com/larvit/fejkdata/data/nn_NO"
	plpl "github.com/larvit/fejkdata/data/pl_PL"
	ptpt "github.com/larvit/fejkdata/data/pt_PT"
	roro "github.com/larvit/fejkdata/data/ro_RO"
	sksk "github.com/larvit/fejkdata/data/sk_SK"
	slsi "github.com/larvit/fejkdata/data/sl_SI"
	svax "github.com/larvit/fejkdata/data/sv_AX"
	svse "github.com/larvit/fejkdata/data/sv_SE"
)

//go:generate go run ../internal/shipped/generate -root ..

// shipped is every module fejkdata ships, in the order Modules returns them. Each has its
// namespace, its own files, and a function that returns those files with the files of every
// module it reads.
var shipped = []struct {
	namespace string
	fsys      fs.FS
	modules   func() []fs.FS
}{
	{"bg_BG", bgbg.FS, bgbg.Modules},
	{"cs_CZ", cscz.FS, cscz.Modules},
	{"da_DK", dadk.FS, dadk.Modules},
	{"de_AT", deat.FS, deat.Modules},
	{"de_DE", dede.FS, dede.Modules},
	{"el_CY", elcy.FS, elcy.Modules},
	{"el_GR", elgr.FS, elgr.Modules},
	{"en_GB", engb.FS, engb.Modules},
	{"en_IE", enie.FS, enie.Modules},
	{"en_US", enus.FS, enus.Modules},
	{"es_ES", eses.FS, eses.Modules},
	{"et_EE", etee.FS, etee.Modules},
	{"fi_FI", fifi.FS, fifi.Modules},
	{"fo_FO", fofo.FS, fofo.Modules},
	{"fr_FR", frfr.FS, frfr.Modules},
	{"fr_LU", frlu.FS, frlu.Modules},
	{"geo.DE", geode.FS, geode.Modules},
	{"geo.DK", geodk.FS, geodk.Modules},
	{"geo.EE", geoee.FS, geoee.Modules},
	{"geo.FI", geofi.FS, geofi.Modules},
	{"geo.FR", geofr.FS, geofr.Modules},
	{"geo.LT", geolt.FS, geolt.Modules},
	{"geo.LV", geolv.FS, geolv.Modules},
	{"geo.NO", geono.FS, geono.Modules},
	{"geo.SE", geose.FS, geose.Modules},
	{"geo.US", geous.FS, geous.Modules},
	{"hr_HR", hrhr.FS, hrhr.Modules},
	{"hu_HU", huhu.FS, huhu.Modules},
	{"is_IS", isis.FS, isis.Modules},
	{"it_IT", itit.FS, itit.Modules},
	{"kl_GL", klgl.FS, klgl.Modules},
	{"lt_LT", ltlt.FS, ltlt.Modules},
	{"lv_LV", lvlv.FS, lvlv.Modules},
	{"misc", misc.FS, misc.Modules},
	{"mt_MT", mtmt.FS, mtmt.Modules},
	{"nb_NO", nbno.FS, nbno.Modules},
	{"nl_BE", nlbe.FS, nlbe.Modules},
	{"nl_NL", nlnl.FS, nlnl.Modules},
	{"nn_NO", nnno.FS, nnno.Modules},
	{"pl_PL", plpl.FS, plpl.Modules},
	{"pt_PT", ptpt.FS, ptpt.Modules},
	{"ro_RO", roro.FS, roro.Modules},
	{"sk_SK", sksk.FS, sksk.Modules},
	{"sl_SI", slsi.FS, slsi.Modules},
	{"sv_AX", svax.FS, svax.Modules},
	{"sv_SE", svse.FS, svse.Modules},
}

// Modules returns every module fejkdata ships, to pass to fejkdata.WithDataFS.
func Modules() []fs.FS {
	out := make([]fs.FS, len(shipped))
	for i, m := range shipped {
		out[i] = m.fsys
	}
	return out
}

// Named returns each shipped module's Modules by its namespace, such as "sv_SE" or "geo.SE",
// to load only the modules a caller names.
func Named() map[string]func() []fs.FS {
	out := make(map[string]func() []fs.FS, len(shipped))
	for _, m := range shipped {
		out[m.namespace] = m.modules
	}
	return out
}
