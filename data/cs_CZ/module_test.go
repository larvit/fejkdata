package cscz_test

import (
	"testing"

	cscz "github.com/larvit/fejkdata/data/cs_CZ"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "cs_CZ", FS: cscz.FS, Modules: cscz.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex: map[string]string{"Marie": "f", "Jana": "f", "Jiří": "m", "Jan": "m"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "žena", "m": "muž"},
			Titles:   []string{"Ing.", "Mgr.", "Bc.", "MUDr.", "MVDr.", "JUDr.", "PhDr.", "RNDr."},
		},
		Phone: &moduletest.Phone{
			Fixed: czechFixedPhone,
		},
		CallingCode: "+420",
	})
}
