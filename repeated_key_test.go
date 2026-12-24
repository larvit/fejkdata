package fejkdata

import (
	"errors"
	"io"
	"strings"
	"testing"
)

// twoRepeated writes "format" twice at the top and in "x".
const twoRepeated = `{"format":"a","format":"b","x":{"format":"1","format":"2"}}`

var twoMistakes = []string{`"format" is written twice`, `"x": "format" is written twice`}

func wantMistakes(t *testing.T, call string, err error, want []string) {
	t.Helper()
	if err == nil {
		t.Errorf("%s loaded, want a refusal naming %q", call, want)
		return
	}
	for _, w := range want {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("%s: %q should say %q", call, err, w)
		}
	}
}

func TestATemplateThatWritesAKeyTwiceFailsToLoadInEveryCall(t *testing.T) {
	f := newGenerator(t, writeData(t, map[string]string{"g": `"x"`}))
	_, _, templateErr := f.NewTemplate(twoRepeated)
	_, writeErr := f.Write(io.Discard, twoRepeated)
	var tagged struct {
		A string `fake:"{\"format\":\"a\",\"format\":\"b\",\"x\":{\"format\":\"1\",\"format\":\"2\"}}"`
	}
	structErr := f.FakeStruct(&tagged)
	for call, err := range map[string]error{"NewTemplate": templateErr, "Write": writeErr, "FakeStruct": structErr} {
		wantMistakes(t, call, err, twoMistakes)
		if errors.Is(err, ErrLoad) {
			t.Errorf("%s: %v matches ErrLoad, and a template's mistake is not the data's", call, err)
		}
	}
}

func TestADatasetThatWritesAKeyTwiceIsDeclaredAndRefused(t *testing.T) {
	const dataset = `{"output":"sql","dataset":{"a":{"columns":{"c":"1"}},"a":{"repeat":1,"repeat":2,"columns":{"c":"2"}}}}`
	want := []string{`"dataset": "a" is written twice`, `"dataset": "a": "repeat" is written twice`}
	declared, err := DeclaresDataset(dataset)
	if !declared {
		t.Errorf("DeclaresDataset(%s) = false, want true", dataset)
	}
	wantMistakes(t, "DeclaresDataset", err, want)
	_, _, writeErr := writeEach(t, nil, dataset)
	wantMistakes(t, "WriteEach", writeErr, want)
}

func TestADataFileThatWritesAKeyTwiceFailsNew(t *testing.T) {
	dir := writeData(t, map[string]string{"g": twoRepeated})
	_, err := New(WithDataPath(dir), WithSeed(1), onTestDay)
	wantMistakes(t, "New", err, []string{`g.json: "format" is written twice`, `g.json: "x": "format" is written twice`})
	if !errors.Is(err, ErrLoad) {
		t.Errorf("New: %v should match ErrLoad", err)
	}
}
