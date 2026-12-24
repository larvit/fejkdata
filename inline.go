package fejkdata

import (
	"fmt"

	"github.com/larvit/fejkdata/internal/engine"
	"github.com/larvit/fejkdata/internal/grammar"
	"github.com/larvit/fejkdata/internal/invariant"
)

// Template is an inline template compiled, referenced and validated against a
// generator's loaded data once, ready to render many times with [Template.Fake].
// It is safe for concurrent use: Fake serializes on its generator's lock, so a
// sequence is reproducible only when one goroutine makes every draw from a generator
// and its templates.
type Template struct {
	g        *Generator
	template engine.Template
}

// Fake renders the template once; each call draws anew. Its error matches [ErrInternal]
// where the library broke one of its own invariants, and is nil otherwise.
func (t *Template) Fake() (string, error) {
	t.g.mu.Lock()
	defer t.g.mu.Unlock()
	return invariant.Return(func() (string, error) { return t.template.Draw(t.g.drawState), nil })
}

// NewTemplate compiles an inline template — a format string or a JSON value — and
// resolves its references against the loaded tree, so repeated renders pay the
// compile and validation once. It shares [New]'s guarantees: a bad template errors
// here, and rendering fails only where the library broke one of its own invariants.
//
// The list it returns holds a warning for each unique column of the template's own that joins
// several drawn parts, as [Generator.Write] says. A template that is one reference gets none.
func (f *Generator) NewTemplate(input string) (t *Template, warnings []string, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	err = invariant.Catch(func() (err error) {
		t, warnings, err = f.newTemplate(input)
		return err
	})
	return t, warnings, err
}

func (f *Generator) newTemplate(input string) (*Template, []string, error) {
	template, err := engine.LoadTemplate(&f.root, input, "template")
	if err != nil {
		return nil, nil, fmt.Errorf("fejkdata: %w", err)
	}
	t := &Template{g: f, template: template}
	record, err := template.Record()
	if err != nil {
		// A template that is no record still prints as text. NewRecordTemplate returns this error.
		return t, nil, nil
	}
	return t, newUniqueRows(record, 0, "").countedWarnings(), nil
}

// FakeTemplate compiles and renders an inline template in one call. It is
// [NewTemplate] then [Template.Fake]; to render the same template many times, hold
// the *Template and call its Fake. It returns NewTemplate's warnings.
func (f *Generator) FakeTemplate(input string) (string, []string, error) {
	t, warnings, err := f.NewTemplate(input)
	if err != nil {
		return "", nil, err
	}
	text, err := t.Fake()
	return text, warnings, err
}

// IsTemplate reports whether arg is an inline template rather than a path, by its shape: an
// arg holding a {, or a valid JSON array or string, is a template, and anything else is a
// path. A path errors where it holds a } or a quote, starts with [, or is no valid path. A path
// may start with /, as a reference does, and every call taking a path drops it.
func IsTemplate(arg string) (bool, error) {
	inline, err := grammar.IsTemplate(arg)
	if err != nil {
		return false, fmt.Errorf("fejkdata: %w", err)
	}
	return inline, nil
}

// IsLonePath reports whether body, the text after a reference's /, is one path and nothing
// else, so {/body} is a lone reference. "users" and "a.b" are; "/users" (body takes no
// leading /), "a." (an empty segment), "x as p", "x(1)", "a|b" and "w where length 5" are not.
func IsLonePath(body string) bool {
	return grammar.IsLonePath(body)
}

// PathName is the final name in path, its selectors and ".." left out: "currency" for
// "misc.currency[US Dollar]". Like every call taking a path, it drops one leading /. It is ""
// when path is not one path, as IsLonePath says.
func PathName(path string) string {
	path, err := grammar.CallerPath(path)
	if err != nil || !grammar.IsLonePath(path) {
		return ""
	}
	segs, err := grammar.SplitPath(path)
	if err != nil {
		return ""
	}
	if names := grammar.IdentifierSegments(segs); len(names) > 0 {
		return names[len(names)-1]
	}
	return ""
}
