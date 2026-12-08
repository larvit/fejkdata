// Package runplan plans a run of linked templates: which template is written before which, which
// categories wait for a template's rows, and the data files that hold those rows. It doesn't render anything.
package runplan

import (
	"errors"
	"fmt"
	"hash/fnv"
	"path"
	"slices"
	"sort"
	"strings"

	"github.com/larvit/fejkdata/internal/invariant"
)

// Emit is the fejkdata package's Emit: a category's path, and how many records of it the run writes.
type Emit struct {
	Template string
	Count    int
}

// Category is a category of the data, the path from the root of each reference its templates spell
// and of each linked table their paths step into, and of each read through a name bound to a
// reference.
type Category struct {
	Path  string
	Reads [][]string
	Named [][]string
}

// Plan is a run that can be written.
type Plan struct {
	Emits []Emit // in the order to write them
	// rows is, by category, each template whose rows it reads, itself or through what it references.
	rows map[string]map[string]bool
	// unnamed is, by category, each /run path it reads, itself or through what it references, that
	// names no template of the run.
	unnamed map[string]map[string]bool
	// fresh is, by category, each path outside /run it reads, itself or through what it
	// references, that draws afresh from a template of the run, such as /orders.total.
	fresh map[string]map[string]bool
	// drawnFrom is, by path in fresh, the template it draws from.
	drawnFrom map[string]string
	// spelledBy is, by path in unnamed or fresh, the first category spelling it.
	spelledBy map[string]string
	// columns is, by template, each column of its rows that a path under /run names.
	columns map[string]map[string]bool
}

