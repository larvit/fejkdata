// Package invariant spells what every package panics with when an invariant breaks, and
// turns that panic into the error a public call returns.
package invariant

import (
	"errors"
	"fmt"
)

// Broken is the panic value for a broken invariant, one phrase every break greps to. Its type is
// private, so a panic a caller's own function raises, with any text, never passes for one.
func Broken(format string, a ...any) error {
	return brokenError("fejkdata: internal error: " + fmt.Sprintf(format, a...))
}

// Err is what a broken invariant's error matches.
var Err = errors.New("fejkdata: internal error")

type brokenError string

func (e brokenError) Error() string { return string(e) }

func (e brokenError) Is(target error) bool { return target == Err }

// Return calls draw and returns its results. A panic carrying Broken's value comes back as an
// error matching Err, with the results left at their zero values. Any other panic, such as one
// from a function the caller passed in, goes on unchanged.
func Return[T any](draw func() (T, error)) (v T, err error) {
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		if broken, ok := r.(brokenError); ok {
			err = broken
			return
		}
		panic(r)
	}()
	return draw()
}

// Catch is Return for a draw that returns only an error.
func Catch(draw func() error) error {
	_, err := Return(func() (struct{}, error) { return struct{}{}, draw() })
	return err
}
