package tree

import (
	"github.com/larvit/fejkdata/internal/invariant"
)

// LoadFinds holds what one load finds for its templates, choices and name bindings: each
// template's and choice's name scope, as the load binds names; what each template reads and
// draws, and what each binding resolves to, as it compiles formats; and each record's columns.
// Each load stage reads here what the stages before it found, until Finish writes it all into
// the nodes.
type LoadFinds struct {
	templates map[*Template]*TemplateFinds
	choices   map[*Choice]*NameScope
	bindings  map[*NameBinding]*BindingFinds
}

func NewLoadFinds() *LoadFinds {
	return &LoadFinds{templates: map[*Template]*TemplateFinds{}, choices: map[*Choice]*NameScope{}, bindings: map[*NameBinding]*BindingFinds{}}
}

// TemplateFinds is what a load found for a template.
type TemplateFinds struct {
	nameScope   *NameScope // where its tokens look a name up
	refs        TemplateRefs
	compiled    FormatOps
	readsColumn *ColumnRead    // the column its format only reads, nil where it reads more
	columns     []RecordColumn // a record's, where it has fields, in the order written
	hidden      []RecordColumn // a record's "hidden" fields in name order, as the columns a run draws them as
	drawOrder   []int          // the indexes of columns in the order they are drawn in
}

func (t *TemplateFinds) Compiled() FormatOps { return t.compiled }

func (t *TemplateFinds) NameScope() *NameScope { return t.nameScope }

func (t *TemplateFinds) ReadsColumn() *ColumnRead { return t.readsColumn }

func (t *TemplateFinds) Refs() TemplateRefs { return t.refs }

// BindingFinds is what a load resolved a name binding to.
type BindingFinds struct {
	target NameTarget
	// addressed maps each key a read of the name lands on or passes to the spelling of the
	// first read reaching that key. A pick keeps the draws at these keys only.
	addressed map[PickKey]string
	slots     *PickSlots
	values    *ValueDraw // what a {ref where … as name} or {ref distinct N as name} draws from; nil without either clause
}

func (b *BindingFinds) Addressed() map[PickKey]string { return b.addressed }

func (b *BindingFinds) Slots() *PickSlots { return b.slots }

func (b *BindingFinds) Target() NameTarget { return b.target }

// Of is what l holds for t, else what Finish wrote into t. Where Finish hasn't written t and
// l doesn't hold it, Of panics, naming the phase.
func (l *LoadFinds) Of(t *Template) *TemplateFinds {
	if tl, loading := l.templates[t]; loading {
		return tl
	}
	return t.found()
}

// Compiled is t's compiled format during l's load, as Template.Compiled is after it.
func (l *LoadFinds) Compiled(t *Template) FormatOps { return l.Of(t).compiled }

// ReadsColumn is the column t reads during l's load, as Template.ReadsColumn is after it.
func (l *LoadFinds) ReadsColumn(t *Template) *ColumnRead { return l.Of(t).readsColumn }

// template is what l holds for t, which must belong to l's load; it makes the entry on first use.
func (l *LoadFinds) template(t *Template) *TemplateFinds {
	tl, held := l.templates[t]
	if !held {
		tl = &TemplateFinds{}
		l.templates[t] = tl
	}
	return tl
}

// Binding is what l holds for b, else what Finish wrote into b. Where Finish hasn't written b
// and l doesn't hold it, Binding panics, naming the phase.
func (l *LoadFinds) Binding(b *NameBinding) *BindingFinds {
	if bl, loading := l.bindings[b]; loading {
		return bl
	}
	return b.found()
}

// SetNameScope records sc as the scope t's tokens look a name up in.
func (l *LoadFinds) SetNameScope(t *Template, sc *NameScope) { l.template(t).nameScope = sc }

// SetChoiceScope records sc as the scope c's items look a name up in.
func (l *LoadFinds) SetChoiceScope(c *Choice, sc *NameScope) { l.choices[c] = sc }

// SetRefs records what t's references resolve to.
func (l *LoadFinds) SetRefs(t *Template, refs TemplateRefs) { l.template(t).refs = refs }

// SetCompiled records t's compiled format.
func (l *LoadFinds) SetCompiled(t *Template, ops FormatOps) { l.template(t).compiled = ops }

// SetOp replaces op i of t's compiled format with o, its call and draw built.
func (l *LoadFinds) SetOp(t *Template, i int, o Op) { l.template(t).compiled.ops[i] = o }

// SetReadsColumn records the column t's format only reads; nil where it reads more.
func (l *LoadFinds) SetReadsColumn(t *Template, c *ColumnRead) { l.template(t).readsColumn = c }

// SetColumns records a record's columns, in the order written, the indexes of those columns
// in the order they are drawn in, and its "hidden" fields as columns, in name order.
func (l *LoadFinds) SetColumns(t *Template, columns []RecordColumn, drawOrder []int, hidden []RecordColumn) {
	f := l.template(t)
	f.columns, f.drawOrder, f.hidden = columns, drawOrder, hidden
}

// SetTarget records what b resolves to, the first find of a binding.
func (l *LoadFinds) SetTarget(b *NameBinding, target NameTarget) {
	l.bindings[b] = &BindingFinds{target: target, slots: NewPickSlots()}
}

// SetAddressed records the keys a read of b lands on or passes, each with the spelling of the
// first read reaching it.
func (l *LoadFinds) SetAddressed(b *NameBinding, keys map[PickKey]string) {
	l.bindings[b].addressed = keys
}

// EachBinding calls visit with each binding l holds and what l found for it, in no order.
func (l *LoadFinds) EachBinding(visit func(*NameBinding, *BindingFinds)) {
	for b, found := range l.bindings {
		visit(b, found)
	}
}

// SetValues records what b's where or distinct clause draws from.
func (l *LoadFinds) SetValues(b *NameBinding, v *ValueDraw) { l.bindings[b].values = v }

// Finish writes what l holds into its templates, choices and bindings. Each is written
// once, by the load that found it, so Finish panics on a template written before; every
// choice and binding a load finds sits in a template of that load.
func (l *LoadFinds) Finish() {
	for t, tl := range l.templates {
		if t.finds != nil {
			panic(invariant.Broken("template %q is finished twice", t.syntax.Format))
		}
		t.finds = tl
	}
	for c, sc := range l.choices {
		c.nameScope = sc
	}
	for b, bl := range l.bindings {
		b.finds = bl
	}
}

func (t *Template) found() *TemplateFinds {
	if t.finds == nil {
		panic(invariant.Broken("template %q is read before LoadFinds.Finish; a load stage reads it through its own load's LoadFinds", t.syntax.Format))
	}
	return t.finds
}

func (b *NameBinding) found() *BindingFinds {
	if b.finds == nil {
		panic(invariant.Broken("name %q is read before LoadFinds.Finish; a load stage reads it through its own load's LoadFinds", b.name))
	}
	return b.finds
}
