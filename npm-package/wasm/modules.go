//go:build js && wasm

package main

import (
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"syscall/js"
	"testing/fstest"

	"github.com/larvit/fejkdata/data"
)

var shipped = data.Named()

func newBridge(names, files js.Value) (bridge, error) {
	layered, err := filesFS(files)
	if err != nil {
		return bridge{}, err
	}
	if names.IsNull() {
		return bridge{chosen: data.Modules(), files: layered}, nil
	}
	chosen, err := chosenModules(names)
	if err != nil {
		return bridge{}, err
	}
	return bridge{chosen: chosen, files: layered, every: append(data.Modules(), layered...)}, nil
}

// chosenModules is the modules the array names names, each with the modules it reads, once.
func chosenModules(names js.Value) ([]fs.FS, error) {
	var chosen []fs.FS
	var unknown []string
	for i := range names.Length() {
		modules, ok := shipped[names.Index(i).String()]
		if !ok {
			unknown = append(unknown, fmt.Sprintf("%q", names.Index(i).String()))
			continue
		}
		for _, m := range modules() {
			if !slices.Contains(chosen, m) {
				chosen = append(chosen, m)
			}
		}
	}
	if unknown != nil {
		return nil, fmt.Errorf("fejkdata: load: data names what isn't a shipped module: %s; the shipped modules are %s", strings.Join(unknown, ", "), shippedNames())
	}
	return chosen, nil
}

func shippedNames() string {
	names := make([]string, 0, len(shipped))
	for name := range shipped {
		names = append(names, name)
	}
	slices.Sort(names)
	return strings.Join(names, ", ")
}

// filesFS is the array of [path, bytes] pairs files as one module, or none where it is empty.
func filesFS(files js.Value) ([]fs.FS, error) {
	if files.Length() == 0 {
		return nil, nil
	}
	module := fstest.MapFS{}
	for i := range files.Length() {
		path, bytes := files.Index(i).Index(0).String(), files.Index(i).Index(1)
		if !fs.ValidPath(path) || path == "." {
			return nil, fmt.Errorf("fejkdata: load: files holds %q, which is no path; write one such as \"mydata/users.json\", with no leading / and no ..", path)
		}
		body := make([]byte, bytes.Length())
		js.CopyBytesToGo(body, bytes)
		module[path] = &fstest.MapFile{Data: body}
	}
	return []fs.FS{module}, nil
}
