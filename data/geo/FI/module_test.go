package geofi_test

import (
	"testing"

	geofi "github.com/larvit/fejkdata/data/geo/FI"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "geo.FI", FS: geofi.FS, Modules: geofi.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveGeo(t, moduletest.Geo{Module: module, StreetsHoldPostalCodes: true, BigCity: "Helsinki", BigCityStreets: 2000})
}
