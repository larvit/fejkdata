package cli

import (
	"bytes"
	"encoding/json"
	"errors"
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

// template is the template the run writes: stdin's, as an object, after each given flag has
// replaced the key it sets. An "output" the CLI can't read stays as written, for Write to refuse,
// with the "repeat" and "separator" the flags set.
func (in invocation) template(src input) (string, error) {
	in.templateRead = true
	object := src.template
	if !isObject(object) {
		object = in.asObject(src)
	} else if !in.formatSet {
		var known bool
		if in, known = in.overOutput(object); !known {
			in.tableSet, in.nullSet = false, false
			return withKeys(object, in.keys()), nil
		}
	}
	if err := in.checkRecordFlags(); err != nil {
		return "", flagError{err}
	}
	return withKeys(object, in.keys()), nil
}

// asObject is stdin that is no JSON object as the object that means the same, so a flag has a key
// to set: text or a JSON string is the object's "format". A lone reference under a record format
// is that reference alone, without the newline echo ends it with, so Write reads it as the record
// the path names. A JSON array or null can't be a "format", so it is a field that the format
// reads. Every text run wraps it so, since the field draws other values for a seed than the array
// alone would, and a flag must not change what a seed draws. Under a record format it stays the
// text it is, which Write refuses for having no columns.
func (in invocation) asObject(src input) string {
	trimmed := strings.Trim(src.template, jsonSpace)
	_, records := recordFormats[in.format]
	switch {
	case records && src.record != "":
		return `{"format":` + jsonText("{/"+src.record+"}") + "}"
	case !json.Valid([]byte(trimmed)):
	case strings.HasPrefix(trimmed, `"`):
		return `{"format":` + trimmed + "}"
	case !records && noFormat(trimmed):
		return `{"format":"{stdin}","stdin":` + itemText(trimmed) + "}"
	}
	return `{"format":` + jsonText(src.template) + "}"
}

// noFormat reports whether valid JSON is an array or null, which a "format" can't hold.
func noFormat(trimmed string) bool {
	return strings.HasPrefix(trimmed, "[") || trimmed == "null"
}

// itemText is a choice's item with each bare number and boolean, at any depth of arrays, written
// as the string that spells it. Alone on stdin such an item is text, and so it stays: in a field,
// Write refuses it as either text or a typed value.
func itemText(item string) string {
	switch {
	case strings.HasPrefix(item, "["):
		var items []json.RawMessage
		_ = json.Unmarshal([]byte(item), &items) // an array within JSON that asObject found valid
		texts := make([]string, len(items))
		for i, nested := range items {
			texts[i] = itemText(string(nested))
		}
		return "[" + strings.Join(texts, ",") + "]"
	case strings.HasPrefix(item, `"`), strings.HasPrefix(item, "{"), item == "null":
		return item
	}
	return jsonText(item)
}

// write writes template, the one in.template made of src, as the library's Write does. A lone
// reference under --format that draws no record is a runtime error until todo.md item
// 01a2849b-6c75-7224-b7a0-1d68c9929b60, save a run asking a unique column for too many rows,
// which is the command's mistake. templateError says what any other refusal of Write's is.
func (in invocation) write(f *fejkdata.Generator, src input, template string, w io.Writer) ([]string, error) {
	out := &firstRefusal{w: w}
	warnings, err := f.Write(out, template)
	switch {
	case err == nil || out.err != nil:
		return warnings, err
	case errors.Is(err, fejkdata.ErrTooManyRows):
		return warnings, templateError(err)
	case src.record != "" && in.format != "text" && !isObject(src.template):
		return warnings, drawnAlone(err)
	}
	return warnings, templateError(spacedReference(src.template, err))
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
	var top map[string]json.RawMessage
	_ = json.Unmarshal([]byte(object), &top) // an object isObject found valid
	output, written := top["output"]
	var name string
	var named map[string]map[string]json.RawMessage
	switch {
	case !written:
		return map[string]map[string]json.RawMessage{"text": {}}
	case json.Unmarshal(output, &name) == nil:
		return map[string]map[string]json.RawMessage{name: {}}
	case json.Unmarshal(output, &named) != nil || len(named) != 1:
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
