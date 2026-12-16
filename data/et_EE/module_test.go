package etee_test

import (
	"regexp"
	"strings"
	"testing"

	etee "github.com/larvit/fejkdata/data/et_EE"
	geoee "github.com/larvit/fejkdata/data/geo/EE"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "et_EE", FS: etee.FS, Modules: etee.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Words: map[string]moduletest.WordTable{
			"noun": {
				Form:    "plural",
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"maja": "majad", "mees": "mehed", "kurat": "kuradid", "sitt": "sitad"},
			},
			"verb": {
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"oskama": ""},
			},
			"adj": {
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"hell": ""},
			},
			"adv": {
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"alati": ""},
			},
		},
		Months:   []string{"jaanuar", "veebruar", "märts", "aprill", "mai", "juuni", "juuli", "august", "september", "oktoober", "november", "detsember"},
		Weekdays: []string{"esmaspäev", "teisipäev", "kolmapäev", "neljapäev", "reede", "laupäev", "pühapäev"},
		Everyday: &moduletest.Everyday{
			Price:    `^\d{1,3}( \d{3})?,\d{2} €$`,
			Time:     `^([01]\d|2[0-3]):[0-5]\d$`,
			URL:      `^https://([a-z]+\.)?example\.(com|org|net|ee)` + moduletest.URLPath + `$`,
			Username: `^[a-z0-9._-]{3,}$`,
			Colors:   []string{"Sinine", "Roheline", "Punane"},
		},
		Names: &moduletest.Names{
			OfOneSex: map[string]string{"Liis": "f", "Kristiina": "f", "Andres": "m", "Toomas": "m"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "naine", "m": "mees"},
			Titles:   []string{"dr", "prof"},
		},
		// The e-Business Register's basic data of 19 November 2026, the businesses entered into the register
		// by ettevotja_oiguslik_vorm: Füüsilisest isikust ettevõtja, Osaühing, Usaldusühing, Aktsiaselts and Täisühing.
		Company: &moduletest.Company{
			Name: regexp.MustCompile(`^\p{Lu}[\p{L}\p{N} &'.-]*[\p{L}\p{N}]$`),
			Bare: moduletest.LegalForm{Code: "FIE", Path: "fie", Units: 24541},
			Marked: []moduletest.LegalForm{
				{Code: "OÜ", Path: "ou", Abbreviation: "OÜ", Units: 288168},
				{Code: "UÜ", Path: "uu", Abbreviation: "UÜ", Units: 3514},
				{Code: "AS", Path: "as", Abbreviation: "AS", Units: 1901},
				{Code: "TÜ", Path: "tu", Abbreviation: "TÜ", Units: 1028},
			},
		},
		CompanyFormOpens: true,
		DateLayout:       "02.01.2006",
		EmailFold:        strings.NewReplacer("ä", "a", "õ", "o", "ö", "o", "ü", "u", "š", "s", "ž", "z"),
		Phone: &moduletest.Phone{
			Fixed: estonianFixedPhone,
		},
		CallingCode:  "+372",
		Address:      &moduletest.Address{Country: geoee.FS},
		ReservedURLs: 7.0 / 12,
	})
}
