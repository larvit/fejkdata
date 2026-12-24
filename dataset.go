package fejkdata

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/larvit/fejkdata/internal/datafiles"
	"github.com/larvit/fejkdata/internal/engine"
	"github.com/larvit/fejkdata/internal/invariant"
	"github.com/larvit/fejkdata/internal/jsonvalue"
	"github.com/larvit/fejkdata/internal/mistakes"
	"github.com/larvit/fejkdata/internal/runplan"
)

// WriteEach writes the records of each entry of template's "dataset", a template whose top holds
// only "dataset" and "output":
//
//	{ "output": "csv", "dataset": {
//	    "customers": { "repeat": 100, "columns": { "id": "{seq()}", "name": "{/sv_SE.person.name}" } },
//	    "orders":    { "repeat": 5, "per": "customers", "columns": { "customer_id": "{/dataset.customers as c}{c.id}" } } } }
//
// An entry is a record's template, written inline or as one reference to a category, such as
// {"format":"{/customers}"}. Its key is its name: the name open gets, the name another entry reads
// its rows by at /dataset.<name>, and the table a format names where the entry's own "output" names
// none, by the key's last segment. Its "repeat" is its records, 1 where it holds none. Its
// "per" names another entry, and its "repeat" then counts records for each record of that entry.
// An entry's "output" names
// the dataset's formatter and sets its settings for that entry alone.
//
// WriteEach calls open once per entry, just before that entry's first record, and writes the
// entry's records to the writer it returns, under the header the format writes. It doesn't close
// that writer. The entries come in the order written, save that an entry moves ahead of the first
// one reading its rows. What an entry reads of another's rows, how it picks among them, and what a
// "per" and a "weight" change, are as [FakeRun] says of an emit: an entry is the emit of that
// name, count and Per, and writes the records FakeRun's fake returns.
//
// An entry draws from the generator's seed and its own name, never from the generator's next
// draw: every call writes the same records, and a call moves no other call's values. WriteEach
// loads the data anew for its run, from the options [New] got, so the generator's own data holds
// no row of a dataset afterwards. That costs a load per call, and keeps a dataset's rows out of a
// generator that concurrent calls share.
//
// WriteEach returns an error before the first open, which matches:
//   - [ErrRun] where template declares no dataset, where the dataset or an entry is malformed, and
//     in each case FakeRun lists;
//   - [ErrNoColumns] where an entry is no record;
//   - [ErrLoad] where the data fails to load.
//
// A mistake in an entry written inline is the template's, as [Generator.Write] has it, and
// matches no ErrLoad. WriteEach reports the mistake of each such entry at once, save an entry that
// needs the rows of a mistaken one. After that WriteEach returns the first error of open or of a write, as it
// is.
//
// The list holds the warnings Write returns, for each entry in the order written, each naming its entry.
func (f *Generator) WriteEach(template string, open func(name string) (io.Writer, error)) ([]string, error) {
	d, err := splitDataset(template, "WriteEach has no entry to write; Write writes a template without one")
	if err != nil {
		return nil, err
	}
	formats, err := formatsOf(d)
	if err != nil {
		return nil, runError{err}
	}
	return f.eachEntry(d, func(e runplan.Entry, fake func() (*Record, error)) error {
		w, err := open(e.Name)
		if err != nil {
			return err
		}
		return writeRun(NewRecordWriter(w, formats[e.Name]), fake, e.Count)
	})
}

// A bench of four readers seated as the README's Go audience all ranked the name FakeRowsEach
// first, over FakeDataset, FakeEach and EachRows: it is to FakeRows what WriteEach is to Write.
// Valid while those names stay, and no later bench of that audience ranks another first.

// FakeRowsEach draws the records of each entry of template's "dataset": those [Generator.WriteEach]
// writes, entry by entry in the same order. It calls each once per entry. name is the entry's name.
// rows is how many records the entry holds in all, such as 500 for a "repeat" of 5 per row of an
// entry of 100. fake returns the entry's next record. It goes on past rows, save in an entry with
// a "per" and at least one row, where it then fails. An entry of 0 rows still gives a record, whose
// columns a writer's header needs. The template needs no "output", and one it names changes no
// record.
//
// FakeRowsEach returns the errors WriteEach does before its first open, save one for the
// "output" that WriteEach needs. After that it returns the first error each returns, as it is.
// The list holds WriteEach's warnings.
func (f *Generator) FakeRowsEach(template string, each func(name string, rows int, fake func() (*Record, error)) error) ([]string, error) {
	d, err := splitDataset(template, "FakeRowsEach has no entry to draw; FakeRows draws the records of a template without one")
	if err != nil {
		return nil, err
	}
	return f.eachEntry(d, func(e runplan.Entry, fake func() (*Record, error)) error {
		return each(e.Name, e.Count, fake)
	})
}

// A bench of three readers seated as the README's Go audience all ranked the name DeclaresDataset
// first, over HasDataset, IsDataset and DatasetTemplate. Valid while no later bench of that
// audience ranks another first.

// DeclaresDataset reports whether template declares a "dataset". [Generator.Write] refuses such a
// template, and [Generator.WriteEach] and [Generator.FakeRowsEach] are the calls for one. err,
// which matches [ErrRun], is what those two refuse about its shape: a "dataset" that is no object,
// a key beside it other than "output", or an object anywhere in the template that writes a key
// twice. Beyond a key written twice, it doesn't check the entries. Nor does it check that the
// template names the "output" that WriteEach needs.
func DeclaresDataset(template string) (declared bool, err error) {
	if declared, err = engine.DeclaresDataset(template); err != nil {
		return declared, runError{fmt.Errorf("fejkdata: %w", err)}
	}
	return declared, nil
}

