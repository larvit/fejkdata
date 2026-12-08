package cli

import (
	"bytes"
	"encoding/json"
	"io"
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

// writeObject writes the JSON object on stdin as the library's Write does, each flag given
// first replacing the key it sets.
func (in invocation) writeObject(f *fejkdata.Generator, object string, w io.Writer) error {
	out := &firstRefusal{w: w}
	err := f.Write(out, in.withFlags(object))
	if err == nil || out.err != nil {
		return err
	}
	return templateError(err)
}

// firstRefusal keeps the first error its writer returns, which tells a write that failed from a
// template that Write refused.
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

// withFlags is object with the key each given flag sets: -n its "repeat", --separator its
// "separator" and --format its "output", with --table and --null-text as that formatter's settings.
func (in invocation) withFlags(object string) string {
	keys := map[string]string{}
	if in.repeatSet {
		keys["repeat"] = strconv.Itoa(in.repeat)
	}
	if in.separatorSet {
		keys["separator"] = jsonText(in.separator)
	}
	if in.formatSet {
		keys["output"] = in.output()
	}
	if len(keys) == 0 {
		return object
	}
	return withKeys(object, keys)
}

// output is --format as a template's "output", with the settings --table and --null-text give it.
func (in invocation) output() string {
	settings := map[string]string{}
	if in.tableSet && recordFormats[in.format].target != "" {
		settings["table"] = in.table
	}
	if in.nullSet {
		settings["null-text"] = in.nullText
	}
	return jsonText(map[string]map[string]string{in.format: settings})
}

func jsonText(v any) string {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	_ = e.Encode(v) // a string, or maps of strings, which always encode
	return strings.TrimSuffix(b.String(), "\n")
}

// withKeys is the JSON object with each of keys set to its JSON value: the other keys stay in
// the order written, since a template's fields are its columns in that order.
func withKeys(object string, keys map[string]string) string {
	d := json.NewDecoder(strings.NewReader(object))
	d.UseNumber()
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
