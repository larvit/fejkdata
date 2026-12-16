package moduletest

import (
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/fejktest"
)

// CompanyLegalDraws is how many companies EachCompanyWithItsLegal draws.
const CompanyLegalDraws = fejktest.ShareDraws / 10

func hasCompany(l Locale) bool { return l.Company != nil }

func sumOfCounts(counts map[string]int) int {
	var total int
	for _, n := range counts {
		total += n
	}
	return total
}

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

func (m Module) eachCompany(t *testing.T, check func(got string)) {
	t.Helper()
	f := m.Generator(t, fejkdata.WithSeed(6))
	fejktest.EachDraw(fejktest.ShareDraws, func() string { return fejktest.Fake(t, f, m.Namespace+".company") }, check)
}

func (m Module) EachCompanyWithItsLegal(t *testing.T, check func(company, legal string)) {
	t.Helper()
	f := m.Generator(t, fejkdata.WithSeed(4))
	fejktest.EachDraw(CompanyLegalDraws, func() string { return fejktest.FakeTemplate(t, f, "{/"+m.Namespace+".company as c}{c}|{c.legal}") }, func(got string) {
		company, legal, _ := strings.Cut(got, "|")
		check(company, legal)
	})
}

var companyTests = []localeTest{
	{"CompanyIsANameThatMayCarryALegalForm", hasCompany, func(t *testing.T, l Locale) {
		t.Parallel()
		l.eachCompany(t, func(got string) {
			if !l.Company.Name.MatchString(got) || l.Company.hasBare() && strings.HasSuffix(got, " "+l.Company.Bare.Code) {
				t.Fatalf("company %q is not a name, optionally carrying a legal form, that doesn't end in %q", got, l.Company.Bare.Code)
			}
		})
	}},
	{"CompanyCarriesALegalFormAsOftenAsItsSourceCountsTheForm", hasCompany, func(t *testing.T, l Locale) {
		t.Parallel()
		bare := l.Company.Bare.Code
		registered, drawn := map[string]int{}, map[string]int{}
		for _, form := range l.Company.forms() {
			registered[form.Code] = form.Units
		}
		l.eachCompany(t, func(got string) {
			if form := l.abbreviationIn(got); form != "" {
				drawn[form]++
			} else {
				drawn[bare]++
			}
		})
		total := sumOfCounts(registered)
		for code, units := range registered {
			t.Run(code, func(t *testing.T) {
				AssertShare(t, code+" of the companies", drawn[code], fejktest.ShareDraws, float64(units)/float64(total))
			})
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
