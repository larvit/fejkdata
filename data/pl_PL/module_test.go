package plpl_test

import (
	"testing"

	plpl "github.com/larvit/fejkdata/data/pl_PL"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "pl_PL", FS: plpl.FS, Modules: plpl.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex:    map[string]string{"Katarzyna": "f", "Małgorzata": "f", "Piotr": "m", "Krzysztof": "m"},
			OfBothSexes: []string{"Anna", "Maria"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "kobieta", "m": "mężczyzna"},
			Titles:   []string{"mgr", "mgr inż.", "inż.", "lic.", "dr", "prof."},
		},
		CountedBearers: true,
	})
}
