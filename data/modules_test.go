package data_test

import (
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/data"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/fejktest"
)

func TestEachModuleProvesItselfInItsOwnFolder(t *testing.T) {
	for _, namespace := range tree.SortedNames(data.Named()) {
		test := strings.ReplaceAll(namespace, ".", "/") + "/module_test.go"
		src, err := os.ReadFile(test)
		if err != nil {
			t.Errorf("%v: want a TestModule that calls moduletest.Prove, ProveLocale or ProveGeo", err)
			continue
		}
		prove := "moduletest.ProveLocale("
		if strings.HasPrefix(namespace, "geo.") {
			prove = "moduletest.ProveGeo("
		} else if namespace == "misc" {
			prove = "moduletest.Prove("
		}
		for _, want := range []string{"func TestModule(t *testing.T)", prove, `Namespace: "` + namespace + `"`} {
			if !strings.Contains(string(src), want) {
				t.Errorf("data/%s does not hold %s", test, want)
			}
		}
	}
}

// A locale's own tests hold its international form to a calling code they state, since reading misc.territory would
// rerun them at each change to misc.
func TestEachLocalesInternationalPhoneOpensWithItsTerritorysCallingCode(t *testing.T) {
	f, err := fejkdata.New(fejkdata.WithDataFS(data.Modules()...), fejkdata.WithSeed(1), fejkdata.WithToday(fejktest.TestDay))
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, namespace := range tree.SortedNames(data.Named()) {
		if _, err := fs.Stat(data.Named()[namespace]()[0], "phone-mobile.json"); err != nil {
			continue
		}
		checked++
		_, territory, _ := strings.Cut(namespace, "_")
		code := "+" + fejktest.Fake(t, f, "misc.territory["+territory+"].calling-code")
		for _, path := range []string{"phone-mobile", "phone-fixed"} {
			got := fejktest.Fake(t, f, namespace+"."+path+".e164")
			if !strings.HasPrefix(got, code) {
				t.Errorf("%s.%s.e164 = %q, want it to open with %s, misc.territory's calling code", namespace, path, got, code)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no module ships phone-mobile")
	}
}
