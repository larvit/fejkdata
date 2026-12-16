package nnno_test

import (
	"testing"

	geono "github.com/larvit/fejkdata/data/geo/NO"
	nbno "github.com/larvit/fejkdata/data/nb_NO"
	nnno "github.com/larvit/fejkdata/data/nn_NO"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "nn_NO", FS: nnno.FS, Modules: nnno.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Words: map[string]moduletest.WordTable{
			"noun": {
				Form:      "definite",
				Spelled:   moduletest.LowerWord,
				Holds:     map[string]string{"hus": "huset", "jente": "jenta"},
				RudeWords: []string{"helvete"},
			},
			"verb": {
				Form:    "present",
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"kaste": "kastar"},
			},
			"adj": {
				Form:    "definite",
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"stor": "store"},
			},
			"adv": {
				Spelled: moduletest.LowerWord,
				Holds:   map[string]string{"ofte": ""},
			},
		},
		Months:   []string{"januar", "februar", "mars", "april", "mai", "juni", "juli", "august", "september", "oktober", "november", "desember"},
		Weekdays: []string{"måndag", "tysdag", "onsdag", "torsdag", "fredag", "laurdag", "søndag"},
		Everyday: &moduletest.Everyday{
			Price:    `^\d{1,3}( \d{3})?(,\d{2})? kr$`,
			Time:     `^([01]\d|2[0-3]):[0-5]\d$`,
			URL:      `^https://([a-z]+\.)?example\.(com|org|net|no)` + moduletest.URLPath + `$`,
			Username: `^[a-z0-9._-]{3,}$`,
			Colors:   []string{"Blå", "Grøn", "Raud"},
		},
		DateLayout: "02.01.2006",
		// nynorsk_test.go covers these, each against Bokmål's.
		TestedElsewhere: []string{"company", "email", "person", "phone", "title"},
		CallingCode:     "+47",
		Address:         &moduletest.Address{Country: geono.FS},
		UsernameNames:   &moduletest.NameTables{FS: nbno.FS, Fold: moduletest.LatinFolds},
		ReservedURLs:    7.0 / 12,
	})
}
