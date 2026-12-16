package engb_test

import (
	"testing"

	engb "github.com/larvit/fejkdata/data/en_GB"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "en_GB", FS: engb.FS, Modules: engb.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex:    map[string]string{"Amelia": "f", "Emily": "f", "Oliver": "m", "Jack": "m"},
			OfBothSexes: []string{"Alex"},
		},
		Phone: &moduletest.Phone{
			TrunkPrefix: "0",
			Fixed:       britishFixedPhone,
			AreaTables:  moduletest.TrunkAreaTables,
		},
		// moduletest.EnglishTitleAgreesWithSex covers its person, sex and title, since Dr is a title of both sexes.
		TestedElsewhere: []string{"person", "sex", "title"},
		PhoneTables: moduletest.PhoneTables{
			Subscriber: map[string]string{"phone-fixed": "phone-fixed-prefix", "phone-mobile": "phone-mobile-prefix"},
			Digits:     []string{"phone-fixed-prefix"},
		},
		CallingCode: "+44",
	})
}
