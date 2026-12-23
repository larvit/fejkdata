package fejkdata

import (
	"fmt"
	"strings"
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

func TestAnIdCallRefusesAnOperandNotProvenUsable(t *testing.T) {
	refused := map[string]string{}
	for call, pre := range map[string]string{"{pre}{fnr(x)}": "0181804", "{pre}-{cpr(x)}": "070761", "{pre}{hetu(x)}": "131052", "{pre}{hetu(x,'issued')}": "131052"} {
		for _, x := range []string{`""`, `"mann"`, `"12"`, `"07"`, `"x7"`, `"-"`, `"1.0"`, `"{int(0,10)}"`, `"{int(-1,9)}"`, `["1","x"]`, `"-0"`, `"+1"`, `["-0","1"]`, `{"format":"{y}","y":"-0"}`} {
			refused[`{"format":"`+call+`","pre":"`+pre+`","x":`+x+`}`] = "is not always one digit"
		}
	}
	for _, call := range []string{"isikukood", "asmenskodas", "nationalregisternumber", "egn", "cnp", "emso", "amka", "rodnecislo", "personalidentificationnumber", "codicefiscale", "pesel", "ptal"} {
		for _, x := range []string{`""`, `"0"`, `"3"`, `"12"`, `"m"`, `"01"`, `"{int(1,3)}"`, `["1","x"]`, `"-0"`, `"+1"`} {
			refused[`{"format":"{`+call+`(x,d)}","d":"19680528","x":`+x+`}`] = "is not always 1 or 2"
		}
	}
	for _, call := range []string{"{isikukood(x,d)}", "{asmenskodas(x,d)}", "{nationalregisternumber(x,d)}", "{egn(x,d)}", "{cnp(x,d)}", "{emso(x,d)}", "{amka(x,d)}", "{rodnecislo(x,d)}", "{personalidentificationnumber(x,d)}", "{codicefiscale(x,d)}", "{pesel(x,d)}", "{ptal(x,d)}", "{personaskods(d)}", "{kennitala(d)}", "{socialinsurancenumber(d)}", "{nationalidentificationnumber(d)}"} {
		for _, d := range []string{
			`""`, `"1968052a"`, `"1968052"`, `"680528"`, `"196805280"`, `"1968-05-28"`, `"17991231"`, `"21000101"`,
			`"19681328"`, `"19680532"`, `"20230229"`, `"{born(0,99,'2006-01-02')}"`, `"{born(0,99,'060102')}"`,
			`"{date(2100-01-01,2100-12-31,'20060102')}"`, `"{date(1700-01-01,1799-12-31,'20060102')}"`,
			`"{date(2090-01-01,2110-12-31,'20060102')}"`, `"{date(1799-12-31,1800-01-01,'20060102')}"`,
			`{"format":"{e}","e":"21000101"}`, `{"format":"{e unique 2 joined ','}","e":["19680528","19680529","19680530"]}`,
			`{"format":"{e where not '19680528' else 'zz'}","e":["19680528","19680529"]}`, `{"format":"{e}","e":["19680528","1968-05-28"]}`,
			`"on {born(0,99,'20060102')}"`, `["{born(0,99,'20060102')}","{date(1990-01-01,1999-12-31,'2006-01-02')}"]`,
		} {
			refused[`{"format":"`+call+`","d":`+d+`,"x":"1"}`] = "is not proven a date written 20060102"
		}
		for _, fallback := range []string{"", " else 'zz'", " else '21000101'", " else w", " else j"} {
			refused[`{"format":"{f as q}{g as w}{e unique 2 joined '-' as j}{e where not q`+fallback+` as d}`+call+`","f":"19680528","g":"1968-05-28","x":"1","e":["19680528","19680529"]}`] = "is not proven a date written 20060102"
		}
		refused[`{"format":"{f as q}`+call+`{e where not q else 'zz' as d}","f":"19680528","x":"1","e":["19680528","19680529"]}`] = "is not proven a date written 20060102"
		refused[`{"format":"{f as q}{e where not q else d as d}`+call+`","f":"19680528","x":"1","e":["19680528","19680529"]}`] = "is not proven a date written 20060102"
		for _, d := range []string{"n", "m"} {
			refused[`{"format":"{e unique 2 joined '-' as n}`+strings.ReplaceAll(call, "d)", d+")")+`","m":"{n}","x":"1","e":["19680528","19680529","19680530"]}`] = "is not proven a date written 20060102"
		}
	}
	for tmpl, want := range refused {
		t.Run(tmpl, func(t *testing.T) {
			if _, err := resolved(t, tmpl); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("compile(%s) = %v, want an error mentioning %q", tmpl, err, want)
			}
		})
	}
}

