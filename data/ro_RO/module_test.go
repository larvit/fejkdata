package roro_test

import (
	"testing"

	roro "github.com/larvit/fejkdata/data/ro_RO"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "ro_RO", FS: roro.FS, Modules: roro.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex: map[string]string{"Maria": "f", "Elena": "f", "Ion": "m", "Gheorghe": "m"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "femeie", "m": "bărbat"},
			Titles:   []string{"Dr.", "Prof.", "Ing."},
		},
	})
}
