package geodk_test

import (
	"testing"

	"github.com/larvit/fejkdata"
	geodk "github.com/larvit/fejkdata/data/geo/DK"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/moduletest"
)

func TestShippedDanishPlacesAreNamedAsDARWritesThem(t *testing.T) {
	districts := moduletest.GeoNameSet(t, geodk.FS, "locality")
	for _, name := range []string{"København K", "Frederiksberg C", "Aarhus C", "Odense C", "Aalborg", "Esbjerg", "Rønne"} {
		t.Run(name, func(t *testing.T) {
			if !districts[name] {
				t.Errorf("geo.DK: no postdistrikt %q", name)
			}
		})
	}
}

// Statistics Denmark's kommune 101 is numbered 0101, as DAR writes it, and its region 084 is
// numbered 1084, as DAGI writes it.
func TestShippedDanishPlacesAreNumberedAsTheRegistersWriteThem(t *testing.T) {
	f := module.Generator(t, fejkdata.WithSeed(1))
	for path, want := range map[string]string{
		"geo.DK.municipality[København].code":    "0101",
		"geo.DK.municipality[Odense].code":       "0461",
		"geo.DK.municipality[Aarhus].code":       "0751",
		"geo.DK.municipality[København].region":  "1084",
		"geo.DK.region[Region Nordjylland].code": "1081",
		"geo.DK.postal-code[8000].locality":      "Aarhus C",
		"geo.DK.postal-code[5000].locality":      "Odense C",
	} {
		t.Run(path, func(t *testing.T) {
			if got := fejktest.Fake(t, f, path); got != want {
				t.Errorf("%s = %q, want %q", path, got, want)
			}
		})
	}
}

func TestShippedDanishPlacesHoldDenmarksFiveRegions(t *testing.T) {
	if n := len(moduletest.GeoRows(t, geodk.FS, "region")); n != 5 {
		t.Errorf("geo.DK holds %d regions, want Denmark's 5", n)
	}
}