func TestIdentityCardNumberRefusesAnIslandNotProvenMaltaOrGozo(t *testing.T) {
	var tmpls []string
	for _, i := range []string{
		`""`, `"malta"`, `"GOZO"`, `"M"`, `"Gozo "`, `"on Malta"`, `"{int(0,1)}"`, `["Malta","Comino"]`,
		`{"format":"{e}","e":"Comino"}`, `{"format":"{e unique 2 joined ','}","e":["Malta","Gozo"]}`,
	} {
		tmpls = append(tmpls, `{"format":"{identitycardnumber(i,d)}","d":"19680528","i":`+i+`}`)
	}
	tmpls = append(tmpls, `{"format":"{f as q}{e where not q else 'zz' as i}{identitycardnumber(i,d)}","d":"19680528","f":"Malta","e":["Malta","Gozo"]}`)
	for _, tmpl := range tmpls {
		t.Run(tmpl, func(t *testing.T) {
			if _, err := resolved(t, tmpl); err == nil || !strings.Contains(err.Error(), "is not always Gozo or Malta") {
				t.Errorf("compile(%s) = %v, want an error saying the island is not always Gozo or Malta", tmpl, err)
			}
		})
	}
}

func TestIdentityCardNumberRefusesADateNotProven(t *testing.T) {
	for _, d := range []string{`""`, `"1968-05-28"`, `"21000101"`, `"{born(0,99,'060102')}"`} {
		tmpl := `{"format":"{identitycardnumber(i,d)}","i":"Malta","d":` + d + `}`
		t.Run(tmpl, func(t *testing.T) {
			if _, err := resolved(t, tmpl); err == nil || !strings.Contains(err.Error(), "is not proven a date written 20060102") {
				t.Errorf("compile(%s) = %v, want an error saying the date is not proven", tmpl, err)
			}
		})
	}
}

func TestIdentityCardNumberRefusalNamesTheCallAnOperandRenders(t *testing.T) {
	for _, tc := range []struct{ island, birth, want string }{
		{`"{born(0,0,'20060102')}"`, `"19680528"`, "it renders {born(0,0,'20060102')}"},
		{`"Malta"`, `"{int(0,1)}"`, "it renders {int(0,1)}"},
	} {
		tmpl := `{"format":"{identitycardnumber(i,d)}","i":` + tc.island + `,"d":` + tc.birth + `}`
		if _, err := resolved(t, tmpl); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("compile(%s) = %v, want an error saying %s", tmpl, err, tc.want)
		}
	}
}

func TestIdentityCardNumberLoadsAnIslandProvenMaltaOrGozo(t *testing.T) {
	var tmpls []string
	for _, i := range []string{
		`"Malta"`, `"Gozo"`, `["Malta","Gozo"]`, `[{"format":"Malta","weight":9},{"format":"Gozo","weight":1}]`,
		`{"format":"{e}","e":["Malta","Gozo"]}`,
	} {
		tmpls = append(tmpls, `{"format":"{identitycardnumber(i,d)}","d":"{born(0,99,'20060102')}","i":`+i+`}`)
	}
	tmpls = append(tmpls, `{"format":"{f as q}{e where not q else 'Gozo' as i}{identitycardnumber(i,d)}","d":"19680528","f":"Malta","e":["Malta","Gozo"]}`)
	for _, tmpl := range tmpls {
		t.Run(tmpl, func(t *testing.T) {
			if _, err := resolved(t, tmpl); err != nil {
				t.Errorf("compile(%s) = %v, want it to load", tmpl, err)
			}
		})
	}
}

