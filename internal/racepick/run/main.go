// Command run runs the tests that internal/racepick lists under the race detector. It fails where a
// test that starts a goroutine isn't listed, or where the listed tests don't reach every goroutine's
// start and every lock. A second run, without the detector, measures by coverage what they reach,
// since one run with both takes about twice as long as the two.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"slices"
	"strings"

	"github.com/larvit/fejkdata/internal/racepick"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "racepick:", err)
		os.Exit(1)
	}
}

func run() error {
	picks := racepick.Picks()
	profile, err := os.CreateTemp("", "racepick-*.out")
	if err != nil {
		return err
	}
	defer os.Remove(profile.Name())
	defer profile.Close()
	cover, err := coverFlag(os.DirFS("."))
	if err != nil {
		return err
	}
	for _, flags := range [][]string{{"-race"}, {cover, "-coverprofile=" + profile.Name()}} {
		args := append([]string{"test", "-tags", "racepick"}, flags...)
		test := exec.Command("go", append(args, testArgs(picks)...)...)
		test.Stdout, test.Stderr = os.Stdout, os.Stderr
		if err := test.Run(); err != nil {
			return fmt.Errorf("go test %s: %w", flags[0], err)
		}
	}
	mistakes, err := check(os.DirFS("."), racepick.Module, picks, profile)
	if err != nil {
		return err
	}
	if len(mistakes) > 0 {
		return errors.New(strings.Join(mistakes, "\n"))
	}
	return nil
}

// testArgs is what go test takes to run picks. A listed name runs in every listed package that has it.
func testArgs(picks []racepick.Pick) []string {
	var names, dirs []string
	for _, p := range picks {
		names, dirs = append(names, p.Test), append(dirs, p.Dir)
	}
	return append([]string{"-run", "^(" + strings.Join(sorted(names), "|") + ")$"}, sorted(dirs)...)
}

func sorted(s []string) []string {
	slices.Sort(s)
	return slices.Compact(s)
}

// coverFlag counts coverage in the folders under root that hold a goroutine's start or a lock.
func coverFlag(root fs.FS) (string, error) {
	src, err := read(root)
	if err != nil {
		return "", err
	}
	var dirs []string
	for _, s := range src.sites {
		dirs = append(dirs, dirOf(s.file))
	}
	return "-coverpkg=" + strings.Join(sorted(dirs), ","), nil
}

// site is a goroutine's start, which is a go statement or a call to a Go method such as sync.WaitGroup's, or a lock.
type site struct {
	file      string
	line, col int
	what      string
	unhooked  bool // a goroutine's start in a function that doesn't call racepick.Workers
}

// source is what check reads from the Go files the build holds.
type source struct {
	sites []site
	funcs map[string]map[string][]ast.Node // the test files' functions and package variables, by folder and name
}

// check returns a line for each mistake, by profile, the listed tests' coverage:
//   - a goroutine's start in a function that doesn't call racepick.Workers
//   - a goroutine's start or a lock that the listed tests don't reach
//   - an unlisted test that starts a goroutine
//   - a listed test that doesn't exist
func check(root fs.FS, module string, picks []racepick.Pick, profile io.Reader) ([]string, error) {
	covered, err := coveredBlocks(profile)
	if err != nil {
		return nil, err
	}
	src, err := read(root)
	if err != nil {
		return nil, err
	}
	var mistakes []string
	for _, s := range src.sites {
		if s.unhooked {
			mistakes = append(mistakes, fmt.Sprintf("%s:%d: call racepick.Workers in the function that holds this %s, so a test that reaches it must be listed", s.file, s.line, s.what))
		}
		if !reached(covered[module+"/"+s.file], s) {
			mistakes = append(mistakes, fmt.Sprintf("%s:%d: no listed test reaches this %s: add one to internal/racepick/tests.txt", s.file, s.line, s.what))
		}
	}
	return append(mistakes, testMistakes(src.funcs, picks)...), nil
}

