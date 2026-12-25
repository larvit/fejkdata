package jsonvalue

import (
	"encoding/json"
	"errors"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestDecodeNamesTheLineAndColumnOfASyntaxError(t *testing.T) {
	for _, c := range []struct{ name, in, want string }{
		{"a trailing comma", "{\"a\": 1,}", "line 1, column 9: invalid character '}' looking for beginning of object key string"},
		{"a missing comma on the third line", "{\n  \"a\": 1\n  \"b\": 2\n}", "line 3, column 3: invalid character '\"' after object key:value pair"},
		{"an empty input", "", "line 1, column 1: unexpected end of JSON input"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if _, err := Decode([]byte(c.in)); err == nil || err.Error() != c.want {
				t.Errorf("Decode(%q) = %v, want %q", c.in, err, c.want)
			}
		})
	}
}

func TestDecodeKeepsAnObjectsKeysInTheOrderWritten(t *testing.T) {
	v, err := Decode([]byte(`{"b": 1, "a": {"z": [{"y": null, "x": true}], "c": "s"}}`))
	if err != nil {
		t.Fatal(err)
	}
	top := v.Any().(Object)
	if got := strings.Join(top.Keys, " "); got != "b a" {
		t.Errorf("top keys = %q, want \"b a\"", got)
	}
	a := top.Fields["a"].(Object)
	if got := strings.Join(a.Keys, " "); got != "z c" {
		t.Errorf("a's keys = %q, want \"z c\"", got)
	}
	inList := a.Fields["z"].([]any)[0].(Object)
	if got := strings.Join(inList.Keys, " "); got != "y x" {
		t.Errorf("keys of the object in a list = %q, want \"y x\"", got)
	}
}

func TestDecodeReportsEveryKeyWrittenTwiceWithItsPlace(t *testing.T) {
	v, err := Decode([]byte(`{"a": [1, {"x": 1, "x": 2, "x": 3}], "b": {"c": 1, "c": 2}, "a": 0}`))
	want := `"a": item 2: "x" is written twice in one object; keep one` + "\n" +
		`"b": "c" is written twice in one object; keep one` + "\n" +
		`"a" is written twice in one object; keep one`
	if err == nil || err.Error() != want {
		t.Fatalf("Decode error = %v, want %q", err, want)
	}
	var repeated *RepeatedKey
	if !errors.As(err, &repeated) {
		t.Errorf("the error %v should be a *RepeatedKey", err)
	}
	top := v.Any().(Object)
	if got := strings.Join(top.Keys, " "); got != "a b" || top.Fields["a"] != json.Number("0") {
		t.Errorf("keys %q and a = %v, want a b and 0: a repeated key keeps its first place and last value", got, top.Fields["a"])
	}
}

// TestDecodeFormatsEachRepeatedKeysPlaceOnce doubles the depth of an object that writes a key twice
// at each level. The places to name double in number and in length, so their text takes four times
// the bytes, and formatting each again at every level would take eight.
func TestDecodeFormatsEachRepeatedKeysPlaceOnce(t *testing.T) {
	allocated := func(depth int) float64 {
		b := []byte(strings.Repeat(`{"a":1,"a":`, depth) + "1" + strings.Repeat("}", depth))
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		_, err := Decode(b)
		runtime.ReadMemStats(&after)
		if err == nil {
			t.Fatalf("Decode of %d repeated keys = nil error", depth)
		}
		return float64(after.TotalAlloc - before.TotalAlloc)
	}
	if small, large := allocated(250), allocated(500); large > 6*small {
		t.Errorf("twice the depth allocated %.0f bytes, over 6 times the %.0f", large, small)
	}
}

func TestDecodeOfASyntaxErrorIsNoRepeatedKey(t *testing.T) {
	var repeated *RepeatedKey
	if _, err := Decode([]byte(`{"a": 1, "a": }`)); err == nil || errors.As(err, &repeated) {
		t.Errorf("Decode error = %v, want a syntax error only", err)
	}
}

func TestSortedObjectListsItsKeysInNameOrder(t *testing.T) {
	o := SortedObject(map[string]Value{"b": String("1"), "a": String("2")}).Any().(Object)
	if got := strings.Join(o.Keys, " "); got != "a b" || o.Fields["b"] != "1" {
		t.Errorf("SortedObject = %v, want keys a b and b holding 1", o)
	}
}

func TestDecodeReadsEveryValueAsEncodingJSONDoes(t *testing.T) {
	for _, in := range []string{
		`null`, ` true `, "\tfalse\n", `0`, `-1.5e+3`, `1E-2`, `""`, `"a b"`, `"a\"b\\"`, `"å😀\n"`,
		"\"\xff\"", `[]`, `[ ]`, `{}`, `{ }`, `[1,"a",null,true,[],{}]`, " [ 1 , [ 2 , 3 ] , { \"a\" : [ ] } ] ",
		`{"a":{"b":{"c":[1,{"d":"e\\"}]}},"f\"g":-0.0,"":null}`, "{\r\n\t\"k\" :\t\"v\"\r\n}",
	} {
		got, err := Decode([]byte(in))
		if err != nil {
			t.Fatalf("%q: %v", in, err)
		}
		dec := json.NewDecoder(strings.NewReader(in))
		dec.UseNumber()
		var want any
		if err := dec.Decode(&want); err != nil {
			t.Fatalf("%q: %v", in, err)
		}
		if g := plain(got.Any()); !reflect.DeepEqual(g, want) {
			t.Errorf("%q: got %#v, want %#v", in, g, want)
		}
	}
}

// plain is v with each Object replaced by its fields, as encoding/json decodes an object.
func plain(v any) any {
	switch v := v.(type) {
	case Object:
		m := map[string]any{}
		for k, f := range v.Fields {
			m[k] = plain(f)
		}
		return m
	case []any:
		list := make([]any, len(v))
		for i, e := range v {
			list[i] = plain(e)
		}
		return list
	}
	return v
}
