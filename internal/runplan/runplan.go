// Package runplan plans a run of linked entries: which entry is written before which, which
// categories wait for an entry's rows, and the data files that hold those rows. It doesn't render anything.
package runplan

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"path"
	"strings"

	"github.com/larvit/fejkdata/internal/invariant"
)

// Entry is one entry of a run: Name is the entry's key in the template's "dataset", which a read
// under /dataset and a Per spell, and Category the path of the category it renders. Count is how
// many records of it the run writes, in all or, where Per names another entry, per row of that one.
type Entry struct {
	Name     string
	Category string
	Count    int
	Per      string
}

// Category is a category of the data and what it reads. Each read is a path from the root. Reads
// holds each reference its templates spell and each linked table their paths step into. Named holds
// each read through a name bound to a reference.
type Category struct {
	Path  string
	Reads [][]string
	Named [][]string
	Whole [][]string
}

// Plan is a run that can be written.
type Plan struct {
	// Entries is the run's entries in the order to write them, each Count its records in all.
	Entries []Entry
	// each is, by entry with a Per, its records per row of the entry Per names.
	each map[string]int
	// per is, by entry with a Per, the entry its Per names.
	per map[string]string
	// drawn is, by category, each entry it draws a row of over all that entry's rows, with no
	// where clause and no unique draw, as it renders, itself or through a category it references.
	// Only such a draw reads the row a Per fixes. rows holds more: where orders draws a row of customers, and customers
	// one of regions, rows lists regions under orders too, and drawn doesn't.
	drawn map[string]map[string]bool
	// rows is, by category, each entry whose rows it reads, itself or through what it references.
	rows map[string]map[string]bool
	// unnamed is, by category, each /dataset path it reads, itself or through what it references,
	// that names no entry of the run.
	unnamed map[string]map[string]bool
	// fresh is, by category, each path outside /dataset it reads, itself or through what it
	// references, that draws afresh from the category of an entry of the run, such as /orders.total.
	fresh map[string]map[string]bool
	// drawnFrom is, by path in fresh, the category it draws from.
	drawnFrom map[string]string
	// writer is, by category an entry renders, that entry.
	writer map[string]string
	// spelledBy is, by path in unnamed or fresh, the first category spelling it, as spell names it.
	spelledBy map[string]string
	// columns is, by entry, each column of its rows that a path under /dataset names.
	columns map[string]map[string]bool
}

// New plans the run of entries over the data's categories: compiled, with what each reads, and
// unloaded, which an index names and no load has read. Its error says why the run can't be written.
func New(entries []Entry, compiled []Category, unloaded []string) (Plan, error) {
	if err := checkEntries(entries, compiled, unloaded); err != nil {
		return Plan{}, err
	}
	p := Plan{rows: map[string]map[string]bool{}, unnamed: map[string]map[string]bool{}, fresh: map[string]map[string]bool{}, drawnFrom: map[string]string{}, spelledBy: map[string]string{}, columns: map[string]map[string]bool{}, each: map[string]int{}, per: map[string]string{}, drawn: map[string]map[string]bool{}}
	p.writer = writerOf(entries)
	p.readNeeds(entries, compiled)
	p.readColumns(entries, compiled)
	entries, err := p.countInAll(entries)
	if err != nil {
		return Plan{}, err
	}
	for _, e := range entries {
		if err := p.refusal(e, entries); err != nil {
			return Plan{}, err
		}
	}
	placed := map[string]bool{}
	for _, e := range entries {
		p.place(e, entries, placed)
	}
	return p, nil
}

// RowReaders holds each category of compiled that reads a path under /dataset, itself or through
// a category it references. Such a category loads only in a run, once the rows it reads are written.
func RowReaders(compiled []Category) map[string]bool {
	queue, referencedBy := rowReadsAndReferences(compiled)
	readers := map[string]bool{}
	for len(queue) > 0 {
		reader := queue[0]
		queue = queue[1:]
		if !readers[reader] {
			readers[reader] = true
			queue = append(queue, referencedBy[reader]...)
		}
	}
	return readers
}

// rowReadsAndReferences is each category of compiled that spells a path under /dataset, and, by
// category, each category that references it.
func rowReadsAndReferences(compiled []Category) (rowReaders []string, referencedBy map[string][]string) {
	isCategory := map[string]bool{}
	for _, c := range compiled {
		isCategory[c.Path] = true
	}
	referencedBy = map[string][]string{}
	for _, c := range compiled {
		for _, segs := range c.Reads {
			switch read := longestPath(segs, isCategory); {
			case len(segs) > 0 && segs[0] == "dataset":
				rowReaders = append(rowReaders, c.Path)
			case read != "":
				referencedBy[read] = append(referencedBy[read], c.Path)
			}
		}
	}
	return rowReaders, referencedBy
}

