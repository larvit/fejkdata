package cli

import (
	"io"
	"sort"
	"strings"

	"github.com/larvit/fejkdata"
)

type recordSource func() (*fejkdata.Record, error)

// recordFormat is one --format that writes records.
type recordFormat struct {
	writes string // what it writes between values, which --separator would seem to set
	format func(table, nullText string) fejkdata.RecordFormat
	target string // what --table names under this format, "" where it does nothing
	nulls  string // what it writes for a null column
}

// recordFormats is every --format that writes records.
var recordFormats = map[string]recordFormat{
	"csv": {
		writes: `always separates fields with ","`,
		format: func(_, nullText string) fejkdata.RecordFormat { return fejkdata.CSV{NullText: nullText} },
	},
	"json": {
		writes: "writes the records as one JSON array",
		nulls:  "writes null",
		format: func(_, _ string) fejkdata.RecordFormat { return fejkdata.JSON{} },
	},
	"ndjson": {
		writes: "writes one record per line",
		nulls:  "writes null",
		format: func(_, _ string) fejkdata.RecordFormat { return fejkdata.NDJSON{} },
	},
	"tsv": {
		writes: "always separates fields with a tab",
		nulls:  "writes a null as an empty cell",
		format: func(_, _ string) fejkdata.RecordFormat { return fejkdata.TSV{} },
	},
	"pgcopy": {
		writes: "always separates fields with a tab",
		nulls:  `writes \N`,
		format: func(table, _ string) fejkdata.RecordFormat { return fejkdata.PGCopy{Table: table} },
		target: "COPY",
	},
	"sql": {
		writes: "writes one INSERT per line",
		nulls:  "writes NULL",
		format: func(table, _ string) fejkdata.RecordFormat { return fejkdata.SQL{Table: table} },
		target: "INSERT",
	},
}

// formatNames lists the --format values, text included, for the misuse error.
func formatNames() string {
	return listNames(append(recordFormatNames(), "text"))
}

func recordFormatNames() []string {
	names := make([]string, 0, len(recordFormats))
	for name := range recordFormats {
		names = append(names, name)
	}
	return names
}

func listNames(names []string) string {
	sort.Strings(names)
	return strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1]
}

// recordStream builds the record drawer for the input, plus the table --format sql or pgcopy
// writes to.
func (in invocation) recordStream(f *fejkdata.Generator, src input) (func() (*fejkdata.Record, error), string, error) {
	record, err := src.drawer(f)
	if err != nil {
		return nil, "", err
	}
	table := in.table
	if table == "" {
		table = defaultTable(src.record)
	}
	return record, table, nil
}

// RecordDrawer draws template's records as --format does: the record a path names where
// template is one reference from the root and nothing else, else template's own columns.
func RecordDrawer(f *fejkdata.Generator, template string) (func() (*fejkdata.Record, error), error) {
	return parseInput(template).drawer(f)
}

func (src input) drawer(f *fejkdata.Generator) (func() (*fejkdata.Record, error), error) {
	if src.record != "" {
		return func() (*fejkdata.Record, error) {
			r, err := f.FakeRecord(src.record)
			return r, drawnAlone(err)
		}, nil
	}
	t, err := f.NewRecordTemplate(src.template)
	if err != nil {
		return nil, templateError(spacedReference(src.template, err))
	}
	return func() (*fejkdata.Record, error) { return t.Fake(), nil }, nil
}

func (in invocation) writeRecords(f *fejkdata.Generator, src input, w io.Writer) error {
	record, table, err := in.recordStream(f, src)
	if err != nil {
		return err
	}
	return writeRecords(record, in.repeat, in.recordFormat(table), w)
}

// recordFormat is --format with its options, writing to table where the format names one.
func (in invocation) recordFormat(table string) fejkdata.RecordFormat {
	return recordFormats[in.format].format(table, in.nullText)
}

// writeRecords writes n records. For none it still draws one: a header's columns come from it,
// and a lone reference to nothing fails as it would with records.
func writeRecords(record recordSource, n int, format fejkdata.RecordFormat, w io.Writer) error {
	out := fejkdata.NewRecordWriter(w, format)
	if n == 0 {
		r, err := record()
		if err != nil {
			return err
		}
		if err := out.WriteHeader(r); err != nil {
			return err
		}
	}
	for i := 0; i < n; i++ {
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

// defaultTable names the INSERT or COPY target when --table is absent: the path's final
// name, or "records" when stdin is not a lone reference.
func defaultTable(path string) string {
	if path == "" {
		return "records"
	}
	return fejkdata.PathName(path)
}
