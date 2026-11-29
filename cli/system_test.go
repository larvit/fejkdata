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
