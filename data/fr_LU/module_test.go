package frlu_test

import (
	"testing"

	frlu "github.com/larvit/fejkdata/data/fr_LU"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "fr_LU", FS: frlu.FS, Modules: frlu.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex:    map[string]string{"Emma": "f", "Mia": "f", "Gabriel": "m", "Liam": "m"},
			OfBothSexes: []string{"Lou"},
		},
		// luxembourgish_test.go covers its person, sex and title, since Dr is a title of both sexes.
		TestedElsewhere: []string{"person", "sex", "title"},
		Phone: &moduletest.Phone{
			Fixed: luxembourgFixedPhone,
		},
		CallingCode: "+352",
	})
}
