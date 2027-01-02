package klgl_test

import (
	"testing"

	klgl "github.com/larvit/fejkdata/data/kl_GL"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "kl_GL", FS: klgl.FS, Modules: klgl.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex:    map[string]string{"Ane": "f", "Abigael": "f", "Hans": "m", "Abel": "m"},
			OfBothSexes: []string{"Nuka", "Nuunu"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "arnaq", "m": "angut"},
			Titles:   []string{"dr.", "prof."},
		},
		Phone: &moduletest.Phone{
			Fixed: greenlandicFixedPhone,
		},
		CallingCode: "+299",
	})
}
