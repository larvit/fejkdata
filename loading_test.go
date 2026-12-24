package fejkdata

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

// TestList pins the discoverable paths: every category, its dotted fields, and
// folder segments — descending transparently through single-variant choices.
func TestList(t *testing.T) {
	dir := writeData(t, map[string]string{
		"person":   `{"format":"{first} {last}","first":"A","last":"B"}`,
		"word":     `["x", "y"]`,
		"geo/city": `"Z"`,
		// A {/path} reference is a render edge, not an addressable field.
		"greeting": `{"format":"hej {/person.first} and {own}","own":"x"}`,
		// Only the fields every variant carries are addressable, so "extra" is not.
		"coin": `[{"format":"{code}","code":"A","name":"Aa"},{"format":"{code}","code":"B","name":"Bb","extra":"x"}]`,
	})
	got := newGenerator(t, dir, WithSeed(1)).listed(t)
	want := []string{"coin", "coin.code", "coin.name", "geo.city", "greeting", "greeting.own", "person", "person.first", "person.last", "word"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("List() = %v, want %v", got, want)
	}
}

func hiddenFieldData(t *testing.T) string {
	t.Helper()
	return writeData(t, map[string]string{
		"ip":    `{"format":"{v4}.{v4}","v4":{"format":"{o}.{o}","hidden":{"o":["1","2"]}}}`,
		"ver":   `{"format":"{n}.{n}","hidden":{"n":{"format":"{d}","d":["1","2"]}},"tag":"x"}`,
		"coin":  `[{"format":"{code}","hidden":{"code":"A"},"name":"Aa"},{"format":"{code}","hidden":{"code":"B"},"name":"Bb"}]`,
		"cheat": `{"format":"{/coin.code}"}`,
	})
}

// TestListLeavesOutHiddenFields pins that a "hidden" field is left out of the listing at any depth,
// with every path below it.
func TestListLeavesOutHiddenFields(t *testing.T) {
	got := newGenerator(t, hiddenFieldData(t), WithSeed(1)).listed(t)
	want := []string{"cheat", "coin", "coin.name", "ip", "ip.v4", "ver", "ver.tag"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("List() = %v, want %v", got, want)
	}
}

// TestHiddenFieldStaysReadableByItsPath pins that a read of a "hidden" field renders, directly and
// through a choice's variants.
func TestHiddenFieldStaysReadableByItsPath(t *testing.T) {
	f := newGenerator(t, hiddenFieldData(t), WithSeed(1))
	for _, p := range []string{"ip.v4.o", "ver.n", "ver.n.d", "coin.code"} {
		t.Run(p, func(t *testing.T) {
			if _, err := f.Fake(p); err != nil {
				t.Errorf("Fake(%q) = %v, but a hidden field stays readable by its path", p, err)
			}
		})
	}
	if got := fejktest.Fake(t, f, "cheat"); got != "A" && got != "B" {
		t.Errorf("Fake(cheat) = %q, want a read through a choice into its variants' hidden field", got)
	}
}

