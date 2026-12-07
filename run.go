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
// FakeRun loads the data once. A category that reads a template's rows loads when a template first
// reaches it, so FakeRun doesn't check one that no template of the run reaches.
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
	data, err := engine.Compile(c.sources)
	if err != nil {
		return fmt.Errorf("fejkdata: %w", err)
	}
	compiled, unloaded := data.References()
	plan, err := runplan.New(planned(emits), categories(compiled), unloaded)
	if err != nil {
		return runError{fmt.Errorf("fejkdata: %w", err)}
	}
	root, err := data.LoadHolding(plan.ReadsRows)
	if err != nil {
		return fmt.Errorf("fejkdata: %w", err)
	}
	return (&runOf{plan: plan, c: c, g: Generator{root: root}}).fake(write)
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

// runOf is a planned run, the config it draws with, and the one generator that holds its data.
// The data is loaded once, save each category that reads a template's rows: that one loads on the
// first render reaching it, by when dryLoad has added the rows it reads. A category that reads rows
// and that no template reaches never loads.
type runOf struct {
	plan runplan.Plan
	c    config
	g    Generator
}

// fake writes each template in turn, after dryLoad.
func (r *runOf) fake(write func(e Emit, fake func() (*Record, error)) error) error {
	if err := r.dryLoad(); err != nil {
		return err
	}
	for _, planned := range r.plan.Emits {
		e := Emit(planned)
		r.start(e.Template)
		if err := write(e, func() (*Record, error) { return r.g.FakeRecord(e.Template) }); err != nil {
			return err
		}
	}
	return nil
}

// start makes the generator draw template's records from their first. A template draws from the
// seed and its own name, so dryLoad's records of it are the ones write gets.
func (r *runOf) start(template string) {
	r.g.drawState = drawstate.New(runplan.Seed(r.c.seed, template), r.c.today)
}

// dryLoad renders the rows of each template a child reads, and one record of any other, so data
// that fails to load fails before the first record is written. It adds those rows to the data, as
// the table their children read.
func (r *runOf) dryLoad() error {
	for _, planned := range r.plan.Emits {
		e := Emit(planned)
		r.start(e.Template)
		if !r.plan.IsRead(e.Template) {
			if _, err := r.g.FakeRecord(e.Template); err != nil {
				return err
			}
			continue
		}
		tsv, err := rowsOf(&r.g, e)
		if err != nil {
			return err
		}
		if err := engine.Add(&r.g.root, datafiles.Files(runplan.Table(e.Template, tsv))); err != nil {
			return fmt.Errorf("fejkdata: %w", err)
		}
	}
	return nil
}

// rowsOf renders e's Count records from g, as the TSV of the rows a child reads, under their
// header. A table can't be empty, so at count 0 rowsOf renders one record.
func rowsOf(g *Generator, e Emit) (string, error) {
	var tsv strings.Builder
	for i := 0; i < max(e.Count, 1); i++ {
		record, err := g.FakeRecord(e.Template)
		if err != nil {
			return "", err
		}
		if i == 0 {
			tsv.WriteString(record.TSVHeader() + "\n")
		}
		line := record.TSVLine()
		if line == "" {
			return "", fmt.Errorf("fejkdata: %s: record %d holds one column, empty or null, which no child can read as a row; give %s a second column", e.Template, i+1, e.Template)
		}
		tsv.WriteString(line + "\n")
	}
	return tsv.String(), nil
}
