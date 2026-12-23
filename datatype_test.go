package fejkdata

import (
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

func TestDatatypeSitsOnlyInAColumn(t *testing.T) {
	for _, src := range []string{
		`{"columns":{"age":{"format":"{int(18,99)}","datatype":"integer"}}}`,
		`{"columns":{"n":{"format":"42","datatype":"integer"}}}`,
		`{"columns":{"gone":null}}`,
		`{"columns":{"middle":[null,"Ann","Eva"]}}`,
		`{"columns":{"age":[null,{"format":"{int(18,99)}","datatype":"integer","weight":9}]}}`,
		`{"columns":{"pick":[[null,"a"],"b"]}}`,
	} {
		t.Run(src, func(t *testing.T) {
			if _, err := resolved(t, src); err != nil {
				t.Errorf("compile(%s) = %v, want a column to take a datatype and null", src, err)
			}
		})
	}
}

func TestDatatypeNamesTheTypesItTakes(t *testing.T) {
	for src, want := range map[string]string{
		`{"columns":{"n":{"format":"1","datatype":"int"}}}`: `datatype takes "string", "integer", "number" or "boolean", got "int"`,
		`{"columns":{"n":{"format":"1","datatype":1}}}`:     "datatype must be a string, not a number",
	} {
		t.Run(src, func(t *testing.T) {
			if _, err := resolved(t, src); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("compile(%s) = %v, want an error containing %q", src, err, want)
			}
		})
	}
}

var datatypeRejectionData = map[string]string{
	"cat": `[{"format":"{code}","code":"200"},{"format":"{code}","code":"2x","note":"n"}]`,
	"src": `{"columns":{"code":[null,"200","2x"],"flag":{"format":"{b}","b":["true","false"],"datatype":"boolean"},"ratio":{"format":"{float(0,9,0)}","datatype":"number"},"score":[null,{"format":"{int(1,9)}","datatype":"integer"}]}}`,
}

