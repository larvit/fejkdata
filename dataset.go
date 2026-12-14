package fejkdata

import (
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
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
// none, by the key's last segment. Its "repeat" is its records, 1 where it holds none, and its
// "per" names the entry it writes that many records for each record of. An entry's "output" names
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
// no row of a dataset afterwards. That costs a load per call, which a run of several tables
// dwarfs, and keeps a dataset's rows out of a generator that concurrent calls share.
//
// WriteEach returns an error before the first open where template declares no dataset, where the
// dataset or an entry is malformed, in each case FakeRun lists, and where an entry is no record
// or fails to load. The first three kinds match [ErrRun], and an entry that is no record
// [ErrNoColumns]. Data that fails to load matches [ErrLoad]; a mistake in an entry written inline
// is the template's, as [Generator.Write] has it, and matches no ErrLoad. After that WriteEach
// returns the first error of open or of a write, as it is.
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
	c := f.c
	c.sources = append(slices.Clone(c.sources), datafiles.Files(entries.inline))
	r, err := newRun(c, entries.emits)
	if err != nil {
		return asWritten(err)
	}
	return r.each(func(e runplan.Emit, records *runRecords) error {
		w, err := open(e.Name)
		if err != nil {
			return err
		}
		return writeRun(NewRecordWriter(w, entries.formats[e.Name]), records.next, e.Count)
	})
}

// entryPlace matches where an error names an entry written inline: its category's path, or the
// file the run keeps its template in.
var entryPlace = regexp.MustCompile(regexp.QuoteMeta(runplan.EntryRoot) + `(/[^:"]*\.json|\.)`)

// asWritten is a run's error with each entry written inline named as the template writes it,
// dataset.<name>. Such an error is about the template, so it no longer matches ErrLoad.
func asWritten(err error) error {
	if !strings.Contains(err.Error(), runplan.EntryRoot) {
		return err
	}
	text := entryPlace.ReplaceAllStringFunc(err.Error(), func(place string) string {
		file := strings.TrimSuffix(strings.TrimPrefix(place, runplan.EntryRoot), ".json")
		return "dataset" + strings.ReplaceAll(file, "/", ".")
	})
	return entryError{text: text, err: err}
}

type entryError struct {
	text string
	err  error
}

func (e entryError) Error() string { return e.text }

func (e entryError) Is(target error) bool { return target != ErrLoad && errors.Is(e.err, target) }

// datasetEntries is a dataset as the run of its entries.
type datasetEntries struct {
	emits   []runplan.Emit
	formats map[string]RecordFormat // by entry name
	inline  map[string]string       // the template of each entry written inline, by its file's path
}

// entriesOf plans d's entries. An entry that is one reference renders the category it names, so
// it is the emit FakeRun takes for that category. An entry written inline becomes a category of its
// own under runplan.EntryRoot, in a source merged after the generator's.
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
			out.inline[strings.ReplaceAll(category, ".", "/")+".json"] = jsonvalue.Compact(entry.Template.Any())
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
