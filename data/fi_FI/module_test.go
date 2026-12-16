package fifi_test

import (
	"regexp"
	"strings"
	"testing"

	fifi "github.com/larvit/fejkdata/data/fi_FI"
	geofi "github.com/larvit/fejkdata/data/geo/FI"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "fi_FI", FS: fifi.FS, Modules: fifi.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex:    map[string]string{"Anne": "f", "Aino": "f", "Juha": "m", "Matti": "m"},
			OfBothSexes: []string{"Kim"},
		},
		Words: map[string]moduletest.WordTable{
			"noun": {
				Spelled:   moduletest.LowerWord,
				Holds:     map[string]string{"talo": "", "kissa": ""},
				RudeWords: []string{"kusi"},
			},
			"verb": {
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"juosta": ""},
			},
			"adj": {
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"suuri": ""},
			},
			"adv": {
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"usein": ""},
			},
		},
		Months:   []string{"tammikuu", "helmikuu", "maaliskuu", "huhtikuu", "toukokuu", "kesäkuu", "heinäkuu", "elokuu", "syyskuu", "lokakuu", "marraskuu", "joulukuu"},
		Weekdays: []string{"maanantai", "tiistai", "keskiviikko", "torstai", "perjantai", "lauantai", "sunnuntai"},
		Everyday: &moduletest.Everyday{
			Price:    `^\d{1,3}( \d{3})?,\d{2} €$`,
			Time:     `^([01]\d|2[0-3])\.[0-5]\d$`,
			URL:      `^https://([a-z]+\.)?example\.(com|org|net|fi)` + moduletest.URLPath + `$`,
			Username: `^[a-z0-9._-]{3,}$`,
			Colors:   []string{"Sininen", "Vihreä", "Punainen"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "nainen", "m": "mies"},
			Titles:   []string{"tohtori", "professori"},
		},
		Company: &moduletest.Company{
			Name: regexp.MustCompile(`^\p{L}[\p{L}\p{N} &'.-]*[\p{L}\p{N}]( (Oy|Ky|Ay|osk))?$`),
			Bare: moduletest.LegalForm{Code: "Tmi", Path: "tmi", Units: 295203},
			Marked: []moduletest.LegalForm{
				{Code: "Oy", Path: "oy", Abbreviation: "Oy", Units: 240524},
				{Code: "Ky", Path: "ky", Abbreviation: "Ky", Units: 13356},
				{Code: "Ay", Path: "ay", Abbreviation: "Ay", Units: 4726},
				{Code: "osk", Path: "osk", Abbreviation: "osk", Units: 2811},
			},
		},
		DateLayout: "2.1.2006",
		EmailFold:  strings.NewReplacer("ä", "a", "ö", "o", "å", "a"),
		Phone: &moduletest.Phone{
			TrunkPrefix: "0",
			Fixed:       finnishFixedPhone,
			AreaTables:  moduletest.TrunkAreaTables,
		},
		PhoneTables: moduletest.PhoneTables{
			Subscriber:   map[string]string{"phone-fixed": "phone-fixed-prefix", "phone-mobile": "phone-mobile-prefix"},
			LengthChoice: map[string]string{"phone-fixed-prefix": "phone-fixed", "phone-mobile-prefix": "phone-mobile"},
		},
		CallingCode:    "+358",
		Address:        &moduletest.Address{Country: geofi.FS, Largest: "Helsinki"},
		CountedBearers: true,
		ReservedURLs:   7.0 / 12,
	})
}