func TestDatatypeRejectsAValueItsTypeRejects(t *testing.T) {
	for _, c := range []struct{ name, column, want string }{
		{"an item beside a typed one", `[{"format":"1","datatype":"integer"},"x"]`, `write it as {"format":"x","datatype":"integer"}`},
		{"a weighted item beside a typed one", `[{"format":"1","datatype":"integer"},{"format":"2","weight":3}]`, `give it "datatype": "integer"`},
		{"an item beside a typed column it reads", `["{/src.score}","5"]`, `write it as {"format":"5","datatype":"integer"}`},
		{"a typed item beside a string column it reads", `["{/src.code}",{"format":"1","datatype":"integer"}]`, `write it as {"format":"{/src.code}","datatype":"integer"}`},
		{"text beside a typed column it reads", `["{/src.score}","n/a"]`, `to read that column as text, write "{/src.score}" as {"format":"{/src.score}","datatype":"string"}`},
		{"a datatype a typed column's values reject", `{"format":"{/src.score}","datatype":"boolean"}`, "{int(1,9)} prints an integer, not a boolean"},
		{"two typed columns it reads", `["{/src.score}","{/src.flag}"]`, `so to read "{/src.score}" as text, write "{/src.score}" as {"format":"{/src.score}","datatype":"string"}`},
		{"a typed column read that holds the datatype declared beside it", `[{"format":"1.5","datatype":"number"},"{/src.score}"]`, `so write "{/src.score}" as {"format":"{/src.score}","datatype":"number"}`},
		{"a typed column read holding the datatype of another", `["{/src.ratio}","{/src.score}"]`, `so write "{/src.ratio}" as {"format":"{/src.ratio}","datatype":"integer"}`},
		{"text before a typed column it reads", `["n/a","{/src.score}"]`, `to read that column as text, write "{/src.score}" as {"format":"{/src.score}","datatype":"string"}`},
		{"a weighted item beside a typed column it reads", `["{/src.score}",{"format":"5","weight":2}]`, `give it "datatype": "integer"`},
		{"a typed column read before the datatype it holds", `["{/src.score}",{"format":"1.5","datatype":"number"}]`, `so write "{/src.score}" as {"format":"{/src.score}","datatype":"number"}`},
		{"a typed column read beside a datatype it does not hold", `["{/src.score}",{"format":"true","datatype":"boolean"}]`, `so to read "{/src.score}" as text, write "{/src.score}" as {"format":"{/src.score}","datatype":"string"}`},
		{"text beside a weighted typed column read", `[{"format":"{/src.score}","weight":3},"n/a"]`, `to read that column as text, give "{/src.score}" "datatype": "string"`},
		{"a value of the column it reads", `{"format":"{/src.code}","datatype":"integer"}`, `"2x" is not an integer`},
		{"a null read into text", `{"format":"{x}","x":"{/src.score}","datatype":"integer"}`, "reads a null"},
		{"a sample with leading zeros", `{"format":"{digits(3)}","datatype":"integer"}`, "{digits(3)} prints text, not an integer"},
		{"a fraction", `{"format":"{v}","v":["1","1.5"],"datatype":"integer"}`, `"1.5" is not an integer`},
		{"a word in the second arm of an alternation", `{"format":"{n|w}","n":{"format":"{int(1,9)}","datatype":"integer"},"w":["cat"],"datatype":"integer"}`, `"cat" is not an integer`},
		{"past int64", `{"format":"9223372036854775808","datatype":"integer"}`, "past the int64 range"},
		{"a float sample", `{"format":"{float(0,1,2)}","datatype":"integer"}`, "{float(0,1,2)} prints a number, not an integer"},
		{"composed digits", `{"format":"1{digits(2)}","datatype":"integer"}`, "is not one value; write one literal or one {float()}, {int()}, {seq()} or {calc()}, or read one"},
		{"a sign before a sample", `{"format":"-{int(1,9)}","datatype":"integer"}`, "is not one value"},
		{"a repeat", `{"format":"{int(1,9)}","repeat":2,"separator":",","datatype":"integer"}`, "carries a repeat"},
		{"through a reference", `{"format":"{/cat.code}","datatype":"integer"}`, `"2x" is not an integer`},
		{"a bare dot", `{"format":".5","datatype":"number"}`, `".5" is not a number`},
		{"a plus sign", `{"format":"+1","datatype":"number"}`, `"+1" is not a number`},
		{"a text sample", `{"format":"{hex(4)}","datatype":"number"}`, "{hex(4)} prints text, not a number"},
		{"a capital", `{"format":"{b}","b":["true","True"],"datatype":"boolean"}`, `"True" is not a boolean`},
		{"a transform", `{"format":"{lowercase(b)}","b":["TRUE","FALSE"],"datatype":"boolean"}`, "{lowercase(b)} rewrites text"},
		{"a number as a boolean", `{"format":"{int(0,1)}","datatype":"boolean"}`, "{int(0,1)} prints an integer, not a boolean"},
		{"an operand that is not always a number", `{"format":"{calc(a * 2)}","a":["1","x"],"datatype":"number"}`, `operand "a": "x" is not a number`},
		{"a divisor that can be zero", `{"format":"{calc(a / b)}","a":"{int(1,9)}","b":"{int(0,9)}","datatype":"number"}`, "divides by b, which is not proven nonzero"},
		{"an overflow", `{"format":"{calc(a * a)}","a":"{digits(200)}","datatype":"number"}`, "is not proven within 1e300"},
		{"a division in an integer column", `{"format":"{calc(a / b)}","a":"{int(1,9)}","b":"{int(1,9)}","datatype":"integer"}`, "prints a number, not an integer"},
		{"a composed operand", `{"format":"{calc(n * 2)}","n":"{int(1,99)}.{digits(2)}","datatype":"number"}`, "one {digits()}, {float()}, {int()}, {seq()} or {calc()}"},
		{"a divisor that prints as zero", `{"format":"{calc(1 / b, 2)}","b":"{float(4.9999999999999994e-79,5e-79,78)}","datatype":"number"}`, "divides by b, which is not proven nonzero"},
		{"a divisor that rounds to zero", `{"format":"{calc(a / b)}","a":"{int(1,9)}","b":"{float(0.1,1,0)}","datatype":"number"}`, "divides by b, which is not proven nonzero"},
		{"a zero among a divisor's literals", `{"format":"{calc(a / b)}","a":"{int(1,9)}","b":["0","5"],"datatype":"number"}`, "divides by b, which is not proven nonzero"},
		{"a negated divisor crossing zero", `{"format":"{calc(a / (-b + 10))}","a":"{int(1,9)}","b":"{int(1,20)}","datatype":"number"}`, "which is not proven nonzero"},
		{"a subtracted divisor crossing zero", `{"format":"{calc(a / (10 - b))}","a":"{int(1,9)}","b":"{int(1,20)}","datatype":"number"}`, "which is not proven nonzero"},
		{"a quotient past the limit", `{"format":"{calc(a / b / b)}","a":"{digits(300)}","b":"{float(0.000001,1,6)}","datatype":"number"}`, "is not proven within 1e300"},
		{"an operand past the limit", `{"format":"{calc(a)}","a":"{digits(400)}","datatype":"number"}`, "is not proven within 1e300"},
		{"a whole calc past int64", `{"format":"{calc(a * 2)}","a":"{seq()}","datatype":"integer"}`, "{calc(a * 2)} is not proven within int64"},
		{"a whole float past int64", `{"format":"{float(0,1e19,0)}","datatype":"integer"}`, "{float(0,1e19,0)} is not proven within int64"},
		{"a sample with a fallback", `{"format":"{calc(a + 1)}","a":{"format":"{v as t}{digits(2) where not t else 'none'}","v":"11"},"datatype":"integer"}`, "may print its fallback"},
		{"a path's empty default", `{"format":"{calc(a + 1)}","a":{"format":"{v as t}{w where not t}","v":"1","w":["1","2"]},"datatype":"integer"}`, "may print its fallback"},
		{"a path's empty default, by a string it contains", `{"format":"{calc(a + 1)}","a":{"format":"{v as t}{w where not containing t}","v":"1","w":["1","2"]},"datatype":"integer"}`, "may print its fallback"},
		{"a name holding a path's draw", `{"format":"{v as t}{w where not t as d}{calc(d + 1)}","v":"1","w":["1","2"],"datatype":"integer"}`, "may print its fallback"},
	} {
		t.Run(c.name, func(t *testing.T) {
			row := `{"columns":{"col":` + c.column + `}}`
			files := maps.Clone(datatypeRejectionData)
			files["row"] = row
			_, err := New(WithSeed(1), onTestDay, WithDataPath(writeData(t, files)))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("%s: New = %v, want an error containing %q", c.name, err, c.want)
			}
			f := newGenerator(t, writeData(t, datatypeRejectionData))
			if _, _, err := f.NewTemplate(row); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("%s: NewTemplate = %v, want the inline template refused the same way", c.name, err)
			}
		})
	}
}

