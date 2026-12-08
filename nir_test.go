package fejkdata

import (
	"fmt"
	"strings"
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

func TestValidNirAcceptsInseesWorkedExample(t *testing.T) {
	if !fejktest.ValidNir("121127713123250") {
		t.Error("121127713123250 is the example in INSEE's Courrier des statistiques, want it valid")
	}
}

func TestValidNirCountsCorsicasDepartmentsAs19And18(t *testing.T) {
	for _, good := range []string{"185052A04101227", "185052B04101254", "185051904101227", "185051804101254"} {
		if !fejktest.ValidNir(good) {
			t.Errorf("%s has the key of its digits with 2A as 19 and 2B as 18, want it valid", good)
		}
	}
	if fejktest.ValidNir("185052A04101254") {
		t.Error("185052A04101254 has the key of 2B, want it invalid")
	}
}

func TestValidNirRefusesAWrongKeyLengthOrCharacter(t *testing.T) {
	for _, bad := range []string{"121127713123251", "12112771312325", "1211277131232500", "12112771312325x", "185052C04101227", "185052a04101227", "1 21 12 77 131 232 50", ""} {
		t.Run(bad, func(t *testing.T) {
			if fejktest.ValidNir(bad) {
				t.Errorf("%q is no NIR with a valid key", bad)
			}
		})
	}
}

func TestBuiltinNirDrawsTheKeyOfTheThirteenCharactersBefore(t *testing.T) {
	f := emptyGenerator(1)
	for pre, key := range map[string]string{
		"1211277131232": "50",
		"185052A041012": "27",
		"185052B041012": "54",
		"1000000000046": "01",
		"1000000000038": "09",
		"1000000000047": "97",
	} {
		t.Run(pre, func(t *testing.T) {
			if got := mustRender(t, f, `{"format":"{pre}{nir()}","pre":"`+pre+`"}`); got != pre+key {
				t.Errorf("nir() after %s = %q, want the key %s", pre, got, key)
			}
		})
	}
}

func TestBuiltinNirReadsOnlyTheLastThirteenLettersAndDigitsEmitted(t *testing.T) {
	f := emptyGenerator(1)
	for _, pre := range []string{"1 21 12 77 131 232", "99-1211277131232", "x1211277131232", "NIR: 1.21.12.77.131.232"} {
		t.Run(pre, func(t *testing.T) {
			if got := mustRender(t, f, `{"format":"{pre}{nir()}","pre":"`+pre+`"}`); got != pre+"50" {
				t.Errorf("nir() after %q = %q, want the key 50 of 1211277131232", pre, got)
			}
		})
	}
}

const nirUnproven = "the text before the call is not proven to end in the thirteen characters a NIR's key completes"

func TestNirRefusesTextBeforeItNotProvenThirteenCharactersOfANir(t *testing.T) {
	refused := map[string]string{}
	for _, pre := range []string{
		`""`, `"121127713123"`, `"18505cx041012"`, `"185052C041012"`, `"185052a041012"`, `"185051A041012"`, `"121127713123a2"`, `"2A12345678901"`,
		`"{digits(12)}"`, `"{digits(5)}2A{digits(5)}"`, `"{digits(6)}A{digits(6)}"`, `"{digits(12)}{int(-9,9)}"`,
		`"{upper(13)}"`, `"{digits(12)}{born(0,99,'Jan6')}"`, `"{digits(9)}{born(0,99,'Jan6')}"`, `"{digits(9)}{born(0,99,'6-1')}"`, `"{digits(12)}{steuerid()}"`,
		`["1211277131232","121127713123"]`, `["1211277131232","{digits(5)}3A{digits(6)}"]`,
		`{"format":"{e}","e":"121127713123"}`, `{"format":"{e}","e":"1211277131232","repeat":0}`,
		`{"format":"{e distinct 2 joined ''}","e":["1211277","1211278","1211279"]}`,
	} {
		refused[`{"format":"{pre}{nir()}","pre":`+pre+`}`] = nirUnproven
	}
	for _, fallback := range []string{"", " else 'zz'", " else '121127713123'", " else w"} {
		refused[`{"format":"{f as q}{g as w}{e where not q`+fallback+` as d}{d}{nir()}","f":"1211277131232","g":"121127713123","e":["1211277131232","1211277131233"]}`] = nirUnproven
	}
	refused[`{"format":"{nir()}"}`] = nirUnproven
	refused[`{"format":"1211277131232{id}","id":"{nir()}"}`] = nirUnproven
	refused[`{"format":"{pre}{nir()}{e as pre}","e":"121127713123"}`] = nirUnproven
	refused[`{"format":"{f as q}{digits(13) where not q else 'x'}{nir()}","f":"1234567890123"}`] = nirUnproven
	for tmpl, want := range refused {
		t.Run(tmpl, func(t *testing.T) {
			if _, err := resolved(t, tmpl); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("compile(%s) = %v, want an error mentioning %q", tmpl, err, want)
			}
		})
	}
}

