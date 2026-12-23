package cli

import (
	"sort"
	"strings"

	"github.com/larvit/fejkdata"
)

// recordFormat is one --format that writes records.
type recordFormat struct {
	writes string // what it writes between values, which --separator would seem to set
	target string // what --table names under this format, "" where it does nothing
	nulls  string // what it writes for a null column
}

// recordFormats is every --format that writes records.
var recordFormats = map[string]recordFormat{
	"csv": {
		writes: `always separates fields with ","`,
	},
	"json": {
		writes: "writes the records as one JSON array",
		nulls:  "writes null",
	},
	"ndjson": {
		writes: "writes one record per line",
		nulls:  "writes null",
	},
	"tsv": {
		writes: "always separates fields with a tab",
		nulls:  "writes a null as an empty cell",
	},
	"pgcopy": {
		writes: "always separates fields with a tab",
		nulls:  `writes \N`,
		target: "COPY",
	},
	"sql": {
		writes: "writes one INSERT per line",
		nulls:  "writes NULL",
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

// RecordDrawer draws the records that template writes under --format, one per call and in row
// order: the record a path names where template is one reference from the root and nothing
// else, else template's own columns. The template's own "repeat" doesn't stop it: the
// caller counts the records. The list holds the warnings FakeRows returns.
func RecordDrawer(f *fejkdata.Generator, template string) (func() (*fejkdata.Record, error), []string, error) {
	return parseInput(template).drawer(f)
}

func (src input) drawer(f *fejkdata.Generator) (func() (*fejkdata.Record, error), []string, error) {
	if src.record == "" {
		draw, warnings, err := f.FakeRows(src.template)
		if err != nil {
			return nil, nil, templateError(spacedReference(src.template, err))
		}
		return draw, warnings, nil
	}
	draw, warnings, err := f.FakeRows(`{"format":` + jsonText("{/"+src.record+"}") + "}")
	if err != nil {
		return nil, nil, drawnAlone(err)
	}
	return func() (*fejkdata.Record, error) {
		r, err := draw()
		return r, drawnAlone(err)
	}, warnings, nil
}
