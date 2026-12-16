package geodk_test

import (
	"testing"

	geodk "github.com/larvit/fejkdata/data/geo/DK"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "geo.DK", FS: geodk.FS, Modules: geodk.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveGeo(t, moduletest.Geo{Module: module, StreetsHoldPostalCodes: true, BigCity: "København S", BigCityStreets: 500})
}
