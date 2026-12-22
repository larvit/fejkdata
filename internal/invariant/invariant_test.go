package invariant

import (
	"errors"
	"testing"
)

func TestReturnCatchesOnlyABrokenInvariant(t *testing.T) {
	_, err := Return(func() (int, error) { panic(Broken("x")) })
	if !errors.Is(err, Err) || err.Error() != Broken("x").Error() {
		t.Errorf("Return = %v, want Err printing %q", err, Broken("x"))
	}
	for _, value := range []any{"plain", Broken("x").Error(), errors.New("an error"), 7} {
		func() {
			defer func() {
				if r := recover(); r != value {
					t.Errorf("recovered %v, want %v passed through", r, value)
				}
			}()
			_, _ = Return(func() (int, error) { panic(value) })
		}()
	}
	if got, err := Return(func() (int, error) { return 3, nil }); got != 3 || err != nil {
		t.Errorf("Return = %d, %v, want 3, nil", got, err)
	}
}
