package load

import (
	"fmt"
	"slices"
	"strings"

	"github.com/larvit/fejkdata/internal/grammar"
	"github.com/larvit/fejkdata/internal/jsonvalue"
)

// Dataset is the records one run writes together, as the "dataset" of the template being run
// declares them. Only that template declares one: anywhere else "dataset" is a field.
type Dataset struct {
	Output  Output // the formatter of every entry, with the settings written at the template's top
	Entries []DatasetEntry
}

// DatasetEntry is one entry of a dataset: a record's template with the run keys beside it.
//
// The entry whose rows this one is counted per is the key "per" beside "repeat". A bench of four
// readers seated as the README's audience split two to two between it and "for-each", and ranked
// both ahead of a "repeat" holding "5/customers" and a "per" holding {"customers": 5}. "per" won
// the tie: three of the four named a misspelt forEach or for_each as the likeliest mistake with
// the other, and the CLI's --emit orders=5/customers already reads as five per customer.
type DatasetEntry struct {
	Name      string          // the entry's key: the name a read under /dataset spells
	Repeat    int             // its records, in all or per row of the entry Per names
	Per       string          // the entry whose rows this one is counted per, empty where none
	Output    Output          // the dataset's, with the settings the entry's own "output" sets over them
	Template  jsonvalue.Value // the entry without its "repeat", "per" and "output"
	Reference string          // the path Template reads, where it is one reference from the root and nothing else
}

// SplitDataset reads v as a template that declares a dataset. declared is false, with no error,
// where v is no object with a "dataset".
func SplitDataset(v jsonvalue.Value) (d Dataset, declared bool, err error) {
	top, isObject := v.Any().(jsonvalue.Object)
	if !isObject || !slices.Contains(top.Keys, "dataset") {
		return Dataset{}, false, nil
	}
	if d.Output, err = datasetOutput(top); err != nil {
		return Dataset{}, true, err
	}
	d.Entries, err = datasetEntries(top.Fields["dataset"], d.Output)
	return d, true, err
}

// datasetOutput is the formatter that top, a template declaring a dataset, names for its entries.
func datasetOutput(top jsonvalue.Object) (Output, error) {
	if i := slices.IndexFunc(top.Keys, func(k string) bool { return k != "dataset" && k != "output" }); i >= 0 {
		return Output{}, fmt.Errorf(`the template holds %q beside "dataset", which takes only "output" beside it: each entry of a dataset holds its own "repeat" and columns, and a field of the template being run that is named "dataset" needs another name`, top.Keys[i])
	}
	output, err := outputOf(top.Fields)
	if err == nil && output.Formatter == "text" {
		return Output{}, fmt.Errorf(`a dataset writes records, so the template's "output" names one of %s`, recordFormatterNames())
	}
	return output, err
}

// datasetEntries reads written, what a template holds under "dataset", as the entries of a
// dataset whose output is of.
func datasetEntries(written any, of Output) ([]DatasetEntry, error) {
	entries, isObject := written.(jsonvalue.Object)
	switch {
	case !isObject:
		return nil, fmt.Errorf(`dataset takes an object of entries, as in {"customers":{"repeat":100,"columns":{"id":"{seq()}"}}}, not %s`, jsonvalue.Kind(written))
	case len(entries.Keys) == 0:
		return nil, fmt.Errorf("dataset holds no entry, so the run has no record to write")
	}
	out := make([]DatasetEntry, 0, len(entries.Keys))
	for _, name := range entries.Keys {
		entry, err := datasetEntry(name, entries.Fields[name], of)
		if err != nil {
			return nil, err
		}
		out = append(out, entry)
	}
	return out, nil
}

func recordFormatterNames() string {
	return strings.Replace(formatterNames(), ", text", "", 1)
}

// datasetEntry reads written, what the dataset holds under name, as an entry of a dataset whose
// output is of.
func datasetEntry(name string, written any, of Output) (DatasetEntry, error) {
	if !isEntryName(name) {
		return DatasetEntry{}, fmt.Errorf("dataset's entry %q is no name that a read can spell, as {/dataset.customers} spells customers; name it without a slash, a space or a bracket, and with a name on each side of a dot", name)
	}
	object, isObject := written.(jsonvalue.Object)
	if !isObject {
		return DatasetEntry{}, fmt.Errorf(`dataset's %q takes an object, a record's template beside its "repeat", as in {"repeat":100,"columns":{"id":"{seq()}"}}, not %s`, name, jsonvalue.Kind(written))
	}
	e := DatasetEntry{Name: name, Template: object.Without("repeat", "per", "output")}
	e.Reference = loneReference(e.Template.Any())
	var err error
	if e.Repeat, err = runRepeat(object.Fields); err != nil {
		return DatasetEntry{}, fmt.Errorf("dataset's %q: %w", name, err)
	}
	if e.Per, err = perOf(object.Fields); err != nil {
		return DatasetEntry{}, fmt.Errorf("dataset's %q: %w", name, err)
	}
	if e.Output, err = entryOutput(name, object.Fields, of); err != nil {
		return DatasetEntry{}, err
	}
	return e, nil
}

// isEntryName reports whether name is dot-separated names that a path can spell after /dataset.
// and that name a file: the CLI writes an entry to a file of its name.
func isEntryName(name string) bool {
	return !slices.Contains(strings.Split(name, "."), "") && !strings.ContainsAny(name, `/\[] `) && grammar.IsLonePath(name)
}

func perOf(m map[string]any) (string, error) {
	written, ok := m["per"]
	if !ok {
		return "", nil
	}
	per, isString := written.(string)
	if !isString || per == "" {
		return "", fmt.Errorf("per names the entry whose rows this one is counted per, as a string, not %s", jsonvalue.Kind(written))
	}
	return per, nil
}

// entryOutput is the dataset's output with the settings that the entry's own "output" sets over
// them. An entry names no formatter of its own: one run writes one format.
func entryOutput(name string, m map[string]any, of Output) (Output, error) {
	if _, written := m["output"]; !written {
		return of, nil
	}
	own, err := outputOf(m)
	if err != nil {
		return Output{}, fmt.Errorf("dataset's %q: %w", name, err)
	}
	if own.Formatter != of.Formatter {
		return Output{}, fmt.Errorf("dataset's %q names the output %q, and the template's is %q; an entry's output sets only that formatter's settings, as in {%q:{…}}", name, own.Formatter, of.Formatter, of.Formatter)
	}
	merged := Output{Formatter: of.Formatter, Settings: map[string]string{}}
	for _, settings := range []map[string]string{of.Settings, own.Settings} {
		for setting, text := range settings {
			merged.Settings[setting] = text
		}
	}
	return merged, nil
}
