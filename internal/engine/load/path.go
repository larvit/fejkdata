package load

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
	"github.com/larvit/fejkdata/internal/invariant"
	"github.com/larvit/fejkdata/internal/mistakes"
)

// ChildNamed is the child tree.Child finds, else an error saying why seg names nothing under n.
func ChildNamed(n tree.Node, seg string) (tree.Node, error) {
	if err := refuseStepSyntax(n, seg); err != nil {
		return nil, err
	}
	if child, ok := tree.Child(n, seg); ok {
		return child, nil
	}
	return nil, noChild(n, seg)
}

// refuseStepSyntax refuses seg where it is a selector or "..": ChildNamed takes neither step.
func refuseStepSyntax(n tree.Node, seg string) error {
	switch {
	case grammar.IsSelector(seg):
		return fmt.Errorf("%s is not a table, so it has no row to select", grammar.SelectorOf(seg))
	case seg == "..":
		if c, ok := n.(*tree.TableColumn); ok {
			return fmt.Errorf(`".." steps up from a table's row, and %q is a column; put the ".." right after the row`, c.Name())
		}
		return fmt.Errorf(`".." steps up only from a table's row; name any other level by its path from the data root`)
	}
	return nil
}

// noChild says why seg names no child of n.
func noChild(n tree.Node, seg string) error {
	switch n := n.(type) {
	case *tree.Folder:
		return NoEntry{seg}
	case *tree.Template, *tree.NullItem:
	case *tree.TableColumn:
		if n.Name() == n.Table().Rows().Options().Parent {
			return fmt.Errorf("no field %q: %q is the link column, holding its parent's key; to read the row it links to, step up with ..%s.%s", seg, n.Name(), n.Name(), seg)
		}
		return fmt.Errorf("no field %q: %q is a column, and a cell holds no fields", seg, n.Name())
	default:
		panic(invariant.Broken("noChild has no case for node %T", n))
	}
	return fmt.Errorf("no field %q", seg)
}

// compiledPath walks a path and proves it reaches a node whichever way the draws go: every
// variant of a choice carries the rest of it, and is walked, a selector names a row inside the
// rows selected before it, and no level read carries a repeat. Once run, it holds the steps a
// draw takes, every leaf the path may render, and the last table it stepped through. headSpans is
// how many of tail's first segments head stands for. An error names a level as head, then tail's
// segments after those, up to that level.
type compiledPath struct {
	pins      tree.Pins
	lastTable *tree.Table
	head      string
	headSpans int
	tail      []string
	steps     []tree.PathStep
	Leaves    []tree.Node
	LeafOdds  []float64          // the odds a draw lands on each leaf, by the items of the choices the path passes
	LeafItems [][]tree.DrawnItem // the items a draw picks on its way to each leaf
	items     []tree.DrawnItem   // the items picked on the way to the variant being walked
}

func (w *compiledPath) run(n tree.Node) (tree.Node, error) {
	return w.walk(n, w.tail)
}

func (w *compiledPath) walk(n tree.Node, tail []string) (tree.Node, error) {
	return w.walkVariant(n, tail, 1)
}

// walkVariant walks tail from n, a variant that a draw lands on with odds odds.
func (w *compiledPath) walkVariant(n tree.Node, tail []string, odds float64) (tree.Node, error) {
	at := pathPos{n: n, tail: tail}
	for at.more() {
		if c, ok := at.n.(*tree.Choice); ok {
			return w.walkEvery(c, at.tail, odds)
		}
		var err error
		if w.steps, err = w.compileStep(&at, w.steps); err != nil {
			return nil, err
		}
	}
	w.Leaves = append(w.Leaves, at.n)
	w.LeafOdds = append(w.LeafOdds, odds)
	w.LeafItems = append(w.LeafItems, slices.Clone(w.items))
	return at.n, nil
}

// repeatLevelError refuses a read into the level that within reaches from head, a field, a name or
// the "/" and path of a category. Only the last is a place: a field may have an entry's name.
func repeatLevelError(head, within string) error {
	level := errors.New(strconv.Quote(join(head, within)))
	if category, isRef := strings.CutPrefix(head, "/"); isRef {
		level = mistakes.Place{Root: category}.Field(within).Quoted("/")
	}
	return fmt.Errorf("the level %w carries a repeat, so a path cannot read one draw of it; read %w whole", level, level)
}

// pathPos is where a walk stands: the node reached, the tail left to walk from it, and fromRow,
// whether the walk entered n, a table, from a row of a table linked to it.
type pathPos struct {
	n       tree.Node
	tail    []string
	fromRow bool
}

func (p pathPos) more() bool { return len(p.tail) > 0 || p.fromRow }