// splitDataset is the dataset template declares. instead says what the caller lacks where it
// declares none, and which call takes such a template.
func splitDataset(template, instead string) (engine.Dataset, error) {
	d, declared, err := engine.SplitDataset(template)
	switch {
	case err != nil:
		return d, runError{fmt.Errorf("fejkdata: %w", err)}
	case !declared:
		return d, runError{fmt.Errorf(`fejkdata: the template declares no "dataset", so %s`, instead)}
	}
	return d, nil
}

// eachEntry loads the run of d's entries, calls each once per entry, parents first, and returns
// the load's warnings.
func (f *Generator) eachEntry(d engine.Dataset, each func(e runplan.Entry, fake func() (*Record, error)) error) (warnings []string, err error) {
	err = invariant.Catch(func() error {
		entries, inline := entriesOf(d)
		r, err := newRun(f.c, entries, inline)
		if r != nil {
			warnings = r.warnings
		}
		if err != nil {
			return err
		}
		return r.each(func(e runplan.Entry, records *runRecords) error { return each(e, records.next) })
	})
	return warnings, err
}

// entryError is a mistake in an entry written inline: the template's, so it matches no ErrLoad. Its
// text spells the place of each such entry, and of a folder of them, dataset.<name>, as a template's
// reference does.
type entryError struct {
	error
	inline map[string]string // the run's entries written inline, by category
}

func (e entryError) Error() string {
	return mistakes.Spell(e.error, func(at mistakes.Place) string {
		if !e.holds(at.Root) {
			return at.String()
		}
		return "dataset" + strings.TrimPrefix(at.Root, runplan.EntryRoot) + at.Within
	})
}

// holds reports whether category is an entry written inline or a folder of one, as auth is of auth.users.
func (e entryError) holds(category string) bool {
	for entry := range e.inline {
		if entry == category || strings.HasPrefix(entry, category+".") {
			return true
		}
	}
	return false
}

func (e entryError) Is(target error) bool { return target != ErrLoad && errors.Is(e.error, target) }

// entryMistakes is the mistakes of several entries written inline, as one error under one
// "fejkdata: " prefix.
type entryMistakes []error

func (m entryMistakes) asError() error {
	switch len(m) {
	case 0:
		return nil
	case 1:
		return m[0]
	}
	return m
}

func (m entryMistakes) Error() string {
	lines := make([]string, len(m))
	for i, mistake := range m {
		lines[i] = strings.TrimPrefix(mistake.Error(), "fejkdata: ")
	}
	return "fejkdata: " + strings.Join(lines, "\n")
}

func (m entryMistakes) Unwrap() []error { return m }

// entryMistake is err, the error of e's dry load, as e's mistake. inline is the run's entries
// written inline, by category. Where the entry has no columns, the error names the entry by its
// key, and tells one with no field to give it "columns". The engine's own error would name a
// one-column record that reads the entry's rows, which the template never wrote.
func entryMistake(e runplan.Entry, inline map[string]string, err error) error {
	var none engine.NoColumnsError
	if !errors.As(err, &none) {
		return entryError{err, inline}
	}
	fix := ""
	if none.Reason == engine.ErrNoColumns {
		fix = fmt.Sprintf(`; give it "columns", as in {%q:{"columns":{"id":"{seq()}"}}}`, e.Name)
	}
	return entryError{fmt.Errorf("fejkdata: dataset's %q %w%s", e.Name, none.Reason, fix), inline}
}

// entryFiles is the source that holds inline, the template of each entry written inline by its
// category.
func entryFiles(inline map[string]string) datafiles.Source {
	files := map[string]string{}
	for category, template := range inline {
		files[strings.ReplaceAll(category, ".", "/")+".json"] = template
	}
	return datafiles.Files(files)
}

// entriesOf is the run of d's entries, and the template of each entry written inline, by its
// category. An entry that is one reference renders the category it names, so it is the emit
// FakeRun takes for that category. An entry written inline becomes a category of its own under
// runplan.EntryRoot, which the run merges after the generator's data.
func entriesOf(d engine.Dataset) (entries []runplan.Entry, inline map[string]string) {
	inline = map[string]string{}
	for _, entry := range d.Entries {
		category := entry.Reference
		if category == "" {
			category = runplan.EntryRoot + "." + entry.Name
			inline[category] = jsonvalue.Compact(entry.Template.Any())
		}
		entries = append(entries, runplan.Entry{Name: entry.Name, Category: category, Count: entry.Repeat, Per: entry.Per})
	}
	return entries, inline
}

// formatsOf is the record format of each of d's entries, by the entry's name.
func formatsOf(d engine.Dataset) (map[string]RecordFormat, error) {
	if err := d.CheckWrites(); err != nil {
		return nil, fmt.Errorf("fejkdata: %w", err)
	}
	formats := map[string]RecordFormat{}
	for _, entry := range d.Entries {
		format, err := recordFormatOf(entry.Output, entry.Name)
		if err != nil {
			return nil, err
		}
		formats[entry.Name] = format
	}
	return formats, nil
}

// writeRun writes count records of record to out and closes it. For none it still draws one,
// whose columns the header names.
func writeRun(out *RecordWriter, record func() (*Record, error), count int) error {
	if count == 0 {
		r, err := record()
		if err != nil {
			return err
		}
		if err := out.WriteHeader(r); err != nil {
			return err
		}
	}
	for range count {
		r, err := record()
		if err != nil {
			return err
		}
		if err := out.Write(r); err != nil {
			return err
		}
	}
	return out.Close()
}
