package proven

import (
	"math"
	"testing"

	"github.com/larvit/fejkdata/internal/datatype"
	"github.com/larvit/fejkdata/internal/grammar"
)

func TestLiteralSaysWhichDatatypesItsTextIs(t *testing.T) {
	for _, c := range []struct {
		text string
		not  [datatype.Count]bool
	}{
		{"42", [datatype.Count]bool{datatype.Boolean: true}},
		{"1.5", [datatype.Count]bool{datatype.Integer: true, datatype.Boolean: true}},
		{"true", [datatype.Count]bool{datatype.Integer: true, datatype.Number: true}},
		{"007", [datatype.Count]bool{datatype.Integer: true, datatype.Number: true, datatype.Boolean: true}},
		{"-0", [datatype.Count]bool{datatype.Boolean: true}},
	} {
		t.Run(c.text, func(t *testing.T) {
			v := Literal(c.text)
			eachDatatypeFromInteger(func(d datatype.DataType) {
				if (v.Is[d].Doubt() != "") != c.not[d] {
					t.Errorf("Literal(%q).Is[%s].Doubt() = %q", c.text, d, v.Is[d].Doubt())
				}
			})
		})
	}
}

func TestLiteralIsIntegralOnlyForAWholeNumber(t *testing.T) {
	for text, want := range map[string]bool{"42": true, "1.5": false} {
		if got := Literal(text).Integral; got != want {
			t.Errorf("Literal(%q).Integral = %v, want %v", text, got, want)
		}
	}
}

func eachDatatypeFromInteger(check func(d datatype.DataType)) {
	for d := datatype.Integer; d < datatype.Count; d++ {
		check(d)
	}
}

func TestOrKeepsTheBoundsOfBoth(t *testing.T) {
	v := Bounded(1, 2, true).Or(Bounded(-3, 0.5, false))
	if v.Lo != -3 || v.Hi != 2 || v.Integral || v.NonZero != 0 {
		t.Errorf("Or = %+v, want [-3, 2], not integral, possibly zero", v)
	}
}

func TestOrKeepsTheFirstReason(t *testing.T) {
	if v := Unproven("first").Or(Unproven("second")); v.Operand.Doubt() != "first" || v.Is[datatype.Number].Doubt() != "first" {
		t.Errorf("Or = %+v, want the first reason kept", v)
	}
}

func factsOfCalcOperand(name string) Facts {
	return map[string]Facts{"a": Bounded(1, 9, true), "b": Bounded(0, 9, true), "big": Bounded(0, 1e299, true), "word": Unproven("it is text")}[name]
}

func ofCalc(t *testing.T, expr string, operand func(string) Facts) (Facts, string) {
	t.Helper()
	c, err := grammar.ParseCalc(expr)
	if err != nil {
		t.Fatal(err)
	}
	return OfCalc(c.Expr, operand)
}

func TestOfCalcDoubtsWhatItsOperandsDoNotProve(t *testing.T) {
	for expr, want := range map[string]string{
		"a * 2 + 1": "",
		"a / b":     "divides by b, which is not proven nonzero",
		"big * 100": "(big * 100) is not proven within 1e300",
		"big":       "",
		"word + 1":  `operand "word": it is text`,
		"1 + word":  `operand "word": it is text`,
		"-(a - 10)": "",
	} {
		t.Run(expr, func(t *testing.T) {
			if _, doubt := ofCalc(t, expr, factsOfCalcOperand); doubt != want {
				t.Errorf("OfCalc(%s) doubts %q, want %q", expr, doubt, want)
			}
		})
	}
}

func TestOfCalcBoundsAnExpressionFromItsOperands(t *testing.T) {
	if v, _ := ofCalc(t, "a * 2 + 1", factsOfCalcOperand); v.Lo != 3 || v.Hi != 19 || !v.Integral || v.NonZero != 3 {
		t.Errorf("OfCalc(%s) = %+v, want [3, 19], integral, nonzero by 3", "a * 2 + 1", v)
	}
}

