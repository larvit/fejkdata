package enus_test

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
)

func streets(rows int) string {
	return fmt.Sprintf(`{"columns":{"street":{"format":"{/en_US.address.street}","unique":true}},"repeat":%d,"output":"csv"}`, rows)
}

// Many places share a street name, so by the rows of the street table a run of 210,268 rows would
// pass the load, and stop at row 160,527 under seed 1.
func TestAUniqueStreetRunIsRefusedByTheNamesItPrints(t *testing.T) {
	var out strings.Builder
	warnings, err := module.Generator(t).Write(&out, streets(210268))
	if !errors.Is(err, fejkdata.ErrTooManyRows) || out.Len() != 0 || len(warnings) != 0 {
		t.Errorf("Write = %q, %v after %d bytes, want the run refused before its first row and no warning", warnings, err, out.Len())
	}
}

func TestAUniqueStreetRunTheLoadAdmitsWritesEveryRow(t *testing.T) {
	if warnings, err := module.Generator(t).Write(io.Discard, streets(50000)); err != nil || len(warnings) != 0 {
		t.Errorf("Write of 50,000 unique streets = %q, %v, want every row and no warning", warnings, err)
	}
}