// compileStep takes the first step of at.tail from at.n, which must not be a choice, moves at past
// it, and appends the step to steps: a field, or the route through a table. It returns steps
// and never keeps them in w. CallerPathSteps hands it a buffer on its caller's stack, and a
// buffer kept in w moves to the heap, which costs every draw an allocation. Go's escape analysis
// tracks a struct's fields as one, so don't merge the path walks into one struct and a loop with a
// mode: what one walk leaks would move the others' buffers to the heap. For the same reason
// render's drawAcrossTables takes its state as parameters. Goal 8. Valid while the analysis does so.
func (w *compiledPath) compileStep(at *pathPos, steps []tree.PathStep) ([]tree.PathStep, error) {
	i := len(w.tail) - len(at.tail)
	switch x := at.n.(type) {
	case *tree.Table:
		r, err := routeThrough(x, at.tail, at.fromRow)
		if err != nil {
			return steps, err
		}
		w.lastTable = x
		*at = r.then
		return routeSteps(steps, &w.pins, x, r, i)
	case *tree.Template:
		if x.Repeat() > 1 && !grammar.IsSelector(at.tail[0]) {
			return steps, repeatLevelError(w.head, grammar.JoinSegments(w.tail[w.headSpans:i]))
		}
	}
	next, err := ChildNamed(at.n, at.tail[0])
	if err != nil {
		return steps, err
	}
	steps = append(steps, tree.PathStep{Kind: tree.StepField, At: i, Name: at.tail[0]})
	*at = pathPos{n: next, tail: at.tail[1:]}
	return steps, nil
}

// walkEvery walks every variant and keeps the first one's steps: every variant carries
// the rest of the path, so each compiles to the same steps past the choice.
func (w *compiledPath) walkEvery(c *tree.Choice, tail []string, odds float64) (tree.Node, error) {
	if err := carriedByAll(c, tail); err != nil {
		return nil, err
	}
	var last tree.Node
	// before has no spare capacity, so each variant's append copies and leaves the first variant's
	// steps intact.
	before, first := w.steps[:len(w.steps):len(w.steps)], w.steps
	picked := w.items[:len(w.items):len(w.items)]
	defer func() { w.items = picked }()
	for i, item := range c.Items() {
		var err error
		w.steps = before
		w.items = append(picked, tree.DrawnItem{Level: len(w.tail) - len(tail), Item: i})
		if last, err = w.walkVariant(item, tail, odds*c.Odds(i)); err != nil {
			return nil, err
		}
		if i == 0 {
			first = w.steps
		}
	}
	w.steps = first
	return last, nil
}

// CallerPathSteps proves a path reaches a node without drawing, appending to steps the steps a
// draw takes. Where compiledPath walks every variant of a choice, it walks the first,
// which carriedByAll lets stand for all.
func CallerPathSteps(n tree.Node, tail []string, steps []tree.PathStep) ([]tree.PathStep, error) {
	w := compiledPath{tail: tail}
	for at := (pathPos{n: n, tail: tail}); at.more(); {
		if c, ok := at.n.(*tree.Choice); ok {
			if err := carriedByAll(c, at.tail); err != nil {
				return nil, err
			}
			at.n = c.Items()[0]
			continue
		}
		var err error
		if steps, err = w.compileStep(&at, steps); err != nil {
			return nil, err
		}
	}
	return steps, nil
}

// LastTableOn is the last table a path from n steps through, nil where it steps through none: a
// path that ends at a table, with no step into it, names the table and steps through none.
func LastTableOn(n tree.Node, tail []string) (*tree.Table, error) {
	w := compiledPath{tail: tail}
	_, err := w.run(n)
	return w.lastTable, err
}

// Paths lists the dot paths a caller is shown below n, relative to it, where "" is n itself.
// A folder has no value of its own, so it contributes only its children's. A field in a
// template's "hidden", and every path below it, is left out: it stays readable by its path.
func Paths(n tree.Node) []string { return walkPaths(n, false) }

// walkPaths lists what Paths lists, or with reachable, every path a read can reach: also the
// paths below a level carrying a repeat, where a path meets the repeat's refusal, and the fields
// in "hidden".
func walkPaths(n tree.Node, reachable bool) []string {
	switch n := n.(type) {
	case *tree.Folder:
		return folderPaths(n, reachable)
	case *tree.Template:
		return templatePaths(n, reachable)
	case *tree.Table:
		return tablePaths(n, reachable)
	case *tree.TableColumn, *tree.TableRow, *tree.NullItem:
		return []string{""}
	case *tree.Choice:
		shared := n.Shared() // built by compileChoice, with reachable set
		if !reachable {
			shared = sharedPaths(n.Items(), false)
		}
		return append([]string{""}, tree.SortedNames(shared)...)
	default:
		panic(invariant.Broken("paths has no case for node %T", n))
	}
}

// folderPaths is each child's paths under its name, the loaded children first, then those its
// index lists.
func folderPaths(f *tree.Folder, reachable bool) []string {
	var out []string
	for _, name := range tree.SortedNames(f.Children()) {
		out = appendUnder(out, name, walkPaths(f.Children()[name], reachable))
	}
	for _, name := range tree.SortedNames(f.Unloaded()) {
		out = appendUnder(out, name, f.Unloaded()[name].Entry().Paths)
	}
	return out
}

