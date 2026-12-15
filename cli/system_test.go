package cli

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

type memoryFile struct {
	bytes.Buffer
	closed bool
}

func (f *memoryFile) Close() error { f.closed = true; return nil }

func TestOutDirWritesThroughTheSystemItIsGiven(t *testing.T) {
	files := map[string]*memoryFile{}
	sys := machine(1, testDay)
	sys.create = func(folder, name string) (io.WriteCloser, error) {
		files[folder+"|"+name] = &memoryFile{}
		return files[folder+"|"+name], nil
	}
	var out, errb bytes.Buffer
	args := []string{"--no-shipped-data", "-d", emitDir(t), "--format", "csv", "--out-dir", "nowhere", "--emit", "products=1"}

	code := run("fejkdata", nil, args, sys, nil, &out, &errb)

	if code != 0 || out.String() != "" {
		t.Fatalf("run = %d, stdout %q, stderr %q, want 0 and nothing on stdout", code, out.String(), errb.String())
	}
	file := files["nowhere|products.csv"]
	if file == nil || !file.closed || !strings.HasPrefix(file.String(), "sku\n") {
		t.Errorf("files = %v, want products.csv created in nowhere, written from its header and closed", files)
	}
}

func TestAnOperandIsAFileWhereTheSystemSaysSo(t *testing.T) {
	sys := machine(1, testDay)
	sys.isFile = func(name string) bool { return name == "people.json" }
	var out, errb bytes.Buffer

	code := run("fejkdata", nil, []string{"people.json"}, sys, nil, &out, &errb)

	if want := "read a file from stdin: fejkdata < people.json"; code != 2 || !strings.Contains(errb.String(), want) {
		t.Errorf("run = %d, stderr %q, want 2 naming %q", code, errb.String(), want)
	}
}

func TestOutDirClosesAnEntrysFileBeforeItCreatesTheNext(t *testing.T) {
	var files []*memoryFile
	sys := machine(1, testDay)
	sys.create = func(_, name string) (io.WriteCloser, error) {
		for _, earlier := range files {
			if !earlier.closed {
				t.Errorf("%s is created while an earlier entry's file is open", name)
			}
		}
		files = append(files, &memoryFile{})
		return files[len(files)-1], nil
	}
	stdin := `{ "output": "csv", "dataset": { "a": { "columns": { "x": "1" } }, "b": { "columns": { "x": "2" } }, "c": { "columns": { "x": "3" } } } }`
	var out, errb bytes.Buffer

	code := run("fejkdata", nil, []string{"--no-shipped-data", "--out-dir", "nowhere"}, sys, strings.NewReader(stdin), &out, &errb)

	if code != 0 || len(files) != 3 || !files[2].closed {
		t.Errorf("run = %d, %d files, stderr %q; want 0 and three files, the last closed", code, len(files), errb.String())
	}
}
