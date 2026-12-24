package builtinfunc

import (
	"fmt"

	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/grammar"
	"github.com/larvit/fejkdata/internal/invariant"
)

// RewordName names the builtin that package fejkdata renders, since only that package holds the
// words a call's list renders and the fakes a render has drawn.
//
// The name says what the call does to the text and claims no more: digits stay, so the output is
// neither anonymised (GDPR recital 26) nor pseudonymised (Article 4(5)). A panel of readers put
// reword first of the names that claim neither term. Goal 5. Valid while a call leaves digits as
// they are.
const RewordName = "reword"

func pathArgs(a []string) error {
	for _, arg := range a {
		if _, _, isCall := grammar.FuncCall(arg); isCall {
			return fmt.Errorf("%s is a call; each argument is a path, as in {%s(t,/en_US.word)}", arg, RewordName)
		}
	}
	return nil
}

func renderedByFejkdata([]string, parsed) Call {
	return func(*drawstate.State, []byte, []string) string {
		panic(invariant.Broken("{%s()} renders in package fejkdata, which holds its words", RewordName))
	}
}
