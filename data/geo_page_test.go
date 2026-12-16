package data_test

import (
	"os"
	"strings"
	"testing"
)

func TestGeoPageSaysGermanStreetsAreOpenStreetMapsAndAPlaceWithoutOneIsLeftOut(t *testing.T) {
	t.Parallel()
	section := geoPageSection(t, "German places")
	if strings.Contains(section, "invented") {
		t.Errorf("docs/locales/geo.md's German places section still says something is invented:\n%s", section)
	}
	for _, want := range []string{"OpenStreetMap", "no street"} {
		if !strings.Contains(section, want) {
			t.Errorf("docs/locales/geo.md's German places section does not say %q:\n%s", want, section)
		}
	}
}

// geoPageSection returns the section of docs/locales/geo.md under a heading.
func geoPageSection(t *testing.T, heading string) string {
	t.Helper()
	b, err := os.ReadFile("../docs/locales/geo.md")
	if err != nil {
		t.Fatal(err)
	}
	_, after, found := strings.Cut(string(b), "## "+heading)
	if !found {
		t.Fatalf("docs/locales/geo.md has no section %q", heading)
	}
	section, _, _ := strings.Cut(after, "\n#")
	return section
}

func TestGeoPageSaysAnEstonianPlaceWithoutAStreetIsLeftOut(t *testing.T) {
	t.Parallel()
	if section := geoPageSection(t, "Estonian places"); !strings.Contains(section, "farm") {
		t.Errorf("docs/locales/geo.md's Estonian places section does not say a place whose addresses are farms' names is left out:\n%s", section)
	}
}

func TestGeoPageSaysFrenchStreetsAreTheBaseAdresseNationalesAndAPlaceWithoutOneIsLeftOut(t *testing.T) {
	t.Parallel()
	section := geoPageSection(t, "French places")
	if strings.Contains(section, "invented") {
		t.Errorf("docs/locales/geo.md's French places section still says something is invented:\n%s", section)
	}
	for _, want := range []string{"no street", "street name"} {
		if !strings.Contains(section, want) {
			t.Errorf("docs/locales/geo.md's French places section does not say %q:\n%s", want, section)
		}
	}
}

func TestGeoPageSaysALithuanianPlaceWithoutAStreetIsLeftOut(t *testing.T) {
	t.Parallel()
	if section := geoPageSection(t, "Lithuanian places"); !strings.Contains(section, "no street") {
		t.Errorf("docs/locales/geo.md's Lithuanian places section does not say a place with no street is left out:\n%s", section)
	}
}

func TestGeoPageSaysALatvianPlaceWithoutAStreetIsLeftOut(t *testing.T) {
	t.Parallel()
	if section := geoPageSection(t, "Latvian places"); !strings.Contains(section, "house's name") {
		t.Errorf("docs/locales/geo.md's Latvian places section does not say a place whose addresses are houses' names is left out:\n%s", section)
	}
}