func TestOfCalcBoundsANegatedDifferenceFromItsOperands(t *testing.T) {
	if v, _ := ofCalc(t, "-(a - 10)", factsOfCalcOperand); v.Lo != 1 || v.Hi != 9 {
		t.Errorf("OfCalc(%s) = %+v, want [1, 9]", "-(a - 10)", v)
	}
}

func TestOfCalcHoldsALoneOperandToTheLimit(t *testing.T) {
	if _, doubt := ofCalc(t, "x", func(string) Facts { return Bounded(0, 1e301, true) }); doubt != "x is not proven within 1e300" {
		t.Errorf("OfCalc(x) doubts %q, want a lone operand held to the limit", doubt)
	}
}

func TestPrintedNumberWidensItsBoundsByTheRounding(t *testing.T) {
	v := PrintedNumber("float(0,1,1)", Bounded(0.2, 0.8, false), 1)
	if math.Abs(v.Lo-0.15) > 1e-12 || math.Abs(v.Hi-0.85) > 1e-12 || v.Is[datatype.Integer].Doubt() == "" || v.Is[datatype.Number].Doubt() != "" {
		t.Errorf("PrintedNumber = %+v, want [0.15, 0.85], a number and no integer", v)
	}
}

func TestPrintedNumberOfAWholeValueIsAnInteger(t *testing.T) {
	if v := PrintedNumber("calc(a)", Bounded(1, 2, true), ShortestDecimals); v.Is[datatype.Integer].Doubt() != "" {
		t.Errorf("PrintedNumber = %+v, want a whole value printed as an integer", v)
	}
}

func TestPrintingNamesTheTextItPrints(t *testing.T) {
	if v := Printing("digits(3)", datatype.String, Bounded(0, 999, true)); v.Is[datatype.Integer].Doubt() != "{digits(3)} prints text, not an integer" {
		t.Errorf("Printing = %q, want the text named", v.Is[datatype.Integer].Doubt())
	}
}

func TestTheZeroFactsClaimNothing(t *testing.T) {
	var v Facts
	if v.Operand.Doubt() == "" {
		t.Error("the zero Facts claim that every render reads as a finite number")
	}
	for d := datatype.Integer; d < datatype.Count; d++ {
		if v.Is[d].Doubt() == "" {
			t.Errorf("the zero Facts claim that every render is of datatype %s", d)
		}
	}
	if v.NeverNull {
		t.Error("the zero Facts claim that no draw is null")
	}
	if _, doubt := OfCalc(grammar.CalcVar{Name: "a"}, func(string) Facts { return Facts{} }); doubt == "" {
		t.Error("a calc over an operand of the zero Facts is proven")
	}
}

func TestADoubtKeepsItsReasonAndAProofHasNone(t *testing.T) {
	if got := Doubted("it is text").Doubt(); got != "it is text" {
		t.Errorf("Doubted(%q).Doubt() = %q", "it is text", got)
	}
	if got := Proven().Doubt(); got != "" {
		t.Errorf("Proven().Doubt() = %q, want none", got)
	}
	if v := Bounded(1, 2, true).Or(Facts{}); v.Operand.Doubt() == "" {
		t.Error("a proven number or the zero Facts is proven a number")
	}
}

func TestADivisionIsBoundedOnBothSidesOfZero(t *testing.T) {
	operand := func(name string) Facts {
		return map[string]Facts{"a": Bounded(1, 9, true), "c": Bounded(2, 4, true)}[name]
	}
	v, doubt := ofCalc(t, "a / c", operand)
	if doubt != "" || v.Lo != -4.5 || v.Hi != 4.5 || v.NonZero != 0.25 {
		t.Errorf("a / c = [%v, %v], at least %v from zero, doubt %q; want [-4.5, 4.5], at least 0.25 from zero", v.Lo, v.Hi, v.NonZero, doubt)
	}
}
