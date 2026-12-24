//go:build js && wasm

// Command wasm is fejkdata built to WebAssembly for the npm package. It hands index.js the
// functions check, render, fake, records and paths, and reads the library's public API, the
// CLI's Execute, parsers and record drawer, and internal/fewrows. Each function takes load's data and files first
// and doesn't keep anything after it returns, so the memory a load's files take is JavaScript's
// to free.
package main

import (
	"errors"
	"io/fs"
	"strings"
	"syscall/js"
	"time"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/cli"
)

func main() {
	js.Global().Call("__fejkdataRun", map[string]any{
		"check":   js.FuncOf(opened(check)),
		"render":  js.FuncOf(opened(bridge.render)),
		"fake":    js.FuncOf(opened(bridge.fake)),
		"records": js.FuncOf(opened(bridge.records)),
		"paths":   js.FuncOf(opened(bridge.paths)),
	})
	select {}
}

// opened builds the bridge over the data and files a call starts with, and runs call over it
// with the arguments after them. It returns {error, kind, exitCode} where it refuses data or files.
func opened(call func(bridge, []js.Value) any) func(js.Value, []js.Value) any {
	return func(_ js.Value, args []js.Value) any {
		b, err := newBridge(args[0], args[1])
		if err != nil {
			return map[string]any{"error": err.Error(), "kind": "misuse", "exitCode": 2}
		}
		return call(b, args[2:])
	}
}

// check returns {} where load's files load over the modules data chose, else {error, kind,
// exitCode}.
func check(b bridge, _ []js.Value) any {
	if b.files == nil {
		return map[string]any{}
	}
	_, err := fejkdata.New(fejkdata.WithDataFS(b.modules()...), fejkdata.WithSeed(0), fejkdata.WithToday(anyDay))
	if err != nil {
		return b.failure(err, func([]fs.FS) error { return err })
	}
	return map[string]any{}
}

// bridge holds the modules a call reads: those load's data chose, then the files over them.
type bridge struct {
	chosen, files []fs.FS
	// every is each shipped module with the files, set where data names the modules.
	every []fs.FS
}

func (b bridge) modules() []fs.FS {
	return append(append([]fs.FS{}, b.chosen...), b.files...)
}

// render(seed, today, repeat, format, template) runs the CLI, with --repeat and --format where
// the caller gave the option: without them an object template's own "repeat" and "output" hold.
// It returns {stdout}, or {error, kind, exitCode} where the CLI fails, and each holds the run's warnings.
func (b bridge) render(args []js.Value) any {
	format, template := given("--format", args[3]), args[4].String()
	flags := []string{"--seed", args[0].String(), "--today", args[1].String()}
	flags = append(append(flags, given("--repeat", args[2])...), format...)
	var stdout capped
	run := cli.Execute(flags, strings.NewReader(template), &stdout, b.modules()...)
	if run.Err == nil {
		return map[string]any{"stdout": stdout.text.String(), "warnings": anys(run.Warnings)}
	}
	if errors.Is(run.Err, fejkdata.ErrReadRows) {
		return b.failure(run.Err, nil) // the CLI, which has no such limit, would report a misuse
	}
	kind, note := b.renderKind(run, stdout.full, b.overFewRows(template, func(template string) func([]fs.FS) error { return compiles(format, template) }))
	return map[string]any{"error": run.Message() + note, "kind": kind, "exitCode": run.ExitCode, "warnings": anys(run.Warnings)}
}

// stageKinds is a failed run's kind by the stage it failed in.
var stageKinds = map[cli.Stage]string{
	cli.StageArguments: "misuse",
	cli.StageTemplate:  "misuse",
	cli.StageLoad:      "load",
	cli.StageInternal:  "internal",
	cli.StageOutput:    "other",
}

// renderKind is a failed run's kind and note: limit where the output passed maxOutput, kindOf's
// where the template failed, since a template also fails where data left out a module it reads,
// else the stage's kind.
func (b bridge) renderKind(run cli.Outcome, full bool, retry func([]fs.FS) error) (string, string) {
	switch {
	case full:
		return "limit", ""
	case run.Stage == cli.StageTemplate:
		return b.kindOf(run.Err, retry)
	}
	return stageKinds[run.Stage], ""
}

// given is the CLI flag with option's value, or no argument where the caller left the option out.
func given(flag string, option js.Value) []string {
	if option.IsUndefined() {
		return nil
	}
	return []string{flag, option.String()}
}

// compiles returns a check that the CLI takes template under the --format flag given, if any,
// over the modules it is given. A dataset refuses --repeat, so its run starts and stops at its
// first write, and any other template's is a run of no render.
func compiles(format []string, template string) func([]fs.FS) error {
	flags := append([]string{"--seed", "0", "--today", anyDay.Format(time.DateOnly)}, format...)
	if declared, _ := fejkdata.DeclaresDataset(template); !declared {
		flags = append(flags, "--repeat", "0")
	}
	return func(modules []fs.FS) error {
		run := cli.Execute(flags, strings.NewReader(template), noWrite{}, modules...)
		if run.Stage == cli.StageOutput {
			return nil
		}
		return run.Err
	}
}

// noWrite refuses every write, so that a run stops once it has loaded.
type noWrite struct{}

func (noWrite) Write([]byte) (int, error) { return 0, errors.New("no output is kept") }

// maxOutput is the shortest string limit among the JavaScript engines, V8's, in UTF-16 units. A
// text holds at least as many UTF-8 bytes as UTF-16 units, so a text within it in bytes fits.
const maxOutput = 1<<29 - 24

var errTooLong = errors.New("the output passes 512 MB, the most a JavaScript string holds; render fewer rows a call")

var errTooMany = errors.New("the rows pass 512 MB, counting 32 bytes a cell beside its text; draw fewer rows a call")

// capped collects what is written to it, and refuses a write that takes it past maxOutput.
type capped struct {
	text strings.Builder
	full bool
}

func (c *capped) Write(p []byte) (int, error) {
	if c.text.Len()+len(p) > maxOutput {
		c.full = true
		return 0, errTooLong
	}
	return c.text.Write(p)
}
