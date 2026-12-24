package moduletest

import (
	"io/fs"
	"slices"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/fejktest"
)

// CompanyLegalDraws is how many companies EachCompanyWithItsLegal draws.
const CompanyLegalDraws = fejktest.ShareDraws / 10

func hasCompany(l Locale) bool { return l.Company != nil }

// abbreviationIn returns the abbreviation a company name ends in, or opens with where the locale allows it, or "".
func (l Locale) abbreviationIn(name string) string {
	for _, form := range l.Company.Marked {
		if strings.HasSuffix(name, " "+form.Abbreviation) || l.CompanyFormOpens && strings.HasPrefix(name, form.Abbreviation+" ") {
			return form.Abbreviation
		}
	}
	return ""
}

func (c *Company) hasBare() bool { return c.Bare.Code != "" }

func (c *Company) forms() []LegalForm {
	if !c.hasBare() {
		return c.Marked
	}
	return append([]LegalForm{c.Bare}, c.Marked...)
}

func (l Locale) isCompanyName(name string) bool {
	return l.Company.Name.MatchString(name) && !(l.Company.hasBare() && strings.HasSuffix(name, " "+l.Company.Bare.Code))
}

// eachCompanyShape calls check with a draw function for each name shape of each legal form, however rarely a company takes it.
func (l Locale) eachCompanyShape(t *testing.T, check func(t *testing.T, draw func() string)) {
	t.Helper()
	f := l.Generator(t, fejkdata.WithSeed(6))
	shapes := ReadCompanyTemplate(t, l.FS).Shapes
	for _, form := range l.Company.forms() {
		if len(shapes[form.Path]) == 0 {
			t.Errorf("company.%s has no name shape", form.Path)
		}
		for _, shape := range shapes[form.Path] {
			t.Run(form.Path+" "+shape.Format, func(t *testing.T) {
				check(t, fejktest.DrawTemplate(t, f, strings.ReplaceAll(shape.Format, "{.", "{/"+l.Namespace+".")))
			})
		}
	}
}

func (m Module) EachCompanyWithItsLegal(t *testing.T, check func(company, legal string)) {
	t.Helper()
	f := m.Generator(t, fejkdata.WithSeed(4))
	fejktest.EachDraw(CompanyLegalDraws, fejktest.DrawTemplate(t, f, "{/"+m.Namespace+".company as c}{c}|{c.legal}"), func(got string) {
		company, legal, _ := strings.Cut(got, "|")
		check(company, legal)
	})
}

var companyTests = []localeTest{
	{"CompanyIsANameThatMayCarryALegalForm", hasCompany, func(t *testing.T, l Locale) {
		t.Parallel()
		f := l.Generator(t, fejkdata.WithSeed(6))
		fejktest.EachDraw(1000, func() string { return fejktest.Fake(t, f, l.Namespace+".company") }, func(got string) {
			if !l.isCompanyName(got) {
				t.Fatalf("company %q is not a name, optionally carrying a legal form, that doesn't end in %q", got, l.Company.Bare.Code)
			}
		})
	}},
	{"EachShapeOfACompanyNameIsAName", hasCompany, func(t *testing.T, l Locale) {
		t.Parallel()
		l.eachCompanyShape(t, func(t *testing.T, draw func() string) {
			fejktest.EachDraw(20, draw, func(got string) {
				if !l.isCompanyName(got) {
					t.Fatalf("drew %q, want a name", got)
				}
			})
		})
	}},
	{"EachWordOfACompanyNameIsANameAlone", hasCompany, func(t *testing.T, l Locale) {
		for _, table := range []string{"company-coined.tsv", "company-word.tsv"} {
			if _, err := fs.Stat(l.FS, table); err != nil {
				continue
			}
			for _, row := range fejktest.TSVRows(t, l.FS, table) {
				if !l.isCompanyName(row["word"]) {
					t.Errorf("%s holds %q, want a word that is a company's name alone", table, row["word"])
				}
			}
		}
	}},
	{"CompanyWeighsEachLegalFormAsItsSourceCountsTheForm", hasCompany, func(t *testing.T, l Locale) {
		company := ReadCompanyTemplate(t, l.FS)
		company.AssertPicksItsFormOnce(t)
		var want []RegisteredForm
		for _, form := range l.Company.forms() {
			want = append(want, RegisteredForm{"{.company." + form.Path + "}", form.Abbreviation, float64(form.Units)})
		}
		got := company.Registered
		byFormat := func(a, b RegisteredForm) int { return strings.Compare(a.Format, b.Format) }
		slices.SortFunc(got, byFormat)
		slices.SortFunc(want, byFormat)
		if !slices.Equal(got, want) {
			t.Errorf("company.json registers %v, want %v", got, want)
		}
	}},
	{"BareCompanyPathDrawsANameCarryingNoLegalForm", func(l Locale) bool { return hasCompany(l) && l.Company.hasBare() }, func(t *testing.T, l Locale) {
		f := l.Generator(t, fejkdata.WithSeed(7))
		path := l.Namespace + ".company." + l.Company.Bare.Path
		fejktest.EachDraw(100, func() string { return fejktest.Fake(t, f, path) }, func(got string) {
			if form := l.abbreviationIn(got); form != "" {
				t.Fatalf("%s = %q, want a name carrying no legal form", path, got)
			}
		})
	}},
	{"MarkedCompanyPathsDrawANameCarryingTheirLegalForm", hasCompany, func(t *testing.T, l Locale) {
		f := l.Generator(t, fejkdata.WithSeed(7))
		for _, form := range l.Company.Marked {
			path := l.Namespace + ".company." + form.Path
			t.Run(path, func(t *testing.T) {
				fejktest.EachDraw(100, func() string { return fejktest.Fake(t, f, path) }, func(got string) {
					if l.abbreviationIn(got) != form.Abbreviation {
						t.Fatalf("%s = %q, want a name carrying %q", path, got, form.Abbreviation)
					}
				})
			})
		}
	}},
	{"CompanyLegalIsTheFormItsNameCarries", hasCompany, func(t *testing.T, l Locale) {
		t.Parallel()
		l.EachCompanyWithItsLegal(t, func(company, legal string) {
			if want := l.abbreviationIn(company); legal != want {
				t.Fatalf("company %q has legal %q, want %q, the form its name carries", company, legal, want)
			}
		})
	}},
}