func TestDatatypeRejectsItemsOfTwoDeclaredDatatypes(t *testing.T) {
	for column, want := range map[string]string{
		`[{"format":"1","datatype":"integer"},{"format":"true","datatype":"boolean"}]`: "its items hold integer and boolean; a column holds one datatype",
		`[{"format":"1","datatype":"integer"},{"format":"1.5","datatype":"number"}]`:   "its items hold integer and number; a column holds one datatype",
	} {
		t.Run(column, func(t *testing.T) {
			row := `{"columns":{"col":` + column + `}}`
			if _, err := New(WithSeed(1), onTestDay, WithDataPath(writeData(t, map[string]string{"row": row}))); err == nil || !strings.HasSuffix(err.Error(), want) {
				t.Errorf("items of two declared datatypes %s: New = %v, want an error ending %q", column, err, want)
			}
			if _, _, err := newGenerator(t, writeData(t, datatypeRejectionData)).NewTemplate(row); err == nil || !strings.HasSuffix(err.Error(), want) {
				t.Errorf("items of two declared datatypes %s: NewTemplate = %v, want an error ending %q", column, err, want)
			}
		})
	}
}

func TestAColumnReadingOneWhoseItemsDisagreeReportsTheColumnReadFirst(t *testing.T) {
	_, err := New(WithSeed(1), onTestDay, WithDataPath(writeData(t, map[string]string{
		"a": `{"columns":{"c":["{/b.x}",{"format":"1","datatype":"integer"}]}}`,
		"b": `{"columns":{"x":["2",{"format":"1","datatype":"integer"}]}}`,
	})))
	if want := `b: field "x": item "2"`; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("a column reading one whose items disagree: New = %v, want the column read reported first, containing %q", err, want)
	}
}