// writeData builds a temp data directory from a map of relative path (without
// ".json") -> file content, creating parent folders as needed. The directory's
// name carries no meaning anymore, so callers pick any layout they like —
// including nested folders, which become dot-path segments.
func writeData(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		p := filepath.Join(dir, name+".json")
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestNewLoadsAnyDirName(t *testing.T) {
	// No locale tag required: a directory named anything loads fine.
	dir := writeData(t, map[string]string{"greeting": `["hej", "hallå"]`})
	f := newGenerator(t, dir, WithSeed(1))
	if got := fejktest.Fake(t, f, "greeting"); got != "hej" && got != "hallå" {
		t.Fatalf("greeting = %q, want hej or hallå", got)
	}
}

// TestFoldersBecomeDotPaths checks the core of the new model: a subfolder is a
// namespace, so data/<loc>/person.json is reachable as "<loc>.person".
func TestFoldersBecomeDotPaths(t *testing.T) {
	dir := writeData(t, map[string]string{
		"sv_SE/greeting": `"hej"`,
		"en_US/greeting": `"hi"`,
	})
	f := newGenerator(t, dir, WithSeed(1))
	if got := fejktest.Fake(t, f, "sv_SE.greeting"); got != "hej" {
		t.Fatalf("sv_SE.greeting = %q, want hej", got)
	}
	if got := fejktest.Fake(t, f, "en_US.greeting"); got != "hi" {
		t.Fatalf("en_US.greeting = %q, want hi", got)
	}
}

// TestNestedFoldersAndJSON crosses both nesting kinds in one dot path: folders
// a/b/c, then deep JSON fields inside the file at the end of that path.
func TestNestedFoldersAndJSON(t *testing.T) {
	dir := writeData(t, map[string]string{
		"a/b/c/thing": `{"format":"{x}","x":{"format":"{y}","y":{"format":"{z}","z":"leaf"}}}`,
	})
	f := newGenerator(t, dir, WithSeed(1))
	// Folders a.b.c, file thing, then JSON fields x.y.z — one continuous path.
	if got := fejktest.Fake(t, f, "a.b.c.thing.x.y.z"); got != "leaf" {
		t.Fatalf("a.b.c.thing.x.y.z = %q, want leaf", got)
	}
	// Rendering the file resolves the same chain top-down.
	if got := fejktest.Fake(t, f, "a.b.c.thing"); got != "leaf" {
		t.Fatalf("a.b.c.thing = %q, want leaf", got)
	}
}

func TestRenderingAFolderErrors(t *testing.T) {
	dir := writeData(t, map[string]string{"sv_SE/greeting": `"hej"`})
	f := newGenerator(t, dir, WithSeed(1))
	if _, err := f.Fake("sv_SE"); err == nil {
		t.Fatal("Fake(folder) = nil error, want a not-a-value error")
	}
}

// TestMultiPathLastWins loads two dirs; on a name clash the later dir wins, and
// non-clashing entries from both are reachable (data combines).
func TestMultiPathLastWins(t *testing.T) {
	a := writeData(t, map[string]string{"greeting": `"from-a"`, "only-a": `"a"`})
	b := writeData(t, map[string]string{"greeting": `"from-b"`, "only-b": `"b"`})
	f := newGeneratorN(t, []string{a, b}, WithSeed(1))
	if got := fejktest.Fake(t, f, "greeting"); got != "from-b" {
		t.Fatalf("greeting = %q, want from-b (last loaded wins)", got)
	}
	if got := fejktest.Fake(t, f, "only-a"); got != "a" {
		t.Fatalf("only-a = %q, want a", got)
	}
	if got := fejktest.Fake(t, f, "only-b"); got != "b" {
		t.Fatalf("only-b = %q, want b", got)
	}
}

// TestMultiPathMergesFolders checks that clashing folders merge by their
// children rather than replacing wholesale: each dir adds a file to sv_SE, and
// a per-file clash inside still resolves last-wins.
func TestMultiPathMergesFolders(t *testing.T) {
	a := writeData(t, map[string]string{"sv_SE/person": `"from-a"`, "sv_SE/shared": `"a"`})
	b := writeData(t, map[string]string{"sv_SE/company": `"from-b"`, "sv_SE/shared": `"b"`})
	f := newGeneratorN(t, []string{a, b}, WithSeed(1))
	if got := fejktest.Fake(t, f, "sv_SE.person"); got != "from-a" {
		t.Fatalf("sv_SE.person = %q, want from-a (folder merged, not replaced)", got)
	}
	if got := fejktest.Fake(t, f, "sv_SE.company"); got != "from-b" {
		t.Fatalf("sv_SE.company = %q, want from-b", got)
	}
	if got := fejktest.Fake(t, f, "sv_SE.shared"); got != "b" {
		t.Fatalf("sv_SE.shared = %q, want b (last loaded wins)", got)
	}
}

// TestListedPathsAllRender is the contract between List and Fake over the shipped
// tree: everything List advertises renders, every time.
func TestListedPathsAllRender(t *testing.T) {
	t.Parallel()
	f := shippedGenerator(t, WithSeed(4))
	for _, p := range f.listed(t) {
		t.Run(p, func(t *testing.T) {
			fejktest.EachDraw(20, func() string {
				got, err := f.Fake(p)
				if err != nil {
					t.Fatalf("Fake(%q) = %v, but List() advertises it", p, err)
				}
				return got
			}, func(string) {})
		})
	}
}

func TestListAdvertisesTheSubFieldsTheDocsName(t *testing.T) {
	paths := shippedGenerator(t, WithSeed(4)).listed(t)
	for _, p := range []string{"misc.car.make", "misc.territory.alpha2", "misc.territory.numeric", "misc.currency.symbol", "misc.httpstatus.code", "misc.mimetype.ext"} {
		t.Run(p, func(t *testing.T) {
			if !slices.Contains(paths, p) {
				t.Errorf("List() omits %q, which the docs advertise and Fake renders", p)
			}
		})
	}
}

// TestHiddenEntriesAreSkipped keeps a data directory usable when it is also a
// checkout or an editor workspace: a dot-prefixed entry is not data, and a folder
// carrying no JSON never contributed a namespace, so neither may fail the load.
func TestHiddenEntriesAreSkipped(t *testing.T) {
	dir := writeData(t, map[string]string{
		"cat":              `"V"`,
		".git/HEAD":        `"ignored"`,
		".hidden":          `"ignored"`,
		"empty.folder/doc": `"ignored"`,
	})
	if err := os.Rename(filepath.Join(dir, "empty.folder", "doc.json"), filepath.Join(dir, "empty.folder", "doc.txt")); err != nil {
		t.Fatal(err)
	}
	f := newGenerator(t, dir, WithSeed(1))
	if got := fejktest.Fake(t, f, "cat"); got != "V" {
		t.Fatalf("cat = %q, want V", got)
	}
	notData := slices.DeleteFunc(slices.Clone(f.listed(t)), func(p string) bool {
		return !strings.HasPrefix(p, ".") && !strings.Contains(p, "empty.folder")
	})
	if len(notData) > 0 {
		t.Errorf("List() advertises %q, which is not data", notData)
	}
}

func TestRepeatProductAlongAPathIsCapped(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"nested": {"cat": `{"format":"{a}","repeat":2048,"a":{"format":"{b}","repeat":2048,"b":"x"}}`},
		"through a reference": {
			"a": `{"format":"{/b}","repeat":2048}`,
			"b": `{"format":"x","repeat":2048}`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := New(WithSeed(1), onTestDay, WithDataPath(writeData(t, files)))
			if err == nil || !strings.Contains(err.Error(), "repeat") || !strings.Contains(err.Error(), "1048576") {
				t.Errorf("%s: New = %v, want the repeat product rejected naming the maximum", name, err)
			}
		})
	}
}

