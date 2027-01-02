package enie_test

import (
	"testing"

	enie "github.com/larvit/fejkdata/data/en_IE"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "en_IE", FS: enie.FS, Modules: enie.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex:    map[string]string{"Aoife": "f", "Saoirse": "f", "Cian": "m", "Oisín": "m"},
			OfBothSexes: []string{"Alex"},
		},
		// moduletest.EnglishTitleAgreesWithSex covers its person, sex and title, since Dr is a title of both sexes.
		TestedElsewhere: []string{"person", "sex", "title"},
		Phone: &moduletest.Phone{
			TrunkPrefix: "0",
			Fixed:       irishFixedPhone,
		},
		CallingCode: "+353",
	})
}
