package load

import (
	"errors"
	"fmt"
	"maps"

	"github.com/larvit/fejkdata/internal/jsonvalue"
)

// besideOptions is o in the one shape the compile reads: a "format" with its fields beside the
// options. A record declares its fields in "columns" and no format, so it gets the empty format
// and its columns as those fields, in the order written. The form a record had before "columns",
// an empty format with fields beside it, fails with the record rewritten.
func besideOptions(o jsonvalue.Object) (jsonvalue.Object, error) {
	columns, isRecord := o.Fields["columns"]
	if !isRecord {
		return o, refuseEmptyFormatWithFields(o)
	}
	if _, both := o.Fields["format"]; both {
		return o, errors.New(`a template holds "format" or "columns", not both: text takes "format" and a record takes "columns", so drop one, or rename the field where "columns" is a field, since "columns" is an option`)
	}
	held, isObject := columns.(jsonvalue.Object)
	if !isObject {
		return o, fmt.Errorf("columns is an option and takes an object of columns, not %s; a field cannot be named \"columns\"", jsonvalue.Kind(columns))
	}
	if beside := writtenFields(o.Keys); len(beside) > 0 {
		return o, fmt.Errorf("field %q is beside columns; move it into columns, or into hidden where it is to write no column", beside[0])
	}
	record := jsonvalue.Object{Keys: held.Keys, Fields: maps.Clone(o.Fields)}
	record.Fields["format"] = ""
	for _, k := range held.Keys {
		if isOption(k) {
			return o, fmt.Errorf("columns holds a record's columns, and %s; name the column otherwise", optionPhrase(k))
		}
		record.Fields[k] = held.Fields[k]
	}
	return record, nil
}

// refuseEmptyFormatWithFields fails where o is a record as one was written before "columns".
func refuseEmptyFormatWithFields(o jsonvalue.Object) error {
	if !emptyFormatWithFields(o) {
		return nil
	}
	return fmt.Errorf(`a record declares its fields in "columns", no longer beside an empty "format"; write %s`, jsonvalue.Compact(inColumns(o)))
}

func emptyFormatWithFields(o jsonvalue.Object) bool {
	format, isString := o.Fields["format"].(string)
	return isString && format == "" && len(writtenFields(o.Keys)) > 0
}

// inColumns is v with each empty format that has fields beside it, at any depth, rewritten as a
// record: "columns" takes the format's place and holds the fields, and the options stay.
func inColumns(v any) any {
	switch v := v.(type) {
	case []any:
		items := make([]any, len(v))
		for i, item := range v {
			items[i] = inColumns(item)
		}
		return items
	case jsonvalue.Object:
		fields := make(map[string]any, len(v.Fields))
		for k, f := range v.Fields {
			fields[k] = inColumns(f)
		}
		if !emptyFormatWithFields(v) {
			return jsonvalue.Object{Keys: v.Keys, Fields: fields}
		}
		return recordOfFields(v.Keys, fields)
	}
	return v
}

// recordOfFields is the record holding in "columns" each field that keys names, and beside it
// each option, with "columns" where "format" was.
func recordOfFields(keys []string, fields map[string]any) jsonvalue.Object {
	record := jsonvalue.Object{Fields: map[string]any{"columns": jsonvalue.Object{Keys: writtenFields(keys), Fields: fields}}}
	for _, k := range keys {
		switch {
		case k == "format":
			record.Keys = append(record.Keys, "columns")
		case isOption(k):
			record.Keys = append(record.Keys, k)
			record.Fields[k] = fields[k]
		}
	}
	return record
}

// missingFormat is the error for a template object m with no string "format" and no "columns".
func missingFormat(m map[string]any) error {
	if _, written := m["format"]; written {
		return errors.New(`template object missing string "format"`)
	}
	return errors.New(`template object holds neither "format", as text does, nor "columns", as a record does`)
}
