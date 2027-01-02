package elcy_test

import (
	"testing"

	elcy "github.com/larvit/fejkdata/data/el_CY"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "el_CY", FS: elcy.FS, Modules: elcy.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex: map[string]string{"Μαρία": "f", "Ελένη": "f", "Ανδρέας": "m", "Γεώργιος": "m"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "γυναίκα", "m": "άνδρας"},
			Titles:   []string{"Δρ."},
		},
		Phone: &moduletest.Phone{
			Fixed: cypriotFixedPhone,
		},
		CallingCode: "+357",
	})
}
