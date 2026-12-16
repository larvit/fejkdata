package nlnl_test

import (
	"testing"

	nlnl "github.com/larvit/fejkdata/data/nl_NL"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "nl_NL", FS: nlnl.FS, Modules: nlnl.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex:    map[string]string{"Monique": "f", "Karin": "f", "Jan": "m", "Peter": "m"},
			OfBothSexes: []string{"Anne"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "vrouw", "m": "man"},
			Titles:   []string{"bc.", "dr.", "drs.", "ing.", "ir.", "mr.", "prof."},
		},
	})
}
