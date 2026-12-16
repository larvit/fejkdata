package geolt_test

import (
	"testing"

	geolt "github.com/larvit/fejkdata/data/geo/LT"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "geo.LT", FS: geolt.FS, Modules: geolt.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveGeo(t, moduletest.Geo{Module: module, StreetsHoldPostalCodes: true})
}
