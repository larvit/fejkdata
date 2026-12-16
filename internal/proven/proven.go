// Package proven holds what a proof knows of every render of a value, and the arithmetic
// that bounds a calc from its operands.
package proven

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/larvit/fejkdata/internal/datatype"
	"github.com/larvit/fejkdata/internal/grammar"
	"github.com/larvit/fejkdata/internal/invariant"
)

// Facts is what a proof knows of every render of a node. The zero Facts don't claim anything: an
// Operand, Is or NeverNull that a proof forgets to set is unproven. Lo and Hi are not so: beside a
// proven Operand, a forgotten bound claims 0.
type Facts struct {
	// Operand is whether every render reads as a finite number, the way calc reads it. Lo, Hi,
	// NonZero and Integral describe that number, and hold only where Operand is proven.
	Operand  Claim
	Lo, Hi   float64
	NonZero  float64 // every value is at least this far from zero; 0 when one can be zero
	Integral bool
	Never    bool // every render is text calc cannot read as a finite number
	// Is is, per datatype, whether every render's text is of it.
	Is [datatype.Count]Claim
	// NeverNull is whether no render is a null: a column with a null item, or reading such a
	// column, breaks it.
	NeverNull bool
}

// Claim is whether something holds of every render. The zero Claim is one nothing has proven.
type Claim struct {
	proven bool
	why    string
}

// Proven is a claim that holds of every render.
func Proven() Claim { return Claim{proven: true} }

// Doubted is a claim some render may break, for why.
func Doubted(why string) Claim { return Claim{why: why} }

// Doubt is why c may not hold, or "" when it is proven.
func (c Claim) Doubt() string {
	switch {
	case c.proven:
		return ""
	case c.why == "":
		return "nothing proves it"
	}
	return c.why
}

// or is the claim of a render that is either of c's or of d's, with the first doubt of the two.
func (c Claim) or(d Claim) Claim {
	if c.proven {
		return d
	}
	return c
}

// ShortestDecimals prints the fewest digits that read back as the same float64.
const ShortestDecimals = -1

// limit is the largest magnitude a proof accepts as finite, far enough below
// math.MaxFloat64 that rounding in the bounds cannot hide an overflow.
const limit = 1e300

// Or is what a proof knows of a render that is either v or w.
func (v Facts) Or(w Facts) Facts {
	v.Lo, v.Hi, v.NonZero = min(v.Lo, w.Lo), max(v.Hi, w.Hi), min(v.NonZero, w.NonZero)
	v.Integral, v.NeverNull, v.Never = v.Integral && w.Integral, v.NeverNull && w.NeverNull, v.Never && w.Never
	v.Operand = v.Operand.or(w.Operand)
	for d := range v.Is {
		v.Is[d] = v.Is[d].or(w.Is[d])
	}
	return v
}

// OfCalc bounds a calc expression from its operands, or says why it cannot.
func OfCalc(expr grammar.CalcNode, operand func(name string) Facts) (Facts, string) {
	v, doubt := bound(expr, operand)
	if doubt == "" && !(magnitude(v) <= limit) {
		doubt = grammar.CalcText(expr) + " is not proven within 1e300"
	}
	return v, doubt
}

func bound(n grammar.CalcNode, operand func(name string) Facts) (Facts, string) {
	switch n := n.(type) {
	case grammar.CalcNum:
		v := float64(n)
		return Bounded(v, v, v == math.Trunc(v)), ""
	case grammar.CalcVar:
		v := operand(n.Name)
		if doubt := v.Operand.Doubt(); doubt != "" {
			return Facts{}, fmt.Sprintf("operand %q: %s", n.Name, doubt)
		}
		return Facts{Operand: Proven(), Lo: v.Lo, Hi: v.Hi, NonZero: v.NonZero, Integral: v.Integral}, ""
	case grammar.CalcNeg:
		v, doubt := bound(n.X, operand)
		v.Lo, v.Hi = -v.Hi, -v.Lo
		return v, doubt
	case grammar.CalcBin:
		return boundBin(n, operand)
	}
	panic(invariant.Broken("calc node %T has no bound", n))
}

// boundBin bounds an operation from the bounds of its two sides, or returns the doubt of the left side, else of the right, else of the operation.
func boundBin(n grammar.CalcBin, operand func(name string) Facts) (Facts, string) {
	l, doubt := bound(n.L, operand)
	if doubt != "" {
		return l, doubt
	}
	r, doubt := bound(n.R, operand)
	if doubt != "" {
		return r, doubt
	}
	return combine(n, l, r)
}

