package engine

import (
	"errors"
	"fmt"
	"sort"

	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/engine/load"
	"github.com/larvit/fejkdata/internal/engine/render"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/grammar"
	"github.com/larvit/fejkdata/internal/mistakes"
)

// MaxRepeat caps a repeat, and caps the renders nested repeats multiply to along any one path.
const MaxRepeat = load.MaxRepeat

// MaxRunRepeat is the highest "repeat" a run takes, at the top of its template or in an entry of
// its dataset.
const MaxRunRepeat = load.MaxRunRepeat

// parseCallerPath strips the / a caller's path may start with and splits the path.
func parseCallerPath(path string) (string, []string, error) {
	path, err := grammar.CallerPath(path)
	if err != nil {
		return "", nil, err
	}
	segs, err := grammar.SplitPath(path)
	return path, segs, err
}

// loadOn loads the unloaded category segs names or passes. A failed load matches ErrLoad.
// The load takes finds of its own, since no other load shares them: a tree.LoadFinds
// holds what one load found for the nodes it compiles, and every load before this one wrote its
// finds into its nodes when it finished (tree.LoadFinds.Finish), where this load reads them.
func loadOn(root *tree.Folder, segs []string) error {
	if c, ok := categoryOn(root, segs); ok && c.unloaded() {
		if err := loadReached(root, nil, tree.NewLoadFinds(), []categoryAt{c}); err != nil {
			return loadError{err}
		}
	}
	return nil
}

// loadCallerPath parses a caller's path and loads the category it reaches, as every entry point
// does before it walks the path, since a walk doesn't load anything.
func loadCallerPath(root *tree.Folder, path string) (string, []string, error) {
	path, segs, err := parseCallerPath(path)
	if err != nil {
		return "", nil, err
	}
	return path, segs, loadOn(root, segs)
}

// Fake draws the value a caller's path names, first loading any unloaded category it reaches.
// A failed load matches ErrLoad.
func Fake(s *drawstate.State, root *tree.Folder, path string) (string, error) {
	path, segments, err := loadCallerPath(root, path)
	if err != nil {
		return "", err
	}
	n, pins, err := drawCallerPath(s, root, segments)
	if err != nil {
		return "", noDataNote(root, mistakes.Place{Root: path}.Errorf(": %w", err))
	}
	if _, ok := n.(*tree.Folder); ok {
		return "", mistakes.Place{Root: path}.Errorf(" names a folder, not a value")
	}
	return render.Pinned(s, n, &pins), nil
}

// drawCallerPath walks a caller's path to the node it names, returning the rows its leaf renders in.
// It walks the path once without drawing first, so a path that fails moves no seeded stream (goal
// 12). Valid while that walk costs little against the draw it guards.
func drawCallerPath(s *drawstate.State, root tree.Node, segments []string) (tree.Node, tree.Pins, error) {
	var buf [16]tree.PathStep
	steps, err := load.CallerPathSteps(root, segments, buf[:0])
	if err != nil {
		return nil, tree.Pins{}, err
	}
	var pins tree.Pins
	n, leafPins := render.Walk(s, root, steps, &pins)
	return n, *leafPins, nil
}

// List is the sorted dotted paths Fake renders.
func List(root *tree.Folder) []string {
	out := load.Paths(root)
	sort.Strings(out)
	return out
}

// noDataNote adds to err, where a segment names nothing and root holds no data at all, that no
// data is loaded.
func noDataNote(root *tree.Folder, err error) error {
	var ne load.NoEntry
	if errors.As(err, &ne) && len(root.Children()) == 0 && len(root.Unloaded()) == 0 {
		return fmt.Errorf("%w; no data is loaded", err)
	}
	return err
}
