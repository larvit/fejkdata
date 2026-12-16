package sksk_test

import (
	"testing"

	sksk "github.com/larvit/fejkdata/data/sk_SK"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "sk_SK", FS: sksk.FS, Modules: sksk.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex: map[string]string{"Mária": "f", "Anna": "f", "Peter": "m", "Ján": "m"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "žena", "m": "muž"},
			Titles:   []string{"Ing.", "Mgr.", "Bc.", "MUDr.", "MVDr.", "JUDr.", "PhDr.", "RNDr."},
		},
	})
}
