package load

import (
	"errors"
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
// Valid while --emit spells that count as orders=5/customers, and no later bench of that
// audience ranks another key first.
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
	if declared, err = DeclaresDataset(v); !declared || err != nil {
		return Dataset{}, declared, err
	}
	top := v.Any().(jsonvalue.Object)
	if d.Output, err = datasetOutput(top); err != nil {
		return Dataset{}, true, err
	}
	d.Entries, err = datasetEntries(top.Fields["dataset"].(jsonvalue.Object), d.Output)
	return d, true, err
}

// DeclaresDataset reports whether v is an object with a "dataset". err is what that object's shape
// breaks: a "dataset" that is no object, or a key beside it other than "output".
func DeclaresDataset(v jsonvalue.Value) (declared bool, err error) {
	top, isObject := v.Any().(jsonvalue.Object)
	if !isObject || !slices.Contains(top.Keys, "dataset") {
		return false, nil
	}
	if _, isObject := top.Fields["dataset"].(jsonvalue.Object); !isObject {
		return true, fmt.Errorf(`a field of the template being run that is named "dataset" needs another name: "dataset" declares the records a run writes, as an object of entries such as {"customers":{"repeat":100,"columns":{"id":"{seq()}"}}}, not %s`, jsonvalue.Kind(top.Fields["dataset"]))
	}
	if i := slices.IndexFunc(top.Keys, func(k string) bool { return k != "dataset" && k != "output" }); i >= 0 {
		return true, fmt.Errorf(`the template holds %q beside "dataset", which takes only "output" beside it: each entry of a dataset holds its own "repeat" and columns, and a field of the template being run that is named "dataset" needs another name`, top.Keys[i])
	}
	return true, nil
}

// CheckWrites refuses a dataset whose "output" names no record format. Only a run that writes d
// needs one: a run that hands out its records takes a dataset without it.
func (d Dataset) CheckWrites() error {
	if d.Output.Formatter == "text" {
		return fmt.Errorf(`a dataset writes records, so the template's "output" names one of %s`, recordFormatterNames())
	}
	return nil
}

func datasetOutput(top jsonvalue.Object) (Output, error) {
	output, err := outputOf(top.Fields)
	switch {
	case err != nil:
		return Output{}, err
	case output.Settings["table"] != "":
		return Output{}, fmt.Errorf(`the template's "output" sets "table" for every entry, and each entry writes a table of its own; set "table" in an entry's own "output", as in {"customers":{"output":{%q:{"table":"app.customers"}}}}`, output.Formatter)
	}
	return output, nil
}

func datasetEntries(entries jsonvalue.Object, of Output) ([]DatasetEntry, error) {
	if len(entries.Keys) == 0 {
		return nil, fmt.Errorf("dataset holds no entry, so the run has no record to write")
	}
	out := make([]DatasetEntry, 0, len(entries.Keys))
	var errs []error
	for _, name := range entries.Keys {
		entry, err := datasetEntry(name, entries.Fields[name], of)
		errs = append(errs, err)
		out = append(out, entry)
	}
	return out, errors.Join(append(errs, checkEntryPrefixes(entries.Keys))...)
}

// checkEntryPrefixes refuses an entry whose name is another's followed by a dot: a read of
// /dataset.a.b could then be the column b of a's rows or the rows of a.b.
func checkEntryPrefixes(names []string) error {
	for _, name := range names {
		for _, other := range names {
			if strings.HasPrefix(other, name+".") {
				return fmt.Errorf("dataset holds the entries %q and %q, and a read of /dataset.%s can't tell them apart; rename one", name, other, other)
			}
		}
	}
	return nil
}

func recordFormatterNames() string {
	return strings.Replace(formatterNames(), ", text", "", 1)
}

func datasetEntry(name string, written any, of Output) (DatasetEntry, error) {
	if err := checkEntryName(name); err != nil {
		return DatasetEntry{}, err
	}
	object, isObject := written.(jsonvalue.Object)
	if !isObject {
		return DatasetEntry{}, fmt.Errorf(`dataset's %q takes an object, a record's template beside its "repeat", as in {"repeat":100,"columns":{"id":"{seq()}"}}, not %s`, name, jsonvalue.Kind(written))
	}
	e := DatasetEntry{Name: name, Template: object.Without("repeat", "per", "output")}
	e.Reference = loneReference(e.Template.Any())
	var repeat, per, output error
	if e.Repeat, repeat = runRepeat(object.Fields); repeat != nil {
		repeat = fmt.Errorf("dataset's %q: %w", name, repeat)
	}
	if e.Per, per = perOf(object.Fields); per != nil {
		per = fmt.Errorf("dataset's %q: %w", name, per)
	}
	e.Output, output = entryOutput(name, object.Fields, of)
	return e, errors.Join(repeat, per, output)
}

// checkEntryName refuses a name that is not dot-separated names that a path can spell after
// /dataset. and that name a file: the CLI writes an entry to a file of its name. Each of those
// names is held to the rule of a category's name too, since an entry written inline becomes one.
func checkEntryName(name string) error {
	segments := strings.Split(name, ".")
	if slices.Contains(segments, "") || strings.ContainsAny(name, `/\[] `) || !grammar.IsLonePath(name) {
		return fmt.Errorf("dataset's entry %q is no name that a read can spell, as {/dataset.customers} spells customers; name it without a slash, a space or a bracket, and with a name on each side of a dot", name)
	}
	for _, segment := range segments {
		if err := grammar.CheckIdentifier(segment); err != nil {
			return fmt.Errorf("dataset's entry %q: %w", name, err)
		}
	}
	return nil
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
	if of.Formatter == "text" { // CheckWrites refuses it where the run writes
		return own, nil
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
