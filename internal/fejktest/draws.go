package fejktest

import "testing"

func EachDraw(n int, draw func() string, check func(got string)) {
	for i := 0; i < n; i++ {
		check(draw())
	}
}

func DrawsInTurn(n int, draw func() string) []string {
	drawn := make([]string, 0, n)
	EachDraw(n, draw, func(got string) { drawn = append(drawn, got) })
	return drawn
}

func TallyDraws(n int, draw func() string) map[string]int {
	seen := map[string]int{}
	EachDraw(n, draw, func(got string) { seen[got]++ })
	return seen
}

// Drawn is draw as a function that returns its value alone, and fails t where draw returns an error.
func Drawn[T any](t testing.TB, draw func() (T, error)) func() T {
	return func() T {
		t.Helper()
		v, err := draw()
		if err != nil {
			t.Fatalf("a draw returned %v, want none", err)
		}
		return v
	}
}

// Once calls draw once, and fails t where it returns an error.
func Once[T any](t testing.TB, draw func() (T, error)) T {
	t.Helper()
	return Drawn(t, draw)()
}
