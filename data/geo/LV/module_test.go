package geolv_test

import (
	"testing"

	geolv "github.com/larvit/fejkdata/data/geo/LV"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "geo.LV", FS: geolv.FS, Modules: geolv.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveGeo(t, moduletest.Geo{Module: module, StreetsHoldPostalCodes: true})
}
