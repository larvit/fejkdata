package load

import (
	"fmt"
	"slices"
	"strings"

	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
	"github.com/larvit/fejkdata/internal/jsonvalue"
)

// Run is a template as a run writes it. Only the template being run declares a run: on a template
// read by reference "repeat" composes one string, under MaxRepeat, and "output" is checked and then ignored.
type Run struct {
	Template  jsonvalue.Value // the template without its "repeat", "separator" and "output"
	Repeat    int             // the rows to write, which MaxRepeat doesn't cap
	Separator string          // what stands between two rows of text
	Output    Output
	Reference string // the path Template reads, where it is one reference from the root and nothing else
}

// Output is the formatter a template's "output" names, with the settings written for it.
type Output struct {
	Formatter string
	Settings  map[string]string
}

// outputSettings holds each formatter "output" takes, with the settings it takes.
var outputSettings = map[string][]string{
	"csv":    {"null-text"},
	"json":   nil,
	"ndjson": nil,
	"pgcopy": {"table"},
	"sql":    {"table"},
	"text":   nil,
	"tsv":    nil,
}

// MaxRunRepeat is the highest "repeat" a run takes, at the top of its template or in an entry of
// its dataset. A repeat is read as a float64, which holds every
// whole number up to it exactly and rounds some above it to another count.
const MaxRunRepeat = 1<<53 - 1

// SplitRun reads v as the template a run writes, taking the run's keys off its top.
func SplitRun(v jsonvalue.Value) (Run, error) {
	run := Run{Template: v.Without("repeat", "separator", "output"), Repeat: 1, Output: Output{Formatter: "text"}}
	run.Reference = loneReference(run.Template.Any())
	m, isObject := jsonvalue.Fields(v.Any())
	if !isObject {
		return run, nil
	}
	var err error
	if run.Repeat, err = runRepeat(m); err != nil {
		return run, err
	}
	if run.Separator, err = separatorOf(m); err != nil {
		return run, err
	}
	run.Output, err = outputOf(m)
	return run, err
}

// runRepeat reads m's "repeat" as a run's row count, 1 where m holds none.
func runRepeat(m map[string]any) (int, error) {
	repeat, written, err := repeatNumber(m)
	if err != nil {
		return 0, err
	}
	if repeat > MaxRunRepeat {
		return 0, fmt.Errorf("repeat %v is more rows than a run can count", written)
	}
	return int(repeat), nil
}

// loneReference is the path v reads where v is one reference from the root and nothing else: as a
// string, or as the format of an object that holds only it.
func loneReference(v any) string {
	if o, isObject := v.(jsonvalue.Object); isObject {
		if len(o.Keys) != 1 {
			return ""
		}
		v = o.Fields["format"]
	}
	text, _ := v.(string)
	path, opens := strings.CutPrefix(text, "{/")
	path, closes := strings.CutSuffix(path, "}")
	if !opens || !closes || !grammar.IsLonePath(path) {
		return ""
	}
	return path
}

// outputOf reads a template's "output" (default "text"): a formatter's name, or an object whose
// one key is that name and holds its settings.
func outputOf(m map[string]any) (Output, error) {
	written, ok := m["output"]
	if !ok {
		return Output{Formatter: "text"}, nil
	}
	name, held, err := outputParts(written)
	if err != nil {
		return Output{}, err
	}
	taken, known := outputSettings[name]
	if !known {
		return Output{}, fmt.Errorf("output takes %s, got %q; %s", formatterNames(), name, outputIsAnOption)
	}
	o := Output{Formatter: name}
	if o.Settings, err = settingsOf(name, taken, held); err != nil {
		return Output{}, err
	}
	return o, checkOutputTable(o.Settings)
}

// settingsOf reads held, what an "output" holds under the formatter name, as the settings of
// those taken that are written there.
func settingsOf(name string, taken []string, held any) (map[string]string, error) {
	written, isObject := jsonvalue.Fields(held)
	if !isObject {
		return nil, fmt.Errorf(`output's %q takes an object of its settings, as in {"sql":{"table":"app.users"}}, not %s`, name, jsonvalue.Kind(held))
	}
	settings := make(map[string]string, len(written))
	for _, setting := range tree.SortedNames(written) {
		if !slices.Contains(taken, setting) {
			return nil, foreignSetting(name, taken, setting)
		}
		text, isString := written[setting].(string)
		if !isString {
			return nil, fmt.Errorf("output's %q takes a string, not %s", setting, jsonvalue.Kind(written[setting]))
		}
		settings[setting] = text
	}
	return settings, nil
}

// outputIsAnOption ends the error for an "output" that names no formatter. A template written
// before "output" was an option, with a field of that name, gets that error.
const outputIsAnOption = `output is an option, so a field cannot be named "output"`

// outputParts splits a written "output" into its formatter's name and what the name holds: no
// settings under a bare name, or else the value written beside it.
func outputParts(written any) (name string, held any, err error) {
	switch v := written.(type) {
	case string:
		return v, jsonvalue.Object{}, nil
	case jsonvalue.Object:
		if len(v.Keys) != 1 {
			return "", nil, fmt.Errorf(`output names one formatter, as in {"sql":{"table":"app.users"}}, and this object holds %d; %s`, len(v.Keys), outputIsAnOption)
		}
		return v.Keys[0], v.Fields[v.Keys[0]], nil
	}
	return "", nil, fmt.Errorf(`output is an option and takes a formatter's name, such as "csv", or an object holding one with its settings, such as {"sql":{"table":"app.users"}}, not %s; a field cannot be named "output"`, jsonvalue.Kind(written))
}

func formatterNames() string {
	names := tree.SortedNames(outputSettings)
	return strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1]
}

// foreignSetting is the error for a setting that the formatter name doesn't take.
func foreignSetting(name string, taken []string, setting string) error {
	if len(taken) == 0 {
		return fmt.Errorf("output's %q takes no settings, so not %q", name, setting)
	}
	return fmt.Errorf("output's %q takes the setting %q, not %q", name, taken[0], setting)
}

// checkOutputTable refuses a written "table" that is empty or leaves a name beside a dot empty:
// each dot splits it into names quoted one by one.
func checkOutputTable(settings map[string]string) error {
	table, written := settings["table"]
	switch {
	case !written:
		return nil
	case table == "":
		return fmt.Errorf(`output's "table" names the table the rows go into, so it cannot be empty`)
	case slices.Contains(strings.Split(table, "."), ""):
		return fmt.Errorf(`output's "table" is %q, which leaves a name beside a dot empty`, table)
	}
	return nil
}
