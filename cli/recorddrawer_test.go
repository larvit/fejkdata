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
	} {
		draw, err := RecordDrawer(f, template)
		if err != nil {
			t.Errorf("RecordDrawer(%q) = %v, want a drawer", template, err)
			continue
		}
		r, err := draw()
		if err != nil || len(r.Columns()) != 1 || r.Columns()[0].Name != want {
			t.Errorf("RecordDrawer(%q) drew %v, %v, want one column named %s", template, r, err, want)
		}
	}
	_, err = RecordDrawer(f, " {/pet} ")
	if !errors.Is(err, fejkdata.ErrNoColumns) || !strings.Contains(err.Error(), "remove it to write the record pet") {
		t.Errorf("RecordDrawer on a spaced lone reference = %v, want ErrNoColumns and the hint to remove the whitespace", err)
	}
	if _, err := RecordDrawer(f, `{"columns":{"id":"{seq()}"},"repeat":3}`); err == nil || !strings.Contains(err.Error(), "repeat") {
		t.Errorf("RecordDrawer on a template with its own repeat = %v, want it to refuse the repeat, which it would not read", err)
	}
	if _, err := RecordDrawer(f, `{"format":"{/pet}","repeat":3}`); !errors.Is(err, fejkdata.ErrNoColumns) {
		t.Errorf("RecordDrawer on an object whose format is a lone reference = %v, want ErrNoColumns", err)
	}
}
