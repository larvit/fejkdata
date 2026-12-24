package runplan

import (
	"slices"
	"strings"
)

// readNeeds fills rows, unnamed, fresh, drawnFrom and spelledBy from what each category spells.
// A category's needs are its entries in rows, unnamed and fresh. Each category then gets the needs
// of what it reads, as inherit says.
func (p *Plan) readNeeds(entries []Entry, compiled []Category) {
	isCategory := map[string]bool{}
	for _, c := range compiled {
		isCategory[c.Path] = true
		p.rows[c.Path] = map[string]bool{}
		p.drawn[c.Path] = map[string]bool{}
		p.unnamed[c.Path] = map[string]bool{}
		p.fresh[c.Path] = map[string]bool{}
	}
	renders, writers := categoryOf(entries), writerOf(entries)
	references := map[string]links{}
	for _, c := range compiled {
		references[c.Path] = p.referenced(c, renders, writers, isCategory)
		p.drawWhole(c, renders)
	}
	for spread := true; spread; {
		spread = false
		for category, read := range references {
			spread = p.inherit(category, read) || spread
		}
	}
}

// categoryOf is, by name, the category each entry renders.
func categoryOf(entries []Entry) map[string]string {
	renders := map[string]string{}
	for _, e := range entries {
		renders[e.Name] = e.Category
	}
	return renders
}

// writerOf is, by category, the name of the entry that renders it.
func writerOf(entries []Entry) map[string]string {
	writers := map[string]string{}
	for _, e := range entries {
		writers[e.Category] = e.Name
	}
	return writers
}

// readColumns fills columns from each path under /dataset that a category spells or reads through a
// name. Of the names, only one bound to a reference can read a row's columns, so these paths name
// every column a template reads. Valid while no name bound to a field reads past that field: item
// 821 may let one do so through a choice of references.
func (p *Plan) readColumns(entries []Entry, compiled []Category) {
	rendered := categoryOf(entries)
	for _, c := range compiled {
		for _, segs := range slices.Concat(c.Reads, c.Named) {
			if len(segs) > 0 && segs[0] == "dataset" {
				p.readColumn(segs[1:], rendered)
			}
		}
	}
}

// readColumn records which column of a template's rows the path /dataset.<rest> reads: the first
// segment after the template's path that is no selector.
func (p *Plan) readColumn(rest []string, rendered map[string]string) {
	template := longestPath(rest, rendered)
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
// categories of the templates whose written rows it reads under /dataset, which don't.
type links struct {
	categories []string
	rowsOf     []string
}

// referenced is what c reads, as c spells it, and records c's own needs. renders is the category
// of each template the run writes, by its name, and writers the reverse.
func (p *Plan) referenced(c Category, renders, writers map[string]string, isCategory map[string]bool) links {
	var read links
	for _, segs := range c.Reads {
		if len(segs) > 0 && segs[0] == "dataset" {
			for _, template := range p.readRows(c.Path, renders, segs[1:]) {
				read.rowsOf = append(read.rowsOf, renders[template])
			}
			continue
		}
		if category := longestPath(segs, writers); category != "" {
			path := "/" + strings.Join(segs, ".")
			p.spell(p.fresh, c.Path, path)
			p.drawnFrom[path] = category
		}
		if category := longestPath(segs, isCategory); category != "" {
			read.categories = append(read.categories, category)
		}
	}
	return read
}

// drawWhole records each template of named that c draws a row of over all its rows.
func (p *Plan) drawWhole(c Category, named map[string]string) {
	for _, segs := range c.Whole {
		if len(segs) == 0 || segs[0] != "dataset" {
			continue
		}
		if template := longestPath(segs[1:], named); template != "" {
			p.drawn[c.Path][template] = true
		}
	}
}

// readRows records that category reads /dataset.<rest>, and returns the template whose rows that reads,
// if the run names it.
func (p *Plan) readRows(category string, named map[string]string, rest []string) []string {
	if template := longestPath(rest, named); template != "" {
		p.rows[category][template] = true
		return []string{template}
	}
	p.spell(p.unnamed, category, "/dataset."+strings.Join(rest, "."))
	return nil
}

// spell records in needs that category reads path, and in spelledBy who spelled path first, as
// an error names it: an entry written inline by the place the template writes it, dataset.<name>.
func (p *Plan) spell(needs map[string]map[string]bool, category, path string) {
	needs[category][path] = true
	if _, spelled := p.spelledBy[path]; !spelled {
		name, inline := strings.CutPrefix(category, EntryRoot+".")
		p.spelledBy[path] = category
		if inline {
			p.spelledBy[path] = "dataset." + name
		}
	}
}

// inherit adds to category's needs those of what it reads, and reports whether it added any. rows
// and unnamed follow both kinds of link. fresh and drawn follow only a referenced category: a
// template read under /dataset isn't rendered, so its draws aren't made.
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

// longestPath is the longest dot path among the keys of paths that segs starts with, "" where none is.
func longestPath[V any](segs []string, paths map[string]V) string {
	for i := len(segs); i > 0; i-- {
		p := strings.Join(segs[:i], ".")
		if _, held := paths[p]; held {
			return p
		}
	}
	return ""
}
