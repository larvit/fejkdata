package mistakes

import (
	"errors"
	"testing"
)

var errA, errB, errC = errors.New("a"), errors.New("b"), errors.New("c")

func TestPrefixOfNoMistakeIsNone(t *testing.T) {
	if err := Prefix("x", nil); err != nil {
		t.Errorf("Prefix = %v, want nil", err)
	}
}

func TestPrefixLabelsOneMistake(t *testing.T) {
	err := Prefix("x", errA)
	if err.Error() != "x: a" || !errors.Is(err, errA) {
		t.Errorf("Prefix = %q, want %q that still wraps its mistake", err, "x: a")
	}
}

func TestPrefixLabelsEachMistakeOfAJoin(t *testing.T) {
	err := Prefix("x", errors.Join(errA, errors.Join(errB, errC)))
	if want := "x: a\nx: b\nx: c"; err.Error() != want {
		t.Errorf("Prefix = %q, want %q", err, want)
	}
	if !errors.Is(err, errC) {
		t.Errorf("Prefix = %v, want it to wrap each mistake", err)
	}
}
