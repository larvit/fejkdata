package klgl_test

import (
	"io/fs"
	"strings"
	"testing"

	dadk "github.com/larvit/fejkdata/data/da_DK"
	klgl "github.com/larvit/fejkdata/data/kl_GL"
	"github.com/larvit/fejkdata/internal/fejktest"
)

// kl_GL.cpr is da_DK.cpr under kl_GL.sex, so the Danish tests cover its dates, ages and shares; this one holds that its three files stay copies of the Danish ones.
func TestGreenlandicCprFilesAreTheDanishOnesUnderItsOwnLocale(t *testing.T) {
	for _, name := range []string{"cpr.json", "individ.json", "individ.tsv"} {
		t.Run(name, func(t *testing.T) {
			danish, err := fs.ReadFile(dadk.FS, name)
			if err != nil {
				t.Fatal(err)
			}
			greenlandic, err := fs.ReadFile(klgl.FS, name)
			if err != nil {
				t.Fatal(err)
			}
			if want := strings.ReplaceAll(string(danish), "da_DK", "kl_GL"); string(greenlandic) != want {
				t.Errorf("kl_GL/%s differs from da_DK/%s with its locale renamed", name, name)
			}
		})
	}
}

func TestGreenlandicCprIsDdmmyyAndFourDigitsWithAValidCheckDigit(t *testing.T) {
	f := module.Generator(t)
	fejktest.EachDraw(20000, func() string { return fejktest.Fake(t, f, "kl_GL.cpr") }, func(got string) {
		if len(got) != 11 || got[6] != '-' || !fejktest.ValidCpr(got) {
			t.Fatalf("%q is not ddmmyy-ssss with a valid check digit", got)
		}
	})
}

func eachGreenlandicCprWithASex(t *testing.T, check func(sex, number string)) {
	t.Helper()
	f := module.Generator(t)
	fejktest.EachDraw(500, func() string {
		got, _, err := f.FakeTemplate("{/kl_GL.sex as s}{s.name}|{/kl_GL.cpr.birth}-{cpr(s.individ.digit)}")
		if err != nil {
			t.Fatal(err)
		}
		return got
	}, func(got string) {
		sex, number, _ := strings.Cut(got, "|")
		check(sex, number)
	})
}

func TestGreenlandicCprAgreesWithABoundSex(t *testing.T) {
	eachGreenlandicCprWithASex(t, func(sex, number string) {
		if odd := (number[10]-'0')%2 == 1; !fejktest.ValidCpr(number) || odd != (sex == "angut") {
			t.Fatalf("%q for %q: want a valid number, odd for an angut and even for an arnaq", number, sex)
		}
	})
}

func TestGreenlandicCprDrawsBothSexesWhenItsSexIsBound(t *testing.T) {
	seen := map[string]bool{}
	eachGreenlandicCprWithASex(t, func(sex, _ string) { seen[sex] = true })
	if len(seen) != 2 {
		t.Errorf("500 draws gave the sexes %v, want both", seen)
	}
}
