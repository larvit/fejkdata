package builtinfunc

import (
	"fmt"
	"strings"

	"github.com/larvit/fejkdata/internal/invariant"
)

// A shape is the letters and digits that some text may hold, in order, one byte each: shapeAB for
// an A or a B, shapeLetter for any other letter, shapeTwo for what is always a 2 and may come
// before an A or a B, and shapeDigit for any other digit. It keeps the last ShapeLength of them,
// which is all an id call reads. A shape that opens with ShapeAny stands for text of which only the
// letters and digits after it are known.
const (
	ShapeAny    = "?"
	ShapeLength = nirLength

	shapeDigit  = 'd'
	shapeTwo    = '2'
	shapeAB     = 'A'
	shapeLetter = 'x'
)

// ShapeOf is the shape of fixed text.
func ShapeOf(text string) string {
	var shape []byte
	for i := range len(text) {
		if isAlnum(text[i]) {
			shape = append(shape, shapeByte(text[i]))
		}
	}
	return JoinShapes("", string(shape))
}

func shapeByte(c byte) byte {
	switch {
	case c == '2':
		return shapeTwo
	case c >= '0' && c <= '9':
		return shapeDigit
	case c == 'A' || c == 'B':
		return shapeAB
	}
	return shapeLetter
}

// JoinShapes is the shape of text of the shape before followed by text of the shape after. A 2 that
// a digit or another letter follows is a digit like any other, so text of fixed digits has one shape
// per length, or two where it may end in a 2.
func JoinShapes(before, after string) string {
	if strings.HasPrefix(after, ShapeAny) {
		return after
	}
	joined := []byte(before + after)
	joined = joined[max(0, len(joined)-ShapeLength):]
	for i := 0; i+1 < len(joined); i++ {
		if joined[i] == shapeTwo && joined[i+1] != shapeAB {
			joined[i] = shapeDigit
		}
	}
	return string(joined)
}

// CallShapes are the shapes of what a call to name may print, nil where nothing says them.
func CallShapes(name string, args []string) []string {
	b := builtins[name]
	if b.shapes == nil {
		return nil
	}
	p, err := b.checkArgs(args)
	if err != nil {
		panic(invariant.Broken("builtin args %q reached the shape proof unvalidated: %v", args, err))
	}
	return b.shapes(args, p)
}

func digitsShape(n int) string { return strings.Repeat(string(shapeDigit), min(n, ShapeLength)) }

// intShapes holds one shape per count of digits from the lowest number's to the highest's, where
// none is negative.
func intShapes(_ []string, p parsed) []string {
	if p.ints[0] < 0 {
		return nil
	}
	var shapes []string
	for n := len(fmt.Sprint(p.ints[0])); n <= len(fmt.Sprint(p.ints[1])); n++ {
		shapes = append(shapes, digitsShape(n))
	}
	return shapes
}

// dateShapes is the one shape of a layout that writes the year, the month and the day in digits
// alone, each at a fixed width, between any punctuation.
func dateShapes(a []string, _ parsed) []string {
	digits, layout := 0, layoutOf(a[2])
	for layout != "" {
		width, rest := fixedDateField(layout)
		if width < 0 {
			return nil
		}
		digits, layout = digits+width, rest
	}
	return []string{digitsShape(digits)}
}

// fixedDateField cuts the field that opens layout, and counts the digits it always prints: 0 for
// punctuation, and -1 for anything but that, a year, a zero-padded month or a zero-padded day.
func fixedDateField(layout string) (width int, rest string) {
	for _, field := range []string{"2006", "01", "02", "06"} {
		if rest, found := strings.CutPrefix(layout, field); found {
			return len(field), rest
		}
	}
	if isAlnum(layout[0]) || layout[0] == '_' {
		return -1, ""
	}
	return 0, layout[1:]
}

// NIRUnproven says why text of shape may not end in the thirteen characters nirKey completes,
// "" where it always does.
func NIRUnproven(shape string) string {
	known := strings.TrimPrefix(shape, ShapeAny)
	switch {
	case shape == ShapeAny:
		return "none of its letters and digits is proven"
	case known != shape:
		return fmt.Sprintf("only its last %d letters and digits are proven", len(known))
	case len(shape) < nirLength:
		return fmt.Sprintf("it may hold only %d letters and digits", len(shape))
	case !nirShape(shape):
		return "its last thirteen letters and digits may hold a letter other than the A or B of a department 2A or 2B, written sixth and seventh"
	}
	return ""
}

func nirShape(shape string) bool {
	for i := range len(shape) {
		corsican := i == 6 && shape[i] == shapeAB && shape[5] == shapeTwo
		if shape[i] != shapeDigit && shape[i] != shapeTwo && !corsican {
			return false
		}
	}
	return true
}
