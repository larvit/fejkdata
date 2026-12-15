package fejkdata

import (
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/larvit/fejkdata/internal/datafiles"
	"github.com/larvit/fejkdata/internal/engine"
	"github.com/larvit/fejkdata/internal/jsonvalue"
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
func (f *Generator) WriteEach(template string, open func(name string) (io.Writer, error)) error {
	d, declared, err := engine.SplitDataset(template)
	switch {
	case !declared:
		return runError{errors.New(`fejkdata: the template declares no "dataset", so WriteEach has no entry to write; Write writes a template without one`)}
	case err != nil:
		return runError{fmt.Errorf("fejkdata: %w", err)}
	}
	entries, err := entriesOf(d)
	if err != nil {
		return err
	}
	r, err := newRun(f.c, entries.emits, entries.inline)
	if err != nil {
		return err
	}
	return r.each(func(e runplan.Emit, records *runRecords) error {
		w, err := open(e.Name)
		if err != nil {
			return err
		}
		return writeRun(NewRecordWriter(w, entries.formats[e.Name]), records.next, e.Count)
	})
}

// entryPlace matches where the engine names an entry written inline: its category's path, or the
// file the run keeps its template in. A file's name runs to the last .json before a space, which
// no entry's name holds.
var entryPlace = regexp.MustCompile(regexp.QuoteMeta(runplan.EntryRoot) + `(/[^ \n]*\.json|\.)`)

// entryError is a mistake in an entry written inline: the template's, so it matches no ErrLoad. Its
// text names each entry as the template writes it, dataset.<name>.
type entryError struct{ error }

func (e entryError) Error() string {
	return entryPlace.ReplaceAllStringFunc(e.error.Error(), func(place string) string {
		file := strings.TrimSuffix(strings.TrimPrefix(place, runplan.EntryRoot), ".json")
		return "dataset" + strings.ReplaceAll(file, "/", ".")
	})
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

// entryMistake is err, the error of e's dry load, as e's mistake. Where the entry has no columns,
// the error names the entry by its key, and tells one with no field to give it "columns". The
// engine's own error would name a one-column record that reads the entry's rows, which the
// template never wrote.
func entryMistake(e runplan.Emit, err error) error {
	var none engine.NoColumnsError
	if !errors.As(err, &none) {
		return entryError{err}
	}
	fix := ""
	if none.Reason == engine.ErrNoColumns {
		fix = fmt.Sprintf(`; give it "columns", as in {%q:{"columns":{"id":"{seq()}"}}}`, e.Name)
	}
	return entryError{fmt.Errorf("fejkdata: dataset's %q %w%s", e.Name, none.Reason, fix)}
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

// datasetEntries is a dataset as the run of its entries.
type datasetEntries struct {
	emits   []runplan.Emit
	formats map[string]RecordFormat // by entry name
	inline  map[string]string       // the template of each entry written inline, by its category
}

// entriesOf plans d's entries. An entry that is one reference renders the category it names, so
// it is the emit FakeRun takes for that category. An entry written inline becomes a category of its
// own under runplan.EntryRoot, which the run merges after the generator's data.
func entriesOf(d engine.Dataset) (datasetEntries, error) {
	out := datasetEntries{formats: map[string]RecordFormat{}, inline: map[string]string{}}
	for _, entry := range d.Entries {
		format, err := recordFormatOf(entry.Output, entry.Name)
		if err != nil {
			return datasetEntries{}, runError{err}
		}
		category := entry.Reference
		if category == "" {
			category = runplan.EntryRoot + "." + entry.Name
			out.inline[category] = jsonvalue.Compact(entry.Template.Any())
		}
		out.formats[entry.Name] = format
		out.emits = append(out.emits, runplan.Emit{Name: entry.Name, Category: category, Count: entry.Repeat, Per: entry.Per})
	}
	return out, nil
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