var jsonInteger = regexp.MustCompile(`^(0|-?[1-9][0-9]*)$`)

func checkEachRecordWritesItsColumnAsItsDatatype(t *testing.T, f *Generator, column string) {
	t.Helper()
	for i := 0; i < 200; i++ {
		r, err := f.FakeRecord("row")
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(r.JSON()), &m); err != nil {
			t.Errorf("%s: JSON() = %s is not JSON: %v", column, r.JSON(), err)
			break
		}
		c := r.Columns()[0]
		_, isBool := m["col"].(bool)
		_, isNumber := m["col"].(float64)
		_, int64Err := strconv.ParseInt(c.Value, 10, 64)
		if c.DataType == DataTypeBoolean && !isBool || c.DataType != DataTypeBoolean && !isNumber || c.DataType == DataTypeInteger && (!jsonInteger.MatchString(c.Value) || int64Err != nil) {
			t.Errorf("%s: column %+v written as %s, want its datatype", column, c, r.JSON())
			break
		}
	}
}

func TestDatatypeAcceptsAColumnThatAlwaysParses(t *testing.T) {
	cat := `[{"format":"{code}","code":"200"},{"format":"{code}","code":"404","reason":"Not Found"}]`
	for _, column := range []string{
		`{"format":"{int(1,99)}","datatype":"integer"}`,
		`{"format":"{int(-9,-1)}","datatype":"integer"}`,
		`{"format":"{seq()}","datatype":"integer"}`,
		`{"format":"{/cat.code}","datatype":"integer"}`,
		`{"format":"{a|b}","a":"1","b":"{int(5,9)}","datatype":"integer"}`,
		`{"format":"{float(-1.5,9.5,0)}","datatype":"integer"}`,
		`{"format":"{float(-1,1,0)}","datatype":"integer"}`,
		`{"format":"{calc(a * b)}","a":"{int(-9,-1)}","b":"{int(0,9)}","datatype":"integer"}`,
		`{"format":"{calc(x + 1)}","x":"{float(0,9,0)}","datatype":"integer"}`,
		`{"format":"{float(-1,1,2)}","datatype":"number"}`,
		`{"format":"{v}","v":["1","2.5","6.022e23"],"datatype":"number"}`,
		`{"format":"{v}","v":["-1e-400","0.5"],"datatype":"number"}`,
		`{"format":"{b}","b":["true","false"],"datatype":"boolean"}`,
		`{"format":"{calc(net * qty, 2)}","net":["19.99","5.00"],"qty":["3","7"],"datatype":"number"}`,
		`{"format":"{calc(a + b)}","a":"{int(1,9)}","b":"{int(-9,9)}","datatype":"integer"}`,
		`{"format":"{calc(x / (b - c), 2)}","x":"{int(1,9)}","b":"{int(10,20)}","c":"{int(1,5)}","datatype":"number"}`,
		`{"format":"{calc(x * x * x * x, 2)}","x":"{float(0,1,80)}","datatype":"number"}`,
		`{"format":"{calc(a / (b + 1), 2)}","a":"{int(1,9)}","b":"{digits(2)}","datatype":"number"}`,
		`{"format":"{n as k}{w where length 4 to k}","n":"{int(5,6)}","w":["true","false"],"datatype":"boolean"}`,
		`{"format":"{calc(a + 1)}","a":"{digits(2) where not '11'}","datatype":"integer"}`,
		`{"format":"{calc(a + 1)}","a":"{digits(2) where not '11' else 'none'}","datatype":"integer"}`,
		`{"format":"{calc(a + 1)}","a":{"format":"{v as t}{digits(2) where not t}","v":"11"},"datatype":"integer"}`,
		`{"format":"{calc(a / b, 0)}","a":"{int(1,9)}","b":"{int(1,9)}","datatype":"integer"}`,
		`{"format":"{calc(sub * 1.25, 2)}","sub":{"format":"{calc(a * b)}","a":"{int(1,9)}","b":"{float(0,5,2)}"},"datatype":"number"}`,
		`{"format":"{/src.code}","datatype":"integer"}`,
		`{"format":"{/src.n}","datatype":"number"}`,
	} {
		t.Run(column, func(t *testing.T) {
			row := `{"columns":{"col":` + column + `}}`
			src := `{"columns":{"code":["200","404"],"n":{"format":"{int(1,9)}","datatype":"integer"}}}`
			f, err := New(WithDataPath(writeData(t, map[string]string{"cat": cat, "row": row, "src": src})), WithSeed(1), onTestDay)
			if err != nil {
				t.Errorf("%s: New = %v, want it loaded", column, err)
				return
			}
			checkEachRecordWritesItsColumnAsItsDatatype(t, f, column)
		})
	}
}

