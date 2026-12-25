//go:build racepick

package racepick

import (
	"fmt"
	"os"
	"runtime"
	"slices"
)

// Workers marks where rows are drawn on workers, and ends the run where the test drawing them isn't
// listed. It exits rather than panics, since the library returns a panic as an error.
func Workers() {
	pcs := make([]uintptr, 128)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(1, pcs)])
	for more := true; more; {
		var frame runtime.Frame
		frame, more = frames.Next()
		if pick, ok := testOf(frame.Function); ok {
			if !slices.Contains(Picks(), pick) {
				fmt.Fprintf(os.Stderr, "racepick: %s draws rows on workers, so add %q to internal/racepick/tests.txt\n",
					pick.Test, pick.Dir+" "+pick.Test)
				os.Exit(1)
			}
			return
		}
	}
}
