package geofr_test

import (
	"testing"

	geofr "github.com/larvit/fejkdata/data/geo/FR"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "geo.FR", FS: geofr.FS, Modules: geofr.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveGeo(t, moduletest.Geo{Module: module, StreetsHoldPostalCodes: true})
}
