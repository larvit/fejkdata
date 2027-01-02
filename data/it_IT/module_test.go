package itit_test

import (
	"testing"

	itit "github.com/larvit/fejkdata/data/it_IT"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "it_IT", FS: itit.FS, Modules: itit.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex: map[string]string{"Maria": "f", "Giulia": "f", "Giuseppe": "m", "Marco": "m"},
		},
		// italian_test.go covers its person, sex and title: three of its titles, `Avv.`, `Arch.` and `Ing.`, belong to both sexes, which moduletest's SexAndTitleAreSelectable cannot select.
		TestedElsewhere: []string{"person", "sex", "title"},
		Phone: &moduletest.Phone{
			Fixed: italianFixedPhone,
		},
		CallingCode: "+39",
	})
}
