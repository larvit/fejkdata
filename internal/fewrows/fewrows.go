// Package fewrows lowers how many rows a dataset's entries hold. The npm package's WebAssembly,
// npm-package/wasm, is its one caller. It is a package of its own since that one builds for
// js/wasm alone, where go test doesn't run.
package fewrows

import (
	"encoding/json"
	"math"
	"strconv"

	"github.com/larvit/fejkdata"
)

// Of is template with the "repeat" of each of its dataset's entries at most most. It returns
// template itself where no entry holds more, or where DeclaresDataset refuses it, since a copy
// built from maps keeps only the last value of a key written twice. A repeat that no run takes,
// such as 1001.5, stays, so a load of the result still reports it.
func Of(template string, most int) string {
	if _, err := fejkdata.DeclaresDataset(template); err != nil {
		return template
	}
	top := objectOf([]byte(template))
	entries := objectOf(top["dataset"])
	lowered := false
	for name, text := range entries {
		entry := objectOf(text)
		if repeat := countOf(entry["repeat"]); repeat > float64(most) {
			entry["repeat"] = json.RawMessage(strconv.Itoa(most))
			entries[name] = textOf(entry)
			lowered = true
		}
	}
	if !lowered {
		return template
	}
	top["dataset"] = textOf(entries)
	return string(textOf(top))
}

// countOf is the count that text holds, or 0 where a run takes no such count.
func countOf(text json.RawMessage) float64 {
	var count float64
	if json.Unmarshal(text, &count) != nil || count != math.Trunc(count) || count > fejkdata.MaxRunRepeat {
		return 0
	}
	return count
}

// objectOf is the object that text holds, or nil where it holds none.
func objectOf(text []byte) map[string]json.RawMessage {
	var object map[string]json.RawMessage
	if json.Unmarshal(text, &object) != nil {
		return nil
	}
	return object
}

// textOf is object as JSON text. Its values came from JSON text, so it can't fail.
func textOf(object map[string]json.RawMessage) json.RawMessage {
	text, _ := json.Marshal(object)
	return text
}
