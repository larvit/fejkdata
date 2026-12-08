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
// read by reference "repeat" composes one string, under MaxRepeat, and "output" does nothing.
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

// maxRunRepeat is the first row count an int may not hold on every target.
const maxRunRepeat = 1 << 62

// SplitRun reads v as the template a run writes, taking the run's keys off its top.
func SplitRun(v jsonvalue.Value) (Run, error) {
	run := Run{Template: v.Without("repeat", "separator", "output"), Repeat: 1, Output: Output{Formatter: "text"}}
	run.Reference = loneReference(run.Template.Any())
	m, isObject := jsonvalue.Fields(v.Any())
	if !isObject {
		return run, nil
	}
	repeat, written, err := repeatNumber(m)
	if err != nil {
		return run, err
	}
	if repeat >= maxRunRepeat {
		return run, fmt.Errorf("repeat %v is more rows than a run can count", written)
	}
	run.Repeat = int(repeat)
	if run.Separator, err = separatorOf(m); err != nil {
		return run, err
	}
	if run.Output, err = outputOf(m); err != nil {
		return run, err
	}
	return run, checkRunSeparator(m, run.Output)
}

// checkRunSeparator refuses a separator beside a record formatter, which frames its records itself
// and would drop the separator silently.
func checkRunSeparator(m map[string]any, o Output) error {
	if _, written := m["separator"]; written && o.Formatter != "text" {
		return fmt.Errorf("separator joins text renders, and output %q writes its own between records; remove one", o.Formatter)
	}
	return nil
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
	name, settings, err := outputParts(written)
	if err != nil {
		return Output{}, err
	}
	taken, known := outputSettings[name]
	if !known {
		return Output{}, fmt.Errorf("output takes %s, got %q", formatterNames(), name)
	}
	o := Output{Formatter: name, Settings: make(map[string]string, len(settings))}
	for _, setting := range tree.SortedNames(settings) {
		if !slices.Contains(taken, setting) {
			return Output{}, foreignSetting(name, taken, setting)
		}
		text, isString := settings[setting].(string)
		if !isString {
			return Output{}, fmt.Errorf("output's %q takes a string, not %s", setting, jsonvalue.Kind(settings[setting]))
		}
		o.Settings[setting] = text
	}
	return o, checkOutputTable(o.Settings)
}

// outputParts splits a written "output" into its formatter's name and the settings beside it.
func outputParts(written any) (name string, settings map[string]any, err error) {
	switch v := written.(type) {
	case string:
		return v, nil, nil
	case jsonvalue.Object:
		if len(v.Keys) != 1 {
			return "", nil, fmt.Errorf(`output names one formatter, as in {"sql":{"table":"app.users"}}, and this object holds %d`, len(v.Keys))
		}
		name = v.Keys[0]
		settings, isObject := jsonvalue.Fields(v.Fields[name])
		if !isObject {
			return "", nil, fmt.Errorf(`output's %q takes an object of its settings, as in {"sql":{"table":"app.users"}}, not %s`, name, jsonvalue.Kind(v.Fields[name]))
		}
		return name, settings, nil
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
