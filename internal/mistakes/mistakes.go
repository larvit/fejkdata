// Package mistakes holds where a load's mistake is, as a value its error carries, and what a load
// does with an error that joins several mistakes.
package mistakes

import (
	"errors"
	"fmt"
)

// Prefix puts label and ": " before each mistake err joins, not only before the first line of its
// text, so a mistake read apart from its neighbours still says where it is.
func Prefix(label string, err error) error {
	return prefixEach(err, func(err error) error { return fmt.Errorf("%s: %w", label, err) })
}

func prefixEach(err error, prefix func(error) error) error {
	if err == nil {
		return nil
	}
	joined, isJoin := err.(interface{ Unwrap() []error })
	if !isJoin {
		return prefix(err)
	}
	parts := joined.Unwrap()
	labelled := make([]error, len(parts))
	for i, part := range parts {
		labelled[i] = prefixEach(part, prefix)
	}
	return errors.Join(labelled...)
}
