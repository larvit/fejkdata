package geous_test

import (
	"strconv"
	"testing"

	geous "github.com/larvit/fejkdata/data/geo/US"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/moduletest"
)

func geoUSHoldsALocalityOfFewerThan(t *testing.T, people int) bool {
	t.Helper()
	for _, r := range fejktest.TSVRows(t, geous.FS, "locality.tsv") {
		n, err := strconv.Atoi(r["population"])
		if err != nil {
			t.Fatal(err)
		}
		if n < people {
			return true
		}
	}
	return false
}

func TestShippedUSPlacesAreDrawnDownToVillages(t *testing.T) {
	if !geoUSHoldsALocalityOfFewerThan(t, 2500) {
		t.Error("geo.US: every locality holds 2500 people or more, want places drawn down to villages")
	}
}

func geoUSLocalitiesWithTheirState(t *testing.T) map[string]bool {
	t.Helper()
	state := map[string]string{}
	for _, r := range moduletest.GeoRows(t, geous.FS, "municipality") {
		state[r[0]] = r[2]
	}
	shipped := map[string]bool{}
	for _, r := range moduletest.GeoRows(t, geous.FS, "locality") {
		shipped[r[1]+", "+state[r[2]]] = true
	}
	return shipped
}

// TestShippedCapitalsAndBigPlaces pins state capitals and places of 100,000 or more that a
// draw by population leaves out.
func TestShippedCapitalsAndBigPlaces(t *testing.T) {
	shipped := geoUSLocalitiesWithTheirState(t)
	for _, place := range []string{
		"Albany, NY", "Augusta, ME", "Baton Rouge, LA", "Bismarck, ND", "Boise, ID", "Charleston, WV",
		"Frankfort, KY", "Harrisburg, PA", "Helena, MT", "Juneau, AK", "Kansas City, KS", "Lafayette, LA",
		"Lexington, KY", "Montpelier, VT", "New Orleans, LA", "Pierre, SD", "St. Paul, MN", "Stockton, CA",
		"Ventura, CA",
	} {
		t.Run(place, func(t *testing.T) {
			if !shipped[place] {
				t.Errorf("geo.US: no locality %s, want every state capital and place of 100,000 or more", place)
			}
		})
	}
}
