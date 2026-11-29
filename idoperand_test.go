package fejkdata

import (
	"strings"
	"testing"
)

func TestAnIdCallRefusesAnOperandNotProvenUsable(t *testing.T) {
	refused := map[string]string{}
	for _, call := range []string{"{pre}{fnr(x)}", "{pre}-{cpr(x)}", "{pre}{hetu(x)}", "{pre}{hetu(x,'issued')}"} {
		for _, x := range []string{`""`, `"mann"`, `"12"`, `"07"`, `"x7"`, `"-"`, `"1.0"`, `"{int(0,10)}"`, `"{int(-1,9)}"`, `["1","x"]`} {
			refused[`{"format":"`+call+`","pre":"0181804","x":`+x+`}`] = "is not always one digit"
		}
	}
	for _, call := range []string{"isikukood", "asmenskodas"} {
		for _, x := range []string{`""`, `"0"`, `"3"`, `"12"`, `"m"`, `"01"`, `"{int(1,3)}"`, `["1","x"]`} {
			refused[`{"format":"{`+call+`(x,d)}","d":"19680528","x":`+x+`}`] = "is not always 1 or 2"
		}
	}
	for _, call := range []string{"{isikukood(x,d)}", "{asmenskodas(x,d)}", "{personaskods(d)}"} {
		for _, d := range []string{
			`""`, `"1968052a"`, `"1968052"`, `"680528"`, `"196805280"`, `"1968-05-28"`, `"17991231"`, `"21000101"`,
			`"19681328"`, `"19680532"`, `"20230229"`, `"{born(0,99,'2006-01-02')}"`, `"{born(0,99,'060102')}"`,
			`"on {born(0,99,'20060102')}"`, `["{born(0,99,'20060102')}","{date(1990-01-01,1999-12-31,'2006-01-02')}"]`,
		} {
			refused[`{"format":"`+call+`","d":`+d+`,"x":"1"}`] = "is not proven a date written 20060102"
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
	} {
		t.Run(tmpl, func(t *testing.T) {
			if _, err := resolved(t, tmpl); err != nil {
				t.Errorf("compile(%s) = %v, want it to load", tmpl, err)
			}
		})
	}
}