func nullColumns(t *testing.T) *Generator {
	t.Helper()
	dir := writeData(t, map[string]string{
		"row": `{"format":"[{middle}]","gone":null,"middle":[null,"Ann"],"score":[null,{"format":"{int(1,9)}","datatype":"integer"}]}`,
	})
	return newGenerator(t, dir, WithSeed(1))
}

func TestANullColumnIsNullEveryDrawAndKeepsItsDatatype(t *testing.T) {
	eachRecordOf(t, nullColumns(t), "row", 100, func(r *Record) {
		gone, middle, score := r.Columns()[0], r.Columns()[1], r.Columns()[2]
		if !gone.Null || gone.Value != "" || gone.DataType != DataTypeString {
			t.Fatalf("gone = %+v, want a null string column every draw", gone)
		}
		if middle.Null == (middle.Value == "Ann") {
			t.Fatalf("middle = %+v, want null or Ann", middle)
		}
		if score.DataType != DataTypeInteger {
			t.Fatalf("score = %+v, want the integer its non-null item declares, null or not", score)
		}
	})
}

func TestNullableColumnDrawsNullAndAValue(t *testing.T) {
	drew := map[bool]bool{}
	eachRecordOf(t, nullColumns(t), "row", 100, func(r *Record) {
		drew[r.Columns()[1].Null] = true
	})
	if len(drew) != 2 {
		t.Errorf("middle drew only null=%v in 100 records, want both", drew)
	}
}

func TestNullRendersAsNoText(t *testing.T) {
	f := nullColumns(t)
	if v := fejktest.Fake(t, f, "row"); v != "[]" && v != "[Ann]" {
		t.Errorf("Fake(row) = %q, want a null to render as \"\"", v)
	}
	if v := fejktest.Fake(t, f, "row.gone"); v != "" {
		t.Errorf("Fake(row.gone) = %q, want \"\"", v)
	}
}

func TestListNamesANullColumn(t *testing.T) {
	f := nullColumns(t)
	if !slices.Contains(f.listed(t), "row.gone") {
		t.Errorf("List() = %v, want the null column row.gone, which Fake accepts", f.listed(t))
	}
}