// combine bounds one operation from the bounds of its sides.
func combine(n grammar.CalcBin, l, r Facts) (Facts, string) {
	var v Facts
	integral := l.Integral && r.Integral
	switch n.Operator {
	case '+':
		v = Bounded(l.Lo+r.Lo, l.Hi+r.Hi, integral)
	case '-':
		v = Bounded(l.Lo-r.Hi, l.Hi-r.Lo, integral)
	case '*':
		v = Bounded(min(l.Lo*r.Lo, l.Lo*r.Hi, l.Hi*r.Lo, l.Hi*r.Hi), max(l.Lo*r.Lo, l.Lo*r.Hi, l.Hi*r.Lo, l.Hi*r.Hi), integral)
		v.NonZero = max(v.NonZero, l.NonZero*r.NonZero)
	default:
		if r.NonZero == 0 {
			return v, fmt.Sprintf("divides by %s, which is not proven nonzero", grammar.CalcText(n.R))
		}
		m := magnitude(l) / r.NonZero
		v = Facts{Operand: Proven(), Lo: -m, Hi: m, NonZero: l.NonZero / magnitude(r)}
	}
	if !(magnitude(v) <= limit) {
		return v, grammar.CalcText(n) + " is not proven within 1e300"
	}
	return v, ""
}

// Bounded is a number in [lo, hi], its distance from zero read off the bounds.
func Bounded(lo, hi float64, integral bool) Facts {
	v := Facts{Operand: Proven(), Lo: lo, Hi: hi, Integral: integral}
	switch {
	case lo > 0:
		v.NonZero = lo
	case hi < 0:
		v.NonZero = -hi
	}
	return v
}

func magnitude(v Facts) float64 { return math.Max(math.Abs(v.Lo), math.Abs(v.Hi)) }

// PrintedNumber is what a token printing v to dp decimals holds.
func PrintedNumber(token string, v Facts, dp int) Facts {
	if dp == ShortestDecimals {
		if v.Integral { // a whole value prints with no point
			return printedInteger(token, v)
		}
		return Printing(token, datatype.Number, v)
	}
	half, _ := strconv.ParseFloat("5e-"+strconv.Itoa(dp+1), 64)
	v = Facts{Operand: v.Operand, Lo: v.Lo - half, Hi: v.Hi + half, NonZero: math.Max(0, v.NonZero-half), Integral: v.Integral || dp == 0}
	if dp == 0 {
		return printedInteger(token, v)
	}
	return Printing(token, datatype.Number, v)
}

func printedInteger(token string, v Facts) Facts {
	v = Printing(token, datatype.Integer, v)
	if !(magnitude(v) < math.MaxInt64) {
		v.Is[datatype.Integer] = Doubted(fmt.Sprintf("{%s} is not proven within int64", token))
	}
	return v
}

// Printing is v for a token whose every render is text of datatype prints, with a reason
// against each datatype that text is not.
func Printing(token string, prints datatype.DataType, v Facts) Facts {
	v.NeverNull = true
	v.Is[datatype.String] = Proven()
	for d := datatype.Integer; d < datatype.Count; d++ {
		v.Is[d] = Proven()
		if prints != d && !(prints == datatype.Integer && d == datatype.Number) {
			v.Is[d] = Doubted(fmt.Sprintf("{%s} prints %s, not %s", token, datatype.Noun(prints), datatype.Noun(d)))
		}
	}
	return v
}

// NeverNumber is a render that reads as no finite number, for why.
func NeverNumber(why string) Facts {
	v := Unproven(why)
	v.Never = true
	return v
}

// NoRender is what holds of a node that never renders, such as a column whose every item is a
// null: every Claim and NeverNull, since no render breaks one.
func NoRender() Facts {
	return Facts{Operand: Proven(), NeverNull: true, Is: [datatype.Count]Claim{Proven(), Proven(), Proven(), Proven()}}
}

// Unproven is a render no datatype and no calc can take, for why.
func Unproven(why string) Facts {
	v := Facts{Operand: Doubted(why), NeverNull: true}
	v.Is[datatype.String] = Proven()
	for d := datatype.Integer; d < datatype.Count; d++ {
		v.Is[d] = Doubted(why)
	}
	return v
}

var (
	integerText = regexp.MustCompile(`^-?(0|[1-9][0-9]*)$`)
	numberText  = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)
)

// calcFacts proves the number calc reads text as, or that text is not a number.
func calcFacts(text string) Facts {
	f, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return Facts{Operand: Doubted(fmt.Sprintf("%q is not a number", text)), Never: true}
	}
	return Bounded(f, f, f == math.Trunc(f))
}

// notInteger says why text is not an integer that fits int64, or returns "" when it is one.
func notInteger(text string) string {
	_, err := strconv.ParseInt(text, 10, 64)
	switch {
	case !integerText.MatchString(text):
		return fmt.Sprintf("%q is not an integer", text)
	case err != nil:
		return fmt.Sprintf("%q is past the int64 range", text)
	}
	return ""
}

// Literal proves fixed text: the number calc reads it as, and each datatype it is.
func Literal(text string) Facts {
	v := calcFacts(text)
	v.NeverNull, v.Is = true, NoRender().Is
	if doubt := notInteger(text); doubt != "" {
		v.Is[datatype.Integer] = Doubted(doubt)
	}
	if v.Operand.Doubt() != "" || !numberText.MatchString(text) {
		v.Is[datatype.Number] = Doubted(fmt.Sprintf("%q is not a number", text))
	}
	if text != "true" && text != "false" {
		v.Is[datatype.Boolean] = Doubted(fmt.Sprintf("%q is not a boolean", text))
	}
	return v
}
