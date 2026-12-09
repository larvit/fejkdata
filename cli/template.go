package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"maps"
	"strconv"
	"strings"

	"github.com/larvit/fejkdata"
)

// isObject reports whether template is a JSON object, which declares its own row count as
// "repeat" and its formatter as "output".
func isObject(template string) bool {
	trimmed := strings.Trim(template, jsonSpace)
	return strings.HasPrefix(trimmed, "{") && json.Valid([]byte(trimmed))
}

// writeObject writes the JSON object on stdin as the library's Write does, after each given
// flag has replaced the key it sets. An "output" the CLI can't read stays as written, for Write
// to refuse.
func (in invocation) writeObject(f *fejkdata.Generator, object string, w io.Writer) error {
	in.templateRead = true
	if !in.formatSet {
		var known bool
		if in, known = in.overOutput(object); !known {
			return writeTemplate(f, object, w)
		}
	}
	if err := in.checkRecordFlags(); err != nil {
		return flagError{err}
	}
	return writeTemplate(f, withKeys(object, in.keys()), w)
}

func writeTemplate(f *fejkdata.Generator, template string, w io.Writer) error {
	out := &firstRefusal{w: w}
	err := f.Write(out, template)
	if err == nil || out.err != nil {
		return err
	}
	return templateError(err)
}

// overOutput is in with the format and settings of object's own "output", and whether the CLI
// can read it: its formatter is text or a record format, alone or over an object of settings.
func (in invocation) overOutput(object string) (invocation, bool) {
	for name, settings := range namedOutput(object) {
		_, records := recordFormats[name]
		in.format, in.settings, in.ownOutput = name, settings, records
		return in, settings != nil && (records || name == "text")
	}
	return in, false
}

// namedOutput maps the formatter that object's "output" names to the settings written for it:
// text where the object has no "output", no settings under a bare name, and nil where the
// "output" is neither a name nor an object with one key.
func namedOutput(object string) map[string]map[string]json.RawMessage {
	var top struct {
		Output json.RawMessage `json:"output"`
	}
	_ = json.Unmarshal([]byte(object), &top) // an object isObject found valid
	var name string
	var named map[string]map[string]json.RawMessage
	switch {
	case top.Output == nil:
		return map[string]map[string]json.RawMessage{"text": {}}
	case json.Unmarshal(top.Output, &name) == nil:
		return map[string]map[string]json.RawMessage{name: {}}
	case json.Unmarshal(top.Output, &named) != nil || len(named) != 1:
		return nil
	}
	return named
}

// firstRefusal keeps the first error its writer returns, so its caller can tell a failed write
// from a template that Write refused.
type firstRefusal struct {
	w   io.Writer
	err error
}

func (r *firstRefusal) Write(p []byte) (int, error) {
	n, err := r.w.Write(p)
	if r.err == nil {
		r.err = err
	}
	return n, err
}

// keys holds the key each given flag sets on the object: -n its "repeat", --separator its
// "separator", and --format, --table and --null-text its "output".
func (in invocation) keys() map[string]string {
	keys := map[string]string{}
	if in.repeatSet {
		keys["repeat"] = strconv.Itoa(in.repeat)
	}
	if in.separatorSet {
		keys["separator"] = jsonText(in.separator)
	}
	if in.formatSet || in.tableSet || in.nullSet {
		keys["output"] = in.output()
	}
	return keys
}

// output is the run's format as a template's "output": the settings the object's own "output"
// holds where no --format replaces it, with the ones --table and --null-text set.
func (in invocation) output() string {
	settings := map[string]json.RawMessage{}
	maps.Copy(settings, in.settings)
	if in.tableSet && recordFormats[in.format].target != "" {
		settings["table"] = json.RawMessage(jsonText(in.table))
	}
	if in.nullSet {
		settings["null-text"] = json.RawMessage(jsonText(in.nullText))
	}
	return jsonText(map[string]map[string]json.RawMessage{in.format: settings})
}

func jsonText(v any) string {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	_ = e.Encode(v) // a string, or maps of valid JSON, which always encode
	return strings.TrimSuffix(b.String(), "\n")
}

// withKeys is the JSON object with each of keys set to its JSON value: the other keys stay in
// the order written, since a template's fields are its columns in that order.
func withKeys(object string, keys map[string]string) string {
	d := json.NewDecoder(strings.NewReader(object))
	d.UseNumber()
	if len(keys) == 0 {
		return object
	}
	_, _ = d.Token() // the opening brace of an object isObject found valid
	var b strings.Builder
	b.WriteByte('{')
	for d.More() {
		key, _ := d.Token()
		var value json.RawMessage
		_ = d.Decode(&value)
		if _, set := keys[key.(string)]; !set {
			b.WriteString(jsonText(key) + ":" + string(value) + ",")
		}
	}
	for _, key := range []string{"repeat", "separator", "output"} {
		if value, set := keys[key]; set {
			b.WriteString(jsonText(key) + ":" + value + ",")
		}
	}
	return strings.TrimSuffix(b.String(), ",") + "}"
}
