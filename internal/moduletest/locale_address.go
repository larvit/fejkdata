package moduletest

import (
	"slices"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/fejktest"
)

func hasAddress(l Locale) bool { return l.Address != nil }

func drawsItsLargestMost(l Locale) bool { return hasAddress(l) && l.Address.Largest != "" }

type drawnAddress struct{ raw, street, postalCode, locality, region, streetOfAnother string }

// eachAddress draws an address through a name, beside a reference to the street of another. The
// region is empty where the geo module's municipalities don't name it as the address prints it.
func (l Locale) eachAddress(t *testing.T, check func(a drawnAddress)) {
	t.Helper()
	region := ""
	if l.Address.RegionAbbreviated {
		region = "{a.region}"
	}
	f := l.Generator(t, fejkdata.WithSeed(3))
	fejktest.EachDraw(2000, func() string {
		return fejktest.FakeTemplate(t, f, "{/"+l.Namespace+".address as a}{a.street}|{a.postal-code}|{a.locality}|"+region+"|{/"+l.Namespace+".address.street}")
	}, func(got string) {
		cells := strings.Split(got, "|")
		check(drawnAddress{got, cells[0], cells[1], cells[2], cells[3], cells[4]})
	})
}

var addressTests = []localeTest{
	{"ShipsAnAddressWithItsEntry", func(l Locale) bool { return hasAddress(l) || ships("address")(l) }, func(t *testing.T, l Locale) {
		if hasAddress(l) != ships("address")(l) {
			t.Errorf("the locale ships address: %v, and its entry's Address is set: %v", ships("address")(l), hasAddress(l))
		}
	}},
	{"AddressIsOneNamedPick", drawsItsLargestMost, func(t *testing.T, l Locale) {
		t.Parallel()
		places := fejktest.GeoPlaces(t, l.Address.Country)
		l.eachAddress(t, func(a drawnAddress) {
			if !places.Has(a.street, a.postalCode, a.locality, a.region) {
				t.Fatalf("%s.address: %q is no street, postal code, locality and region of one place", l.Namespace, a.raw)
			}
		})
	}},
	{"AddressReferenceBesideANameIsAnotherAddress", drawsItsLargestMost, func(t *testing.T, l Locale) {
		t.Parallel()
		apart := false
		l.eachAddress(t, func(a drawnAddress) { apart = apart || a.street != a.streetOfAnother })
		if !apart {
			t.Errorf("%s: a reference beside a name drew the name's street in 2000 renders, want two addresses", l.Namespace)
		}
	}},
	{"AddressDrawsItsLargestLocalityMost", drawsItsLargestMost, func(t *testing.T, l Locale) {
		t.Parallel()
		localities, largest := map[string]int{}, l.Address.Largest
		l.eachAddress(t, func(a drawnAddress) { localities[a.locality]++ })
		for locality, n := range localities {
			if n > localities[largest] {
				t.Errorf("%s.address drew %s %d times and %s %d, want the locality weighted by population", l.Namespace, locality, n, largest, localities[largest])
			}
		}
	}},
	{"AddressHoldsItsCountrysColumns", hasAddress, func(t *testing.T, l Locale) {
		got, want := addressColumns(t, l.FS), addressColumns(t, l.Address.Country)
		if !slices.Equal(got, want) {
			t.Errorf("%s.address holds the columns %q, where its country's holds %q", l.Namespace, got, want)
		}
	}},
	{"AddressNamesTheMunicipalityAndRegionOfItsLocality", hasAddress, func(t *testing.T, l Locale) {
		t.Parallel()
		parents := localityParents(t, *l.Address)
		f := l.Generator(t, fejkdata.WithSeed(4))
		fejktest.EachDraw(500, func() string {
			return fejktest.FakeTemplate(t, f, `{/`+l.Namespace+`.address as a}{a.locality}|{a.municipality}|{a.region}`)
		}, func(got string) {
			if !parents[got] {
				t.Fatalf("%s.address: %q is no locality, municipality and region of one place", l.Namespace, got)
			}
		})
	}},
}

// localityParents holds "locality|municipality|region" for every locality of the address's country,
// the region as the address prints it.
func localityParents(t *testing.T, a Address) map[string]bool {
	t.Helper()
	regions := map[string]string{}
	for _, r := range fejktest.TSVRows(t, a.Country, "region.tsv") {
		if a.RegionAbbreviated {
			regions[r["abbr"]] = r["abbr"]
		} else {
			regions[r["code"]] = r["name"]
		}
	}
	municipalities := map[string]string{}
	for _, m := range fejktest.TSVRows(t, a.Country, "municipality.tsv") {
		municipalities[m["code"]] = m["name"] + "|" + regions[m["region"]]
	}
	parents := map[string]bool{}
	for _, l := range fejktest.TSVRows(t, a.Country, "locality.tsv") {
		parents[l["name"]+"|"+municipalities[l["municipality"]]] = true
	}
	return parents
}
