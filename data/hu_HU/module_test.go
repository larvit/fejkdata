package huhu_test

import (
	"testing"

	huhu "github.com/larvit/fejkdata/data/hu_HU"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "hu_HU", FS: huhu.FS, Modules: huhu.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex: map[string]string{"Hanna": "f", "Katalin": "f", "István": "m", "János": "m"},
		},
		Person: &moduletest.Person{
			SexWords:      map[string]string{"f": "nő", "m": "férfi"},
			Titles:        []string{"dr."},
			LastNameFirst: true,
		},
		Phone: &moduletest.Phone{
			TrunkPrefix: "06 ",
			Fixed:       hungarianFixedPhone,
		},
		CallingCode: "+36",
	})
}
