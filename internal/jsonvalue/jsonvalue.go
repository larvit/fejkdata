// Package jsonvalue holds a decoded JSON value whose numbers keep the text they are written in.
package jsonvalue

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Value is a JSON value that only Decode, String and SortedObject make, so a template never
// compiles from a value encoding/json decoded with its numbers as float64. The zero Value is JSON null.
type Value struct{ v any }

// Object is a JSON object: its fields by key, and its keys in the order written. A key written
// twice, which Decode reports, keeps its first place and its last value.
type Object struct {
	Keys   []string
	Fields map[string]any
}

// RepeatedKey is the mistake of an object writing Key twice: a reader could take either value.
type RepeatedKey struct{ Key string }

func (e *RepeatedKey) Error() string {
	return fmt.Sprintf("%q is written twice in one object; keep one", e.Key)
}

// Decode decodes one JSON value, keeping each number as the json.Number it is written as and each
// object's keys in the order written. Each key an object writes twice is a *RepeatedKey in err,
// under the keys and list items that lead to the object, and then the value is still returned.
func Decode(b []byte) (Value, error) {
	if !json.Valid(b) {
		var v any
		return Value{}, located(b, json.Unmarshal(b, &v))
	}
	p := parser{b: b}
	v := Value{p.value()}
	return v, p.err()
}

// parser reads JSON that json.Valid passed, so it checks no syntax. It allocates less than
// json.Decoder's tokens do, which New's allocation gate holds it to.
type parser struct {
	b        []byte
	i        int
	repeated []repeat
}

// repeat is a key written twice, and the places that lead to its object, the innermost first. The
// places are joined once, at the end, since formatting them at each level would copy them again.
type repeat struct {
	key    RepeatedKey
	places []string
}

func (p *parser) err() error {
	errs := make([]error, len(p.repeated))
	for i := range p.repeated {
		r := &p.repeated[i]
		errs[i] = &r.key
		if len(r.places) > 0 {
			slices.Reverse(r.places)
			errs[i] = fmt.Errorf("%s: %w", strings.Join(r.places, ": "), errs[i])
		}
	}
	return errors.Join(errs...)
}

// space steps past whitespace before a value, a key, a colon, a comma or a closing bracket, one
// of which always follows.
func (p *parser) space() {
	for bytes.IndexByte([]byte(" \t\r\n"), p.b[p.i]) >= 0 {
		p.i++
	}
}

// value reads the next value, after any whitespace.
func (p *parser) value() any {
	p.space()
	switch p.b[p.i] {
	case '{':
		return p.object()
	case '[':
		return p.list()
	case '"':
		return p.str()
	case 't':
		p.i += len("true")
		return true
	case 'f':
		p.i += len("false")
		return false
	case 'n':
		p.i += len("null")
		return nil
	}
	return p.number()
}

func (p *parser) object() Object {
	o := Object{Fields: map[string]any{}}
	var reported map[string]bool
	for p.i++; !p.closes('}'); {
		key := p.str()
		p.space()
		p.i++
		if _, twice := o.Fields[key]; !twice {
			o.Keys = append(o.Keys, key)
		} else if !reported[key] {
			if reported == nil {
				reported = map[string]bool{}
			}
			reported[key] = true
			p.repeated = append(p.repeated, repeat{key: RepeatedKey{key}})
		}
		before := len(p.repeated)
		o.Fields[key] = p.value()
		if len(p.repeated) > before {
			p.within(before, strconv.Quote(key))
		}
	}
	return o
}

// within puts each repeat in p.repeated from index before on inside place.
func (p *parser) within(before int, place string) {
	for i := before; i < len(p.repeated); i++ {
		p.repeated[i].places = append(p.repeated[i].places, place)
	}
}

func (p *parser) list() []any {
	list := []any{}
	for p.i++; !p.closes(']'); {
		before := len(p.repeated)
		list = append(list, p.value())
		if len(p.repeated) > before {
			p.within(before, "item "+strconv.Itoa(len(list)))
		}
	}
	return list
}

// closes steps past whitespace and a comma to the next member, or past end where the object or
// list ends there.
func (p *parser) closes(end byte) bool {
	p.space()
	if p.b[p.i] == ',' {
		p.i++
		p.space()
	}
	if p.b[p.i] != end {
		return false
	}
	p.i++
	return true
}

