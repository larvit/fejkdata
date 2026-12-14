// Package runplan plans a run of linked templates: which template is written before which, which
// categories wait for a template's rows, and the data files that hold those rows. It doesn't render anything.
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

// Emit is one entry of a run: Name is the entry's key in the template's "dataset", which a read
// under /dataset and a Per spell, and Category the path of the category it renders. Count is how
// many records of it the run writes, in all or, where Per names another entry, per row of that one.
type Emit struct {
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
	// Emits is the run's emits in the order to write them, each Count its records in all.
	Emits []Emit
	// A template below is an entry, by its Name; a category is a path in the data.
	// each is, by template with a Per, its records per row of the template Per names.
	each map[string]int
	// per is, by template with a Per, the template its Per names.
	per map[string]string
	// drawn is, by category, each template it draws a row of over all that template's rows, with no
	// where clause and no unique draw, as it renders, itself or through a category it references.
	// Only such a draw reads the row a Per fixes. rows holds more: where orders draws a row of customers, and customers
	// one of regions, rows lists regions under orders too, and drawn doesn't.
	drawn map[string]map[string]bool
	// rows is, by category, each template whose rows it reads, itself or through what it references.
	rows map[string]map[string]bool
	// unnamed is, by category, each /dataset path it reads, itself or through what it references,
	// that names no template of the run.
	unnamed map[string]map[string]bool
	// fresh is, by category, each path outside /dataset it reads, itself or through what it
	// references, that draws afresh from the category of a template of the run, such as /orders.total.
	fresh map[string]map[string]bool
	// drawnFrom is, by path in fresh, the category it draws from.
	drawnFrom map[string]string
	// writer is, by category a template renders, that template.
	writer map[string]string
	// spelledBy is, by path in unnamed or fresh, the first category spelling it.
	spelledBy map[string]string
	// columns is, by template, each column of its rows that a path under /dataset names.
	columns map[string]map[string]bool
}

// New plans the run of emits over the data's categories: compiled, with what each reads, and
// unloaded, which an index names and no load has read. Its error says why the run can't be written.
func New(emits []Emit, compiled []Category, unloaded []string) (Plan, error) {
	if err := checkEmits(emits, compiled, unloaded); err != nil {
		return Plan{}, err
	}
	p := bare()
	p.writer = writerOf(emits)
	p.readNeeds(emits, compiled)
	p.readColumns(emits, compiled)
	emits, err := p.countInAll(emits)
	if err != nil {
		return Plan{}, err
	}
	for _, e := range emits {
		if err := p.refusal(e, emits); err != nil {
			return Plan{}, err
		}
	}
	placed := map[string]bool{}
	for _, e := range emits {
		p.place(e, emits, placed)
	}
	return p, nil
}

func bare() Plan {
	return Plan{rows: map[string]map[string]bool{}, unnamed: map[string]map[string]bool{}, fresh: map[string]map[string]bool{}, drawnFrom: map[string]string{}, spelledBy: map[string]string{}, columns: map[string]map[string]bool{}, each: map[string]int{}, per: map[string]string{}, drawn: map[string]map[string]bool{}}
}

// RowReaders holds each category of compiled that reads a path under /dataset, itself or through
// what it reads. Such a category loads only in a run, once the rows it reads are written.
func RowReaders(compiled []Category) map[string]bool {
	p := bare()
	p.readNeeds(nil, compiled)
	readers := map[string]bool{}
	for _, c := range compiled {
		if p.ReadsRows(c.Path) {
			readers[c.Path] = true
		}
	}
	return readers
}

// checkEmits refuses a run for what its emits name, whatever the templates read.
func checkEmits(emits []Emit, compiled []Category, unloaded []string) error {
	if len(emits) == 0 {
		return errors.New("the run names no template")
	}
	categories, err := runCategories(compiled, unloaded)
	if err != nil {
		return err
	}
	named, written := map[string]bool{}, map[string]string{}
	for _, e := range emits {
		if err := checkEmit(e, categories, named, written); err != nil {
			return err
		}
		named[e.Name], written[e.Category] = true, e.Name
	}
	return nil
}

// EntryRoot is the root name under which a run keeps the entries a dataset writes inline, each a
// category at EntryRoot.<name>. The space keeps it apart from every path a reference spells, so no
// template reads an entry as a category, and data at that root name is refused as "dataset" is.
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

// checkEmit refuses e for its own values. named holds the names of the emits before it, and
// written the name of each by its category.
func checkEmit(e Emit, categories, named map[string]bool, written map[string]string) error {
	switch {
	case e.Count < 0:
		return fmt.Errorf("template %s has count %d, and a count is 0 or more", e.Name, e.Count)
	case named[e.Name]:
		return fmt.Errorf("template %s is named twice", e.Name)
	case !categories[e.Category]:
		return fmt.Errorf("template %s is no category of the data", e.Category)
	case written[e.Category] != "":
		return fmt.Errorf("%s and %s both write %s, and a run writes a category once", written[e.Category], e.Name, e.Category)
	}
	return nil
}

// IsRead reports whether a template of the run reads template's rows.
func (p Plan) IsRead(template string) bool {
	for _, e := range p.Emits {
		if p.rows[e.Category][template] {
			return true
		}
	}
	return false
}

// Each is how many records template is given per row of the template its Per names: record i of
// it, counted from 0, reads row i/Each of that one. It is 0 for a template with no Per.
func (p Plan) Each(template string) int { return p.each[template] }

// Per is the template whose rows template is counted per, empty where its emit names none.
func (p Plan) Per(template string) string { return p.per[template] }

// Keeps reports whether a path under /dataset reads the column of template's rows, so the run holds it.
func (p Plan) Keeps(template, column string) bool {
	return p.columns[template][column]
}

// ReadsRows reports whether category reads a path under /dataset, itself or through what it reads: a
// category it references, or a linked table its paths step into.
// Such a category can load only once the rows it reads are written, and never where the run
// writes no such rows.
func (p Plan) ReadsRows(category string) bool {
	return len(p.rows[category]) > 0 || len(p.unnamed[category]) > 0
}

// Table is the data files that give a run the rows template wrote: the category /dataset.<template>,
// whose format is its first column. tsv holds those rows, under their header. weight is the header
// cell of the column the table weighs its rows by, empty where a row is picked evenly.
func Table(template, tsv, weight string) map[string]string {
	header, _, found := strings.Cut(tsv, "\n")
	if !found {
		panic(invariant.Broken("the rows of %s hold no header line", template))
	}
	file := strings.ReplaceAll(TablePath(template), ".", "/")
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

// TablePath is the category path of the table that holds the rows template wrote.
func TablePath(template string) string { return "dataset." + template }

// Seed is the seed template draws from in a run seeded with seed. Mixing in the template's name
// keeps its records the same whatever else the run names; seeded output depends on this exact mix.
func Seed(seed uint64, template string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(template))
	return seed ^ h.Sum64()
}
