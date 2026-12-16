package moduletest

import (
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
)

// A company's format reads its wording through a name, so a read of the wording beside it would be a
// second company, and the load says how to write each meaning.
func (m Module) ACompanysRegisteredBesideTheCompanyIsRefused(t *testing.T) {
	t.Parallel()
	f := m.Generator(t, fejkdata.WithSeed(3))
	company := "/" + m.Namespace + ".company"
	_, err := f.NewTemplate("{" + company + " as c}{c} / {c.registered}")
	if err == nil {
		t.Fatalf("%s: {c.registered} beside {c} loaded, want it refused", m.Namespace)
	}
	for _, want := range []string{"{c.registered}", "{" + company + ".registered}"} {
		t.Run("names "+want, func(t *testing.T) {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: error %q, want it to name %s", m.Namespace, err, want)
			}
		})
	}
}

// ACompanyLoadsWhereItsRegisteredIsNotReadBesideIt TODO
func (m Module) ACompanyLoadsWhereItsRegisteredIsNotReadBesideIt(t *testing.T) {
	t.Parallel()
	f := m.Generator(t, fejkdata.WithSeed(3))
	company := "/" + m.Namespace + ".company"
	for _, loads := range []string{"{" + company + " as c}{c}|{c.legal}", "{" + company + " as c}{c.registered}", "{" + company + ".registered}"} {
		t.Run(loads, func(t *testing.T) {
			if _, err := f.NewTemplate(loads); err != nil {
				t.Errorf("NewTemplate(%s) = %v, want it to load", loads, err)
			}
		})
	}
}
