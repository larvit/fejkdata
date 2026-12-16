package grammar

import (
	"reflect"
	"testing"
)

func TestCutWordIgnoresAnApostropheOutsideAClauseOrInsideASelector(t *testing.T) {
	for _, c := range []struct{ body, head, rest string }{
		{"o'neil where not 'a where b'", "o'neil", "not 'a where b'"},
		{"t[a'b] where length 3", "t[a'b]", "length 3"},
		{"t[x where y] where length 3", "t[x where y]", "length 3"},
	} {
		head, rest, found := cutWord(c.body, whereWord, false)
		if !found || head != c.head || rest != c.rest {
			t.Errorf("cutWord(%q) = %q, %q, %v, want %q, %q", c.body, head, rest, found, c.head, c.rest)
		}
	}
}

func TestCutWordHonoursAQuoteOnceAClauseOpens(t *testing.T) {
	head, rest, found := cutWord("w where not 'a unique b' unique 2", uniqueWord, false)
	if !found || head != "w where not 'a unique b'" || rest != "2" {
		t.Errorf("cutWord(unique) = %q, %q, %v, want %q, %q", head, rest, found, "w where not 'a unique b'", "2")
	}
}

func TestCutWordFollowsEachRuleOfItsGrammar(t *testing.T) {
	for name, c := range map[string]struct {
		body, word string
		inClause   bool
		head, rest string
		found      bool
	}{
		"a keyword is a whole word":                    {"wherever where x", whereWord, false, "wherever", "x", true},
		"a longer word holding it is no keyword":       {"a nowhere", whereWord, false, "a nowhere", "", false},
		"a word opening the body is no keyword":        {"where x", whereWord, false, "where x", "", false},
		"a keyword may end the body":                   {"a where", whereWord, false, "a", "", true},
		"the word after as is the name bound":          {"x as where", whereWord, false, "x as where", "", false},
		"a keyword may follow a name spelt like it":    {"x as where where length 3", whereWord, false, "x as where", "length 3", true},
		"a selector holds no keyword":                  {"t[a where b]", whereWord, false, "t[a where b]", "", false},
		"an apostrophe before the clause is text":      {"it's unique 2", uniqueWord, false, "it's", "2", true},
		"a unique clause opens a clause for where too": {"w unique 2 joined ' where ' where x", whereWord, false, "w unique 2 joined ' where '", "x", true},
		"a quote in a clause holds no keyword":         {"w where not ' unique '", uniqueWord, false, "w where not ' unique '", "", false},
		"a body inside a clause quotes from its start": {"not 'a unique b' unique 2", uniqueWord, true, "not 'a unique b'", "2", true},
		"a selector in a clause holds no keyword":      {"t[a unique b] unique 2", uniqueWord, true, "t[a unique b]", "2", true},
		"the cut drops one space after the keyword":    {"a where  x", whereWord, false, "a", " x", true},
	} {
		t.Run(name, func(t *testing.T) {
			head, rest, found := cutWord(c.body, c.word, c.inClause)
			if head != c.head || rest != c.rest || found != c.found {
				t.Errorf("cutWord(%q, %q, %v) = %q, %q, %v, want %q, %q, %v", c.body, c.word, c.inClause, head, rest, found, c.head, c.rest, c.found)
			}
		})
	}
}

func TestLastAsOutsideSkipsAQuotedAs(t *testing.T) {
	before, name, found := lastAsOutside("not 'x as y' as n")
	if !found || before != "not 'x as y'" || name != "n" {
		t.Errorf("lastAsOutside = %q, %q, %v, want %q, %q", before, name, found, "not 'x as y'", "n")
	}
}

func TestCutOutsideAndIndexOutsideSkipASelectorAndIgnoreAnApostrophe(t *testing.T) {
	if before, after, found := cutOutside("a[x as y] as n", AsWord); !found || before != "a[x as y]" || after != "n" {
		t.Errorf("cutOutside(%q, as) = %q, %q, %v, want %q, %q", "a[x as y] as n", before, after, found, "a[x as y]", "n")
	}
	if i := indexOutside("o'neil|b", '|'); i != 6 {
		t.Errorf("indexOutside(%q, '|') = %d, want 6", "o'neil|b", i)
	}
	if i := indexOutside("a[x|y]|b", '|'); i != 6 {
		t.Errorf("indexOutside(%q, '|') = %d, want 6", "a[x|y]|b", i)
	}
}

func TestSplitArgsSkipsACommaInAQuoteOrASelector(t *testing.T) {
	for in, want := range map[string][]string{
		"'a,b', [c,d], e": {"'a,b'", "[c,d]", "e"},
		"x[a'b], c":       {"x[a'b]", "c"},
		"'[a', b":         {"'[a'", "b"},
	} {
		if got := splitArgs(in); !reflect.DeepEqual(got, want) {
			t.Errorf("splitArgs(%q) = %q, want %q", in, got, want)
		}
	}
}
