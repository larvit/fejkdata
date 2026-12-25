// Package racepick picks the tests that run under the race detector on a pull request that cuts no
// release: those tests.txt lists. The detector finds nothing in code that runs in one goroutine, and
// running every test with it takes several times as long, so only the pull request that cuts a
// release does that. Valid while goroutines and locks are few.
//
// Two checks stop a test from being left out. Built with the racepick tag, Workers ends a run where
// an unlisted test reaches a goroutine's start. internal/racepick/run fails where a goroutine's start
// outside a test file doesn't call Workers, where an unlisted test starts a goroutine itself, or where
// the listed tests don't reach a goroutine's start or a lock.
package racepick

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"
)

// Module is the module whose tests tests.txt lists.
const Module = "github.com/larvit/fejkdata"

//go:embed tests.txt
var list string

// Pick is a listed test: its package's folder, as `go test` takes it, and its name.
type Pick struct{ Dir, Test string }

// Picks are the tests tests.txt lists.
func Picks() []Pick { return parse(list) }

func parse(text string) []Pick {
	var picks []Pick
	for _, line := range strings.Split(text, "\n") {
		if fields := strings.Fields(line); len(fields) == 2 && fields[0] != "#" {
			picks = append(picks, Pick{fields[0], fields[1]})
		}
	}
	return picks
}

// refusal is why a run ends that starts a goroutine in the innermost of functions, its stack, or
// empty where the test in that stack is listed. A subtest that is a helper's function, not a
// closure in the test, has a stack without its test.
func refusal(functions []string, picks []Pick) string {
	for _, function := range functions {
		if pick, ok := testOf(function); ok {
			if slices.Contains(picks, pick) {
				return ""
			}
			return fmt.Sprintf("%s reaches code that starts goroutines, so add %q to internal/racepick/tests.txt", pick.Test, pick.Dir+" "+pick.Test)
		}
	}
	return "a goroutine with no test in its stack reaches code that starts goroutines, so call that code from a function of a listed test:\n" +
		strings.Join(functions, "\n")
}

// testOf is the test that a stack frame's function is in.
func testOf(function string) (Pick, bool) {
	rest, inModule := strings.CutPrefix(function, Module)
	pkg, names, found := strings.Cut(rest, ".")
	name, _, _ := strings.Cut(names, ".")
	if !inModule || !found || !strings.HasPrefix(name, "Test") {
		return Pick{}, false
	}
	return Pick{"." + strings.TrimSuffix(pkg, "_test"), name}, true
}