func TestAReadOfAPathIntoAColumnIsNotThatColumn(t *testing.T) {
	for _, src := range []string{
		`{"format":"{w.x as p}{p}","w":{"format":"{int(1,9)}","datatype":"integer","x":"abc"},"c":"{p}"}`,
		`{"format":"{w as p}{p}","w":{"format":"{int(1,9)}","datatype":"integer","x":"abc"},"c":"{p.x}"}`,
	} {
		t.Run(src, func(t *testing.T) {
			f := newGenerator(t, writeData(t, map[string]string{"row": src}), WithSeed(1))
			r, err := f.FakeRecord("row")
			if err != nil {
				t.Fatal(err)
			}
			if c := columnsByName(r)["c"]; c.Name != "c" || c.DataType != DataTypeString || c.Value != "abc" {
				t.Errorf("%s: columns = %+v, want c the string abc", src, r.Columns())
			}
		})
	}
}

func TestAColumnItsOwnRecordReadsIsNamedByItsCategory(t *testing.T) {
	_, err := New(WithDataPath(writeData(t, map[string]string{
		"row": `{"format":"{place as p}","place":[{"format":"{int(1,9)}","datatype":"integer"},"x"],"a":"{p}"}`,
	})), WithSeed(1), onTestDay)
	if err == nil || !strings.Contains(err.Error(), `row: field "place"`) {
		t.Errorf("New = %v, want the disagreeing column named under its category", err)
	}
}

func TestASignedZeroIsZero(t *testing.T) {
	f := newGenerator(t, writeData(t, map[string]string{"row": `{"columns":{"i":{"format":"-0","datatype":"integer"},"n":{"format":"-0.00","datatype":"number"}}}`}))
	r, err := f.FakeRecord("row")
	if err != nil {
		t.Fatal(err)
	}
	if c := r.Columns(); c[0].Value != "-0" || c[1].Value != "-0.00" {
		t.Errorf("columns = %+v, want each written as its format", c)
	}
}

func TestADeclaredDatatypeOverAColumnRead(t *testing.T) {
	f := newGenerator(t, writeData(t, map[string]string{
		"src": `{"columns":{"score":[null,{"format":"{int(1,9)}","datatype":"integer"}]}}`,
		"row": `{"columns":{"same":{"format":"{/src.score}","datatype":"integer"},"text":{"format":"{/src.score}","datatype":"string"}}}`,
	}), WithSeed(1), onTestDay)
	empty := 0
	eachRecordOf(t, f, "row", 50, func(r *Record) {
		same, text := r.Columns()[0], r.Columns()[1]
		if same.DataType != DataTypeInteger || text.DataType != DataTypeString || text.Null {
			t.Fatalf("columns = %+v, want an integer column restated and a string column never null", r.Columns())
		}
		if text.Value == "" {
			empty++
		}
	})
	if empty == 0 {
		t.Error(`50 records never read a null as "", want the string column to render one so`)
	}
}

func TestATypedColumnBoundToAUniqueDrawOrAWhereClauseThatMayFallBackFailsToLoad(t *testing.T) {
	f := newGenerator(t, writeData(t, map[string]string{"x": `["x"]`}))
	ints := `"n":{"format":"{d}","d":["1","2","3"],"datatype":"integer"}`
	for src, want := range map[string][]string{
		`{"format":"{n unique 2 joined ',' as q}",` + ints + `}`: {
			`field "n": the column is an integer, but the format binds it as {n unique 2 joined ',' as q}, which writes its members rather than one value; drop "datatype", or bind the whole field without "unique"`,
		},
		`{"format":"{t as u}{n where not u else 'none' as q}","t":["1","2"],` + ints + `}`: {
			`field "n": the column is an integer, but the format binds it as {n where not u else 'none' as q}, which may write its else text or an empty value; drop "datatype", or bind the whole field without "where"`,
		},
		`{"format":"{t as u}{n where not u as q}","t":["1","2"],` + ints + `}`: {
			`{n where not u as q}, which may write its else text or an empty value`,
		},
		`{"format":"{n unique 2 joined ',' as q}{b unique 2 joined ',' as p}",` + ints + `,"b":{"format":"{v}","v":["true","false"],"datatype":"boolean"}}`: {
			`field "b": the column is a boolean, but the format binds it as {b unique 2 joined ',' as p}`,
			`field "n": the column is an integer, but the format binds it as {n unique 2 joined ',' as q}`,
		},
	} {
		t.Run(src, func(t *testing.T) {
			_, _, err := f.NewRecordTemplate(src)
			for _, w := range want {
				if err == nil || !strings.Contains(err.Error(), w) {
					t.Errorf("NewRecordTemplate = %v, want an error containing %q", err, w)
				}
			}
		})
	}
}

