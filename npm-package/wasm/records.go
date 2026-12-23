//go:build js && wasm

package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"sync"
	"syscall/js"
	"time"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/cli"
	"github.com/larvit/fejkdata/internal/fewrows"
)

// records(seed, today, repeat, template) returns {names, types, values}: each column's name and
// datatype, and every row's values in turn, a null as null. For a template that declares a
// dataset it returns {entries}, one such object per entry, parents first, with the entry's name.
// It returns {error, kind, exitCode} where it fails.
func (b bridge) records(args []js.Value) any {
	seed, today, template := args[0].String(), args[1].String(), args[3].String()
	repeat := args[2]
	if top := objectTop(template); top["dataset"] != nil {
		entries, warnings, err := drawDataset(b.modules(), seed, today, repeat, template)
		if err != nil {
			return warned(b.failure(err, b.overFewRows(template, datasetDraws)), warnings)
		}
		return warned(map[string]any{"entries": entries}, warnings)
	}
	rows, warnings, err := drawRecords(b.modules(), seed, today, repeat, template)
	if err != nil {
		return warned(b.failure(err, compiles([]string{"--format", "json"}, template)), warnings)
	}
	return warned(rows.js(), warnings)
}

// warned is result with warnings under its key of that name.
func warned(result map[string]any, warnings []string) map[string]any {
	result["warnings"] = anys(warnings)
	return result
}

// anys is texts as the list js.ValueOf takes.
func anys(texts []string) []any {
	list := make([]any, len(texts))
	for i, text := range texts {
		list[i] = text
	}
	return list
}

// objectTop is the keys at the top of template, or nil where it isn't a JSON object.
func objectTop(template string) map[string]json.RawMessage {
	var top map[string]json.RawMessage
	if json.Unmarshal([]byte(template), &top) != nil {
		return nil
	}
	return top
}

// fake(seed, today, path) returns {value}, what the library's Fake draws for path, or {error,
// kind, exitCode}.
func (b bridge) fake(args []js.Value) any {
	seed, today, path := args[0].String(), args[1].String(), args[2].String()
	value, err := fakeValue(b.modules(), seed, today, path)
	if err != nil {
		return b.failure(err, func(modules []fs.FS) error {
			_, err := fakeValue(modules, seed, today, path)
			return err
		})
	}
	return map[string]any{"value": value}
}

func fakeValue(modules []fs.FS, seedText, todayText, path string) (string, error) {
	f, err := generator(modules, seedText, todayText)
	if err != nil {
		return "", err
	}
	return f.Fake(path)
}

// paths() returns {paths}, what fejkdata --list prints, or {error, kind, exitCode}.
func (b bridge) paths([]js.Value) any {
	f, err := fejkdata.New(fejkdata.WithDataFS(b.modules()...), fejkdata.WithSeed(0), fejkdata.WithToday(anyDay))
	if err != nil {
		return b.failure(err, func([]fs.FS) error { return err })
	}
	listed, err := f.List()
	if err != nil {
		return b.failure(err, func([]fs.FS) error { return err })
	}
	return map[string]any{"paths": anys(listed)}
}

// anyDay is the day a call that draws nothing gives New.
var anyDay = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

func drawRecords(modules []fs.FS, seed, today string, repeatOption js.Value, template string) (*table, []string, error) {
	f, err := generator(modules, seed, today)
	if err != nil {
		return nil, nil, err
	}
	draw, warnings, err := cli.RecordDrawer(f, template)
	if err != nil {
		return nil, nil, err
	}
	repeat, err := rowCount(repeatOption, template)
	if err != nil {
		return nil, nil, err
	}
	if repeat == 0 {
		_, err := draw()
		return &table{}, warnings, err
	}
	rows := &table{rows: repeat}
	return rows, warnings, rows.draw(draw)
}

// rowCount is the repeat option, or without one the "repeat" at the top of template, which
// RecordDrawer has checked, or 1.
func rowCount(option js.Value, template string) (int, error) {
	if !option.IsUndefined() {
		repeat, err := cli.ParseRepeat(option.String())
		if err != nil {
			return 0, misuse("fejkdata: repeat %v", err)
		}
		return repeat, nil
	}
	own := objectTop(template)["repeat"]
	if own == nil {
		return 1, nil
	}
	var repeat float64
	err := json.Unmarshal(own, &repeat)
	return int(repeat), err
}

