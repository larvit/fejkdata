package nlbe_test

import (
	"testing"

	nlbe "github.com/larvit/fejkdata/data/nl_BE"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "nl_BE", FS: nlbe.FS, Modules: nlbe.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex:    map[string]string{"Maria": "f", "Emma": "f", "Marc": "m", "Jan": "m"},
			OfBothSexes: []string{"Noah"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "vrouw", "m": "man"},
			Titles:   []string{"Dr.", "Ir.", "Mr.", "Prof."},
		},
		Phone: &moduletest.Phone{
			TrunkPrefix: "0",
			Fixed:       belgianFixedPhone,
		},
		CallingCode: "+32",
	})
}
