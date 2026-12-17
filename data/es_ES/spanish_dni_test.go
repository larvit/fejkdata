package eses_test

import (
	"regexp"
	"strconv"
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

// The Interior Ministry's rule: the letter at the number's remainder modulo 23 in this row.
func validDNI(dni string) bool {
	number, err := strconv.Atoi(dni[:8])
	return err == nil && dni[8] == "TRWAGMYFPDXBNJZSQVHLCKE"[number%23]
}

func TestSpanishDNIIsEightDigitsAndItsCheckLetter(t *testing.T) {
	dni := regexp.MustCompile(`^[0-9]{8}[A-Z]$`)
	f := module.Generator(t)
	opening := map[byte]bool{}
	fejktest.EachDraw(2000, func() string { return fejktest.Fake(t, f, "es_ES.dni") }, func(got string) {
		if !dni.MatchString(got) || !validDNI(got) {
			t.Fatalf("es_ES.dni = %q, want eight digits and the check letter", got)
		}
		opening[got[0]] = true
	})
	if len(opening) < 8 {
		t.Errorf("es_ES.dni opened with %d digits, want most of them", len(opening))
	}
}
