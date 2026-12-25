package moduletest

import (
	"encoding/json"
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/larvit/fejkdata/internal/datafiles"
	"github.com/larvit/fejkdata/internal/fejktest"
)

var (
	placeholder   = regexp.MustCompile(`\{([^{}]*)\}`)
	notContaining = regexp.MustCompile(`^not containing '([^']*)'$`)
	// The category that person.json draws each name of a bound person from, by the reference a shape reads it with.
	namesOfAPerson = map[string]string{"p.first": ".first-name", "p.last": ".last-name"}
)

// EachValueOfACompanyName calls check with every value that a name shape can read from a category, in a
// subtest for each reference. It fails on a reference or a category that it can't read.
func (m Module) EachValueOfACompanyName(t *testing.T, check func(t *testing.T, reference, value string)) {
	t.Helper()
	references := m.companyNameReferences(t)
	if len(references) == 0 {
		t.Fatal("no name shape in company.json reads a category")
	}
	for reference := range references {
		t.Run(reference, func(t *testing.T) {
			for _, value := range m.valuesOf(t, reference) {
				check(t, reference, value)
			}
		})
	}
}

// companyNameReferences returns what the name shapes read, except numbers and the binding of a person, since a binding doesn't print anything.
func (m Module) companyNameReferences(t *testing.T) map[string]bool {
	t.Helper()
	references := map[string]bool{}
	for _, shapes := range ReadCompanyTemplate(t, m.FS).Shapes {
		for _, shape := range shapes {
			for _, read := range placeholder.FindAllStringSubmatch(shape.Format, -1) {
				if read[1] != ".person as p" && !strings.HasPrefix(read[1], "int(") {
					references[read[1]] = true
				}
			}
		}
	}
	return references
}

// valuesOf returns the values that a reference such as "/geo.DE.locality where not containing '('" can print.
func (m Module) valuesOf(t *testing.T, reference string) []string {
	t.Helper()
	path, where, filtered := strings.Cut(reference, " where ")
	if category, ok := namesOfAPerson[path]; ok {
		path = category
	}
	values := m.categoryValues(t, path)
	if filtered {
		for _, clause := range strings.Split(where, " and ") {
			values = valuesPassing(t, clause, values)
		}
	}
	if len(values) == 0 {
		t.Fatalf("{%s} reads no value", reference)
	}
	return values
}

func valuesPassing(t *testing.T, clause string, values []string) []string {
	t.Helper()
	refused := notContaining.FindStringSubmatch(clause)
	if refused == nil {
		t.Fatalf("this test can't read the where clause %q", clause)
	}
	var passing []string
	for _, value := range values {
		if !strings.Contains(value, refused[1]) {
			passing = append(passing, value)
		}
	}
	return passing
}

// categoryValues returns the values of a category that is a list of words, a table, or a format over hidden
// lists. A placeholder it can't fill stays in the value, so the value fails its check.
func (m Module) categoryValues(t *testing.T, path string) []string {
	t.Helper()
	fsys, file := m.categoryFile(t, path)
	if raw := ReadJSON[json.RawMessage](t, fsys, file+".json"); raw[0] == '[' {
		return ReadJSON[[]string](t, fsys, file+".json")
	}
	category := ReadJSON[struct {
		Format, Rows string
		Hidden       map[string][]string
	}](t, fsys, file+".json")
	if category.Rows == "" {
		return filledFromLists(category.Format, category.Hidden)
	}
	var values []string
	for _, row := range fejktest.TSVRows(t, fsys, category.Rows) {
		values = append(values, filledFromRow(category.Format, row))
	}
	return values
}

// categoryFile returns the module that holds a category, and the category's file there without its extension.
func (m Module) categoryFile(t *testing.T, path string) (fs.FS, string) {
	t.Helper()
	if strings.HasPrefix(path, ".") {
		path = "/" + m.Namespace + path
	}
	path = strings.TrimPrefix(path, "/")
	for _, fsys := range m.Modules() {
		manifest, err := datafiles.FS(fsys).Manifest()
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := manifest.Index[path]; ok {
			return fsys, strings.TrimPrefix(path, manifest.Namespace+".")
		}
	}
	t.Fatalf("no module holds the category %s", path)
	return nil, ""
}

func filledFromRow(format string, row map[string]string) string {
	for column, cell := range row {
		format = strings.ReplaceAll(format, "{"+column+"}", cell)
	}
	return format
}

// filledFromLists returns the format with each combination of the lists' words.
func filledFromLists(format string, lists map[string][]string) []string {
	values := []string{format}
	for name, words := range lists {
		var filled []string
		for _, value := range values {
			for _, word := range words {
				filled = append(filled, strings.ReplaceAll(value, "{"+name+"}", word))
			}
		}
		values = filled
	}
	return values
}
