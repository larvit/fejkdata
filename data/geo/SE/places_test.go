package geose_test

import (
	"testing"

	geose "github.com/larvit/fejkdata/data/geo/SE"
	"github.com/larvit/fejkdata/internal/moduletest"
)

// TestShippedSwedishSmallPlacesKeepTheirPopulation pins postorter that lie inside an SCB småort
// of 2023, which holds 50 to 199 people.
func TestShippedSwedishSmallPlacesKeepTheirPopulation(t *testing.T) {
	t.Parallel()
	localities := geoSELocalityRowsByName(t)
	for name, people := range map[string]string{"Ambjörby": "127", "Storlien": "89", "Utö": "54", "Målerås": "196", "Latikberg": "51"} {
		t.Run(name, func(t *testing.T) {
			r, ok := localities[name]
			if !ok {
				t.Errorf("geo.SE: no locality %s", name)
				return
			}
			if r[2] != people {
				t.Errorf("geo.SE: %s holds %s people, want %s from SCB's småorter 2023", r[0], r[2], people)
			}
		})
	}
}

func geoSELocalityRowsByName(t *testing.T) map[string][]string {
	t.Helper()
	rows := map[string][]string{}
	for _, r := range moduletest.GeoRows(t, geose.FS, "locality") {
		if _, held := rows[r[0]]; !held {
			rows[r[0]] = r
		}
	}
	return rows
}

func TestShippedSwedishPostortTakesTheKommunOfTheSmaortHoldingItsCentre(t *testing.T) {
	t.Parallel()
	localities := geoSELocalityRowsByName(t)
	for name, w := range map[string][2]string{"Lönneberga": {"0860", "129"}, "Axmar": {"2180", "103"}, "Rökå": {"2418", "60"}, "Torsö": {"1083", "57"}} {
		t.Run(name, func(t *testing.T) {
			r, ok := localities[name]
			if !ok {
				t.Errorf("geo.SE: no locality %s", name)
				return
			}
			if r[1] != w[0] || r[2] != w[1] {
				t.Errorf("geo.SE: %s lies in kommun %s with %s people, want %s with %s from the SCB småort holding its centre", r[0], r[1], r[2], w[0], w[1])
			}
		})
	}
}

func TestShippedSwedishStreetsAreStreetNames(t *testing.T) {
	localityOf := geoSEStreetLocalities(t)
	for _, refused := range []string{
		"Färjeled Henriksdalsbryggan - Barnängsbryggan", "HÄLLSÄTTERSLEDEN", "Kärrs VSF",
		"Länsväg 694", "NN", "Risövägen,Dejstolvägen,Runvägen", "tornslingan",
		"Öresundsvägen, Bondevägen",
	} {
		t.Run(refused, func(t *testing.T) {
			if locality, held := localityOf[refused]; held {
				t.Errorf("geo.SE: street %q in %s, want no road number, ferry route, label, placeholder, two names or miscased name", refused, locality)
			}
		})
	}
}

func geoSEStreetLocalities(t *testing.T) map[string]string {
	t.Helper()
	localityOf := map[string]string{}
	for _, r := range moduletest.GeoRows(t, geose.FS, "street") {
		if _, held := localityOf[r[0]]; !held {
			localityOf[r[0]] = r[1]
		}
	}
	return localityOf
}

func TestSwedishPostortKeepsItsDeliveryDigitNineCodes(t *testing.T) {
	t.Parallel()
	shipped := geoSEPostalCodeLocalities(t)
	for code, locality := range map[string]string{"169 41": "Solna", "169 34": "Solna", "589 41": "Linköping"} {
		t.Run(code, func(t *testing.T) {
			if shipped[code] != locality {
				t.Errorf("%s belongs to %q, want %s, where people and companies have street addresses", code, shipped[code], locality)
			}
		})
	}
}

func geoSEPostalCodeLocalities(t *testing.T) map[string]string {
	t.Helper()
	shipped := map[string]string{}
	for _, r := range moduletest.GeoRows(t, geose.FS, "postal-code") {
		shipped[r[0]] = r[1]
	}
	return shipped
}

func TestSwedishStreetSitsInThePostortWhoseAreaHoldsIt(t *testing.T) {
	t.Parallel()
	streets := geoSEStreetsByLocality(t)
	for _, c := range []struct{ locality, name string }{
		{"Stockholm", "Sveavägen"}, {"Stockholm", "Birger Jarlsgatan"}, {"Stockholm", "Hornsgatan"}, {"Stockholm", "Götgatan"}, {"Stockholm", "Odengatan"}, {"Stockholm", "Fleminggatan"},
		{"Bromma", "Bergslagsvägen"},
	} {
		t.Run(c.locality+" "+c.name, func(t *testing.T) {
			if !streets[c.locality][c.name] {
				t.Errorf("%s has no %s", c.locality, c.name)
			}
		})
	}
}

func TestSwedishStockholmHoldsTheStreetsOfACapitalsOwnPostort(t *testing.T) {
	t.Parallel()
	if got := len(geoSEStreetsByLocality(t)["Stockholm"]); got < 1000 {
		t.Errorf("Stockholm has %d streets, want the 1000 or more of a capital's own postort", got)
	}
}

func geoSEStreetsByLocality(t *testing.T) map[string]map[string]bool {
	t.Helper()
	streets := map[string]map[string]bool{}
	for _, r := range moduletest.GeoRows(t, geose.FS, "street") {
		if streets[r[1]] == nil {
			streets[r[1]] = map[string]bool{}
		}
		streets[r[1]][r[0]] = true
	}
	return streets
}
