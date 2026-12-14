package fejkdata

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// readmeGoBlocks says how to run each README go block: a marker only that block holds, whether it
// is built without running, the arguments of a run, and what a run prints.
var readmeGoBlocks = []struct {
	marker      string
	compileOnly bool
	fill        string
	args        []string
	prints      []string
}{
	{marker: "func TestSignup", prints: []string{"ok"}},
	{marker: "paths := f.List()", compileOnly: true},
	{marker: "fejkdata.NewRecordWriter(os.Stdout, fejkdata.CSV{})", prints: []string{"birthdate,first,last"}},
	{marker: "f.Write(os.Stdout", prints: []string{"id,name\n1,"}},
	{marker: "type Address struct", fill: "User"},
	{marker: "f.WriteEach(", prints: []string{`INSERT INTO "customers"`, `INSERT INTO "orders"`}},
	{marker: "fejkdata.FakeRun(", prints: []string{`INSERT INTO "customers"`, `INSERT INTO "orders"`}},
	{marker: "cli.Main(", args: []string{"--version"}, prints: []string{"fejkdata"}},
}

var (
	readmeGoQualifiers = map[string]string{
		"fejkdata": `"github.com/larvit/fejkdata"`,
		"svse":     `svse "github.com/larvit/fejkdata/data/sv_SE"`,
		"io":       `"io"`,
		"os":       `"os"`,
		"time":     `"time"`,
		"log":      `"log"`,
	}
	qualifierUse = regexp.MustCompile(`\b([a-z]+)\.[A-Za-z]`)
	unusedLine   = regexp.MustCompile(`declared and not used`)
)

const readmeGoPrelude = `
var (
	user struct{}
	arg  string
)

func must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}
`

const readmeGoNew = "must(fejkdata.New(fejkdata.WithDataFS(svse.Modules()...), fejkdata.WithSeed(1), fejkdata.WithToday(time.Now())))"

func readmeGoFile(block, fill string) (name, src string) {
	switch {
	case strings.HasPrefix(block, "package "):
		name = "main.go"
		if strings.Contains(block, "func Test") {
			name = "block_test.go"
		}
		return name, block
	case strings.HasPrefix(block, "type "):
		return "main.go", readmeGoSource(nil, block+"\nfunc main() {\n\tf := "+readmeGoNew+"\n\tif err := f.FakeStruct(&"+fill+"{}); err != nil {\n\t\tlog.Fatal(err)\n\t}\n}\n")
	}
	var imports []string
	if strings.HasPrefix(block, "import (") {
		end := strings.Index(block, "\n)\n")
		imports = readmeGoImportSpecs(block[len("import ("):end])
		block = block[end+len("\n)\n"):]
	}
	body := block
	if regexp.MustCompile(`\bf\.`).MatchString(block) {
		body = "f := " + readmeGoNew + "\n" + block
	}
	last := "nil"
	if strings.Contains(block, "\nerr := ") {
		last = "err"
	}
	main := "func main() {\n\tif err := run(); err != nil {\n\t\tlog.Fatal(err)\n\t}\n}\n\nfunc run() error {\n" + body + "\n\treturn " + last + "\n}\n"
	return "main.go", readmeGoSource(imports, main)
}

func readmeGoImportSpecs(block string) []string {
	var specs []string
	for _, line := range strings.Split(block, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			specs = append(specs, line)
		}
	}
	return specs
}

func readmeGoSource(imports []string, rest string) string {
	rest += readmeGoPrelude
	have := map[string]bool{}
	for _, spec := range imports {
		have[spec] = true
	}
	for _, m := range qualifierUse.FindAllStringSubmatch(rest+strings.Join(imports, "\n"), -1) {
		if spec, ok := readmeGoQualifiers[m[1]]; ok && !have[spec] {
			have[spec] = true
			imports = append(imports, spec)
		}
	}
	return "package main\n\nimport (\n\t" + strings.Join(imports, "\n\t") + "\n)\n\n" + rest
}