// New plans the run of emits over the data's categories: compiled, with what each reads, and
// unloaded, which an index names and no load has read. Its error says why the run can't be written.
func New(emits []Emit, compiled []Category, unloaded []string) (Plan, error) {
	if err := checkEmits(emits, compiled, unloaded); err != nil {
		return Plan{}, err
	}
	p := Plan{rows: map[string]map[string]bool{}, unnamed: map[string]map[string]bool{}, fresh: map[string]map[string]bool{}, drawnFrom: map[string]string{}, spelledBy: map[string]string{}, columns: map[string]map[string]bool{}}
	p.readNeeds(emits, compiled)
	p.readColumns(emits, compiled)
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

// checkEmits refuses a run for what its emits name, whatever the templates read.
func checkEmits(emits []Emit, compiled []Category, unloaded []string) error {
	if len(emits) == 0 {
		return errors.New("the run names no template")
	}
	categories, err := runCategories(compiled, unloaded)
	if err != nil {
		return err
	}
	named := map[string]bool{}
	for _, e := range emits {
		if err := checkEmit(e, categories, named); err != nil {
			return err
		}
		named[e.Template] = true
	}
	return nil
}

// runCategories is every category of the data by its path, refused where one sits at the root name "run".
func runCategories(compiled []Category, unloaded []string) (map[string]bool, error) {
	categories := map[string]bool{}
	for _, c := range compiled {
		unloaded = append(unloaded, c.Path)
	}
	for _, category := range unloaded {
		if category == "run" || strings.HasPrefix(category, "run.") {
			return nil, fmt.Errorf(`the data holds %s, and a run keeps the root name "run" for the rows its templates read; rename it`, category)
		}
		categories[category] = true
	}
	return categories, nil
}

func checkEmit(e Emit, categories, named map[string]bool) error {
	switch {
	case e.Count < 0:
		return fmt.Errorf("template %s has count %d, and a count is 0 or more", e.Template, e.Count)
	case named[e.Template]:
		return fmt.Errorf("template %s is named twice", e.Template)
	case !categories[e.Template]:
		return fmt.Errorf("template %s is no category of the data", e.Template)
	}
	return nil
}

// readNeeds fills rows, unnamed, fresh, drawnFrom and spelledBy from what each category spells.
// A category's needs are its entries in rows, unnamed and fresh. Each category then gets the needs
// of what it reads, as inherit says.
func (p *Plan) readNeeds(emits []Emit, compiled []Category) {
	isCategory := map[string]bool{}
	for _, c := range compiled {
		isCategory[c.Path] = true
		p.rows[c.Path] = map[string]bool{}
		p.unnamed[c.Path] = map[string]bool{}
		p.fresh[c.Path] = map[string]bool{}
	}
	named := templates(emits)
	references := map[string]links{}
	for _, c := range compiled {
		references[c.Path] = p.referenced(c, named, isCategory)
	}
	for spread := true; spread; {
		spread = false
		for category, read := range references {
			spread = p.inherit(category, read) || spread
		}
	}
}

func templates(emits []Emit) map[string]bool {
	named := map[string]bool{}
	for _, e := range emits {
		named[e.Template] = true
	}
	return named
}

// readColumns fills columns from each path under /run that a category reads, itself or through a
// name. A name reads a row's columns only where it binds a reference, so these paths name every
// column a template reads, valid while no name bound to a field reads past it: item 821 may let
// one do so through a choice of references.
func (p *Plan) readColumns(emits []Emit, compiled []Category) {
	named := templates(emits)
	for _, c := range compiled {
		for _, segs := range slices.Concat(c.Reads, c.Named) {
			if len(segs) > 0 && segs[0] == "run" {
				p.readColumn(segs[1:], named)
			}
		}
	}
}

// readColumn records the column that /run.<rest> names of a template's rows: the first segment after
// the template's path that is no selector.
func (p *Plan) readColumn(rest []string, named map[string]bool) {
	template := longestPath(rest, named)
	if template == "" {
		return
	}
	for _, seg := range rest[strings.Count(template, ".")+1:] {
		if strings.HasPrefix(seg, "[") {
			continue
		}
		if p.columns[template] == nil {
			p.columns[template] = map[string]bool{}
		}
		p.columns[template][seg] = true
		return
	}
}

// links is what a category reads: the categories it references, which render with it, and the
// templates whose written rows it reads under /run, which don't.
type links struct {
	categories []string
	rowsOf     []string
}

// referenced is what c reads, as c spells it, and records c's own needs. named holds the templates
// the run writes.
func (p *Plan) referenced(c Category, named, isCategory map[string]bool) links {
	var read links
	for _, segs := range c.Reads {
		if len(segs) > 0 && segs[0] == "run" {
			read.rowsOf = append(read.rowsOf, p.readRows(c.Path, named, segs[1:])...)
			continue
		}
		if template := longestPath(segs, named); template != "" {
			path := "/" + strings.Join(segs, ".")
			p.spell(p.fresh, c.Path, path)
			p.drawnFrom[path] = template
		}
		if category := longestPath(segs, isCategory); category != "" {
			read.categories = append(read.categories, category)
		}
	}
	return read
}

// readRows records that category reads /run.<rest>, and returns the template whose rows that reads,
// if the run names it.
func (p *Plan) readRows(category string, named map[string]bool, rest []string) []string {
	if template := longestPath(rest, named); template != "" {
		p.rows[category][template] = true
		return []string{template}
	}
	p.spell(p.unnamed, category, "/run."+strings.Join(rest, "."))
	return nil
}

// spell records in needs that category reads path, and in spelledBy who spelled path first.
func (p *Plan) spell(needs map[string]map[string]bool, category, path string) {
	needs[category][path] = true
	if _, spelled := p.spelledBy[path]; !spelled {
		p.spelledBy[path] = category
	}
}

// inherit adds to category's needs those of what it reads, and reports whether it added any. rows
// and unnamed follow both kinds of link. fresh follows only a referenced category: a template read
// under /run isn't rendered, so its fresh draws aren't made.
func (p *Plan) inherit(category string, read links) bool {
	added := false
	for _, from := range slices.Concat(read.categories, read.rowsOf) {
		added = addAll(p.rows[category], p.rows[from]) || added
		added = addAll(p.unnamed[category], p.unnamed[from]) || added
	}
	for _, from := range read.categories {
		added = addAll(p.fresh[category], p.fresh[from]) || added
	}
	return added
}

func addAll(to, from map[string]bool) bool {
	added := false
	for key := range from {
		if !to[key] {
			to[key], added = true, true
		}
	}
	return added
}

// longestPath is the longest dot path in paths that segs starts with, "" where none is.
func longestPath(segs []string, paths map[string]bool) string {
	for i := len(segs); i > 0; i-- {
		if p := strings.Join(segs[:i], "."); paths[p] {
			return p
		}
	}
	return ""
}

// refusal is why the run can't write e, nil where it can.
func (p Plan) refusal(e Emit, emits []Emit) error {
	if unnamed := sorted(p.unnamed[e.Template]); len(unnamed) > 0 {
		return fmt.Errorf("%s reads %s, and the run doesn't name the template those rows belong to", p.spelledBy[unnamed[0]], unnamed[0])
	}
	if err := p.freshRefusal(e); err != nil {
		return err
	}
	for _, parent := range emits {
		if err := p.parentRefusal(e, parent); err != nil {
			return err
		}
	}
	if p.rows[e.Template][e.Template] {
		return fmt.Errorf("%s reads the rows of %s, its own; a template reads only another's rows", e.Template, e.Template)
	}
	return nil
}

// freshRefusal is why the run can't write e where e draws afresh from another template the run
// writes, nil where it doesn't. Such a draw is a row the run never writes, so an id it prints may
// match no written row, or the wrong one. A draw from e itself is allowed: a category may reference
// itself, and the /run form would read e's own rows, which refusal refuses. The error names the
// read's path under /run as the fix.
func (p Plan) freshRefusal(e Emit) error {
	for _, read := range sorted(p.fresh[e.Template]) {
		if from := p.drawnFrom[read]; from != e.Template {
			return fmt.Errorf("%s reads %s afresh, though the run writes %s; read its written rows with /run.%s", p.spelledBy[read], read, from, read[1:])
		}
	}
	return nil
}

func sorted(set map[string]bool) []string {
	var out []string
	for key := range set {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

// parentRefusal is why the run can't write e after parent, nil where it can or where e reads no row of it.
func (p Plan) parentRefusal(e, parent Emit) error {
	switch {
	case parent.Template == e.Template || !p.rows[e.Template][parent.Template]:
		return nil
	case p.rows[parent.Template][e.Template]:
		return fmt.Errorf("%s reads the rows of %s, which reads the rows of %s: a cycle, so neither can be written first", e.Template, parent.Template, e.Template)
	case e.Count > 0 && parent.Count == 0:
		return fmt.Errorf("%s reads the rows of %s, whose count is 0; give %s a count above 0, or %s the count 0", e.Template, parent.Template, parent.Template, e.Template)
	}
	return nil
}

// place appends e to the plan's emits, after each template it needs.
func (p *Plan) place(e Emit, emits []Emit, placed map[string]bool) {
	if placed[e.Template] {
		return
	}
	placed[e.Template] = true
	for _, parent := range emits {
		if p.rows[e.Template][parent.Template] {
			p.place(parent, emits, placed)
		}
	}
	p.Emits = append(p.Emits, e)
}

// IsRead reports whether a template of the run reads template's rows.
func (p Plan) IsRead(template string) bool {
	for _, e := range p.Emits {
		if p.rows[e.Template][template] {
			return true
		}
	}
	return false
}

// Keeps reports whether a path under /run names column of the rows template writes, so the run
// holds that column. The run holds the rows' first column as well, as it is their table's format.
func (p Plan) Keeps(template, column string) bool {
	return p.columns[template][column]
}

// ReadsRows reports whether category reads a path under /run, itself or through what it reads: a
// category it references, or a linked table its paths step into.
// Such a category can load only once the rows it reads are written, and never where the run
// writes no such rows.
func (p Plan) ReadsRows(category string) bool {
	return len(p.rows[category]) > 0 || len(p.unnamed[category]) > 0
}

// Table is the data files that give a run the rows template wrote: the category /run.<template>,
// whose format is its first column. tsv holds those rows, under their header.
func Table(template, tsv string) map[string]string {
	header, _, found := strings.Cut(tsv, "\n")
	if !found {
		panic(invariant.Broken("the rows of %s hold no header line", template))
	}
	file := strings.ReplaceAll(TablePath(template), ".", "/")
	firstColumn, _, _ := strings.Cut(header, "\t")
	return map[string]string{
		file + ".json": fmt.Sprintf(`{"format":"{%s}","rows":"%s.tsv"}`, firstColumn, path.Base(file)),
		file + ".tsv":  tsv,
	}
}

// TablePath is the category path of the table that holds the rows template wrote.
func TablePath(template string) string { return "run." + template }

// Seed is the seed template draws from in a run seeded with seed. Mixing in the template's name
// keeps its records the same whatever else the run names; seeded output depends on this exact mix.
func Seed(seed uint64, template string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(template))
	return seed ^ h.Sum64()
}