func TestRodneCisloRefusesADayOutside1880To2053(t *testing.T) {
	for _, d := range []string{
		`"18000101"`, `"18791231"`, `"20540101"`, `"20991231"`, `["19680528","18791231"]`,
		`"{date(1800-01-01,2099-12-31,'20060102')}"`, `"{date(1879-12-31,1900-01-01,'20060102')}"`, `"{date(2000-01-01,2054-01-01,'20060102')}"`,
	} {
		tmpl := `{"format":"{rodnecislo(x,d)}","d":` + d + `,"x":"1"}`
		t.Run(tmpl, func(t *testing.T) {
			if _, err := resolved(t, tmpl); err == nil || !strings.Contains(err.Error(), "is not proven a date written 20060102") {
				t.Errorf("compile(%s) = %v, want an error mentioning the date proof", tmpl, err)
			}
		})
	}
}

func TestAnIdCallLoadsAnOperandProvenUsable(t *testing.T) {
	for _, tmpl := range []string{
		`{"format":"{pre}{fnr(x)}","pre":"0181804","x":"{int(0,9)}"}`,
		`{"format":"{pre}-{cpr(x)}","pre":"070761","x":["0","9"]}`,
		`{"format":"{pre}{hetu(x,'issued')}","pre":"131052","x":{"format":"{d}","d":"4"}}`,
		`{"format":"{isikukood(x,d)}","x":"{int(1,2)}","d":["18000101","20991231"]}`,
		`{"format":"{egn(x,d)}","x":"{int(1,2)}","d":["18000101","20991231"]}`,
		`{"format":"{pesel(x,d)}","x":"{int(1,2)}","d":["18000101","20991231"]}`,
		`{"format":"{rodnecislo(x,d)}","x":"{int(1,2)}","d":["18800101","20531231"]}`,
		`{"format":"{rodnecislo(x,d)}","x":"1","d":"{date(1880-01-01,2053-12-31,'20060102')}"}`,
		`{"format":"{personalidentificationnumber(x,d)}","x":"{int(1,2)}","d":["18000101","20991231"]}`,
		`{"format":"{codicefiscale(x,d)}","x":"{int(1,2)}","d":["18000101","20991231"]}`,
		`{"format":"{asmenskodas(x,d)}","x":"2","d":["{born(0,99,'20060102')}","{date(1990-01-01,1999-12-31,'20060102')}"]}`,
		`{"format":"{b as d}{personaskods(d)}","b":"{born(18,64,'20060102')}"}`,
		`{"format":"{personaskods(d)}","d":["19680528","{born(0,99,'20060102')}"]}`,
		`{"format":"{personaskods(d)}","d":{"format":"{e}","e":"19680528"}}`,
		`{"format":"{isikukood(x,d)}","x":"1","d":{"format":"{e}","e":["18000101","{born(0,99,'20060102')}"]}}`,
		`{"format":"{personaskods(d)}","d":"{date(1800-01-01,2099-12-31,'20060102')}"}`,
		`{"format":"{personaskods(d)}","d":"{date(today-30,today,'20060102')}"}`,
		`{"format":"{kennitala(d)}","d":["18000101","{born(0,99,'20060102')}"]}`,
		`{"format":"{nationalidentificationnumber(d)}","d":["20991231","{born(0,99,'20060102')}"]}`,
		`{"format":"{f as q}{e where not q else '19680530' as d}{personaskods(d)}","f":"19680528","e":["19680528","19680529"]}`,
		`{"format":"{f as q}{e where not q else q as d}{personaskods(d)}","f":"19680528","e":["19680528","19680529"]}`,
		`{"format":"{f as q}{g as w}{e where not q else w as d}{personaskods(d)}","f":"19680528","g":"{born(0,99,'20060102')}","e":["19680528"]}`,
		`{"format":"{e where not '19680528' else 'zz' as d}{personaskods(d)}","e":["19680528","19680529"]}`,
	} {
		t.Run(tmpl, func(t *testing.T) {
			if _, err := resolved(t, tmpl); err != nil {
				t.Errorf("compile(%s) = %v, want it to load", tmpl, err)
			}
		})
	}
}

