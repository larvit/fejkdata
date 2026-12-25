package fejkdata

import (
	"errors"
	"go/build"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var allowedImports = map[string][]string{
	".":                           {"internal/builtinfunc", "internal/datafiles", "internal/datatype", "internal/drawstate", "internal/engine", "internal/engine/tree", "internal/grammar", "internal/invariant", "internal/jsonvalue", "internal/mistakes", "internal/racepick", "internal/runplan"},
	"cli":                         {"."},
	"cmd/fejkdata":                {"cli", "data"},
	"internal/avoid":              nil,
	"internal/builtinfunc":        {"internal/avoid", "internal/datatype", "internal/drawstate", "internal/grammar", "internal/invariant", "internal/proven"},
	"internal/datafiles":          {"internal/grammar", "internal/jsonvalue", "internal/mistakes"},
	"internal/datatype":           nil,
	"internal/drawstate":          nil,
	"internal/engine":             {"internal/datafiles", "internal/datatype", "internal/drawstate", "internal/engine/fence", "internal/engine/fence/names", "internal/engine/load", "internal/engine/pool", "internal/engine/render", "internal/engine/tree", "internal/grammar", "internal/invariant", "internal/jsonvalue", "internal/mistakes"},
	"internal/engine/fence":       {"internal/builtinfunc", "internal/datatype", "internal/engine/fence/names", "internal/engine/load", "internal/engine/pool", "internal/engine/tree", "internal/grammar", "internal/invariant", "internal/mistakes", "internal/proven"},
	"internal/engine/fence/names": {"internal/engine/load", "internal/engine/tree", "internal/grammar", "internal/invariant", "internal/mistakes"},
	"internal/engine/load":        {"internal/avoid", "internal/builtinfunc", "internal/datafiles", "internal/datatype", "internal/engine/tree", "internal/grammar", "internal/invariant", "internal/jsonvalue", "internal/mistakes", "internal/proven", "internal/rows"},
	"internal/engine/pool":        {"internal/avoid", "internal/builtinfunc", "internal/engine/load", "internal/engine/tree", "internal/grammar", "internal/invariant"},
	"internal/engine/render":      {"internal/avoid", "internal/drawstate", "internal/engine/tree", "internal/grammar", "internal/invariant"},
	"internal/engine/tree":        {"internal/avoid", "internal/builtinfunc", "internal/datafiles", "internal/datatype", "internal/grammar", "internal/invariant", "internal/rows"},
	"internal/fejktest":           nil,
	"internal/fewrows":            {"."},
	"internal/grammar":            nil,
	"internal/invariant":          nil,
	"internal/jsonvalue":          nil,
	"internal/mistakes":           nil,
	"internal/moduletest":         {".", "internal/datafiles", "internal/engine/tree", "internal/fejktest"},
	"internal/proven":             {"internal/datatype", "internal/grammar", "internal/invariant"},
	"internal/racepick":           nil,
	"internal/racepick/run":       {"internal/racepick"},
	"internal/rows":               {"internal/drawstate", "internal/grammar", "internal/invariant"},
	"internal/runplan":            {"internal/invariant"},
	"internal/shipped":            {"internal/datafiles", "internal/drawstate", "internal/engine", "internal/engine/load", "internal/engine/tree", "internal/invariant"},
	"internal/shipped/generate":   {"data", "internal/shipped"},
	// Åland is part of Finland, whose numbers and ids it uses.
	"data/sv_AX": {"data/fi_FI"},
}

var allowedTestImports = map[string][]string{
	".":                     {"internal/engine/fence", "internal/engine/load", "internal/engine/render", "internal/fejktest", "internal/shipped"},
	"cli":                   {"internal/grammar", "internal/invariant"},
	"data":                  {".", "internal/engine/tree", "internal/fejktest"},
	"data/kl_GL":            {"data/da_DK"},
	"data/sv_SE":            {"data/misc"},
	"internal/engine/fence": {"internal/jsonvalue"},
}

// What the tests of each module under data/ may import.
var allowedModuleTestImports = []string{".", "internal/fejktest", "internal/moduletest"}

func moduleNamedInGoMod(t *testing.T) string {
	t.Helper()
	mod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(mod), "\n") {
		if f := strings.Fields(line); len(f) > 1 && f[0] == "module" {
			return strings.Trim(f[1], `"`)
		}
	}
	t.Fatal("go.mod names no module")
	return ""
}

type moduleImport struct {
	dir, rel string
	testOnly bool
}

