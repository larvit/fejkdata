package fence

import (
	"strings"
	"testing"
)

func TestLookUpWorkCoversTheBytesOfEveryPartOfAText(t *testing.T) {
	text := strings.Repeat("a", 1000)
	for _, c := range []struct{ size, want int }{
		{4, 1000},            // the 997 parts are short, so only the text's length counts
		{500, 1000 + 501*31}, // 501 parts of 500 bytes, 31 units of 16 bytes each
		{1000, 1000 + 62},    // the whole text
		{1001, 1000},         // no part is as long
	} {
		if got := lookUpWork(text, map[int]bool{c.size: true}); got != c.want {
			t.Errorf("looking up the parts of %d bytes takes %d units, want %d", c.size, got, c.want)
		}
	}
	if got := lookUpWork(text, map[int]bool{4: true, 1000: true}); got != 2062 {
		t.Errorf("looking up parts of two sizes takes %d units, want 2062", got)
	}
}
