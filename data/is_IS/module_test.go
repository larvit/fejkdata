package isis_test

import (
	"testing"

	isis "github.com/larvit/fejkdata/data/is_IS"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "is_IS", FS: isis.FS, Modules: isis.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex:    map[string]string{"Guðrún": "f", "Sigríður": "f", "Jón": "m", "Gunnar": "m"},
			OfBothSexes: []string{"Blær"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "kona", "m": "karl"},
			Titles:   []string{"dr.", "prófessor"},
		},
		Phone: &moduletest.Phone{
			Fixed: icelandicFixedPhone,
		},
		CallingCode: "+354",
	})
}