// checkEntries refuses a run for what its entries name, whatever the templates read.
func checkEntries(entries []Entry, compiled []Category, unloaded []string) error {
	if len(entries) == 0 {
		return errors.New("the run names no template")
	}
	categories, err := runCategories(compiled, unloaded)
	if err != nil {
		return err
	}
	named, written := map[string]bool{}, map[string]string{}
	for _, e := range entries {
		if err := checkEntry(e, categories, named, written); err != nil {
			return err
		}
		named[e.Name], written[e.Category] = true, e.Name
	}
	return nil
}

// EntryRoot is the root name under which a run keeps the entries a dataset writes inline, each a
// category at EntryRoot.<name>, apart from the table of its rows at dataset.<name>. Data may hold
// that root too: an entry written inline then stands in for the data's category at its path.
const EntryRoot = "dataset entry"

// runCategories is every category of the data by its path, refused where one sits at the root name "dataset".
func runCategories(compiled []Category, unloaded []string) (map[string]bool, error) {
	categories := map[string]bool{}
	for _, c := range compiled {
		unloaded = append(unloaded, c.Path)
	}
	for _, category := range unloaded {
		if category == "dataset" || strings.HasPrefix(category, "dataset.") {
			return nil, fmt.Errorf(`the data holds %s, and a run keeps the root name "dataset" for the rows its templates read; rename it`, category)
		}
		categories[category] = true
	}
	return categories, nil
}

// checkEntry refuses e for its own values. named holds the names of the entries before it, and
// written the name of each by its category.
func checkEntry(e Entry, categories, named map[string]bool, written map[string]string) error {
	switch {
	case e.Count < 0:
		return fmt.Errorf("template %s has count %d, and a count is 0 or more", e.Name, e.Count)
	case named[e.Name]:
		return fmt.Errorf("%s is named twice", e.Name)
	case !categories[e.Category] && e.Name == e.Category:
		return fmt.Errorf("%s is no category of the data", e.Category)
	case !categories[e.Category]:
		return fmt.Errorf("%s renders %s, which is no category of the data", e.Name, e.Category)
	case written[e.Category] != "":
		return fmt.Errorf("%s and %s both write %s, and a run writes a category once", written[e.Category], e.Name, e.Category)
	}
	return nil
}

// IsRead reports whether an entry of the run reads e's rows.
func (p Plan) IsRead(e Entry) bool {
	for _, x := range p.Entries {
		if p.rows[x.Category][e.Name] {
			return true
		}
	}
	return false
}

// Each is how many records entry is given per row of the entry its Per names: record i of it,
// counted from 0, reads row i/Each of that one. It is 0 for an entry with no Per.
func (p Plan) Each(entry string) int { return p.each[entry] }

// Per is the entry whose rows entry is counted per, empty where it names none.
func (p Plan) Per(entry string) string { return p.per[entry] }

// Keeps reports whether a path under /dataset reads the column of entry's rows, so the run holds it.
func (p Plan) Keeps(entry, column string) bool {
	return p.columns[entry][column]
}

// ReadsRows reports whether category reads a path under /dataset, itself or through what it reads: a
// category it references, or a linked table its paths step into.
// Such a category can load only once the rows it reads are written, and never where the run
// writes no such rows.
func (p Plan) ReadsRows(category string) bool {
	return len(p.rows[category]) > 0 || len(p.unnamed[category]) > 0
}

// Needs reports whether e reads the rows of an entry in entries, or is counted per one.
func (p Plan) Needs(e Entry, entries map[string]bool) bool {
	for entry := range p.rows[e.Category] {
		if entries[entry] {
			return true
		}
	}
	return entries[p.per[e.Name]]
}

// DrawsFrom reports whether category reads, itself or through what it references, a path that
// draws afresh from the category of an entry of the run, where written holds for that category.
func (p Plan) DrawsFrom(category string, written func(category string) bool) bool {
	for path := range p.fresh[category] {
		if written(p.drawnFrom[path]) {
			return true
		}
	}
	return false
}

// Table is the data files that give a run the rows entry wrote: the category /dataset.<entry>,
// whose format is its first column. tsv holds those rows, under their header. weight is the header
// cell of the column the table weighs its rows by, empty where a row is picked evenly.
func Table(entry, tsv, weight string) map[string]string {
	header, _, found := strings.Cut(tsv, "\n")
	if !found {
		panic(invariant.Broken("the rows of %s hold no header line", entry))
	}
	file := strings.ReplaceAll(TablePath(entry), ".", "/")
	firstColumn, _, _ := strings.Cut(header, "\t")
	options := ""
	if weight != "" {
		quoted, _ := json.Marshal(weight) // a string always marshals
		options = `,"weight":` + string(quoted)
	}
	return map[string]string{
		file + ".json": fmt.Sprintf(`{"format":"{%s}","rows":"%s.tsv"%s}`, firstColumn, path.Base(file), options),
		file + ".tsv":  tsv,
	}
}

// TablePath is the category path of the table that holds the rows entry wrote.
func TablePath(entry string) string { return "dataset." + entry }

// Seed is the seed entry draws from in a run seeded with seed. Mixing in the entry's name keeps
// its records the same whatever else the run names; seeded output depends on this exact mix.
func Seed(seed uint64, entry string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(entry))
	return seed ^ h.Sum64()
}
