package fejkdata

import (
	"strings"
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

func TestAnIdCallRefusesAnOperandNotProvenUsable(t *testing.T) {
	refused := map[string]string{}
	for _, call := range []string{"{pre}{fnr(x)}", "{pre}-{cpr(x)}", "{pre}{hetu(x)}", "{pre}{hetu(x,'issued')}"} {
		for _, x := range []string{`""`, `"mann"`, `"12"`, `"07"`, `"x7"`, `"-"`, `"1.0"`, `"{int(0,10)}"`, `"{int(-1,9)}"`, `["1","x"]`, `"-0"`, `"+1"`, `["-0","1"]`, `{"format":"{y}","y":"-0"}`} {
			refused[`{"format":"`+call+`","pre":"0181804","x":`+x+`}`] = "is not always one digit"
		}
	}
	for _, call := range []string{"isikukood", "asmenskodas"} {
		for _, x := range []string{`""`, `"0"`, `"3"`, `"12"`, `"m"`, `"01"`, `"{int(1,3)}"`, `["1","x"]`, `"-0"`, `"+1"`} {
			refused[`{"format":"{`+call+`(x,d)}","d":"19680528","x":`+x+`}`] = "is not always 1 or 2"
		}
	}
	for _, call := range []string{"{isikukood(x,d)}", "{asmenskodas(x,d)}", "{personaskods(d)}"} {
		for _, d := range []string{
			`""`, `"1968052a"`, `"1968052"`, `"680528"`, `"196805280"`, `"1968-05-28"`, `"17991231"`, `"21000101"`,
			`"19681328"`, `"19680532"`, `"20230229"`, `"{born(0,99,'2006-01-02')}"`, `"{born(0,99,'060102')}"`,
			`"{date(2100-01-01,2100-12-31,'20060102')}"`, `"{date(1700-01-01,1799-12-31,'20060102')}"`,
			`"{date(2090-01-01,2110-12-31,'20060102')}"`, `"{date(1799-12-31,1800-01-01,'20060102')}"`,
			`{"format":"{e}","e":"21000101"}`, `{"format":"{e distinct 2 joined ','}","e":["19680528","19680529","19680530"]}`,
			`{"format":"{e where not '19680528' else 'zz'}","e":["19680528","19680529"]}`, `{"format":"{e}","e":["19680528","1968-05-28"]}`,
			`"on {born(0,99,'20060102')}"`, `["{born(0,99,'20060102')}","{date(1990-01-01,1999-12-31,'2006-01-02')}"]`,
		} {
			refused[`{"format":"`+call+`","d":`+d+`,"x":"1"}`] = "is not proven a date written 20060102"
		}
		for _, fallback := range []string{"", " else 'zz'", " else '21000101'", " else w", " else j"} {
			refused[`{"format":"{f as q}{g as w}{e distinct 2 joined '-' as j}{e where not q`+fallback+` as d}`+call+`","f":"19680528","g":"1968-05-28","x":"1","e":["19680528","19680529"]}`] = "is not proven a date written 20060102"
		}
		refused[`{"format":"{f as q}`+call+`{e where not q else 'zz' as d}","f":"19680528","x":"1","e":["19680528","19680529"]}`] = "is not proven a date written 20060102"
		for _, d := range []string{"n", "m"} {
			refused[`{"format":"{e distinct 2 joined '-' as n}`+strings.ReplaceAll(call, "d)", d+")")+`","m":"{n}","x":"1","e":["19680528","19680529","19680530"]}`] = "is not proven a date written 20060102"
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

func TestAnIdCallLoadsAnOperandProvenUsable(t *testing.T) {
	for _, tmpl := range []string{
		`{"format":"{pre}{fnr(x)}","pre":"0181804","x":"{int(0,9)}"}`,
		`{"format":"{pre}-{cpr(x)}","pre":"070761","x":["0","9"]}`,
		`{"format":"{pre}{hetu(x,'issued')}","pre":"131052","x":{"format":"{d}","d":"4"}}`,
		`{"format":"{isikukood(x,d)}","x":"{int(1,2)}","d":["18000101","20991231"]}`,
		`{"format":"{asmenskodas(x,d)}","x":"2","d":["{born(0,99,'20060102')}","{date(1990-01-01,1999-12-31,'20060102')}"]}`,
		`{"format":"{b as d}{personaskods(d)}","b":"{born(18,64,'20060102')}"}`,
		`{"format":"{personaskods(d)}","d":["19680528","{born(0,99,'20060102')}"]}`,
		`{"format":"{personaskods(d)}","d":{"format":"{e}","e":"19680528"}}`,
		`{"format":"{isikukood(x,d)}","x":"1","d":{"format":"{e}","e":["18000101","{born(0,99,'20060102')}"]}}`,
		`{"format":"{personaskods(d)}","d":"{date(1800-01-01,2099-12-31,'20060102')}"}`,
		`{"format":"{personaskods(d)}","d":"{date(today-30,today,'20060102')}"}`,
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
			tp, err := f.NewTemplate(`{"format":"{personaskods(d)}","d":"` + d + `"}`)
			if err != nil {
				t.Fatalf("NewTemplate reading %s: %v", d, err)
			}
			if got := tp.Fake(); !fejktest.ValidPersonasKods(got) {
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
			if _, err := f.NewTemplate(`{"format":"{personaskods(d)}","d":"` + d + `"}`); err == nil || !strings.Contains(err.Error(), want) {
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
