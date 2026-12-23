package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/larvit/fejkdata"
)

// member is one key of a JSON object, with its value as written.
type member struct {
	key   string
	value json.RawMessage
}

// object is a JSON object's members in the order written: an entry's fields are its columns in
// that order, and a dataset's entries are written in theirs.
type object []member

// objectOf reads text as a JSON object. isObject is false where it is any other value, or holds
// text after the object.
func objectOf(text string) (o object, isObject bool) {
	d := json.NewDecoder(strings.NewReader(text))
	d.UseNumber()
	if t, err := d.Token(); err != nil || t != json.Delim('{') {
		return nil, false
	}
	for d.More() {
		key, _ := d.Token()
		var value json.RawMessage
		if d.Decode(&value) != nil {
			return nil, false
		}
		o = append(o, member{key.(string), value})
	}
	if _, err := d.Token(); err != nil {
		return nil, false
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, false
	}
	return o, true
}

func (o object) get(key string) (string, bool) {
	i := slices.IndexFunc(o, func(m member) bool { return m.key == key })
	if i < 0 {
		return "", false
	}
	return string(o[i].value), true
}

// with is o with key holding value, in the place it held one, or else last.
func (o object) with(key, value string) object {
	out := slices.Clone(o)
	if i := slices.IndexFunc(out, func(m member) bool { return m.key == key }); i >= 0 {
		out[i].value = json.RawMessage(value)
		return out
	}
	return append(out, member{key, json.RawMessage(value)})
}

// repeated is the first key that o holds twice, or "".
func (o object) repeated() string {
	seen := map[string]bool{}
	for _, m := range o {
		if seen[m.key] {
			return m.key
		}
		seen[m.key] = true
	}
	return ""
}

func (o object) keys() []string {
	keys := make([]string, len(o))
	for i, m := range o {
		keys[i] = m.key
	}
	return keys
}

func (o object) text() string {
	parts := make([]string, len(o))
	for i, m := range o {
		var value bytes.Buffer
		_ = json.Compact(&value, m.value) // objectOf decoded the value, so it is JSON
		parts[i] = jsonText(m.key) + ":" + value.String()
	}
	return "{" + strings.Join(parts, ",") + "}"
}

// declaresDataset reports whether template is an object whose top holds a "dataset".
func declaresDataset(template string) bool {
	top, _ := objectOf(template)
	_, declared := top.get("dataset")
	return declared
}

// datasetTemplate is the template of a run that writes a dataset: stdin's, or an empty one under
// --emit alone, after each flag has set its key. --emit <entry>=<count> sets the entry's "repeat",
// and its "per" where a parent follows a slash, making the entry a reference to the category of
// its name where the dataset holds none. --table <entry>=<target> sets the table in the entry's
// own "output", and --format and --null-text set the top "output". entries are the dataset's
// keys, and out is in with the run's format.
//
// A template that datasetOf leaves to WriteEach, or an "output" the CLI can't read, stays as
// written, for WriteEach to refuse.
func (in invocation) datasetTemplate(stdin string) (out invocation, template string, entries []string, err error) {
	top, _ := objectOf(stdin)
	dataset, refused, err := datasetOf(top)
	if err != nil || refused {
		return in, stdin, nil, err
	}
	if in, err = in.overDataset(stdin); err != nil {
		return in, stdin, nil, err
	}
	if dataset, err = in.withEntryFlags(dataset); err != nil || !in.setsDatasetKey() {
		return in, stdin, dataset.keys(), err
	}
	return in, in.withOutput(top.with("dataset", dataset.text())).text(), dataset.keys(), nil
}

// datasetOf is the object that top, stdin's template, holds under "dataset". refused is true where
// WriteEach refuses the template as written, whose error then says what is wrong: a "dataset" that
// is no object, which a field of that name needs another name, or a key beside it other than
// "output". A key written twice, in an entry too, is refused here, since the CLI would read the first and WriteEach
// the last.
func datasetOf(top object) (dataset object, refused bool, err error) {
	written, declared := top.get("dataset")
	dataset, isObject := objectOf(written)
	if key := top.repeated(); key != "" {
		return nil, false, fmt.Errorf("the template holds %q twice; keep one", key)
	}
	if key := dataset.repeated(); key != "" {
		return nil, false, fmt.Errorf("dataset holds %q twice; keep one", key)
	}
	if err := repeatedInEntry(dataset); err != nil {
		return nil, false, err
	}
	beside := slices.ContainsFunc(top.keys(), func(k string) bool { return k != "dataset" && k != "output" })
	return dataset, declared && (!isObject || beside), nil
}