func TestNirLoadsTextBeforeItProvenThirteenCharactersOfANir(t *testing.T) {
	f := emptyGenerator(1)
	for _, tmpl := range []string{
		`{"format":"{digits(13)}{nir()}"}`,
		`{"format":"{digits(40)}{nir()}"}`,
		`{"format":"{digits(12)}{int(0,9)}{nir()}"}`,
		`{"format":"{upper(3)} {digits(5)}2{a|b}{digits(6)}{nir()}","a":"A","b":"B"}`,
		`{"format":"{int(1,2)}{born(0,99,'0601')}{dep}{digits(6)}{nir()}","dep":["75","2A","2B","{int(10,99)}"]}`,
		`{"format":"{int(1,2)} {born(0,99,'06 01')}{date(2000-01-01,2000-12-31,'2006-01-02')}{nir()}"}`,
		`{"format":"{pre}{nir()}","pre":{"format":"{e}{digits(1)}","e":["121127713123","185052A04101"]}}`,
		`{"format":"{x as s}{digits(12)}{s}{nir()}","x":"1"}`,
		`{"format":"{pre}{nir()}{e as pre}","e":"1211277131232"}`,
		`{"format":"{id}","id":{"format":"{pre}{nir()}","pre":"1211277131232"}}`,
		`{"format":"{f as q}{e where not q else '185052B041012' as d}{d}{nir()}","f":"1211277131232","e":["1211277131232","1211277131233"]}`,
		`{"format":"{f as q}{g as w}{e where not q else w as d}{d}{nir()}","f":"1211277131232","g":"{digits(13)}","e":["1211277131232"]}`,
	} {
		t.Run(tmpl, func(t *testing.T) {
			for range 50 {
				got := strings.NewReplacer(" ", "", "-", "").Replace(mustRender(t, f, tmpl))
				if !fejktest.ValidNir(got[len(got)-15:]) {
					t.Fatalf("%s ends in %q without its spaces and hyphens, want a NIR with a valid key", tmpl, got)
				}
			}
		})
	}
}

func TestNirCompletesTextReadFromATableColumnRowByRow(t *testing.T) {
	files := map[string]string{
		"dep.json": `{"format":"{code}","rows":"dep.tsv","key":"code"}`,
		"dep.tsv":  "code\tcommune\twhole\tshort\n75\t{digits(3)}\t75{digits(3)}\t75{digits(3)}\n2A\t{digits(3)}\t2A{digits(3)}\t2A{digits(3)}\n971\t{digits(2)}\t971{digits(2)}\t971{digits(1)}\n",
	}
	f := newGenerator(t, writeFiles(t, files))
	whole := `{"format":"1{digits(4)}{/dep.whole}{digits(3)}{nir()}"}`
	tp, err := f.NewTemplate(whole)
	if err != nil {
		t.Fatalf("NewTemplate(%s): %v", whole, err)
	}
	for range 50 {
		if got := tp.Fake(); !fejktest.ValidNir(got) {
			t.Fatalf("%s = %q, want a NIR with a valid key", whole, got)
		}
	}
	for _, tmpl := range []string{
		`{"format":"1{digits(4)}{/dep.short}{digits(3)}{nir()}"}`,
		`{"format":"1{digits(4)}{/dep as d}{d.code}{d.commune}{digits(3)}{nir()}"}`,
	} {
		if _, err := f.NewTemplate(tmpl); err == nil || !strings.Contains(err.Error(), nirUnproven) {
			t.Errorf("NewTemplate(%s) = %v, want an error mentioning %q", tmpl, err, nirUnproven)
		}
	}
}

func TestNirSaysWhyTheTextBeforeItIsNotProvenAndHowToWriteIt(t *testing.T) {
	const fix = "; write the sex, the year and month of birth, the place and the order number as fixed text, {digits(n)}, {int(min,max)} from 0 up between numbers of one length, or {born(min,max,'0601')}, here or in the fields that text reads"
	for tmpl, why := range map[string]string{
		`{"format":"{pre}{nir()}","pre":"121127713123"}`:           "it may hold only 12 letters and digits",
		`{"format":"{upper(3)}{pre}{nir()}","pre":"121127713123"}`: "only its last 12 letters and digits are proven",
		`{"format":"{pre}{nir()}","pre":"185052C041012"}`:          "its last thirteen letters and digits may hold a letter other than the A or B of a department 2A or 2B, written sixth and seventh",
		`{"format":"{digits(12)}{int(-9,9)}{nir()}"}`:              "none of its letters and digits is proven",
		`{"format":"{digits(6)}A{digits(6)}{nir()}"}`:              "its last thirteen letters and digits may hold a letter other than the A or B of a department 2A or 2B, written sixth and seventh",
	} {
		t.Run(tmpl, func(t *testing.T) {
			want := "token {nir()}: " + nirUnproven + ": " + why + fix
			if _, err := resolved(t, tmpl); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("compile(%s) = %v, want an error ending %q", tmpl, err, want)
			}
		})
	}
}