func (imp moduleImport) allowed() bool {
	may := allowedImports[imp.dir]
	if imp.testOnly {
		may = slices.Concat(may, allowedTestImports[imp.dir])
		if strings.HasPrefix(imp.dir, "data/") {
			may = append(may, allowedModuleTestImports...)
		}
	}
	return imp.rel == imp.dir || slices.Contains(may, imp.rel) || mayImportShippedData(imp.dir, imp.rel, imp.testOnly)
}

func moduleImports(t *testing.T) []moduleImport {
	t.Helper()
	module := moduleNamedInGoMod(t)
	var imports []moduleImport
	eachPackage(t, func(dir string, pkg *build.Package) {
		for _, imp := range slices.Concat(pkg.Imports, pkg.TestImports, pkg.XTestImports) {
			if imp != module && !strings.HasPrefix(imp, module+"/") {
				continue
			}
			rel := strings.TrimPrefix(strings.TrimPrefix(imp, module), "/")
			if rel == "" {
				rel = "."
			}
			if found := (moduleImport{dir, rel, !slices.Contains(pkg.Imports, imp)}); !slices.Contains(imports, found) {
				imports = append(imports, found)
			}
		}
	})
	if len(imports) == 0 {
		t.Fatalf("no package imports a package of module %s, which go.mod names", module)
	}
	return imports
}

// TestPackageImports holds each package in the module to the module packages it may import.
func TestPackageImports(t *testing.T) {
	for _, imp := range moduleImports(t) {
		t.Run(imp.dir+" imports "+imp.rel, func(t *testing.T) {
			if !imp.allowed() {
				t.Errorf("package %s imports %s, which its list does not allow", imp.dir, imp.rel)
			}
		})
	}
}

func TestEveryPackageIsListedWithTheModulePackagesItMayImport(t *testing.T) {
	eachPackage(t, func(dir string, _ *build.Package) {
		if _, listed := allowedImports[dir]; !listed && !isShippedData(dir) {
			t.Errorf("package %s is not listed: add the module packages it may import", dir)
		}
	})
}

func TestEveryListedPackageExists(t *testing.T) {
	seen := map[string]bool{}
	eachPackage(t, func(dir string, _ *build.Package) { seen[dir] = true })
	for dir := range allowedImports {
		t.Run(dir, func(t *testing.T) {
			if !seen[dir] {
				t.Errorf("listed package %s does not exist", dir)
			}
		})
	}
}

func TestEachModuleOfTheShippedDataProvesItselfInItsOwnFolder(t *testing.T) {
	moduletest := moduleNamedInGoMod(t) + "/internal/moduletest"
	eachPackage(t, func(dir string, pkg *build.Package) {
		if dir == "data" || !isShippedData(dir) {
			return
		}
		if !slices.Contains(pkg.XTestGoFiles, "module_test.go") || !slices.Contains(pkg.XTestImports, moduletest) {
			t.Errorf("%s has no module_test.go that proves the module with internal/moduletest, as data/da_DK/module_test.go does", dir)
		}
	})
}

func isShippedData(dir string) bool { return dir == "data" || strings.HasPrefix(dir, "data/") }

// mayImportShippedData reports whether dir may import rel, a package under data/. The data package
// imports them all, a locale data/<ll_CC> only data/geo/<CC> and the other locales of CC, and the
// root's tests any. misc and a geo package import none.
func mayImportShippedData(dir, rel string, testOnly bool) bool {
	switch {
	case !isShippedData(rel):
		return false
	case dir == "data":
		return true
	case dir == ".":
		return testOnly
	}
	_, country, isLocale := strings.Cut(strings.TrimPrefix(dir, "data/"), "_")
	if !isShippedData(dir) || !isLocale {
		return false
	}
	_, relCountry, relIsLocale := strings.Cut(strings.TrimPrefix(rel, "data/"), "_")
	return rel == "data/geo/"+country || relIsLocale && relCountry == country
}

// eachPackage calls fn with every Go package in the module and its slash-separated directory.
func eachPackage(t *testing.T, fn func(dir string, pkg *build.Package)) {
	t.Helper()
	err := filepath.WalkDir(".", func(dir string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		if dir != "." && (strings.HasPrefix(d.Name(), ".") || d.Name() == "testdata") {
			return filepath.SkipDir
		}
		pkg, err := build.ImportDir(dir, 0)
		var noGo *build.NoGoError
		if errors.As(err, &noGo) {
			return nil
		}
		if err != nil {
			return err
		}
		fn(filepath.ToSlash(dir), pkg)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