func (p *parser) str() string {
	start, escaped := p.i, false
	for p.i++; p.b[p.i] != '"'; p.i++ {
		if p.b[p.i] == '\\' {
			escaped = true
			p.i++
		}
	}
	p.i++
	if raw := p.b[start+1 : p.i-1]; !escaped && utf8.Valid(raw) {
		return string(raw)
	}
	var s string
	_ = json.Unmarshal(p.b[start:p.i], &s)
	return s
}

func (p *parser) number() json.Number {
	start := p.i
	for p.i < len(p.b) && bytes.IndexByte([]byte("+-.eE0123456789"), p.b[p.i]) >= 0 {
		p.i++
	}
	return json.Number(p.b[start:p.i])
}

// located prefixes a syntax error with the line and column where decoding stopped.
func located(b []byte, err error) error {
	var syntax *json.SyntaxError
	if !errors.As(err, &syntax) {
		return err
	}
	before := b[:max(syntax.Offset-1, 0)]
	line := bytes.Count(before, []byte("\n")) + 1
	column := utf8.RuneCount(before[bytes.LastIndexByte(before, '\n')+1:]) + 1
	return fmt.Errorf("line %d, column %d: %w", line, column, err)
}

// String is the JSON string s.
func String(s string) Value { return Value{s} }

// SortedObject is the JSON object holding fields, its keys in name order.
func SortedObject(fields map[string]Value) Value {
	o := Object{Fields: make(map[string]any, len(fields))}
	for k, f := range fields {
		o.Keys = append(o.Keys, k)
		o.Fields[k] = f.v
	}
	slices.Sort(o.Keys)
	return Value{o}
}

// Any is the value as Decode gives it: an Object, []any, string, json.Number, bool or nil.
func (v Value) Any() any { return v.v }

// Fields is the fields of v where v is an Object.
func Fields(v any) (fields map[string]any, isObject bool) {
	o, isObject := v.(Object)
	return o.Fields, isObject
}

// Kind names the kind of a value as Any gives it, in the data format's own terms, such as
// "a number" or "a list".
func Kind(v any) string {
	switch v.(type) {
	case json.Number:
		return "a number"
	case bool:
		return "a boolean"
	case string:
		return "a string"
	case []any:
		return "a list"
	case Object:
		return "an object"
	case nil:
		return "null"
	}
	return fmt.Sprintf("%T", v)
}

// Compact writes v, a value as Any gives it, as JSON on one line: an object's keys in the order
// written, with <, > and & as they are, where encoding/json would escape them.
func Compact(v any) string {
	var b bytes.Buffer
	writeCompact(&b, v)
	return b.String()
}

func writeCompact(b *bytes.Buffer, v any) {
	switch v := v.(type) {
	case Object:
		b.WriteByte('{')
		for i, k := range v.Keys {
			writeItem(b, i, k)
			b.WriteByte(':')
			writeCompact(b, v.Fields[k])
		}
		b.WriteByte('}')
	case []any:
		b.WriteByte('[')
		for i, item := range v {
			writeItem(b, i, item)
		}
		b.WriteByte(']')
	default:
		enc := json.NewEncoder(b)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(v) // a string, number, boolean or null that Any gives always encodes
		b.Truncate(b.Len() - 1)
	}
}

// writeItem writes the item at index i of a list, or a key of an object, after a comma where it is not the first.
func writeItem(b *bytes.Buffer, i int, item any) {
	if i > 0 {
		b.WriteByte(',')
	}
	writeCompact(b, item)
}

// Without is o as a Value, without the fields that keys names.
func (o Object) Without(keys ...string) Value { return Value{o}.Without(keys...) }

// Without is v without the fields that keys names, where v is an object; any other v is
// returned as it is.
func (v Value) Without(keys ...string) Value {
	o, isObject := v.v.(Object)
	if !isObject {
		return v
	}
	kept := Object{Fields: make(map[string]any, len(o.Fields))}
	for _, k := range o.Keys {
		if !slices.Contains(keys, k) {
			kept.Keys = append(kept.Keys, k)
			kept.Fields[k] = o.Fields[k]
		}
	}
	return Value{kept}
}
