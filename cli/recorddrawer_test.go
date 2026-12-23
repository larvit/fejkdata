package cli

import (
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/larvit/fejkdata"
)

func TestRecordDrawerDrawsALoneReferencesRecordAndATemplatesColumns(t *testing.T) {
	module := fstest.MapFS{"pet.json": {Data: []byte(`{"format":"{name}","name":["Fido"]}`)}}
	f, err := fejkdata.New(fejkdata.WithSeed(1), fejkdata.WithToday(testDay), fejkdata.WithDataFS(module))
	if err != nil {
		t.Fatal(err)
	}
	for template, want := range map[string]string{
		"{/pet}\n":                               "name",
		`"{/pet}"`:                               "name",
		`{"format":"{dog}","dog":"{/pet.name}"}`: "dog",
		`{"format":"{/pet}","repeat":3}`:         "name",
	} {
		draw, _, err := RecordDrawer(f, template)
		if err != nil {
			t.Errorf("RecordDrawer(%q) = %v, want a drawer", template, err)
			continue
		}
		r, err := draw()
		if err != nil || len(r.Columns()) != 1 || r.Columns()[0].Name != want {
			t.Errorf("RecordDrawer(%q) drew %v, %v, want one column named %s", template, r, err, want)
		}
	}
	_, _, err = RecordDrawer(f, " {/pet} ")
	if !errors.Is(err, fejkdata.ErrNoColumns) || !strings.Contains(err.Error(), "remove it to write the record pet") {
		t.Errorf("RecordDrawer on a spaced lone reference = %v, want ErrNoColumns and the hint to remove the whitespace", err)
	}
	if _, _, err := RecordDrawer(f, `{"columns":{"id":"{seq()}"},"repeat":3}`); err != nil {
		t.Errorf("RecordDrawer on a template with its own repeat = %v, want a drawer, whose caller counts the rows", err)
	}
	unique := `{"columns":{"n":{"format":"{v where length 1}{w}","v":["a","b"],"w":["a","b"],"unique":true}}}`
	if _, warnings, err := RecordDrawer(f, unique); err != nil || len(warnings) != 1 {
		t.Errorf("RecordDrawer on a unique column of two drawn parts = %q, %v, want one warning", warnings, err)
	}
}