// repeatedInEntry refuses a key that an entry of dataset holds twice.
func repeatedInEntry(dataset object) error {
	for _, m := range dataset {
		entry, _ := objectOf(string(m.value))
		if key := entry.repeated(); key != "" {
			return fmt.Errorf("dataset's %q holds %q twice; keep one", m.key, key)
		}
	}
	return nil
}

// withEntryFlags is dataset after each --emit and --table has set its entry's key.
func (in invocation) withEntryFlags(dataset object) (object, error) {
	if err := in.checkEntryOutputs(dataset); err != nil {
		return nil, err
	}
	dataset, err := in.withEmits(dataset)
	if err != nil {
		return nil, err
	}
	return in.withTables(dataset)
}

// withOutput is top with the "output" that --format and --null-text make, last as withKeys puts
// it. It holds no table, which a dataset sets per entry.
func (in invocation) withOutput(top object) object {
	if !in.formatSet && !in.nullSet {
		return top
	}
	in.tableSet = false
	return slices.DeleteFunc(top, func(m member) bool { return m.key == "output" }).with("output", in.output())
}

// checkEntryOutputs refuses an entry of dataset whose own "output" names another format than
// --format, which sets the format of the whole run.
func (in invocation) checkEntryOutputs(dataset object) error {
	if !in.formatSet {
		return nil
	}
	for _, m := range dataset {
		entry, _ := objectOf(string(m.value))
		if _, written := entry.get("output"); !written {
			continue
		}
		for name := range namedOutput(string(m.value)) {
			if name != in.format {
				return fmt.Errorf(`--format %s sets the run's format, and dataset's %q names the output %q; drop --format, or that entry's "output"`, in.format, m.key, name)
			}
		}
	}
	return nil
}

func (in invocation) setsDatasetKey() bool {
	return len(in.emits)+len(in.tables) > 0 || in.formatSet || in.nullSet
}

// overDataset is in with the format a dataset's run writes, --format's or else the one stdin's
// own "output" names, and refuses each flag that fits no dataset or not that format.
func (in invocation) overDataset(stdin string) (invocation, error) {
	in.templateRead, in.dataset = true, true
	if !in.formatSet && stdin != "" {
		var known bool
		if in, known = in.overOutput(stdin); !known {
			return in, nil
		}
	}
	_, records := recordFormats[in.format]
	switch {
	case in.repeatSet:
		return in, flagError{errors.New(`--repeat counts one template's records, and each entry of a "dataset" holds its own "repeat"; drop --repeat, and set an entry's count with its "repeat", or with --emit <entry>=<count>`)}
	case records:
		return in, in.checkRecordFlags()
	case stdin == "":
		return in, flagError{fmt.Errorf("--emit writes records, so it needs --format %s", listNames(recordFormatNames()))}
	}
	return in, fmt.Errorf(`a dataset writes records, so it needs --format %s, or an "output" naming one of them at the template's top`, listNames(recordFormatNames()))
}

func (in invocation) withEmits(dataset object) (object, error) {
	named := map[string]bool{}
	for _, e := range in.emits {
		if named[e.Template] {
			return nil, fmt.Errorf("--emit names %s twice, and an entry holds one count", e.Template)
		}
		named[e.Template] = true
		written, held := dataset.get(e.Template)
		entry, isObject := objectOf(written)
		switch {
		case !held:
			entry = object{{"format", json.RawMessage(jsonText("{/" + e.Template + "}"))}}
		case !isObject:
			continue
		}
		entry = entry.with("repeat", strconv.Itoa(e.Count))
		if e.Per != "" {
			entry = entry.with("per", jsonText(e.Per))
		}
		dataset = dataset.with(e.Template, entry.text())
	}
	return dataset, nil
}

// withTables sets the table each --table <entry>=<target> names, in the "output" of its entry,
// beside what that "output" already sets for the run's format. Under a format that writes to no
// table it only checks them.
func (in invocation) withTables(dataset object) (object, error) {
	named := map[string]bool{}
	for _, v := range in.tables {
		name, target, err := entryTable(v, dataset.keys())
		switch {
		case err != nil:
			return nil, err
		case named[name]:
			return nil, fmt.Errorf("--table names the target of %s twice", name)
		}
		named[name] = true
		written, _ := dataset.get(name)
		entry, isObject := objectOf(written)
		if !isObject || recordFormats[in.format].target == "" {
			continue
		}
		settings := map[string]json.RawMessage{}
		maps.Copy(settings, namedOutput(written)[in.format])
		settings["table"] = json.RawMessage(jsonText(target))
		dataset = dataset.with(name, entry.with("output", jsonText(map[string]map[string]json.RawMessage{in.format: settings})).text())
	}
	return dataset, nil
}

