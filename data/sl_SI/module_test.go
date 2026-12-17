package slsi_test

import (
	"testing"

	slsi "github.com/larvit/fejkdata/data/sl_SI"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "sl_SI", FS: slsi.FS, Modules: slsi.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex: map[string]string{"Marija": "f", "Ana": "f", "Franc": "m", "Janez": "m"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "ženska", "m": "moški"},
			Titles:   []string{"dr.", "mag.", "prof."},
		},
	})
}
