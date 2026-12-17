package eses_test

import (
	"testing"

	eses "github.com/larvit/fejkdata/data/es_ES"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "es_ES", FS: eses.FS, Modules: eses.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex: map[string]string{"Carmen": "f", "Laura": "f", "Antonio": "m", "Manuel": "m"},
		},
		Person: &moduletest.Person{
			SexWords:     map[string]string{"f": "mujer", "m": "hombre"},
			Titles:       []string{"Dr.", "Dra."},
			TwoLastNames: true,
		},
	})
}
