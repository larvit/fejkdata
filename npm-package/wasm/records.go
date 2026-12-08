//go:build js && wasm

package main

import (
	"io/fs"
	"syscall/js"
	"time"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/cli"
)

// records(seed, today, repeat, template) returns {names, types, values}: each column's name and
// datatype, and every row's values in turn, a null as null. It returns {error, kind, exitCode}
// where it fails.
func (b bridge) records(args []js.Value) any {
	seed, today, repeat, template := args[0].String(), args[1].String(), args[2].String(), args[3].String()
	rows, err := drawRecords(b.modules(), seed, today, repeat, template)
	if err != nil {
		return b.failure(err, compiles([]string{"--format", "json"}, template))
	}
	return rows.js()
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
	options, err := drawSettings(seedText, todayText)
	if err != nil {
		return "", err
	}
	f, err := fejkdata.New(append(options, fejkdata.WithDataFS(modules...))...)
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
	var paths []any
	for _, path := range f.List() {
		paths = append(paths, path)
	}
	return map[string]any{"paths": paths}
}

// anyDay is the day a call that draws nothing gives New.
var anyDay = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

func drawRecords(modules []fs.FS, seedText, todayText, repeatText, template string) (*table, error) {
	options, err := drawSettings(seedText, todayText)
	if err != nil {
		return nil, err
	}
	repeat, err := cli.ParseRepeat(repeatText)
	if err != nil {
		return nil, misuse("fejkdata: repeat %v", err)
	}
	f, err := fejkdata.New(append(options, fejkdata.WithDataFS(modules...))...)
	if err != nil {
		return nil, err
	}
	draw, err := cli.RecordDrawer(f, template)
	if err != nil {
		return nil, err
	}
	if repeat == 0 {
		_, err := draw()
		return &table{}, err
	}
	return drawRows(draw, repeat)
}

func drawRows(draw func() (*fejkdata.Record, error), repeat int) (*table, error) {
	rows := table{rows: repeat}
	for range repeat {
		r, err := draw()
		if err != nil {
			return nil, err
		}
		if err := rows.add(r.Columns()); err != nil {
			return nil, err
		}
	}
	return &rows, nil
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
// turn. size counts their text, and cellCost for each cell.
type table struct {
	names, types, values []any
	size, rows           int
}

const cellCost = 32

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
