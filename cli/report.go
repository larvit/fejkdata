package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/larvit/fejkdata"
)

// Stage is the part of a run a failure comes from.
type Stage string

const (
	// StageArguments is an argument the CLI refuses: a flag, alone or beside another, or an
	// argument that is no flag.
	StageArguments Stage = "arguments"
	// StageTemplate is the template: none on stdin, a stdin that cannot be read, one with no dataset sent
	// beside --emit, one that does not compile, a run the library refuses, one with no columns under a
	// record format, or a lone reference that draws no record.
	StageTemplate Stage = "template"
	// StageLoad is data that fails to load.
	StageLoad Stage = "load"
	// StageInternal is a state fejkdata's own code should never reach: a fault of fejkdata, never of the template or the data.
	StageInternal Stage = "internal"
	// StageOutput is a write that fails, such as one stdout refuses. It is the write of a render, once
	// the template compiled over loaded data, or of the list, the help or the version.
	StageOutput Stage = "output"
)

// Outcome is what a run came to. The zero Outcome is a run that passed, and only Execute makes
// one that failed.
type Outcome struct {
	ExitCode int
	Stage    Stage
	Err      error
	// Advice is a line the CLI prints after Message, or "".
	Advice string
	// Warnings is what the library warns about the run, whether it passed or failed.
	Warnings []string
	name     string
}

// Message is what the CLI prints for Err, without Advice. It opens with the command's name, and so
// does each later line the library opened with its own. A line about an entry named warning takes
// "error: " after that name, so it never reads as a warning. It is "" for a run that passed.
func (o Outcome) Message() string {
	if o.Err == nil {
		return ""
	}
	msg := strings.ReplaceAll(strings.TrimPrefix(o.Err.Error(), "fejkdata: "), "\nfejkdata: ", "\n"+o.name+": ")
	opens := "\n" + o.name + ": "
	return strings.ReplaceAll(opens+msg, opens+"warning: ", opens+"error: warning: ")[1:]
}

// print writes a line per warning, "fejkdata: warning: " before it, and then the error. A line break
// in an entry's name prints as \n, since the Python package reads its warnings back a line at a time.
func (o Outcome) print(stderr io.Writer) {
	for _, warning := range o.Warnings {
		fmt.Fprintln(stderr, o.name+": warning: "+strings.ReplaceAll(strings.TrimPrefix(warning, "fejkdata: "), "\n", `\n`))
	}
	if o.Err == nil {
		return
	}
	fmt.Fprintln(stderr, o.Message())
	if o.Advice != "" {
		fmt.Fprintln(stderr, o.Advice)
	}
}

const internalAdvice = "this is a fault of fejkdata, not of your template or data; report it, with the template, at https://github.com/larvit/fejkdata/issues"

const quotesAdvice = "wrap that JSON in single quotes, which keep a shell from expanding its braces"

func helpAdvice(name string) string { return "try '" + name + " --help'" }

// adviceLines is every line an Outcome's Advice may hold that helps only at a shell, for the command name.
func adviceLines(name string) []string { return []string{helpAdvice(name), quotesAdvice} }

func misuse(name string, stage Stage, err error) Outcome {
	return Outcome{ExitCode: 2, Stage: stage, Err: err, Advice: helpAdvice(name), name: name}
}

// failure is the outcome of a run that failed with err, in its render or in a write.
func failure(name string, err error) Outcome {
	var fe flagError
	if errors.As(err, &fe) {
		return misuse(name, StageArguments, fe.error)
	}
	var te inputError
	if errors.As(err, &te) {
		return misuse(name, StageTemplate, te.error)
	}
	return fault(name, err)
}

// fault is the outcome of a run that failed past its arguments and its template's reading.
func fault(name string, err error) Outcome {
	out := Outcome{ExitCode: 1, Stage: StageOutput, Err: err, name: name}
	var lone loneReferenceError
	switch {
	case errors.Is(err, fejkdata.ErrInternal):
		out.Stage, out.Advice = StageInternal, internalAdvice
	case errors.Is(err, fejkdata.ErrLoad):
		out.Stage = StageLoad
	case errors.As(err, &lone), errors.Is(err, fejkdata.ErrNoColumns):
		out.Stage = StageTemplate
	}
	if errors.Is(err, fejkdata.ErrNoColumns) && out.Stage != StageInternal {
		out.Advice = quotesAdvice
	}
	return out
}
