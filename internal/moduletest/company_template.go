package moduletest

import (
	"encoding/json"
	"io/fs"
	"strings"
	"testing"
)

// CompanyTemplate is a company.json that picks a legal form by weight from registered, where each form
// has name shapes of its own. en_US and nn_NO write theirs another way.
type CompanyTemplate struct {
	Format, Legal string
	Registered    []RegisteredForm
	// The name shapes of each form, by the form's path under company.
	Shapes map[string][]NameShape
}

type RegisteredForm struct {
	Format, Legal string
	Weight        float64
}

// NameShape is one item of a form's name, such as "{.company-coined} {.company-word}".
type NameShape struct {
	Format string
	Weight float64
}

func (s *NameShape) UnmarshalJSON(b []byte) error {
	if b[0] == '"' {
		s.Weight = 1
		return json.Unmarshal(b, &s.Format)
	}
	type object NameShape
	return json.Unmarshal(b, (*object)(s))
}

func ReadCompanyTemplate(t *testing.T, fsys fs.FS) CompanyTemplate {
	t.Helper()
	company := ReadJSON[CompanyTemplate](t, fsys, "company.json")
	company.Shapes = map[string][]NameShape{}
	for path, raw := range ReadJSON[map[string]json.RawMessage](t, fsys, "company.json") {
		if raw[0] != '{' {
			continue
		}
		var form struct{ Name json.RawMessage }
		if err := json.Unmarshal(raw, &form); err != nil {
			t.Fatalf("company.json %s: %v", path, err)
		}
		company.Shapes[path] = nameShapes(t, path, form.Name)
	}
	return company
}

// nameShapes reads a form's name, which is a list of shapes or one shape alone.
func nameShapes(t *testing.T, path string, name json.RawMessage) []NameShape {
	t.Helper()
	list := string(name)
	if !strings.HasPrefix(list, "[") {
		list = "[" + list + "]"
	}
	var shapes []NameShape
	if err := json.Unmarshal([]byte(list), &shapes); err != nil {
		t.Fatalf("company.json %s.name: %v", path, err)
	}
	return shapes
}

// AssertPicksItsFormOnce holds a company and its legal to one pick of its registered forms.
func (c CompanyTemplate) AssertPicksItsFormOnce(t *testing.T) {
	t.Helper()
	if c.Format != "{registered as r}{r}" || c.Legal != "{r.legal}" {
		t.Errorf("company.json has format %q and legal %q, want both to read one pick of registered", c.Format, c.Legal)
	}
}
