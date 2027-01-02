package elgr_test

import (
	"testing"

	elgr "github.com/larvit/fejkdata/data/el_GR"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "el_GR", FS: elgr.FS, Modules: elgr.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex: map[string]string{"Μαρία": "f", "Ελένη": "f", "Γεώργιος": "m", "Ιωάννης": "m"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "γυναίκα", "m": "άνδρας"},
			Titles:   []string{"Δρ."},
		},
		Phone: &moduletest.Phone{
			Fixed: greekFixedPhone,
		},
		CallingCode: "+30",
	})
}