func testMistakes(funcs map[string]map[string][]ast.Node, picks []racepick.Pick) []string {
	var unlisted []string
	for dir, byName := range funcs {
		for name := range startingGoroutines(byName) {
			if isTest(name) && !slices.Contains(picks, racepick.Pick{Dir: dir, Test: name}) {
				unlisted = append(unlisted, fmt.Sprintf("%s %s starts a goroutine: add it to internal/racepick/tests.txt", dir, name))
			}
		}
	}
	slices.Sort(unlisted)
	return append(unlisted, missingTests(funcs, picks)...)
}

func missingTests(funcs map[string]map[string][]ast.Node, picks []racepick.Pick) []string {
	var missing []string
	for _, p := range picks {
		if !isTest(p.Test) || funcs[p.Dir][p.Test] == nil {
			missing = append(missing, fmt.Sprintf("%s %s is in internal/racepick/tests.txt, but no test has that name", p.Dir, p.Test))
		}
	}
	slices.Sort(missing)
	return missing
}

func isTest(name string) bool { return strings.HasPrefix(name, "Test") && name != "TestMain" }

// startingGoroutines is the names whose function or package variable starts a goroutine, or names one that does.
func startingGoroutines(funcs map[string][]ast.Node) map[string]bool {
	starting := map[string]bool{}
	for grew := true; grew; {
		grew = false
		for name, decls := range funcs {
			if !starting[name] && slices.ContainsFunc(decls, func(d ast.Node) bool { return starts(d, starting) }) {
				starting[name], grew = true, true
			}
		}
	}
	return starting
}

func starts(decl ast.Node, starting map[string]bool) bool {
	found := false
	ast.Inspect(decl, func(n ast.Node) bool {
		what, _ := siteOf(n)
		name, isName := n.(*ast.Ident)
		found = found || what == goroutine || isName && starting[name.Name]
		return !found
	})
	return found
}

// read is the sites and test functions of the Go files under root that a build with the racepick
// tag holds, as go test ./... takes them: not those under testdata, or a folder whose name starts with . or _.
func read(root fs.FS) (source, error) {
	r := reader{root: root, build: build.Default, fset: token.NewFileSet(), src: source{funcs: map[string]map[string][]ast.Node{}}}
	r.build.BuildTags = []string{"racepick"}
	r.build.JoinPath = path.Join
	r.build.OpenFile = func(name string) (io.ReadCloser, error) { return root.Open(name) }
	err := fs.WalkDir(root, ".", r.visit)
	return r.src, err
}

type reader struct {
	root  fs.FS
	build build.Context
	fset  *token.FileSet
	src   source
}

func (r *reader) visit(file string, entry fs.DirEntry, err error) error {
	switch {
	case err != nil:
		return err
	case entry.IsDir() && skipped(file, entry.Name()):
		return fs.SkipDir
	case entry.IsDir() || !strings.HasSuffix(file, ".go"):
		return nil
	}
	return r.add(file)
}

func skipped(dir, name string) bool {
	return dir != "." && (name == "testdata" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_"))
}

// add reads file where the build holds it.
func (r *reader) add(file string) error {
	if built, err := r.build.MatchFile(path.Dir(file), path.Base(file)); err != nil || !built {
		return err
	}
	text, err := fs.ReadFile(r.root, file)
	if err != nil {
		return err
	}
	parsed, err := parser.ParseFile(r.fset, file, text, 0)
	if err != nil {
		return err
	}
	if strings.HasSuffix(file, "_test.go") {
		r.src.addFuncs(dirOf(file), parsed)
	} else {
		r.src.addSites(r.fset, file, parsed)
	}
	return nil
}

func dirOf(file string) string {
	if dir := path.Dir(file); dir != "." {
		return "./" + dir
	}
	return "."
}

func (s *source) addFuncs(dir string, file *ast.File) {
	if s.funcs[dir] == nil {
		s.funcs[dir] = map[string][]ast.Node{}
	}
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			s.funcs[dir][d.Name.Name] = append(s.funcs[dir][d.Name.Name], d)
		case *ast.GenDecl:
			addVariables(s.funcs[dir], d)
		}
	}
}

