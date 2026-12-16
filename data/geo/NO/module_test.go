package geono_test

import (
	"testing"

	geono "github.com/larvit/fejkdata/data/geo/NO"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "geo.NO", FS: geono.FS, Modules: geono.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveGeo(t, moduletest.Geo{Module: module, StreetsHoldPostalCodes: true, BigCity: "Oslo", BigCityStreets: 2000})
}