// drawDataset draws every entry of template's dataset. The entries share maxOutput.
func drawDataset(modules []fs.FS, seed, today string, repeat js.Value, template string) ([]any, []string, error) {
	if !repeat.IsUndefined() {
		return nil, nil, misuse(`fejkdata: the repeat option counts one template's rows, and each entry of a "dataset" holds its own "repeat"; leave the option out, and set "repeat" in the entry`)
	}
	f, err := generator(modules, seed, today)
	if err != nil {
		return nil, nil, err
	}
	entries, size := []any{}, 0
	warnings, err := f.FakeRowsEach(template, func(name string, count int, next func() (*fejkdata.Record, error)) error {
		rows := table{rows: count, size: size}
		if err := rows.draw(next); err != nil {
			return err
		}
		size = rows.size
		entry := rows.js()
		entry["name"] = name
		entries = append(entries, entry)
		return nil
	})
	return entries, warnings, err
}

// datasetDraws returns a check that template's dataset loads over the modules it is given.
func datasetDraws(template string) func([]fs.FS) error {
	loaded := errors.New("loaded")
	return func(modules []fs.FS) error {
		f, err := generator(modules, "0", anyDay.Format(time.DateOnly))
		if err != nil {
			return err
		}
		_, err = f.FakeRowsEach(template, func(string, int, func() (*fejkdata.Record, error)) error { return loaded })
		if errors.Is(err, loaded) {
			return nil
		}
		return err
	}
}

// mostRetryRows is the highest "repeat" an entry keeps in a retry at first. A load renders every
// row that another entry reads, and addition loads once per shipped module.
const mostRetryRows = 1000

// overFewRows is check of template with few rows an entry. Where those rows don't load over every
// shipped module either, a child can need one further down, so it is check of template as it is.
func (b bridge) overFewRows(template string, check func(template string) func([]fs.FS) error) func([]fs.FS) error {
	chosen := sync.OnceValue(func() func([]fs.FS) error {
		few := fewrows.Of(template, mostRetryRows)
		if few != template && check(few)(b.every) == nil {
			return check(few)
		}
		return check(template)
	})
	return func(modules []fs.FS) error { return chosen()(modules) }
}

func generator(modules []fs.FS, seed, today string) (*fejkdata.Generator, error) {
	options, err := drawSettings(seed, today)
	if err != nil {
		return nil, err
	}
	return fejkdata.New(append(options, fejkdata.WithDataFS(modules...))...)
}

// drawSettings reads seed and today as the CLI reads its flags of those names.
func drawSettings(seedText, todayText string) ([]fejkdata.Option, error) {
	seed, err := cli.ParseSeed(seedText)
	if err != nil {
		return nil, misuse("fejkdata: seed %v", err)
	}
	today, err := cli.ParseToday(todayText)
	if err != nil {
		return nil, misuse("fejkdata: today %v", err)
	}
	return []fejkdata.Option{fejkdata.WithSeed(seed), fejkdata.WithToday(today)}, nil
}

// table holds the rows records returns, as their column names and datatypes and every value in
// turn. size counts their text, and cellCost for each cell, on top of what the dataset's earlier
// entries take.
type table struct {
	names, types, values []any
	size, rows           int
}

const cellCost = 32

func (t *table) draw(next func() (*fejkdata.Record, error)) error {
	for range t.rows {
		r, err := next()
		if err != nil {
			return err
		}
		if err := t.add(r.Columns()); err != nil {
			return err
		}
	}
	return nil
}

func (t *table) add(columns []fejkdata.Column) error {
	if t.names == nil {
		if err := t.name(columns); err != nil {
			return err
		}
	}
	for _, c := range columns {
		t.size += cellCost + len(c.Value)
		if t.size > maxOutput {
			return kindError{"limit", errTooMany}
		}
		if c.Null {
			t.values = append(t.values, nil)
		} else {
			t.values = append(t.values, c.Value)
		}
	}
	return nil
}

// name takes the columns' names and types, and refuses rows whose cells alone pass maxOutput.
func (t *table) name(columns []fejkdata.Column) error {
	for _, c := range columns {
		t.names = append(t.names, c.Name)
		t.types = append(t.types, c.DataType.String())
		t.size += 2*cellCost + len(c.Name) + len(c.DataType.String())
	}
	if len(columns) > 0 && t.rows > (maxOutput-t.size)/(len(columns)*cellCost) {
		return kindError{"limit", errTooMany}
	}
	return nil
}

func (t *table) js() map[string]any {
	return map[string]any{"names": t.names, "types": t.types, "values": t.values}
}
