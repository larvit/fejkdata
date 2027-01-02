package deat_test

import (
	"testing"

	deat "github.com/larvit/fejkdata/data/de_AT"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "de_AT", FS: deat.FS, Modules: deat.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex:    map[string]string{"Anna": "f", "Emma": "f", "Lukas": "m", "Felix": "m"},
			OfBothSexes: []string{"Noa"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "Frau", "m": "Mann"},
			Titles:   []string{"Dr.", "Mag.", "Ing.", "Dipl.-Ing.", "Prof."},
		},
		Phone: &moduletest.Phone{
			TrunkPrefix: "0",
			Fixed:       austrianFixedPhone,
		},
		CallingCode: "+43",
	})
}