func TestRepeatProductOf1024By1024AlongOnePathIsAccepted(t *testing.T) {
	if _, err := New(WithSeed(1), onTestDay, WithDataPath(writeData(t, map[string]string{
		"cat": `{"format":"{a}{c}","repeat":1024,"a":{"format":"{b}","repeat":1024,"b":"x"},"c":{"format":"y","repeat":1024}}`,
	}))); err != nil {
		t.Errorf("New = %v, want 1024 x 1024 along one path accepted", err)
	}
}

func TestNewRefusesAFileAsItsDataPath(t *testing.T) {
	file := filepath.Join(t.TempDir(), "xx_XX")
	if err := os.WriteFile(file, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := New(WithSeed(1), onTestDay, WithDataPath(file)); err == nil || !strings.Contains(err.Error(), "xx_XX: not a directory") {
		t.Errorf("New(file) = %v, want not-a-directory error", err)
	}
}

func TestNewRefusesInvalidJSONInACategoryFile(t *testing.T) {
	if _, err := New(WithSeed(1), onTestDay, WithDataPath(writeData(t, map[string]string{"broken": `{ not json`}))); err == nil {
		t.Error("New(invalid JSON) = nil error")
	}
}

func TestNewNamesAnOptionWithNoEffectAndANameNoPathCanReach(t *testing.T) {
	rejected := map[string]struct {
		files map[string]string
		want  string
	}{
		"non-numeric weight outside a choice": {
			map[string]string{"a": `{"format":"x","weight":"bad"}`},
			"takes a number, not a string",
		},
		"weight used as a field": {
			map[string]string{"a": `{"format":"{name} {weight}kg","name":"Anvil","weight":["7"]}`},
			`a field cannot be named "weight"`,
		},
		"an option name used as a token": {
			map[string]string{"a": `"{weight}"`},
			`"weight" is an option and can never be a field`,
		},
		"the old option name used as a token": {
			map[string]string{"a": `"{let}"`},
			`"let" was the option now named hidden and can never be a field`,
		},
		"category name with a dot": {
			map[string]string{"a.b": `"1"`},
			`category "a.b" contains "."`,
		},
		"folder name with a dot": {
			map[string]string{"a.b/cat": `"1"`},
			`/a.b: folder "a.b" contains "."`,
		},
		// The token grammar reserves three more characters. A name carrying one
		// still resolves by dot path, but no format can name it, so it is rejected
		// where it is authored rather than at the token that cannot reach it.
		"field name with a pipe": {
			map[string]string{"a": `{"format":"{x}","x":"1","b|c":"2"}`},
			`field "b|c" contains "|"`,
		},
		"field name with a paren": {
			map[string]string{"a": `{"format":"{x}","x":"1","b(c":"2"}`},
			`field "b(c" contains "("`,
		},
		"field name with a closing brace": {
			map[string]string{"a": `{"format":"{x}","x":"1","b}c":"2"}`},
			`field "b}c" contains "}"`,
		},
		"category name with a pipe": {
			map[string]string{"a|b": `"1"`},
			`category "a|b" contains "|"`,
		},
		"field name with a bracket": {
			map[string]string{"a": `{"format":"{x}","x":"1","b[c":"2"}`},
			`field "b[c" contains "["`,
		},
		"category name with a bracket": {
			map[string]string{"[abc]": `"1"`},
			`category "[abc]" contains "["`,
		},
		"field name with a quote": {
			map[string]string{"a": `{"format":"{x}","x":"1","b\"c":"2"}`},
			`field "b\"c" contains "\""`,
		},
		// An empty name is not a path segment, so List never offered it — while a
		// bare {}, a trailing dot in Fake("a.") and a {/a.} reference all reached
		// it. The engine accepted spellings it would never advertise.
		"empty field name": {
			map[string]string{"a": `{"format":"[{}]","":"VALUE"}`},
			`field "" is empty`,
		},
		"folder name with a paren": {
			map[string]string{"a(b/cat": `"1"`},
			`folder "a(b" contains "("`,
		},
		"field name a struct tag reserves": {
			map[string]string{"a": `{"format":"{x}","x":"1","-":"2"}`},
			`field "-" is reserved`,
		},
		"repeated arm with no path": {
			map[string]string{"a": `"{/|/}"`},
			"reference has no path",
		},
		// No field can be named "", so the token is told that rather than sent to
		// name one — the fix "no field" points at is itself a load error.
		"repeated empty arm": {
			map[string]string{"a": `"{|}"`},
			"a name is never empty",
		},
		"bare empty token": {
			map[string]string{"a": `{"format":"[{}]","x":"1"}`},
			"a name is never empty",
		},
	}
	for name, c := range rejected {
		t.Run(name, func(t *testing.T) {
			_, err := New(WithSeed(1), onTestDay, WithDataPath(writeData(t, c.files)))
			if err == nil {
				t.Errorf("%s: New = nil error, want it rejected at load", name)
				return
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("%s: New = %v, want it to mention %q", name, err, c.want)
			}
		})
	}
}

func TestNewAcceptsANameThatOnlyResemblesAnOptionOrRepeatsAnArm(t *testing.T) {
	accepted := map[string]struct {
		files map[string]string
		path  string
		want  string
	}{
		"option name as a field":     {map[string]string{"a": `{"format":"{name} {Weight}kg","name":"Anvil","Weight":"7"}`}, "a", "Anvil 7kg"},
		"format spelling as a field": {map[string]string{"a": `{"format":"{Format}","Format":"PDF"}`}, "a", "PDF"},
		"hyphenated field":           {map[string]string{"a": `{"format":"{x-y}","x-y":"1"}`}, "a.x-y", "1"},
		"category named Format":      {map[string]string{"Format": `"1"`}, "Format", "1"},
		"folder named Repeat":        {map[string]string{"Repeat/cat": `"1"`}, "Repeat.cat", "1"},
		"field with a closing paren": {map[string]string{"a": `{"format":"{b)c}","b)c":"2"}`}, "a", "2"},
		"repeat without a separator": {map[string]string{"a": `{"format":"{x}","repeat":3,"x":"1"}`}, "a", "111"},
		"one name in two tokens":     {map[string]string{"a": `{"format":"{x}{x}","x":"1"}`}, "a", "11"},
		"repeated alternation arm":   {map[string]string{"a": `{"format":"{x|x}","x":"1"}`}, "a", "1"},
		"repeated path arm":          {map[string]string{"a": `{"format":"{p.v|p.v}","p":{"format":"{v}","v":"1"}}`}, "a", "1"},
		"repeated reference arm":     {map[string]string{"a": `"x"`, "b": `"{/a|/a}"`}, "b", "x"},
	}
	for name, c := range accepted {
		t.Run(name, func(t *testing.T) {
			f, err := New(WithSeed(1), onTestDay, WithDataPath(writeData(t, c.files)))
			if err != nil {
				t.Errorf("%s: New = %v, want it accepted", name, err)
				return
			}
			if got, err := f.Fake(c.path); err != nil || got != c.want {
				t.Errorf("%s: Fake(%q) = %q, %v, want %q", name, c.path, got, err, c.want)
			}
		})
	}
}

func TestCategoryRootShapes(t *testing.T) {
	dir := writeData(t, map[string]string{
		"obj": `"{digits(2)}"`, // object root
		"lit": `"hello"`,       // bare-string root
	})
	f := newGenerator(t, dir, WithSeed(1))
	if got := fejktest.Fake(t, f, "obj"); !regexp.MustCompile(`^\d\d$`).MatchString(got) {
		t.Errorf("object-root category = %q, want two digits", got)
	}
	if got := fejktest.Fake(t, f, "lit"); got != "hello" {
		t.Errorf("string-root category = %q, want hello", got)
	}
}

func numberedNames(n int) []string {
	names := make([]string, n)
	for i := range names {
		names[i] = fmt.Sprintf("name-%04d", i)
	}
	return names
}

func TestLongStringList(t *testing.T) {
	const n = 2000
	names := numberedNames(n)
	list, err := json.Marshal(names)
	if err != nil {
		t.Fatal(err)
	}
	f := newGenerator(t, writeData(t, map[string]string{"name": string(list)}), WithSeed(1))

	seen := map[string]bool{}
	fejktest.EachDraw(20000, func() string { return fejktest.Fake(t, f, "name") }, func(v string) {
		if _, valid := slices.BinarySearch(names, v); !valid {
			t.Fatalf("got %q, not in the list", v)
		}
		seen[v] = true
	})
	if len(seen) < n*8/10 {
		t.Fatalf("only %d/%d distinct values seen; selection looks skewed", len(seen), n)
	}
}
