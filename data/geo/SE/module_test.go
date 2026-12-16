package geose_test

import (
	"testing"

	geose "github.com/larvit/fejkdata/data/geo/SE"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "geo.SE", FS: geose.FS, Modules: geose.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveGeo(t, moduletest.Geo{Module: module, BigCity: "Göteborg", BigCityStreets: 1500})
}
