package tree_test

import (
	"testing"

	"github.com/larvit/fejkdata/internal/engine/tree"
)

func TestOpenScopeSaysWhichNodesOpenAScopeAndOfWhichKind(t *testing.T) {
	once := tree.NewTemplate(tree.TemplateSyntax{Format: "x"})
	repeated := tree.NewTemplate(tree.TemplateSyntax{Format: "x", Repeat: 3})
	choice := tree.NewChoice(nil, nil, nil)
	cases := map[string]struct {
		n          tree.Node
		root, item bool
		kind       tree.ScopeKind
		opens      bool
	}{
		"a category's root":                {once, true, false, tree.ScopeCategory, true},
		"a root that is a choice":          {choice, true, false, tree.ScopeCategory, true},
		"a root that repeats":              {repeated, true, false, tree.ScopeRepeat, true},
		"a repeat below the root":          {repeated, false, false, tree.ScopeRepeat, true},
		"a choice's item that repeats":     {repeated, false, true, tree.ScopeRepeat, true},
		"a choice's item":                  {once, false, true, tree.ScopeChoiceItem, true},
		"a field rendered once":            {once, false, false, 0, false},
		"a choice that is a choice's item": {choice, false, true, 0, false},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			scope, opens := tree.OpenScope(nil, c.n, c.root, c.item)
			if opens != c.opens {
				t.Fatalf("OpenScope opens = %v, want %v", opens, c.opens)
			}
			if opens && scope.Kind() != c.kind {
				t.Errorf("the scope's Kind = %v, want %v", scope.Kind(), c.kind)
			}
		})
	}
}
