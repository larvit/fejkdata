package bgbg_test

import (
	"testing"

	bgbg "github.com/larvit/fejkdata/data/bg_BG"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "bg_BG", FS: bgbg.FS, Modules: bgbg.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex: map[string]string{"Мария": "f", "Елена": "f", "Георги": "m", "Иван": "m"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "жена", "m": "мъж"},
			Titles:   []string{"д-р", "проф.", "доц."},
		},
		Phone: &moduletest.Phone{
			TrunkPrefix: "0",
			Fixed:       bulgarianFixedPhone,
		},
		CallingCode: "+359",
	})
}
