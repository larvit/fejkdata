package ptpt_test

import (
	"testing"

	ptpt "github.com/larvit/fejkdata/data/pt_PT"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "pt_PT", FS: ptpt.FS, Modules: ptpt.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex: map[string]string{"Maria": "f", "Matilde": "f", "João": "m", "Francisco": "m"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "mulher", "m": "homem"},
			Titles:   []string{"Arq.", "Arq.ª", "Dr.", "Dr.ª", "Eng.", "Eng.ª", "Prof.", "Prof.ª"},
		},
	})
}
