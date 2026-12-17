package fofo_test

import (
	"testing"

	fofo "github.com/larvit/fejkdata/data/fo_FO"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "fo_FO", FS: fofo.FS, Modules: fofo.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex: map[string]string{"Anna": "f", "Maria": "f", "Jákup": "m", "Rúni": "m"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "kvinna", "m": "maður"},
			Titles:   []string{"dr.", "prof."},
		},
	})
}
