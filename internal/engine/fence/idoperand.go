package fence

import (
	"fmt"
	"math"

	"github.com/larvit/fejkdata/internal/builtinfunc"
	"github.com/larvit/fejkdata/internal/datatype"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/proven"
)

// digitNeeds are the bounds of the one digit each digit need asks an operand to print.
var digitNeeds = map[builtinfunc.Need]struct {
	lo, hi float64
	what   string
}{
	builtinfunc.NeedsDigit: {0, 9, "one digit 0 to 9"},
	builtinfunc.NeedsSex:   {1, 2, "1 or 2"},
}

// proveIDDigits proves, for each id call of t, that each digit operand always prints a digit its
// call can use. The load already proved each date operand.
func (p *valueProof) proveIDDigits(label string, t *tree.Template) error {
	for _, o := range t.Compiled().Ops() {
		for i, need := range builtinfunc.Needs(o.Token().Fn) {
			if err := p.proveDigit(need, o.Operands()[i]); err != nil {
				return fmt.Errorf("%s: token {%s}: %w", label, o.Token().Body, err)
			}
		}
	}
	return nil
}

func (p *valueProof) proveDigit(need builtinfunc.Need, n tree.Read) error {
	d, isDigit := digitNeeds[need]
	if !isDigit {
		return nil
	}
	if why := outside(p.proveRead(n), d.lo, d.hi); why != "" {
		return fmt.Errorf("%s is not always %s: %s; write one, or read one such as {int(%g,%g)}", n.Spelling(), d.what, why, d.lo, d.hi)
	}
	return nil
}

// outside says why a render that v bounds may be something other than an integer from lo to hi, or
// "" where none can be. A lower bound of -0 means a render may print -0, which is no digit.
func outside(v proven.Facts, lo, hi float64) string {
	switch {
	case v.NotOperand != "":
		return v.NotOperand
	case v.Not[datatype.Integer] != "":
		return v.Not[datatype.Integer]
	case v.Lo < lo || v.Hi > hi || math.Signbit(v.Lo):
		return fmt.Sprintf("it may print %g to %g", v.Lo, v.Hi)
	}
	return ""
}
