//go:build js && wasm

package main

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"slices"

	"github.com/larvit/fejkdata"
)

// kindError is an error whose kind is known where it arises.
type kindError struct {
	kind string
	err  error
}

func (e kindError) Error() string { return e.err.Error() }

func misuse(format string, args ...any) error {
	return kindError{"misuse", fmt.Errorf(format, args...)}
}

// failure is {error, kind, exitCode} for err. retry redoes over other modules the step that gave
// err. The exit code is 2 where the CLI would call err misuse.
func (b bridge) failure(err error, retry func([]fs.FS) error) map[string]any {
	kind, note := b.kindOf(err, retry)
	exitCode := 1
	if kind == "misuse" || note != "" {
		exitCode = 2
	}
	return map[string]any{"error": err.Error() + note, "kind": kind, "exitCode": exitCode}
}

// kindOf is the kind of err, and a note to add to its message: internal where fejkdata broke one of its
// own invariants, limit where the rows a
// dataset's entries read of each other pass 512 MB, load where the data fails to load,
// or where retry fails over the modules data chose and passes once every shipped module is
// loaded, else misuse. A retry that passes over the chosen modules replaced what failed, as
// --repeat replaces a template's own repeat.
func (b bridge) kindOf(err error, retry func([]fs.FS) error) (string, string) {
	if kind, known := errorKind(err); known {
		return kind, ""
	}
	if b.every != nil && retry(b.modules()) != nil && retry(b.every) == nil {
		return "load", b.addition(retry)
	}
	return "misuse", ""
}

// errorKind is the kind err names by itself, and whether it names one.
func errorKind(err error) (string, bool) {
	var known kindError
	switch {
	case errors.As(err, &known):
		return known.kind, true
	case errors.Is(err, fejkdata.ErrInternal):
		return "internal", true
	case errors.Is(err, fejkdata.ErrReadRows):
		return "limit", true
	case errors.Is(err, fejkdata.ErrLoad):
		return "load", true
	}
	return "", false
}

// addition is a note naming the shipped module that lets retry pass once added to the modules
// data chose, trying the modules that load fewest first.
func (b bridge) addition(retry func([]fs.FS) error) string {
	for _, name := range byLoaded() {
		modules := slices.Clone(b.chosen)
		for _, m := range shipped[name]() {
			if !slices.Contains(modules, m) {
				modules = append(modules, m)
			}
		}
		if retry(append(modules, b.files...)) == nil {
			return fmt.Sprintf("; add %q to load's data", name)
		}
	}
	return "; load's data leaves out more than one module this reads"
}

// byLoaded is the shipped modules' names, by how many modules each loads, then by name.
func byLoaded() []string {
	names := make([]string, 0, len(shipped))
	for name := range shipped {
		names = append(names, name)
	}
	slices.SortFunc(names, func(a, b string) int {
		return cmp.Or(cmp.Compare(len(shipped[a]()), len(shipped[b]())), cmp.Compare(a, b))
	})
	return names
}
