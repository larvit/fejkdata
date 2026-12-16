// Package mistakes holds what a load does with an error that joins several mistakes.
package mistakes

import (
	"errors"
	"fmt"
)

// Prefix puts label and ": " before each mistake err joins, not only before the first line of its
// text, so a mistake read apart from its neighbours still says where it is.
func Prefix(label string, err error) error {
	if err == nil {
		return nil
	}
	joined, isJoin := err.(interface{ Unwrap() []error })
	if !isJoin {
		return fmt.Errorf("%s: %w", label, err)
	}
	parts := joined.Unwrap()
	labelled := make([]error, len(parts))
	for i, part := range parts {
		labelled[i] = Prefix(label, part)
	}
	return errors.Join(labelled...)
}