// entryTable splits v, a --table beside a dataset, into one of its entries and that entry's target.
func entryTable(v string, entries []string) (entry, target string, err error) {
	entry, target, paired := strings.Cut(v, "=")
	switch {
	case !paired:
		return "", "", fmt.Errorf("beside a dataset, --table names one entry's target, as in --table %s=<target>", strings.Join(entries[:min(1, len(entries))], ""))
	case entry == "":
		return "", "", fmt.Errorf("--table %s names no entry; write --table <entry>=%s", v, target)
	case target == "":
		return "", "", fmt.Errorf("--table %s gives an empty target; write --table %s=<target>", v, entry)
	case !slices.Contains(entries, entry):
		return "", "", fmt.Errorf("--table %s names %s, which is no entry of the dataset; its entries are %s", v, entry, strings.Join(entries, ", "))
	}
	return entry, target, emptyNameError(v, target)
}

// writeDataset writes the dataset that stdin and the flags declare, each entry to stdout, or
// under --out-dir to the file named by the entry and the format.
func (in invocation) writeDataset(modules []fs.FS, sys system, stdin string, stdout io.Writer) ([]string, error) {
	in, template, entries, err := in.datasetTemplate(stdin)
	switch {
	case err != nil:
		return nil, inputError{err}
	case in.printTemplate:
		_, err := fmt.Fprintln(stdout, template)
		return nil, err
	case len(entries) > 1 && recordFormats[in.format].target == "" && !in.outDirSet:
		return nil, streamError(stdin, fmt.Errorf("%s cannot hold more than one entry of a dataset in one stream; write sql or pgcopy, which name each entry's table, or give --out-dir <folder>, which gets a file per entry", in.formatName()))
	}
	f, err := fejkdata.New(in.options(modules, sys)...)
	if err != nil {
		return nil, err
	}
	out := entryWriters{in: in, create: sys.create, stdout: stdout}
	warnings, err := f.WriteEach(template, out.open)
	return warnings, out.closed(err)
}

// streamError is err, a dataset's refusal of one stream for its entries, as the flags' alone where
// stdin holds no template.
func streamError(stdin string, err error) error {
	if stdin == "" {
		return flagError{err}
	}
	return inputError{err}
}

// entryWriters opens the writer of each entry of a dataset, and holds the files to close.
type entryWriters struct {
	in     invocation
	create func(folder, name string) (io.WriteCloser, error)
	stdout io.Writer
	opened bool
	file   io.Closer // the entry being written, where --out-dir gives each its own
}

func (w *entryWriters) open(name string) (io.Writer, error) {
	w.opened = true
	if !w.in.outDirSet {
		return w.stdout, nil
	}
	if err := w.closeFile(); err != nil {
		return nil, err
	}
	file, err := w.create(w.in.outDir, name+"."+w.in.format)
	if err != nil {
		return nil, err
	}
	w.file = file
	return file, nil
}

// closeFile closes the file of the entry written last. WriteEach finishes an entry before it opens
// the next, so one file is open at a time, however many entries the dataset holds.
func (w *entryWriters) closeFile() error {
	if w.file == nil {
		return nil
	}
	file := w.file
	w.file = nil
	return file.Close()
}

// closed closes the last file and returns err, the error WriteEach returned, with any error of
// that close. A broken invariant is never misuse, whatever else it is joined with. A dataset the library refuses is misuse, and so is a mistake in an entry written
// inline. So is a unique column with no value left for a row, as it is under one template.
func (w *entryWriters) closed(err error) error {
	err = errors.Join(err, w.closeFile())
	if errors.Is(err, fejkdata.ErrInternal) {
		return err
	}
	if errors.Is(err, fejkdata.ErrRun) || errors.Is(err, fejkdata.ErrTooManyRows) || !w.opened && isEntryMistake(err) {
		return inputError{err}
	}
	return err
}

// isEntryMistake reports whether err, which WriteEach returned before its first open, is a
// mistake in an entry written inline: the template's, so misuse. Data that fails to load is not,
// and an entry with no columns is a runtime error as a lone reference with none is, until
// todo.md item 01a2849b-6c75-7224-b7a0-1d68c9929b60.
func isEntryMistake(err error) bool {
	return err != nil && !errors.Is(err, fejkdata.ErrLoad) && !errors.Is(err, fejkdata.ErrInternal) && !errors.Is(err, fejkdata.ErrNoColumns)
}