func TestATypedColumnOfSeveralItemsBoundToAUniqueDrawNamesAFixThatLoads(t *testing.T) {
	f := newGenerator(t, writeData(t, map[string]string{"num": `{"columns":{"n":{"format":"{d}","d":["1","2","3"],"datatype":"integer"}}}`}))
	for src, c := range map[string]struct{ want, fixed string }{
		`{"format":"{m unique 2 joined ',' as q}","m":[{"format":"5","datatype":"integer"},"{/num.n}"]}`: {
			want:  `field "m": the column is an integer, but the format binds it as {m unique 2 joined ',' as q}, which writes its members rather than one value; drop "datatype" from "5" and write "{/num.n}" as {"format":"{/num.n}","datatype":"string"}, or bind the whole field without "unique"`,
			fixed: `{"format":"{m unique 2 joined ',' as q}","m":[{"format":"5"},{"format":"{/num.n}","datatype":"string"}]}`,
		},
		`{"format":"{t as u}{m where not u else 'none' as q}","t":["1","2"],"m":[{"format":"{/num.n}","datatype":"integer"},[{"format":"7","datatype":"integer"},{"format":"{/num.n}","weight":2}]]}`: {
			want:  `field "m": the column is an integer, but the format binds it as {m where not u else 'none' as q}, which may write its else text or an empty value; give "{/num.n}" "datatype": "string" and drop "datatype" from "7", or bind the whole field without "where"`,
			fixed: `{"format":"{t as u}{m where not u else 'none' as q}","t":["1","2"],"m":[{"format":"{/num.n}","datatype":"string"},[{"format":"7"},{"format":"{/num.n}","weight":2,"datatype":"string"}]]}`,
		},
	} {
		t.Run(src, func(t *testing.T) {
			if _, _, err := f.NewRecordTemplate(src); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("NewRecordTemplate = %v, want an error containing %q", err, c.want)
			}
			if _, _, err := f.NewRecordTemplate(c.fixed); err != nil {
				t.Errorf("NewRecordTemplate(%s) = %v, want the template rewritten as the error says to load", c.fixed, err)
			}
		})
	}
}

func TestATypedColumnBoundWholeToTextItsFieldRendersLoads(t *testing.T) {
	f := newGenerator(t, writeData(t, map[string]string{"x": `["x"]`}))
	ints := `"n":{"format":"{d}","d":["1","2","3"],"datatype":"integer"}`
	for _, src := range []string{
		`{"format":"{n as q}",` + ints + `}`,
		`{"format":"{n where not '1' as q}",` + ints + `}`,
		`{"format":"{n unique 2 joined ',' as q}","n":["1","2","3"]}`,
	} {
		t.Run(src, func(t *testing.T) {
			if _, _, err := f.NewRecordTemplate(src); err != nil {
				t.Errorf("NewRecordTemplate = %v, want it loaded", err)
			}
		})
	}
}

func TestAColumnThatTakesItsDatatypeFromAReadAndIsBoundToAUniqueDrawNamesTheTextSpelling(t *testing.T) {
	f := newGenerator(t, writeData(t, map[string]string{"num": `{"columns":{"n":{"format":"{d}","d":["1","2","3"],"datatype":"integer"}}}`}))
	want := `field "m": the column is an integer, but the format binds it as {m unique 2 joined ',' as q}, which writes its members rather than one value; write "{/num.n}" as {"format":"{/num.n}","datatype":"string"}, or bind the whole field without "unique"`
	if _, _, err := f.NewRecordTemplate(`{"format":"{m unique 2 joined ',' as q}","m":"{/num.n}"}`); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("NewRecordTemplate = %v, want an error containing %q", err, want)
	}
}
