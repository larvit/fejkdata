package geode_test

import (
	"testing"

	geode "github.com/larvit/fejkdata/data/geo/DE"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "geo.DE", FS: geode.FS, Modules: geode.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveGeo(t, moduletest.Geo{Module: module, StreetsHoldPostalCodes: true})
}
