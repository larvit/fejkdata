package dede_test

import (
	"regexp"
	"strings"
	"testing"

	dede "github.com/larvit/fejkdata/data/de_DE"
	geode "github.com/larvit/fejkdata/data/geo/DE"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "de_DE", FS: dede.FS, Modules: dede.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex:    map[string]string{"Emilia": "f", "Marie": "f", "Maximilian": "m", "Felix": "m"},
			OfBothSexes: []string{"Noa"},
		},
		Words: map[string]moduletest.WordTable{
			"noun": {
				Form:      "plural",
				Spelled:   moduletest.CapitalisedWord,
				Holds:     map[string]string{"Haus": "Häuser", "Frau": "Frauen"},
				RudeWords: []string{"Arsch", "Titte"},
			},
			"verb": {
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"laufen": ""},
			},
			"adj": {
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"groß": ""},
			},
			"adv": {
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"oft": ""},
			},
		},
		Months:   []string{"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"},
		Weekdays: []string{"Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag", "Sonntag"},
		Everyday: &moduletest.Everyday{
			Price:    `^\d{1,3}(\.\d{3})?,\d{2} €$`,
			Time:     `^([01]\d|2[0-3]):[0-5]\d$`,
			URL:      `^https://([a-z]+\.)?example\.(com|org|net|de)` + moduletest.URLPath + `$`,
			Username: `^[a-z0-9._-]{3,}$`,
			Colors:   []string{"Blau", "Grün", "Rot"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "Frau", "m": "Mann"},
			Titles:   []string{"Dr.", "Prof.", "Prof. Dr."},
		},
		// Destatis' Unternehmensregister, 2024: 2,062,752 sole proprietors, 440,951 partnerships and 861,720
		// corporations, each group split evenly over the forms drawn.
		Company: &moduletest.Company{
			Name: regexp.MustCompile(`^\p{Lu}[\p{L}\p{N} &'.-]*[\p{L}\p{N}]( (KG|OHG|GmbH|UG \(haftungsbeschränkt\)|AG))?$`),
			Bare: moduletest.LegalForm{Code: "Einzelunternehmen", Path: "einzel", Units: 2062752},
			Marked: []moduletest.LegalForm{
				{Code: "KG", Path: "kg", Abbreviation: "KG", Units: 220476},
				{Code: "OHG", Path: "ohg", Abbreviation: "OHG", Units: 220475},
				{Code: "GmbH", Path: "gmbh", Abbreviation: "GmbH", Units: 287240},
				{Code: "UG (haftungsbeschränkt)", Path: "ug", Abbreviation: "UG (haftungsbeschränkt)", Units: 287240},
				{Code: "AG", Path: "ag", Abbreviation: "AG", Units: 287240},
			},
		},
		// DIN 5008 writes a date as TT.MM.JJJJ.
		DateLayout: "02.01.2006",
		EmailFold:  strings.NewReplacer("ä", "a", "ö", "o", "ü", "u", "ß", "ss"),
		Phone: &moduletest.Phone{
			TrunkPrefix: "0",
			Fixed:       germanFixedPhone,
			AreaTables:  moduletest.TrunkAreaTables,
		},
		PhoneTables: moduletest.PhoneTables{
			Subscriber: map[string]string{"phone-fixed": "phone-fixed-prefix", "phone-mobile": "phone-mobile-prefix"},
		},
		CallingCode:  "+49",
		Address:      &moduletest.Address{Country: geode.FS},
		ReservedURLs: 7.0 / 12,
	})
}
