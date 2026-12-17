package svax_test

import (
	"testing"

	svax "github.com/larvit/fejkdata/data/sv_AX"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "sv_AX", FS: svax.FS, Modules: svax.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex: map[string]string{"Anna": "f", "Maria": "f", "Karl": "m", "Johan": "m"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "kvinna", "m": "man"},
			Titles:   []string{"dr", "prof"},
		},
		Phone: &moduletest.Phone{
			TrunkPrefix: "0",
			Fixed:       alandFixedPhone,
		},
		CallingCode: "+358",
	})
}
