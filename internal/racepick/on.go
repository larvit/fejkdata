//go:build racepick

package racepick

import (
	"fmt"
	"os"
	"runtime"
)

// Workers goes in each function that starts a goroutine outside a test file, and ends the run where
// the test that reaches it isn't listed. It exits rather than panics, since the library returns a
// panic as an error.
func Workers() {
	pcs := make([]uintptr, 128)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(1, pcs)])
	var functions []string
	for more := true; more; {
		var frame runtime.Frame
		frame, more = frames.Next()
		functions = append(functions, frame.Function)
	}
	if why := refusal(functions, Picks()); why != "" {
		fmt.Fprintln(os.Stderr, "racepick:", why)
		os.Exit(1)
	}
}