func TestNirProvesACategoryManyCategoriesReadOnce(t *testing.T) {
	files := map[string]string{"l0": `"1211277131232"`, "id": `"{/l40}{nir()}"`}
	for i := 1; i <= 40; i++ {
		files[fmt.Sprintf("l%d", i)] = fmt.Sprintf(`["{/l%d}","{/l%d}"]`, i-1, i-1)
	}
	if _, err := loadFence(t, files); err != nil {
		t.Errorf("New() = %v, want it to load", err)
	}
}

const (
	nirHoldsALetter = "its last thirteen letters and digits may hold a letter other than the A or B of a department 2A or 2B"
	nirNoneProven   = "none of its letters and digits is proven"
)

// lettersAndOnes lists the first n texts of the given width that hold only a 1 or an a at each place.
func lettersAndOnes(n, width int) []string {
	var items []string
	for i := 0; i < n; i++ {
		items = append(items, fmt.Sprintf("%q", strings.NewReplacer("0", "1", "1", "a").Replace(fmt.Sprintf("%0*b", width, i))))
	}
	return items
}

func wantNirRefusal(t *testing.T, files map[string]string, why string) {
	t.Helper()
	if _, err := loadFence(t, files); err == nil || !strings.Contains(err.Error(), nirUnproven+": "+why) {
		t.Errorf("New() = %v, want an error holding %q", err, nirUnproven+": "+why)
	}
}

func TestNirFollowsAChoiceOfAsManyShapesAsTheCapAndNoMore(t *testing.T) {
	items := lettersAndOnes(1025, 13)
	files := map[string]string{"id": `"{/c}{nir()}"`, "c": "[" + strings.Join(items[:1024], ",") + "]"}
	wantNirRefusal(t, files, nirHoldsALetter)
	files["c"] = "[" + strings.Join(items, ",") + "]"
	wantNirRefusal(t, files, nirNoneProven)
}

func TestNirJoinsAsManyShapePairsAsTheCapAndNoMore(t *testing.T) {
	items := lettersAndOnes(33, 6)
	files := map[string]string{"id": `"{/c}{digits(7)}{/c}{nir()}"`, "c": "[" + strings.Join(items[:32], ",") + "]"}
	wantNirRefusal(t, files, nirHoldsALetter)
	files["c"] = "[" + strings.Join(items, ",") + "]"
	wantNirRefusal(t, files, nirNoneProven)
}

func TestNirLoadsFieldsOfFixedDigitsHoweverManyHoldATwo(t *testing.T) {
	numbers := func(from, to int, format string) string {
		var items []string
		for i := from; i <= to; i++ {
			items = append(items, fmt.Sprintf(`"`+format+`"`, i))
		}
		return "[" + strings.Join(items, ",") + "]"
	}
	tmpl := `{"format":"{sex}{yy}{mm}{dep}{com}{ord}{nir()}","sex":["1","2"],"yy":` + numbers(0, 99, "%02d") + `,"mm":` + numbers(1, 12, "%02d") +
		`,"dep":["01","02","20","22","75","2A"],"com":` + numbers(1, 999, "%03d") + `,"ord":` + numbers(1, 999, "%03d") + `}`
	f := emptyGenerator(1)
	tm, err := f.NewTemplate(tmpl)
	if err != nil {
		t.Fatalf("NewTemplate() = %v, want fields of fixed digits to load", err)
	}
	for i := 0; i < 200; i++ {
		if got := tm.Fake(); !fejktest.ValidNir(got) {
			t.Fatalf("Fake() = %q, want a valid NIR", got)
		}
	}
}

func TestNirDrawsPeopleBornAbroadUnderDepartment99AndAnInseeCountryCode(t *testing.T) {
	f := shippedGenerator(t)
	for code, name := range map[string]string{"104": "Suède", "430": "Groenland", "216": "Chine"} {
		if got := fejktest.FakeTemplate(t, f, `"{/fr_FR.birth-country[`+code+`].name}"`); got != name {
			t.Errorf("fr_FR.birth-country[%s].name = %q, want INSEE's %q", code, got, name)
		}
	}
	abroad := 0
	for range 3000 {
		nir := fejktest.FakeTemplate(t, f, `"{/fr_FR.nir}"`)
		if !fejktest.ValidNir(nir) {
			t.Fatalf("fr_FR.nir drew %s, which fails the key check", nir)
		}
		if nir[5:7] != "99" {
			continue
		}
		abroad++
		if nir[7:10] == "100" {
			t.Fatalf("fr_FR.nir drew %s, born abroad in France", nir)
		}
		if got := fejktest.FakeTemplate(t, f, `"{/fr_FR.birth-country[`+nir[7:10]+`].code}"`); got != nir[7:10] {
			t.Fatalf("fr_FR.nir drew %s, whose country %s fr_FR.birth-country doesn't hold", nir, nir[7:10])
		}
	}
	if abroad == 0 {
		t.Error("fr_FR.nir drew nobody born abroad over 3000 draws, want department 99 among the 102")
	}
}
