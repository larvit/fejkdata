package engine

import (
	"encoding/json"
	"fmt"

	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/engine/fence"
	"github.com/larvit/fejkdata/internal/engine/load"
	"github.com/larvit/fejkdata/internal/engine/render"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
	"github.com/larvit/fejkdata/internal/jsonvalue"
	"github.com/larvit/fejkdata/internal/mistakes"
)

// InputValue reads an inline template as the value load.Compile takes: the JSON object, array, string
// or null it holds, the whitespace around it dropped, or else the input itself as a format string,
// a bare number or boolean among them.
func InputValue(input string) jsonvalue.Value {
	raw, err := jsonvalue.Decode([]byte(input))
	if err != nil {
		return jsonvalue.String(input)
	}
	switch raw.Any().(type) {
	case json.Number, bool:
		return jsonvalue.String(input)
	}
	return raw
}

// Template is an inline template whose load finished, ready to draw.
type Template struct{ n tree.Node }

// LoadTemplate compiles an inline template, a format string or a JSON value, loads the unloaded
// categories it reads, and runs it through the pipeline against root. A failed lazy load
// matches ErrLoad.
func LoadTemplate(root *tree.Folder, input, label string) (Template, error) {
	return loadValue(root, InputValue(input), mistakes.Place{Root: label})
}

func loadValue(root *tree.Folder, v jsonvalue.Value, at mistakes.Place) (Template, error) {
	l := tree.NewLoadFinds()
	n, err := load.Compile(v, l)
	if err != nil {
		return Template{}, err
	}
	if err := loadInline(root, n, l, at, nil); err != nil {
		return Template{}, noDataNote(root, err)
	}
	return Template{n}, nil
}

// Output is the formatter a run's template names, with its settings.
type Output = load.Output

// Run is an inline template loaded as the one a run writes: load.Run's fields, with Template loaded.
type Run struct {
	Template  Template
	Repeat    int
	Separator string
	Output    Output
	Reference string
}

// Dataset is the records one run writes together, as a template's "dataset" declares them.
type Dataset = load.Dataset

// SplitDataset reads input as a template that declares a dataset. declared is false, with no
// error, where it declares none.
func SplitDataset(input string) (d Dataset, declared bool, err error) {
	return load.SplitDataset(InputValue(input))
}

// DeclaresDataset reports whether input declares a dataset, and what of its shape SplitDataset refuses.
func DeclaresDataset(input string) (declared bool, err error) {
	return load.DeclaresDataset(InputValue(input))
}

// LoadRun loads an inline template as LoadTemplate does, but as the template a run writes: its
// top "repeat" is the run's row count, which MaxRepeat doesn't cap, and its "output" the formatter.
//
// It refuses a template that declares a "dataset": that one writes several records' rows, each to
// a writer of its own, which no single Run holds.
func LoadRun(root *tree.Folder, input, label string) (Run, error) {
	at := mistakes.Place{Root: label}
	_, declared, err := SplitDataset(input)
	if err != nil {
		return Run{}, loadError{at.Errorf(": %w", err)}
	}
	if declared {
		return Run{}, loadError{at.Errorf(` declares a "dataset", whose entries each write to a writer of their own; write it with WriteEach, or draw its records with FakeRowsEach`)}
	}
	split, err := load.SplitRun(InputValue(input))
	if err != nil {
		return Run{}, err
	}
	t, err := loadValue(root, split.Template, at)
	return Run{Template: t, Repeat: split.Repeat, Separator: split.Separator, Output: split.Output, Reference: split.Reference}, err
}

// Draw draws t once.
func (t Template) Draw(s *drawstate.State) string { return render.Once(s, t.n) }

// Record is the record t is.
func (t Template) Record() (Record, error) {
	record, err := recordOf(t.n)
	if err != nil {
		return Record{}, fmt.Errorf("an inline record %w", err)
	}
	return Record{template: record}, nil
}

func loadInline(root *tree.Folder, n tree.Node, l *tree.LoadFinds, at mistakes.Place, typedBy *fence.GoStruct) error {
	nodes := inlineNodes(n, at)
	if err := refuseFolderRefs(nodes); err != nil {
		return err
	}
	if err := loadReached(root, nil, tree.NewLoadFinds(), referenced(root, nil, nodes)); err != nil {
		return loadError{err}
	}
	return pipeline{
		nodes:   nodes,
		finds:   l,
		resolve: func() ([]load.TemplateSite, error) { return load.ResolveInlineTemplates(n, at, root.Children(), l) },
		typedBy: typedBy,
	}.run()
}

// refuseFolderRefs refuses each reference in nodes not written from the root, {/x}: an
// inline node sits in no folder.
func refuseFolderRefs(nodes fence.NodeSet) error {
	return nodes(func(at mistakes.Place, m tree.Node) error {
		t, ok := m.(*tree.Template)
		if !ok {
			return nil
		}
		for _, spelling := range load.RefSpellings(t.Tokens()) {
			sigil, rest, err := grammar.RefShape(spelling)
			if err != nil {
				return at.Errorf(": reference {%s}: %w", spelling, err)
			}
			if sigil != "/" {
				return at.Errorf(": reference {%s}: an inline template has no folder; write {/%s}", spelling, rest)
			}
		}
		return nil
	})
}