func readmeGoSources(t *testing.T) []string {
	t.Helper()
	var blocks []string
	for _, m := range goBlock.FindAllStringSubmatch(readme(t), -1) {
		blocks = append(blocks, m[1])
	}
	return blocks
}

func readmeGoLinkedTemplateFiles(t *testing.T) map[string]string {
	t.Helper()
	section := readmeSection(t, readme(t), "### Linked templates")
	blocks := jsonBlock.FindAllStringSubmatch(section, -1)
	if len(blocks) != 3 {
		t.Fatalf("the Linked templates section holds %d json blocks, want customers, orders and the dataset", len(blocks))
	}
	return map[string]string{"customers": blocks[0][1], "orders": blocks[1][1]}
}

func readmeGoModule(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(packageDir(t).Dir)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	gomod := "module readmeexamples\n\ngo 1.22\n\nrequire github.com/larvit/fejkdata v0.0.0\n\nreplace github.com/larvit/fejkdata => " + root + "\n"
	for name, content := range map[string]string{"go.mod": gomod} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for name, content := range readmeGoLinkedTemplateFiles(t) {
		if err := os.MkdirAll(filepath.Join(dir, "shop"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "shop", name+".json"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func goTool(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod", "GOTOOLCHAIN=local")
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	return out.String(), err
}

func readmeGoOtherErrors(out string) string {
	var rest []string
	for _, line := range strings.Split(out, "\n") {
		if line != "" && !strings.HasPrefix(line, "#") && !unusedLine.MatchString(line) {
			rest = append(rest, line)
		}
	}
	return strings.Join(rest, "\n")
}

func TestReadmeGoBlocksBuildAndRun(t *testing.T) {
	module := readmeGoModule(t)
	blocks := readmeGoSources(t)
	if len(blocks) != len(readmeGoBlocks) {
		t.Fatalf("README holds %d go blocks, readmeGoBlocks describes %d", len(blocks), len(readmeGoBlocks))
	}
	used := map[int]bool{}
	for i, block := range blocks {
		spec := -1
		for j, b := range readmeGoBlocks {
			if strings.Contains(block, b.marker) {
				if spec >= 0 {
					t.Fatalf("README's go block %d holds the markers of entries %d and %d of readmeGoBlocks", i+1, spec, j)
				}
				spec = j
			}
		}
		if spec < 0 || used[spec] {
			t.Fatalf("README's go block %d has no entry of its own in readmeGoBlocks: %.60q", i+1, block)
		}
		used[spec] = true
		b := readmeGoBlocks[spec]
		dir := fmt.Sprintf("block%d", i+1)
		name, src := readmeGoFile(block, b.fill)
		if err := os.MkdirAll(filepath.Join(module, dir), 0o755); err != nil {
			t.Fatal(err)
		}
		files := map[string]string{name: src}
		if strings.Contains(src, "//go:embed *.json") {
			files["customer.json"] = `{ "format": "x" }`
		}
		for file, content := range files {
			if err := os.WriteFile(filepath.Join(module, dir, file), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		t.Run(dir, func(t *testing.T) {
			t.Parallel()
			var out string
			var err error
			switch {
			case b.compileOnly:
				out, err = goTool(t, module, "build", "-gcflags=-e", "-o", os.DevNull, "./"+dir)
				if rest := readmeGoOtherErrors(out); rest != "" {
					t.Fatalf("README's go block %d does not compile:\n%s\n%s", i+1, rest, src)
				}
				return
			case strings.HasSuffix(name, "_test.go"):
				out, err = goTool(t, module, "test", "./"+dir)
			default:
				out, err = goTool(t, module, append([]string{"run", "./" + dir}, b.args...)...)
			}
			if err != nil {
				t.Fatalf("README's go block %d fails: %v\n%s\n%s", i+1, err, out, src)
			}
			for _, want := range b.prints {
				if !strings.Contains(out, want) {
					t.Errorf("README's go block %d prints %q, want %q", i+1, out, want)
				}
			}
		})
	}
}
