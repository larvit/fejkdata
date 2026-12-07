package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"

	"github.com/larvit/fejkdata"
)

func parseEmit(v string) (fejkdata.Emit, error) {
	template, count, counted := strings.Cut(v, "=")
	if template == "" {
		return fejkdata.Emit{}, fmt.Errorf("--emit needs <template>=<count>, got %q", v)
	}
	if !counted {
		return fejkdata.Emit{}, fmt.Errorf("--emit %s gives no count; write --emit %s=<count>", v, v)
	}
	n, err := ParseRepeat(count)
	if err != nil {
		return fejkdata.Emit{}, named("--emit "+template, err)
	}
	return fejkdata.Emit{Template: template, Count: n}, nil
}

// checkEmitFlags rejects --out-dir without --emit, --emit beside a flag that sets what each
// template sets for itself, or under a format that can't hold its templates, and a --table
// that names no template's target.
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
	if err := in.checkEmitTables(); err != nil {
		return err
	}
	return in.checkEmitFormat()
}

// checkEmitTables rejects a --table under --emit that isn't <template>=<target> for a template
// the run names, or that names one template's target twice.
func (in invocation) checkEmitTables() error {
	named := map[string]bool{}
	for _, v := range in.tables {
		template, target, paired := strings.Cut(v, "=")
		switch {
		case !paired:
			return fmt.Errorf("under --emit, --table names one template's target, as in --table %s=%s", in.emits[0].Template, v)
		case target == "":
			return fmt.Errorf("--table %s gives an empty target; write --table %s=<target>", v, template)
		case !in.emitted(template):
			return fmt.Errorf("--table %s names %s, which no --emit names", v, template)
		case named[template]:
			return fmt.Errorf("--table names the target of %s twice", template)
		}
		named[template] = true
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

// emitTarget is template's INSERT or COPY target: the one its --table names, else the last
// segment of its path. A panel of four readers, seated as two bulk fixture authors, a coding
// agent and a data author, chose this 3 to 1 on 2026-12-07 over taking the whole path as the
// target, which would send --emit sv_SE.person to a schema sv_SE and differ from the default
// outside --emit; the fourth chose a target after the count, --emit auth.users=3:auth.users.
// Valid while --table's default outside --emit is the last segment.
func (in invocation) emitTarget(template string) string {
	for _, v := range in.tables {
		if t, target, _ := strings.Cut(v, "="); t == template {
			return target
		}
	}
	return fejkdata.PathName(template)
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
	err := fejkdata.FakeRun(in.emits, func(e fejkdata.Emit, fake func() (*fejkdata.Record, error)) error {
		return in.writeTemplate(e, fake, sys.create, stdout)
	}, in.options(modules, sys)...)
	if errors.Is(err, fejkdata.ErrRun) {
		return inputError{fmt.Errorf("--emit: %s", strings.TrimPrefix(err.Error(), "fejkdata: "))}
	}
	return err
}

// writeTemplate writes e's records to stdout, or under --out-dir to the file named by e's template and the format.
func (in invocation) writeTemplate(e fejkdata.Emit, fake recordSource, create func(folder, name string) (io.WriteCloser, error), stdout io.Writer) (err error) {
	w := stdout
	if in.outDirSet {
		file, err := create(in.outDir, e.Template+"."+in.format)
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, file.Close()) }()
		w = file
	}
	return writeRecords(fake, e.Count, in.recordFormat(in.emitTarget(e.Template)), w)
}
