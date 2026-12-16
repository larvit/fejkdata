package cscz_test

import (
	"testing"

	"github.com/larvit/fejkdata/internal/moduletest"
)

// The shares of the people aged 0 to 99 on 1 January 2025 in Eurostat's table demo_pjan: of 10,908,523,
// 2,070,933 were under 18, 6,582,680 were 18 to 64 and 2,254,910 were 65 to 99.
func TestCzechRodneCislo(t *testing.T) {
	moduletest.ProveRodneCislo(t, module, moduletest.RodneCisloAges{Under18: 18.98, From18To64: 60.35, From65To99: 20.67})
}
