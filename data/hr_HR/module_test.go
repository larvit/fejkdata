package hrhr_test

import (
	"testing"

	hrhr "github.com/larvit/fejkdata/data/hr_HR"
	"github.com/larvit/fejkdata/internal/moduletest"
)

var module = moduletest.Module{Namespace: "hr_HR", FS: hrhr.FS, Modules: hrhr.Modules}

func TestModule(t *testing.T) {
	moduletest.ProveLocale(t, moduletest.Locale{
		Module: module,
		Names: &moduletest.Names{
			OfOneSex: map[string]string{"Marija": "f", "Ana": "f", "Ivan": "m", "Marko": "m"},
		},
		Person: &moduletest.Person{
			SexWords: map[string]string{"f": "žena", "m": "muškarac"},
			Titles:   []string{"dr. sc.", "dr. art."},
		},
		Phone: &moduletest.Phone{
			TrunkPrefix: "0",
			Fixed:       croatianFixedPhone,
		},
		CallingCode: "+385",
	})
}
