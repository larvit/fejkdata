package misc_test

import (
	"testing"

	"github.com/larvit/fejkdata/data/misc"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "misc", FS: misc.FS, Modules: misc.Modules}

func TestModule(t *testing.T) {
	moduletest.Prove(t, module)
}
