package sksk_test

import (
	"testing"

	"github.com/larvit/fejkdata/internal/moduletest"
)

// The shares of the people aged 0 to 99 on 1 January 2025 in Eurostat's table demo_pjan: of 5,418,172,
// 1,025,875 were under 18, 3,374,851 were 18 to 64 and 1,017,446 were 65 to 99.
func TestSlovakRodneCislo(t *testing.T) {
	moduletest.ProveRodneCislo(t, module, moduletest.RodneCisloAges{Under18: 18.93, From18To64: 62.29, From65To99: 18.78})
}
