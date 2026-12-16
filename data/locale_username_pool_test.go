package data_test

import (
	"fmt"
	"io"
	"testing"

	"github.com/larvit/fejkdata"
)

func TestLocaleUsernamePoolHoldsAMillionRowsUnique(t *testing.T) {
	eachLocale(t, ships(t, "username"), func(t *testing.T, l shippedLocale) {
		wantAMillionUniqueRows(t, l.name+".username")
	})
}

// A run the load admits can still fail where values the load counts apart print one text, such as the year 1990 and the four digits 1990.
func TestLocaleUsernameUniqueRunOfAMillionRows(t *testing.T) {
	for _, name := range []string{"da_DK", "lt_LT", "lv_LV", "sv_SE"} {
		for _, seed := range []uint64{1, 12} {
			t.Run(fmt.Sprintf("%s seed %d", name, seed), func(t *testing.T) {
				t.Parallel()
				template := fmt.Sprintf(`{"columns":{"u":{"format":"{/%s.username}","unique":true}},"repeat":1000000,"output":"csv"}`, name)
				if err := shipped(t, fejkdata.WithSeed(seed)).Write(io.Discard, template); err != nil {
					t.Fatalf("a million unique %s.username rows from seed %d: %v", name, seed, err)
				}
			})
		}
	}
}
