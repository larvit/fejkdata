package engine

import (
	"github.com/larvit/fejkdata/internal/engine/fence"
	"github.com/larvit/fejkdata/internal/engine/load"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/mistakes"
)

func siteNodes(sites []categorySite) fence.NodeSet {
	return func(fn func(at mistakes.Place, n tree.Node) error) error {
		for _, s := range sites {
			if err := load.EachNode(s.n, s.place(), fn); err != nil {
				return err
			}
		}
		return nil
	}
}

func inlineNodes(n tree.Node, at mistakes.Place) fence.NodeSet {
	return func(fn func(at mistakes.Place, m tree.Node) error) error { return load.EachNode(n, at, fn) }
}

// pipeline is the one load pipeline, run over a set of nodes and the finds the compile of those nodes began;
// its fields are where entry points differ.
type pipeline struct {
	nodes   fence.NodeSet
	finds   *tree.LoadFinds
	resolve func() ([]load.TemplateSite, error)
	// The struct whose fields type the columns; nil where the data types them.
	typedBy *fence.GoStruct
}

// categoryPipeline is the pipeline over the categories of one load, their references
// resolving against root.
func categoryPipeline(sites []categorySite, root map[string]tree.Node, l *tree.LoadFinds) pipeline {
	return pipeline{
		nodes: siteNodes(sites),
		finds: l,
		resolve: func() ([]load.TemplateSite, error) {
			if err := linkTables(sites); err != nil {
				return nil, err
			}
			return resolveCategoryTemplates(sites, root, l)
		},
	}
}

// run loads, then fences. resolve binds what each template's tokens read, and refuses a name or
// reference that can't resolve. load.SettleRecords fixes each record's columns, and Finish writes
// what the load found into the nodes, so every fence reads finished nodes.
func (p pipeline) run() error {
	ts, err := p.resolve()
	if err != nil {
		return err
	}
	load.SettleRecords(p.nodes, p.finds)
	p.finds.Finish()
	return fence.Check(p.nodes, ts, p.typedBy)
}

func linkTables(sites []categorySite) error {
	for _, s := range sites {
		if t, isTable := s.n.(*tree.Table); isTable {
			if err := load.LinkTable(t, s.in.Children()); err != nil {
				return s.place().Errorf(": %w", err)
			}
		}
	}
	return nil
}

// resolveCategoryTemplates resolves every template of the categories, once all data is merged, so a
// reference sees the override-resolved tree. A format holding a reference can be checked only once
// it is connected, so a format's references are checked after that, and such an error names the
// category's path, not the file. Code health. Valid while checking a format needs its references
// connected.
func resolveCategoryTemplates(sites []categorySite, root map[string]tree.Node, l *tree.LoadFinds) ([]load.TemplateSite, error) {
	var ts []load.TemplateSite
	for _, s := range sites {
		if err := load.EachNode(s.n, s.place(), func(at mistakes.Place, n tree.Node) error {
			if t, isTemplate := n.(*tree.Template); isTemplate {
				ts = append(ts, load.TemplateSite{Template: t, Folder: s.dir, Place: at})
			}
			return nil
		}); err != nil {
			return nil, err
		}
	}
	if err := load.CompileTemplates(ts, root, l); err != nil {
		return nil, err
	}
	return ts, nil
}