// templatePaths is the template itself, then each field's paths under its name, none below a
// repeat and none of a hidden field, unless reachable.
func templatePaths(t *tree.Template, reachable bool) []string {
	out := []string{""}
	if t.Repeat() > 1 && !reachable {
		return out
	}
	for _, name := range tree.SortedNames(t.Fields()) {
		if t.Hiddens()[name] && !reachable {
			continue
		}
		out = appendUnder(out, name, walkPaths(t.Fields()[name], reachable))
	}
	return out
}

func appendUnder(out []string, name string, ps []string) []string {
	for _, p := range ps {
		out = append(out, join(name, p))
	}
	return out
}

// tablePaths is a table's columns, then each table linked to it under its name: the
// direct descents, a step at a time. A path may skip a table, as region.locality skips
// municipality, but such a path is not listed: a chain of tables has one for every subsequence of
// it, which would bury the direct one. Goal 5. Valid while a path may skip a table.
func tablePaths(t *tree.Table, reachable bool) []string {
	out := append([]string{""}, t.Rows().Header()...)
	sort.Strings(out[1:])
	for _, c := range t.ChildTables() {
		out = appendUnder(out, c.Rows().Segment(), walkPaths(c, reachable))
	}
	return out
}

// CategoryPath is the dot path of the category name in the folders dir.
func CategoryPath(dir []string, name string) string { return join(strings.Join(dir, "."), name) }

func join(prefix, name string) string {
	switch {
	case prefix == "":
		return name
	case name == "":
		return prefix
	}
	return prefix + "." + name
}

// sharedPaths is the sub-paths every item carries — the only ones a path may step
// through a choice to reach. It intersects, bailing as soon as the set
// is empty, which is immediate for a choice of plain strings.
func sharedPaths(items []tree.Node, reachable bool) map[string]bool {
	shared := subPaths(items[0], reachable)
	for _, it := range items[1:] {
		if len(shared) == 0 {
			return nil
		}
		next := subPaths(it, reachable)
		for p := range shared {
			if !next[p] {
				delete(shared, p)
			}
		}
	}
	return shared
}

// subPaths is walkPaths(n, reachable) as a set, without the empty path that means n itself.
func subPaths(n tree.Node, reachable bool) map[string]bool {
	out := map[string]bool{}
	for _, p := range walkPaths(n, reachable) {
		if p != "" {
			out[p] = true
		}
	}
	return out
}

// carriedByAll is the choice rule a path that must reach a node on every call obeys:
// the rest of the tail must be one every variant carries.
func carriedByAll(c *tree.Choice, rest []string) error {
	if want := strings.Join(rest, "."); !c.Shared()[want] {
		return unreachableInChoice(c, want)
	}
	return nil
}

// unreachableInChoice reports that a path cannot step through this choice, listing
// what every variant does carry. An item that only reads a reference carries no path, though the
// category it reads may hold the field, so the error names that item and not a missing field.
func unreachableInChoice(c *tree.Choice, want string) error {
	if ref, found := referenceItem(c); found {
		return fmt.Errorf("item {%s} of this %d-way choice is a reference, and a path reads only a field an item holds itself; %s", ref, len(c.Items()), fixForReferenceItems(want))
	}
	if len(c.Shared()) == 0 {
		return fmt.Errorf("no variant of this %d-way choice carries %q", len(c.Items()), want)
	}
	offered := tree.SortedNames(c.Shared())
	return fmt.Errorf("not every variant of this %d-way choice carries %q; all carry %v", len(c.Items()), want, offered)
}

// fixForReferenceItems names no field for a path of two steps or more: a field named after the
// first step is read deeper only where it holds fields of its own, and a column's cell never is.
func fixForReferenceItems(want string) string {
	if strings.Contains(want, ".") {
		return "give each item a field that holds the value, or make the items rows of a table with a column that holds it"
	}
	return fmt.Sprintf("give each item a field %q, or make the items rows of a table with a column %q", want, want)
}

func referenceItem(c *tree.Choice) (string, bool) {
	for _, it := range c.Items() {
		if ref, found := itemReference(it); found {
			return ref, true
		}
	}
	return "", false
}

func itemReference(n tree.Node) (string, bool) {
	t, isTemplate := n.(*tree.Template)
	if !isTemplate || len(t.Fields()) > 0 || len(t.Tokens()) != 1 {
		return "", false
	}
	tok := t.Tokens()[0]
	return tok.Body, tok.Kind == grammar.PathRead && len(tok.Arms) == 1 && grammar.IsRef(tok.Arms[0])
}

func provePath(n tree.Node, tail []string, head string, headSpans int) error {
	_, err := (&compiledPath{head: head, headSpans: headSpans, tail: tail}).run(n)
	return err
}

// CompilePath compiles a path provePath proved.
func CompilePath(n tree.Node, tail []string) compiledPath {
	w := compiledPath{tail: tail}
	if _, err := w.run(n); err != nil {
		panic(invariant.Broken("%s: %v; the path should have been proved before it was compiled", grammar.JoinSegments(tail), err))
	}
	return w
}
