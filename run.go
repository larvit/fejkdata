package fejkdata

import (
	"errors"
	"fmt"
	"strings"

	"github.com/larvit/fejkdata/internal/datafiles"
	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/engine"
	"github.com/larvit/fejkdata/internal/runplan"
)

// Emit is one template of a run. A run's template is a category that holds a record, named by its
// path in Template, unlike the inline template [NewTemplate] compiles. Count is how many records
// of it the run writes.
type Emit struct {
	Template string
	Count    int
}

// ErrRun marks a run that [FakeRun] refuses before it loads the data: its emits, or what its
// templates read of each other, can't make a run. FakeRun's doc lists each case.
var ErrRun = errors.New("fejkdata: the run's templates cannot be written")

type runError struct{ error }

func (e runError) Unwrap() error      { return e.error }
func (runError) Is(target error) bool { return target == ErrRun }

// FakeRun writes several linked templates in one run. A template is a category, rendered as
// [Generator.FakeRecord] renders it. It reads the rows another template of the run wrote through
// {/run.<template>}, a table of that template's columns whose format is its first column:
// {/run.customers as c} keeps one customer, and {c.id} and {c.name} read that row. The template
// read is the parent, and the one reading it the child.
//
// FakeRun calls write once per emit, and each call of fake renders that template's next record.
// A child reads its parent's first Count records, the ones fake returns. FakeRun renders them once
// before the first write as well. The emits come in the order given, save that a parent moves ahead
// of its first child. opts are those of [New]. A template draws from the seed and its own name, so
// its records stay the same whatever else the run names, and a {seq()} counts within one template.
//
// FakeRun returns an error before the first write in each of these cases. The error matches [ErrRun]
// where:
//   - emits is empty, or an emit names no category, a category twice or a count below 0;
//   - a template reads the rows of a template the run doesn't name;
//   - a template draws afresh from another template the run writes, as {/customers} does;
//     {/run.customers} reads the rows written instead;
//   - a template with a count above 0 reads the rows of one with count 0;
//   - a template reads its own rows, or two templates read each other's;
//   - the data holds a root entry named run.
//
// The error matches [ErrLoad] where the data fails to load, as it does where a child reads a column
// its parent lacks, and it is the error of [New] where opts are refused. After that, FakeRun returns
// the first error write returns, as it is.
func FakeRun(emits []Emit, write func(e Emit, fake func() (*Record, error)) error, opts ...Option) error {
	c, err := configOf(opts)
	if err != nil {
		return err
	}
	compiled, unloaded, err := engine.References(c.sources)
	if err != nil {
		return fmt.Errorf("fejkdata: %w", err)
	}
	plan, err := runplan.New(planned(emits), categories(compiled), unloaded)
	if err != nil {
		return runError{fmt.Errorf("fejkdata: %w", err)}
	}
	return runOf{plan, c}.fake(write)
}

func planned(emits []Emit) []runplan.Emit {
	out := make([]runplan.Emit, len(emits))
	for i, e := range emits {
		out[i] = runplan.Emit(e)
	}
	return out
}

func categories(compiled []engine.CategoryReads) []runplan.Category {
	out := make([]runplan.Category, len(compiled))
	for i, c := range compiled {
		out[i] = runplan.Category(c)
	}
	return out
}

// runOf is a planned run and the config it loads and draws with.
type runOf struct {
	plan runplan.Plan
	c    config
}

// fake writes each template in turn, loading the data for it over the tables dryLoad returns.
func (r runOf) fake(write func(e Emit, fake func() (*Record, error)) error) error {
	tables, err := r.dryLoad()
	if err != nil {
		return err
	}
	for _, planned := range r.plan.Emits {
		e := Emit(planned)
		g, err := r.generator(e.Template, tables)
		if err != nil {
			return err
		}
		if err := write(e, func() (*Record, error) { return g.FakeRecord(e.Template) }); err != nil {
			return err
		}
	}
	return nil
}

// dryLoad loads each template in turn and renders the rows of each one a child reads, and one record
// of any other, so data that fails to load fails before the first record is written. It returns those rows as tables, by template.
func (r runOf) dryLoad() (map[string]string, error) {
	tables := map[string]string{}
	for _, planned := range r.plan.Emits {
		e := Emit(planned)
		g, err := r.generator(e.Template, tables)
		if err != nil {
			return nil, err
		}
		if !r.plan.IsRead(e.Template) {
			if _, err := g.FakeRecord(e.Template); err != nil {
				return nil, err
			}
			continue
		}
		if err := keepInto(tables, g, e); err != nil {
			return nil, err
		}
	}
	return tables, nil
}

// generator loads the data for rendering template: the caller's sources, then the files the plan
// adds for it.
func (r runOf) generator(template string, tables map[string]string) (*Generator, error) {
	sources := r.c.sources[:len(r.c.sources):len(r.c.sources)]
	root, err := engine.Load(append(sources, datafiles.Files(r.plan.Files(template, tables))))
	if err != nil {
		return nil, fmt.Errorf("fejkdata: %w", err)
	}
	return &Generator{drawState: drawstate.New(runplan.Seed(r.c.seed, template), r.c.today), root: root}, nil
}

// keepInto renders e's Count records from g and puts them into tables as the rows a child reads. A
// template draws from the seed and its own name, so they are the records write gets. A table can't
// be empty, so at count 0 keepInto renders one record.
func keepInto(tables map[string]string, g *Generator, e Emit) error {
	var tsv strings.Builder
	for i := 0; i < max(e.Count, 1); i++ {
		record, err := g.FakeRecord(e.Template)
		if err != nil {
			return err
		}
		if i == 0 {
			tsv.WriteString(record.TSVHeader() + "\n")
		}
		line := record.TSVLine()
		if line == "" {
			return fmt.Errorf("fejkdata: %s: record %d holds one column, empty or null, which no child can read as a row; give %s a second column", e.Template, i+1, e.Template)
		}
		tsv.WriteString(line + "\n")
	}
	tables[e.Template] = tsv.String()
	return nil
}
