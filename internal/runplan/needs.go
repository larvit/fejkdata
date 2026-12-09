package runplan

import (
	"slices"
	"strings"
)

// readNeeds fills rows, unnamed, fresh, drawnFrom and spelledBy from what each category spells.
// A category's needs are its entries in rows, unnamed and fresh. Each category then gets the needs
// of what it reads, as inherit says.
func (p *Plan) readNeeds(emits []Emit, compiled []Category) {
	isCategory := map[string]bool{}
	for _, c := range compiled {
		isCategory[c.Path] = true
		p.rows[c.Path] = map[string]bool{}
		p.drawn[c.Path] = map[string]bool{}
		p.unnamed[c.Path] = map[string]bool{}
		p.fresh[c.Path] = map[string]bool{}
	}
	named := templates(emits)
	references := map[string]links{}
	for _, c := range compiled {
		references[c.Path] = p.referenced(c, named, isCategory)
		p.drawWhole(c, named)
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

// readColumns fills columns from each path under /run that a category spells or reads through a
// name. Of the names, only one bound to a reference can read a row's columns, so these paths name
// every column a template reads. Valid while no name bound to a field reads past that field: item
// 821 may let one do so through a choice of references.
func (p *Plan) readColumns(emits []Emit, compiled []Category) {
	emitted := templates(emits)
	for _, c := range compiled {
		for _, segs := range slices.Concat(c.Reads, c.Named) {
			if len(segs) > 0 && segs[0] == "run" {
				p.readColumn(segs[1:], emitted)
			}
		}
	}
}

// readColumn records which column of a template's rows the path /run.<rest> reads: the first
// segment after the template's path that is no selector.
func (p *Plan) readColumn(rest []string, emitted map[string]bool) {
	template := longestPath(rest, emitted)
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

// drawWhole records each template of named that c draws a row of over all its rows.
func (p *Plan) drawWhole(c Category, named map[string]bool) {
	for _, segs := range c.Whole {
		if len(segs) == 0 || segs[0] != "run" {
			continue
		}
		if template := longestPath(segs[1:], named); template != "" {
			p.drawn[c.Path][template] = true
		}
	}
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
// and unnamed follow both kinds of link. fresh and drawn follow only a referenced category: a
// template read under /run isn't rendered, so its draws aren't made.
func (p *Plan) inherit(category string, read links) bool {
	added := false
	for _, from := range slices.Concat(read.categories, read.rowsOf) {
		added = addAll(p.rows[category], p.rows[from]) || added
		added = addAll(p.unnamed[category], p.unnamed[from]) || added
	}
	for _, from := range read.categories {
		added = addAll(p.fresh[category], p.fresh[from]) || added
		added = addAll(p.drawn[category], p.drawn[from]) || added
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