func TestAnIdCallReadsItsDateFromATableColumnOfDays(t *testing.T) {
	f := newGenerator(t, writeFiles(t, map[string]string{
		"day.json":   `{"format":"{day}","rows":"day.tsv","key":"code"}`,
		"day.tsv":    "code\tday\tspelled\tlate\nA\t19680528\t1968-05-28\t19680528\nB\t20991231\t2099-12-31\t21000101\n",
		"drawn.json": `{"format":"{day}","rows":"drawn.tsv"}`,
		"drawn.tsv":  "day\n19680528\n{born(0,99,'20060102')}\n",
		"loose.json": `{"format":"{day}","rows":"loose.tsv"}`,
		"loose.tsv":  "day\n19680528\n{born(0,99,'2006-01-02')}\n",
	}))
	for _, d := range []string{"{/day.day}", "{/day[A].day}", "{/drawn.day}"} {
		t.Run(d, func(t *testing.T) {
			tp, _, err := f.NewTemplate(`{"format":"{personaskods(d)}","d":"` + d + `"}`)
			if err != nil {
				t.Fatalf("NewTemplate reading %s: %v", d, err)
			}
			if got := fejktest.Once(t, tp.Fake); !fejktest.ValidPersonasKods(got) {
				t.Errorf("personaskods reading %s = %q, want a valid code", d, got)
			}
		})
	}
	for d, want := range map[string]string{
		"{/day.spelled}": `"1968-05-28" is no day of 1800 to 2099 written 20060102`,
		"{/day.late}":    `"21000101" is no day of 1800 to 2099 written 20060102`,
		"{/loose.day}":   "it prints in '2006-01-02'",
		"{/day}":         "is not proven a date written 20060102",
	} {
		t.Run(d, func(t *testing.T) {
			if _, _, err := f.NewTemplate(`{"format":"{personaskods(d)}","d":"` + d + `"}`); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("NewTemplate reading %s = %v, want an error mentioning %q", d, err, want)
			}
		})
	}
}

func TestAnIdCallNamesTheDateCallsInBraces(t *testing.T) {
	_, err := resolved(t, `{"format":"{personaskods(d)}","d":"680528"}`)
	want := "write one such as 19680528, or read a field whose format is {born(min,max,'20060102')} or {date(from,to,'20060102')}"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("compile = %v, want an error ending %q", err, want)
	}
}

func TestCprAndHetuRefuseTextBeforeThemNotProvenADate(t *testing.T) {
	refused := map[string]string{}
	for _, call := range []string{"-{cpr(x)}", "{hetu(x)}", "{hetu(x,'issued')}"} {
		for _, pre := range []string{
			`""`, `"07076"`, `"311368"`, `"19680528"`, `"310268"`, `"{digits(6)}"`, `"{born(0,99,'20060102')}"`, `"{born(0,99,'060102')}"`,
			`"{date(1990-01-01,1999-12-31,'02-01-06')}"`, `["070761","0707"]`, `{"format":"{e}","e":"07076"}`,
			`{"format":"{e unique 2 joined ''}","e":["070761","070762","070763"]}`, `"{born(0,99,'020106')}{digits(1)}"`,
			`{"format":"{e}","e":"070761","repeat":0}`,
		} {
			refused[`{"format":"{pre}`+call+`","pre":`+pre+`,"x":"1"}`] = "is not proven a date written 020106"
		}
		for _, fallback := range []string{"", " else 'zz'", " else '311368'", " else w", " else j"} {
			refused[`{"format":"{f as q}{g as w}{e unique 2 joined '' as j}{e where not q`+fallback+` as d}{d}`+call+`","f":"070761","g":"0707","x":"1","e":["070761","070762"]}`] = "is not proven a date written 020106"
		}
		refused[`{"format":"{e unique 2 joined '' as n}{n}`+call+`","x":"1","e":["070761","070762","070763"]}`] = "joins several values"
		refused[`{"format":"`+call+`","x":"1"}`] = "is not proven a date written 020106"
		refused[`{"format":"0707{yy}`+call+`","yy":"61","x":"1"}`] = "is not proven a date written 020106"
		refused[`{"format":"070761{id}","id":{"format":"`+call+`","x":"1"}}`] = "is not proven a date written 020106"
		refused[`{"format":"{pre}`+call+`{e as pre}","e":"0707","x":"1"}`] = "is not proven a date written 020106"
		refused[`{"format":"{f as q}{e where not q else n1 as n1}{n1}-`+call+`","x":"1","f":"070761","e":["070761","070762"]}`] = "is not proven a date written 020106"
		refused[`{"format":"{f as q}{e where not q else n2 as n1}{e where not q else n1 as n2}{n1}-`+call+`","x":"1","f":"070761","e":["070761","070762"]}`] = "is not proven a date written 020106"
	}
	for tmpl, want := range refused {
		t.Run(tmpl, func(t *testing.T) {
			if _, err := resolved(t, tmpl); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("compile(%s) = %v, want an error mentioning %q", tmpl, err, want)
			}
		})
	}
}

