package geous_test

import (
	"testing"

	geous "github.com/larvit/fejkdata/data/geo/US"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "geo.US", FS: geous.FS, Modules: geous.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveGeo(t, moduletest.Geo{Module: module, StreetsHoldPostalCodes: true, BigCity: "0644000", BigCityStreets: 2500})
}
