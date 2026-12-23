package load

import (
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
	"github.com/larvit/fejkdata/internal/mistakes"
)

// TemplateSite is a template to resolve, with the folders holding its category and the place
// its errors carry.
type TemplateSite struct {
	Template *tree.Template
	Folder   []string
	Place    mistakes.Place
}

// ResolveInlineTemplates resolves every template in n against the categories in root. An error in
// one names its place, counted from at, the place of n.
func ResolveInlineTemplates(n tree.Node, at mistakes.Place, root map[string]tree.Node, l *tree.LoadFinds) ([]TemplateSite, error) {
	var ts []TemplateSite
	if err := EachNode(n, at, func(at mistakes.Place, n tree.Node) error {
		if t, isTemplate := n.(*tree.Template); isTemplate {
			ts = append(ts, TemplateSite{Template: t, Place: at})
		}
		return nil
	}); err != nil {
		return nil, err
	}
	if err := CompileTemplates(ts, root, l); err != nil {
		return nil, err
	}
	return ts, nil
}

// IndexPaths records in index, for n and each node under it, the segments reaching it from
// where path reaches n; a node already in index keeps its first path.
func IndexPaths(n tree.Node, path []string, index map[tree.Node][]string) {
	if _, seen := index[n]; seen {
		return
	}
	index[n] = path
	for _, c := range Contained(n) {
		below := path
		if c.name != "" {
			below = append(path[:len(path):len(path)], c.name)
		}
		IndexPaths(c.Node, below, index)
	}
	if t, isTable := n.(*tree.Table); isTable {
		for _, linked := range t.ChildTables() {
			IndexPaths(linked, append(path[:len(path):len(path)], linked.Rows().Segment()), index)
		}
	}
}

// stage is what one compile stage hands the next: the templates of one CompileTemplates call and
// what the load has found for them. Each type below names the stages that have run. A stage's
// function takes the type the one before it returns, so the compiler holds their order: each
// reads what the stages before it wrote.
type stage struct {
	ts []TemplateSite
	l  *tree.LoadFinds
}

type (
	// withRefs holds each template's references resolved.
	withRefs stage
	// withTargets also holds what each name binds, found from its binder's references.
	withTargets stage
	// withFormats also holds each format compiled against its references and its names' targets.
	withFormats stage
	// withOps also holds each op's call and draw. It needs every format compiled, since an adddays
	// call takes the layout its date operand prints in.
	withOps stage
	// withReads also holds the column each template reads, and what each name's reads address.
	withReads stage
)

// CompileTemplates compiles ts into l in the stages that the types above name. The last,
// placeFreshReads, numbers a slot for each fresh read a name's pick keeps, from what the name's
// reads address.
func CompileTemplates(ts []TemplateSite, root map[string]tree.Node, l *tree.LoadFinds) error {
	refs, err := resolveAllRefs(stage{ts: ts, l: l}, root)
	if err != nil {
		return err
	}
	formats, err := compileFormats(setNameTargets(refs))
	if err != nil {
		return err
	}
	ops, err := buildOps(formats)
	if err != nil {
		return err
	}
	placeFreshReads(setReads(ops))
	return nil
}

func resolveAllRefs(s stage, root map[string]tree.Node) (withRefs, error) {
	for _, site := range s.ts {
		refs, err := resolveRefs(site.Template, site.Folder, site.Place, root)
		if err != nil {
			return withRefs{}, err
		}
		s.l.SetRefs(site.Template, refs)
	}
	return withRefs(s), nil
}

func setNameTargets(s withRefs) withTargets {
	for b, target := range nameTargets(s.ts, s.l) {
		s.l.SetTarget(b, target)
	}
	return withTargets(s)
}

func compileFormats(s withTargets) (withFormats, error) {
	for _, site := range s.ts {
		compiled, err := compileFormat(site.Template, s.l)
		if err != nil {
			return withFormats{}, site.Place.Errorf(": %w", err)
		}
		s.l.SetCompiled(site.Template, compiled)
	}
	return withFormats(s), nil
}

func setReads(s withOps) withReads {
	for _, site := range s.ts {
		s.l.SetReadsColumn(site.Template, columnReadOf(site.Template, s.l))
	}
	for b, keys := range tree.AddressedKeys(ReadsOfNames(s.ts, s.l.Compiled)) {
		s.l.SetAddressed(b, keys)
	}
	return withReads(s)
}

// buildOps completes each op of s, and gives its finds the draw
// of each name bound to a token with a where or a unique clause.
func buildOps(s withFormats) (withOps, error) {
	l, words := s.l, map[tree.WordsAt]*tree.WordList{}
	for _, site := range s.ts {
		tl := l.Of(site.Template)
		for i, parts := range tl.Compiled().Ops() {
			o, err := newOp(site.Template, parts, l, words)
			if err != nil {
				return withOps{}, site.Place.Errorf(": token {%s}: %w", parts.Token().Body, err)
			}
			l.SetOp(site.Template, i, o)
			if v, ok := o.Draw().(*tree.ValueDraw); ok && o.Token().Kind == grammar.NameBind {
				l.SetValues(tl.NameScope().Bindings()[o.Token().Bound], v)
			}
		}
	}
	return withOps(s), nil
}