func TestCprAndHetuLoadTextBeforeThemProvenADate(t *testing.T) {
	for _, call := range []string{"-{cpr(x)}", "{hetu(x)}", "{hetu(x,'issued')}"} {
		for _, tmpl := range []string{
			`{"format":"070761` + call + `","x":"1"}`,
			`{"format":"born 07-07-61 ` + call + `","x":"1"}`,
			`{"format":"{born(0,99,'020106')}` + call + `","x":"1"}`,
			`{"format":"{date(1990-01-01,1999-12-31,'020106')}` + call + `","x":"1"}`,
			`{"format":"{date(1700-01-01,1799-12-31,'020106')}` + call + `","x":"1"}`,
			`{"format":"{pre}` + call + `","pre":["070761","{born(0,99,'020106')}","290200"],"x":"1"}`,
			`{"format":"{pre}` + call + `","pre":{"format":"{e}","e":["070761","131052"]},"x":"1"}`,
			`{"format":"{pre}` + call + `","pre":"on {born(0,99,'020106')} ","x":"1"}`,
			`{"format":"{a|b}` + call + `","a":"070761","b":"131052","x":"1"}`,
			`{"format":"{b as d}{x as s}{d}` + call + `","b":"{born(18,64,'020106')}","x":"1"}`,
			`{"format":"{pre}` + call + `{e as pre}","e":"070761","x":"1"}`,
			`{"format":"{id}","id":{"format":"{pre}` + call + `","pre":"070761","x":"1"}}`,
			`{"format":"{f as q}{e where not q else '131052' as d}{d}` + call + `","f":"070761","x":"1","e":["070761","070762"]}`,
			`{"format":"{f as q}{g as w}{e where not q else w as d}{d}` + call + `","f":"070761","g":"{born(0,99,'020106')}","x":"1","e":["070761"]}`,
			`{"format":"{e where not '070761' else 'zz' as d}{d}` + call + `","x":"1","e":["070761","070762"]}`,
		} {
			t.Run(tmpl, func(t *testing.T) {
				if _, err := resolved(t, tmpl); err != nil {
					t.Errorf("compile(%s) = %v, want it to load", tmpl, err)
				}
			})
		}
	}
}

