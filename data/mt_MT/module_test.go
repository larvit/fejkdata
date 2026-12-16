package mtmt_test

import (
	"testing"

	mtmt "github.com/larvit/fejkdata/data/mt_MT"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "mt_MT", FS: mtmt.FS, Modules: mtmt.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex: map[string]string{"Maria": "f", "Josephine": "f", "Joseph": "m", "Mario": "m"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "mara", "m": "raġel"},
			Titles:   []string{"Dr"},
		},
	})
}
