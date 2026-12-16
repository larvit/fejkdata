package enus_test

import (
	"strings"
	"testing"

	enus "github.com/larvit/fejkdata/data/en_US"
	geous "github.com/larvit/fejkdata/data/geo/US"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "en_US", FS: enus.FS, Modules: enus.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex:    map[string]string{"Delilah": "f", "Brielle": "f", "Jakob": "m", "Tobias": "m"},
			OfBothSexes: []string{"Taylor"},
		},
		Words: map[string]moduletest.WordTable{
			"noun": {
				Spelled: moduletest.AsciiWord,
				Holds:   map[string]string{"house": "", "river": ""},
			},
			"verb": {
				Form:    "present",
				Spelled: moduletest.AsciiWord,
				Holds:   map[string]string{"run": "runs", "carry": "carries", "go": "goes", "pass": "passes", "have": "has", "be": "is", "woo": "woos", "tattoo": "tattoos", "radio": "radios", "solo": "solos", "echo": "echoes", "veto": "vetoes", "stomach": "stomachs"},
			},
			"adj": {
				Spelled: moduletest.AsciiWord,
				Holds:   map[string]string{"big": ""},
			},
			"adv": {
				Spelled: moduletest.AsciiWord,
				Holds:   map[string]string{"often": ""},
			},
		},
		Months:     []string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
		Weekdays:   []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"},
		DateLayout: "01/02/2006",
		// english_test.go covers its person, sex, title and phone, and TestShippedDataCategories of package fejkdata the rest.
		TestedElsewhere: []string{"color", "company", "email", "person", "phone", "price", "sex", "time", "title", "url", "username"},
		CallingCode:     "+1",
		Address:         &moduletest.Address{Country: geous.FS, RegionAbbreviated: true, Largest: "New York"},
		CountedBearers:  true,
		UsernameNames:   &moduletest.NameTables{FS: enus.FS, Fold: strings.NewReplacer()},
		ReservedURLs:    13.0 / 16,
		ReservedEmails:  10.0 / 15,
	})
}
