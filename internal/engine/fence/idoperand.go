package fence

import (
	"fmt"
	"math"

	"github.com/larvit/fejkdata/internal/builtinfunc"
	"github.com/larvit/fejkdata/internal/datatype"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/mistakes"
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

// proveIDCalls proves each id call of t: that each operand always prints what the call can use, and
// that the text before the call is the text it completes.
// An operand the load can't prove fails the load: a template that reads the wrong field would
// otherwise load, write a short id or none into every row, and exit 0. Only a year counted from
// today, a date the load doesn't see, loads unproven.
func (p *valueProof) proveIDCalls(at mistakes.Place, t *tree.Template) error {
	ops := t.Compiled().Ops()
	for i, o := range ops {
		err := checkIDOperands(o)
		if err == nil {
			err = checkIDCompleted(ops, i)
		}
		if err == nil {
			err = p.proveIDDigits(o)
		}
		if err != nil {
			return at.Errorf(": token {%s}: %w", o.Token().Body, err)
		}
	}
	return nil
}

// proveIDDigits proves that each digit operand of o always prints a digit the call can use.
func (p *valueProof) proveIDDigits(o tree.Op) error {
	for i, need := range builtinfunc.Needs(o.Token().Fn) {
		if err := p.proveDigit(need, o.Operands()[i]); err != nil {
			return err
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
// "" where none can be.
func outside(v proven.Facts, lo, hi float64) string {
	switch {
	case v.Operand.Doubt() != "":
		return v.Operand.Doubt()
	case v.Is[datatype.Integer].Doubt() != "":
		return v.Is[datatype.Integer].Doubt()
	case v.Lo < lo || v.Hi > hi:
		return fmt.Sprintf("it may print %g to %g", v.Lo, v.Hi)
	case math.Signbit(v.Lo):
		return "it may print -0"
	}
	return ""
}