// addVariables adds each name d declares, save _, which every function may write.
func addVariables(byName map[string][]ast.Node, d *ast.GenDecl) {
	for _, spec := range d.Specs {
		v, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		for _, name := range v.Names {
			if name.Name != "_" {
				byName[name.Name] = append(byName[name.Name], v)
			}
		}
	}
}

func (s *source) addSites(fset *token.FileSet, file string, parsed *ast.File) {
	for _, decl := range parsed.Decls {
		hooked := callsWorkers(decl)
		ast.Inspect(decl, func(n ast.Node) bool {
			if what, at := siteOf(n); what != "" {
				position := fset.Position(at)
				s.sites = append(s.sites, site{file, position.Line, position.Column, what, what == goroutine && !hooked})
			}
			return true
		})
	}
}

func callsWorkers(decl ast.Decl) bool {
	found := false
	ast.Inspect(decl, func(n ast.Node) bool {
		selector, ok := n.(*ast.SelectorExpr)
		found = found || ok && selector.Sel.Name == "Workers"
		return !found
	})
	return found
}

const goroutine = "goroutine's start"

// siteOf returns what n does, start a goroutine or take a lock, and the position coverage counts it
// at. It returns an empty string for any other node.
func siteOf(n ast.Node) (string, token.Pos) {
	if g, ok := n.(*ast.GoStmt); ok {
		return goroutine, g.Pos()
	}
	call, ok := n.(*ast.CallExpr)
	if !ok {
		return "", token.NoPos
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", token.NoPos
	}
	switch selector.Sel.Name {
	case "Go":
		return goroutine, call.Pos()
	case "Lock", "RLock", "Do":
		return "lock", call.Pos()
	case "OnceFunc", "OnceValue", "OnceValues":
		return "lock", onceAt(call)
	}
	return "", token.NoPos
}

// onceAt is where coverage counts a sync.OnceValue and its like: in the function it takes, since
// coverage doesn't count anything outside a function, such as a package's variable.
func onceAt(call *ast.CallExpr) token.Pos {
	if len(call.Args) == 1 {
		if f, ok := call.Args[0].(*ast.FuncLit); ok && len(f.Body.List) > 0 {
			return f.Body.List[0].Pos()
		}
	}
	return call.Pos()
}

// block is a stretch of a file that a run reached.
type block struct{ fromLine, fromCol, toLine, toCol int }

// coveredBlocks is each file's blocks that profile counts above zero.
func coveredBlocks(profile io.Reader) (map[string][]block, error) {
	covered := map[string][]block{}
	lines := bufio.NewScanner(profile)
	for lines.Scan() {
		if strings.HasPrefix(lines.Text(), "mode:") {
			continue
		}
		colon := strings.LastIndex(lines.Text(), ":")
		var b block
		var statements, count int
		if colon < 0 {
			return nil, fmt.Errorf("coverage line %q names no file", lines.Text())
		}
		if _, err := fmt.Sscanf(lines.Text()[colon+1:], "%d.%d,%d.%d %d %d", &b.fromLine, &b.fromCol, &b.toLine, &b.toCol, &statements, &count); err != nil {
			return nil, fmt.Errorf("coverage line %q: %w", lines.Text(), err)
		}
		if count > 0 {
			covered[lines.Text()[:colon]] = append(covered[lines.Text()[:colon]], b)
		}
	}
	return covered, lines.Err()
}

func reached(blocks []block, s site) bool {
	return slices.ContainsFunc(blocks, func(b block) bool {
		return (s.line > b.fromLine || s.line == b.fromLine && s.col >= b.fromCol) &&
			(s.line < b.toLine || s.line == b.toLine && s.col < b.toCol)
	})
}