func TestFnrRefusesTextBeforeItNotProvenSevenDigits(t *testing.T) {
	refused := map[string]string{}
	for _, pre := range []string{
		`""`, `"018180"`, `"01.81.80"`, `"{digits(6)}"`, `"{int(0,99)}{digits(5)}"`, `"{upper(7)}"`, `["0181804","018180"]`,
		`{"format":"{e}","e":"018180"}`, `{"format":"{e}{digits(1)}","e":"01818"}`, `{"format":"{e}","e":"0181804","repeat":0}`,
		`{"format":"{e unique 2 joined ''}","e":["018","019","010"]}`,
	} {
		refused[`{"format":"{pre}{fnr(x)}","pre":`+pre+`,"x":"1"}`] = "is not proven to hold 7 digits"
	}
	for _, fallback := range []string{"", " else 'zz'", " else '018180'", " else w", " else j"} {
		refused[`{"format":"{f as q}{g as w}{e unique 2 joined '' as j}{e where not q`+fallback+` as d}{d}{fnr(x)}","f":"0181804","g":"018180","x":"1","e":["0181804","0181805"]}`] = "is not proven to hold 7 digits"
	}
	refused[`{"format":"{e unique 2 joined '' as n}{n}{fnr(x)}","x":"1","e":["018","019","010"]}`] = "is not proven to hold 7 digits"
	refused[`{"format":"{fnr(x)}","x":"1"}`] = "is not proven to hold 7 digits"
	refused[`{"format":"0181804{id}","id":{"format":"{fnr(x)}","x":"1"}}`] = "is not proven to hold 7 digits"
	refused[`{"format":"{pre}{fnr(x)}{e as pre}","e":"018180","x":"1"}`] = "is not proven to hold 7 digits"
	refused[`{"format":"{f as q}{e where not q else n1 as n1}{n1}{fnr(x)}","x":"1","f":"0707611","e":["0707611","0707621"]}`] = "is not proven to hold 7 digits"
	refused[`{"format":"{f as q}{digits(7) where not q else 'x'}{fnr(x)}","f":"1234567","x":"1"}`] = "is not proven to hold 7 digits"
	for tmpl, want := range refused {
		t.Run(tmpl, func(t *testing.T) {
			if _, err := resolved(t, tmpl); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("compile(%s) = %v, want an error mentioning %q", tmpl, err, want)
			}
		})
	}
}

func TestFnrLoadsTextBeforeItProvenSevenDigits(t *testing.T) {
	for _, tmpl := range []string{
		`{"format":"0181804{fnr(x)}","x":"1"}`,
		`{"format":"01.81.80 4{fnr(x)}","x":"1"}`,
		`{"format":"0181{int(4,9)}{digits(1)}{int(0,4)}{fnr(x)}","x":"1"}`,
		`{"format":"{digits(4)}{int(10,99)}{int(0,9)}{fnr(x)}","x":"1"}`,
		`{"format":"{pre}{fnr(x)}","pre":["0181804","01018045","{digits(7)}"],"x":"1"}`,
		`{"format":"{pre}{fnr(x)}","pre":{"format":"{e}{digits(1)}","e":["018180","018181"]},"x":"1"}`,
		`{"format":"{a|b}{fnr(x)}","a":"0181804","b":"0181805","x":"1"}`,
		`{"format":"{ddmm}{x as s}{yy}{digits(1)}{fnr(s)}","ddmm":"0181","yy":"80","x":"1"}`,
		`{"format":"{pre}{fnr(x)}{e as pre}","e":"0181804","x":"1"}`,
		`{"format":"{id}","id":{"format":"{pre}{fnr(x)}","pre":"0181804","x":"1"}}`,
		`{"format":"{f as q}{e where not q else '0181805' as d}{d}{fnr(x)}","f":"0181804","x":"1","e":["0181804","0181806"]}`,
		`{"format":"{f as q}{g as w}{e where not q else w as d}{d}{fnr(x)}","f":"0181804","g":"{digits(7)}","x":"1","e":["0181804"]}`,
	} {
		t.Run(tmpl, func(t *testing.T) {
			if _, err := resolved(t, tmpl); err != nil {
				t.Errorf("compile(%s) = %v, want it to load", tmpl, err)
			}
		})
	}
}

