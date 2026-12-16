package geoee_test

import (
	"testing"

	geoee "github.com/larvit/fejkdata/data/geo/EE"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "geo.EE", FS: geoee.FS, Modules: geoee.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveGeo(t, moduletest.Geo{Module: module, StreetsHoldPostalCodes: true})
}
