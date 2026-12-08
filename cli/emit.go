package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"

	"github.com/larvit/fejkdata"
)

// parseEmit reads --emit's <template>=<count>, or <template>=<count>/<parent> for count records
// per row of parent. A bench of four readers seated as the README's audience chose the slash, three
// to one, over a --per flag, <parent>*<count> and a key in the template. It reads as a rate, and it
// keeps the count and what it counts in one argument. The choice is valid while a template's name
// holds no slash and the count is a flag's; todo.md item 846 moves the count into a template.
func parseEmit(v string) (fejkdata.Emit, error) {
	template, count, counted := strings.Cut(v, "=")
	if template == "" {
		return fejkdata.Emit{}, fmt.Errorf("--emit needs <template>=<count>, got %q", v)
	}
	if !counted {
		return fejkdata.Emit{}, fmt.Errorf("--emit %s gives no count; write --emit %s=<count>", v, v)
	}
	count, per, perParent := strings.Cut(count, "/")
	n, err := ParseRepeat(count)
	if err != nil {
		return fejkdata.Emit{}, named("--emit "+template, err)
	}
	if perParent && per == "" {
		return fejkdata.Emit{}, fmt.Errorf("--emit %s names no template after the slash; write --emit %s<template> for %d records per row of that template, or --emit %s=%d", v, v, n, template, n)
	}
	return fejkdata.Emit{Template: template, Count: n, Per: per}, nil
}

// checkEmitFlags rejects --out-dir without --emit, and under --emit: --repeat, a --table that
// emitTargets refuses, and a format that can't hold the run's templates.
func (in invocation) checkEmitFlags() error {
	switch {
	case in.list:
		return nil
	case len(in.emits) == 0 && in.outDirSet:
		return errors.New("--out-dir names the folder --emit writes to, and no --emit is given")
	case len(in.emits) == 0:
		return nil
	case in.repeatSet:
		return fmt.Errorf("--repeat counts one template's records, and under --emit each template has its own count, as in --emit %s=%d; drop --repeat", in.emits[0].Template, in.emits[0].Count)
	}
	if _, err := in.emitTargets(); err != nil {
		return err
	}
	return in.checkEmitFormat()
}

// emitTargets maps each --emit template to its INSERT or COPY target: the one a --table
// <template>=<target> names, else the last segment of the template's path, as outside --emit.
// The default isn't the whole path, which would put --emit sv_SE.person in a schema sv_SE.
// Valid while --table's default outside --emit is the last segment.
func (in invocation) emitTargets() (map[string]string, error) {
	targets := map[string]string{}
	for _, v := range in.tables {
		template, target, err := in.emitTable(v)
		if err != nil {
			return nil, err
		}
		if _, named := targets[template]; named {
			return nil, fmt.Errorf("--table names the target of %s twice", template)
		}
		targets[template] = target
	}
	for _, e := range in.emits {
		if _, named := targets[e.Template]; !named {
			targets[e.Template] = fejkdata.PathName(e.Template)
		}
	}
	return targets, nil
}

// emitTable splits v, a --table under --emit, into a template the run names and its target.
func (in invocation) emitTable(v string) (template, target string, err error) {
	template, target, paired := strings.Cut(v, "=")
	switch {
	case !paired:
		return "", "", fmt.Errorf("under --emit, --table names one template's target, as in --table %s=<target>", in.emits[0].Template)
	case template == "":
		return "", "", fmt.Errorf("--table %s names no template; write --table <template>=%s", v, target)
	case target == "":
		return "", "", fmt.Errorf("--table %s gives an empty target; write --table %s=<target>", v, template)
	case !in.emitted(template):
		return "", "", fmt.Errorf("--table %s names %s, which no --emit names", v, template)
	}
	return template, target, emptyNameError(v, target)
}

// emptyNameError rejects a target with no name on one side of a dot, such as auth. or .users,
// which would write the empty identifier "".
func emptyNameError(v, target string) error {
	if slices.Contains(strings.Split(target, "."), "") {
		return fmt.Errorf("--table %s leaves a name beside a dot empty; a target needs a name on each side of a dot, as in auth.users", v)
	}
	return nil
}

func (in invocation) emitted(template string) bool {
	for _, e := range in.emits {
		if e.Template == template {
			return true
		}
	}
	return false
}

func (in invocation) checkEmitFormat() error {
	f, records := recordFormats[in.format]
	switch {
	case !records:
		return fmt.Errorf("--emit writes records, so it needs --format %s", listNames(recordFormatNames()))
	case in.outDirSet && in.outDir == "":
		return errors.New("--out-dir names a folder, so it cannot be empty")
	case len(in.emits) > 1 && f.target == "" && !in.outDirSet:
		return fmt.Errorf("--format %s cannot hold more than one template in one stream; give --out-dir <folder>, which gets a file per template", in.format)
	}
	return nil
}

// emit writes each --emit template in turn. A run the library refuses with ErrRun is misuse.
func (in invocation) emit(modules []fs.FS, sys system, stdin io.Reader, stdout io.Writer) error {
	if stdin != nil {
		raw, err := io.ReadAll(stdin)
		if err != nil {
			return inputError{fmt.Errorf("stdin cannot be read: %w", err)}
		}
		if len(raw) > 0 {
			return inputError{errors.New("--emit names its templates, and stdin holds one too; send nothing on stdin, or drop --emit")}
		}
	}
	targets, err := in.emitTargets()
	if err != nil {
		return inputError{err}
	}
	err = fejkdata.FakeRun(in.emits, func(e fejkdata.Emit, fake func() (*fejkdata.Record, error)) error {
		return in.writeTemplate(e, targets[e.Template], fake, sys.create, stdout)
	}, in.options(modules, sys)...)
	if errors.Is(err, fejkdata.ErrRun) {
		return inputError{fmt.Errorf("--emit: %s", strings.TrimPrefix(err.Error(), "fejkdata: "))}
	}
	return err
}

// writeTemplate writes e's records into target, to stdout, or under --out-dir to the file named by e's template and the format.
func (in invocation) writeTemplate(e fejkdata.Emit, target string, fake recordSource, create func(folder, name string) (io.WriteCloser, error), stdout io.Writer) (err error) {
	w := stdout
	if in.outDirSet {
		file, err := create(in.outDir, e.Template+"."+in.format)
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, file.Close()) }()
		w = file
	}
	return writeRecords(fake, e.Count, in.recordFormat(target), w)
}