func TestAnIdCallCompletesTextReadFromATableColumn(t *testing.T) {
	f := newGenerator(t, writeFiles(t, map[string]string{
		"day.json":   `{"format":"{short}","rows":"day.tsv","key":"code"}`,
		"day.tsv":    "code\tshort\tlong\tddmm\tseven\nA\t280568\t19680528\t2805\t2805681\nB\t311299\t20991231\t3112\t3112991\n",
		"drawn.json": `{"format":"{day}","rows":"drawn.tsv"}`,
		"drawn.tsv":  "day\tloose\n280568\t280568\n{born(0,99,'020106')}\t{born(0,99,'2006-01-02')}\n",
	}))
	valid := map[string]func(string) bool{"cpr": fejktest.ValidCpr, "fnr": fejktest.ValidFnr}
	for tmpl, call := range map[string]string{
		`{"format":"{d}-{cpr(x)}","d":"{/day.short}","x":"1"}`:                    "cpr",
		`{"format":"{/day[A].short}-{cpr(x)}","x":"1"}`:                           "cpr",
		`{"format":"{/drawn.day}-{cpr(x)}","x":"1"}`:                              "cpr",
		`{"format":"{/drawn.day}{hetu(x)}","x":"1"}`:                              "",
		`{"format":"{/day.seven}{fnr(x)}","x":"1"}`:                               "fnr",
		`{"format":"{/day.ddmm}{int(4,9)}{digits(1)}{int(0,4)}{fnr(x)}","x":"1"}`: "fnr",
	} {
		t.Run(tmpl, func(t *testing.T) {
			tp, _, err := f.NewTemplate(tmpl)
			if err != nil {
				t.Fatalf("NewTemplate(%s): %v", tmpl, err)
			}
			if got := fejktest.Once(t, tp.Fake); valid[call] != nil && !valid[call](got) {
				t.Errorf("%s = %q, want a valid id", tmpl, got)
			}
		})
	}
	for tmpl, want := range map[string]string{
		`{"format":"{/day.long}-{cpr(x)}","x":"1"}`:    `"19680528" does not end in a day written 020106`,
		`{"format":"{/day.ddmm}{hetu(x)}","x":"1"}`:    `"2805" does not end in a day written 020106`,
		`{"format":"{/drawn.loose}-{cpr(x)}","x":"1"}`: "it prints in '2006-01-02'",
		`{"format":"{/day}-{cpr(x)}","x":"1"}`:         "is not proven a date written 020106",
		`{"format":"{/day.short}{fnr(x)}","x":"1"}`:    "is not proven to hold 7 digits, only 6",
		`{"format":"{/day}{fnr(x)}","x":"1"}`:          "is not proven to hold 7 digits, only 0",
	} {
		t.Run(tmpl, func(t *testing.T) {
			if _, _, err := f.NewTemplate(tmpl); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("NewTemplate(%s) = %v, want an error mentioning %q", tmpl, err, want)
			}
		})
	}
}

func TestAnIdCallSaysHowToWriteTheTextItCompletes(t *testing.T) {
	for tmpl, want := range map[string]string{
		`{"format":"{pre}-{cpr(x)}","pre":"0181804","x":"1"}`: `the text before the call is not proven a date written 020106: "0181804" does not end in a day written 020106; write one such as 280568, or read a field whose format is {born(min,max,'020106')} or {date(from,to,'020106')}`,
		`{"format":"{hetu(x)}","x":"1"}`:                      `the text before the call is not proven a date written 020106: no text holding a digit comes before it; write one such as 280568, or read a field whose format is {born(min,max,'020106')} or {date(from,to,'020106')}`,
		`{"format":"{pre}{fnr(x)}","pre":"018180","x":"1"}`:   `the text before the call is not proven to hold 7 digits, only 6; write them as fixed text, {digits(n)} or {int(min,max)}, here or in the fields that text reads`,
	} {
		t.Run(tmpl, func(t *testing.T) {
			if _, err := resolved(t, tmpl); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("compile(%s) = %v, want an error ending %q", tmpl, err, want)
			}
		})
	}
}

func TestFnrProvesACategoryManyCategoriesReadOnce(t *testing.T) {
	files := map[string]string{"l0": `"0181804"`, "id": `{"format":"{/l40}{fnr(x)}","x":"1"}`}
	for i := 1; i <= 40; i++ {
		files[fmt.Sprintf("l%d", i)] = fmt.Sprintf(`["{/l%d}","{/l%d}"]`, i-1, i-1)
	}
	if _, err := loadFence(t, files); err != nil {
		t.Errorf("New() = %v, want it to load", err)
	}
}

func TestCprProvesACategoryManyCategoriesReadOnce(t *testing.T) {
	files := map[string]string{"l0": `"070761"`, "id": `{"format":"{/l40}-{cpr(x)}","x":"1"}`}
	for i := 1; i <= 40; i++ {
		files[fmt.Sprintf("l%d", i)] = fmt.Sprintf(`["{/l%d}","{/l%d}"]`, i-1, i-1)
	}
	if _, err := loadFence(t, files); err != nil {
		t.Errorf("New() = %v, want it to load", err)
	}
}
