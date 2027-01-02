package fejkdata

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"github.com/larvit/fejkdata/internal/engine/load"
	"github.com/larvit/fejkdata/internal/engine/tree"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/grammar"
)

// writeFiles writes a data directory from a map of relative file name, extension
// included, to content.
func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// geo is three linked tables: region <- municipality <- locality.
func geo() map[string]string {
	return map[string]string{
		"region.json":       `{"format":"{name}","rows":"region.tsv","key":"code","name":"name","weight":"population"}`,
		"region.tsv":        "code\tname\tpopulation\ttimezone\n01\tStockholms län\t2400000\tEurope/Stockholm\n12\tSkåne län\t1400000\tEurope/Stockholm\n14\tVästra Götalands län\t1750000\tEurope/Stockholm\n",
		"municipality.json": `{"format":"{name}","rows":"municipality.tsv","key":"code","name":"name","parent":"region","weight":"population"}`,
		"municipality.tsv":  "code\tname\tregion\tpopulation\n0180\tStockholm\t01\t980000\n0184\tSolna\t01\t85000\n1280\tMalmö\t12\t360000\n1281\tLund\t12\t130000\n1480\tGöteborg\t14\t590000\n",
		"locality.json":     `{"format":"{name}","rows":"locality.tsv","key":"code","name":"name","parent":"municipality"}`,
		"locality.tsv":      "code\tname\tmunicipality\nL1\tStockholm\t0180\nL2\tSolna\t0184\nL3\tMalmö\t1280\nL4\tLund\t1281\nL5\tGöteborg\t1480\nL6\tHisingen\t1480\nL7\tSandby\t1281\nL8\tSandby\t0184\n",
	}
}

var (
	municipalityOf = map[string]string{"L1": "0180", "L2": "0184", "L3": "1280", "L4": "1281", "L5": "1480", "L6": "1480", "L7": "1281", "L8": "0184"}
	regionOf       = map[string]string{"0180": "01", "0184": "01", "1280": "12", "1281": "12", "1480": "14"}
)

func siblings() map[string]string {
	return with(geo(), map[string]string{
		"postal-code.json": `{"format":"{code}","rows":"postal-code.tsv","key":"code","parent":"locality"}`,
		"postal-code.tsv":  "code\tlocality\n111 20\tL1\n111 21\tL1\n171 41\tL2\n211 20\tL3\n221 00\tL4\n223 50\tL4\n411 01\tL5\n417 05\tL6\n247 45\tL7\n170 71\tL8\n",
		"street.json":      `{"format":"{name}","rows":"street.tsv","parent":"locality","weight":"segments"}`,
		"street.tsv":       "name\tlocality\tsegments\nDrottninggatan\tL1\t30\nSveavägen\tL1\t12\nRåsundavägen\tL2\t8\nStorgatan\tL3\t20\nStora Södergatan\tL4\t9\nKlostergatan\tL4\t4\nAvenyn\tL5\t15\nHisingsgatan\tL6\t3\nSandbyvägen\tL7\t2\nSandbyvägen\tL8\t2\n",
	})
}

var (
	localityOfCode   = map[string]string{"111 20": "L1", "111 21": "L1", "171 41": "L2", "211 20": "L3", "221 00": "L4", "223 50": "L4", "411 01": "L5", "417 05": "L6", "247 45": "L7", "170 71": "L8"}
	localityOfStreet = map[string][]string{"Drottninggatan": {"L1"}, "Sveavägen": {"L1"}, "Råsundavägen": {"L2"}, "Storgatan": {"L3"}, "Stora Södergatan": {"L4"}, "Klostergatan": {"L4"}, "Avenyn": {"L5"}, "Hisingsgatan": {"L6"}, "Sandbyvägen": {"L7", "L8"}}
)

func with(files map[string]string, more map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range files {
		out[k] = v
	}
	for k, v := range more {
		out[k] = v
	}
	return out
}

var geoRegionNames = map[string]bool{"Stockholms län": true, "Skåne län": true, "Västra Götalands län": true}

func TestTableRendersARowsFormatAndColumns(t *testing.T) {
	f := newGenerator(t, writeFiles(t, geo()), WithSeed(1))
	fejktest.EachDraw(50, func() string { return fejktest.Fake(t, f, "region") }, func(v string) {
		if !geoRegionNames[v] {
			t.Fatalf("region = %q, want a row's format", v)
		}
		if v := fejktest.Fake(t, f, "region.timezone"); v != "Europe/Stockholm" {
			t.Fatalf("region.timezone = %q", v)
		}
		if v := fejktest.Fake(t, f, "region.code"); v != "01" && v != "12" && v != "14" {
			t.Fatalf("region.code = %q", v)
		}
	})
}

func TestTableListsItsColumnsAndLinkedTables(t *testing.T) {
	f := newGenerator(t, writeFiles(t, geo()), WithSeed(1))
	want := []string{
		"locality", "locality.code", "locality.municipality", "locality.name",
		"municipality", "municipality.code", "municipality.locality", "municipality.locality.code", "municipality.locality.municipality", "municipality.locality.name", "municipality.name", "municipality.population", "municipality.region",
		"region", "region.code", "region.municipality", "region.municipality.code", "region.municipality.locality", "region.municipality.locality.code", "region.municipality.locality.municipality", "region.municipality.locality.name", "region.municipality.name", "region.municipality.population", "region.municipality.region", "region.name", "region.population", "region.timezone",
	}
	if got := f.listed(t); !reflect.DeepEqual(got, want) {
		t.Fatalf("List() = %v\nwant %v", got, want)
	}
}

func TestTableRecordHoldsOneRowsCellsAsStrings(t *testing.T) {
	f := newGenerator(t, writeFiles(t, geo()), WithSeed(1))
	r, err := f.FakeRecord("region")
	if err != nil {
		t.Fatal(err)
	}
	if r.CSVHeader() != "code,name,population,timezone" {
		t.Fatalf("CSVHeader = %q", r.CSVHeader())
	}
	line := strings.Split(r.CSVLine(), ",")
	if len(line) != 4 || !geoRegionNames[line[1]] || line[3] != "Europe/Stockholm" {
		t.Fatalf("CSVLine = %q, want one row's cells", r.CSVLine())
	}
	columns := r.Columns()
	if i := slices.IndexFunc(columns, func(c Column) bool { return c.DataType != DataTypeString || c.Null }); i >= 0 {
		c := columns[i]
		t.Fatalf("column %q is %s null=%v, want a string", c.Name, c.DataType, c.Null)
	}
}

func TestTableFormatCalculatesFromAColumn(t *testing.T) {
	calc := newGenerator(t, writeFiles(t, map[string]string{
		"r.json": `{"format":"{name} {calc(population * 2)}","rows":"r.tsv","key":"code"}`,
		"r.tsv":  "code\tname\tpopulation\n01\tA\t10\n02\tB\t4\n",
		"w.json": `"{/r}"`,
	}))
	fejktest.EachDraw(20, func() string { return fejktest.Fake(t, calc, "r") }, func(got string) {
		if got != "A 20" && got != "B 8" {
			t.Fatalf("r = %q, want a row doubling its population", got)
		}
		if got := fejktest.Fake(t, calc, "r[01]"); got != "A 20" {
			t.Fatalf("r[01] = %q, want A 20", got)
		}
		if got := fejktest.Fake(t, calc, "w"); got != "A 20" && got != "B 8" {
			t.Fatalf("w = %q, want a row doubling its population", got)
		}
	})
}

func TestTableWeightSkewsTheDraw(t *testing.T) {
	f := newGenerator(t, writeFiles(t, geo()), WithSeed(3))
	t.Run("across the table", func(t *testing.T) {
		count := fejktest.TallyDraws(3000, func() string { return fejktest.Fake(t, f, "region.code") })
		if count["01"] < 1200 || count["12"] > 900 {
			t.Fatalf("region draws %v, want weighted by population (01 ≈ 43%%, 12 ≈ 25%%)", count)
		}
	})
	t.Run("inside a selected parent row", func(t *testing.T) {
		count := fejktest.TallyDraws(3000, func() string { return fejktest.Fake(t, f, "region[01].municipality.code") })
		if count["0180"] < 2500 || count["0184"] == 0 || len(count) != 2 {
			t.Fatalf("municipality draws inside 01 %v, want Stockholm ≈ 92%% and Solna the rest", count)
		}
	})
}

func generatorOfPlaceCells(t *testing.T) *Generator {
	t.Helper()
	dir := writeFiles(t, map[string]string{
		"w.json":     `"x"`,
		"place.json": `{"format":"{zip} {name}","rows":"place.tsv","key":"name"}`,
		"place.tsv":  "name\tzip\ttag\nStockholm\t1{digits(2)} {digits(2)}\t{/w}\nTranås\t573 {digits(2)}\tplain\n",
	})
	return newGenerator(t, dir, WithSeed(1))
}

func TestATableCellExpandsItsTokens(t *testing.T) {
	f := generatorOfPlaceCells(t)
	zip := regexp.MustCompile(`^(1\d\d \d\d Stockholm|573 \d\d Tranås)$`)
	fejktest.EachDraw(50, func() string { return fejktest.Fake(t, f, "place") }, func(v string) {
		if !zip.MatchString(v) {
			t.Fatalf("place = %q, want the cell's tokens expanded", v)
		}
	})
}

func TestATableCellRendersItsReference(t *testing.T) {
	f := generatorOfPlaceCells(t)
	if v := fejktest.Fake(t, f, "place[Stockholm].tag"); v != "x" {
		t.Fatalf("place[Stockholm].tag = %q, want the reference rendered", v)
	}
}

func TestATableCellReadingAColumnIsRefused(t *testing.T) {
	bad := writeFiles(t, map[string]string{
		"place.json": `{"format":"{name}","rows":"place.tsv"}`,
		"place.tsv":  "name\tzip\nA\t{name}\nB\t2\n",
	})
	if _, err := New(WithSeed(1), onTestDay, WithDataPath(bad)); err == nil || !strings.Contains(err.Error(), "place.tsv") || !strings.Contains(err.Error(), `no field "name"`) {
		t.Fatalf("New = %v, want a cell reading a column refused, naming the file", err)
	}
}

func generatorOfGeoAndCities(t *testing.T) *Generator {
	t.Helper()
	files := with(geo(), map[string]string{
		"city.json": `{"format":"{name}","rows":"city.tsv","key":"code","name":"name"}`,
		"city.tsv":  "code\tname\nSTL\tSt. Louis\nSPI\tSpringfield\n",
	})
	return newGenerator(t, writeFiles(t, files), WithSeed(1))
}

func TestTableSelectsARowByKeyOrName(t *testing.T) {
	f := generatorOfGeoAndCities(t)
	for path, want := range map[string]string{
		"region[12]":                               "Skåne län",
		"region[Skåne län].code":                   "12",
		"municipality[1281].locality[Sandby]":      "Sandby",
		"municipality[1281].locality[Sandby].code": "L7",
		"municipality[0184].locality[Sandby].code": "L8",
		"city[St. Louis].code":                     "STL",
	} {
		t.Run(path, func(t *testing.T) {
			if got := fejktest.Fake(t, f, path); got != want {
				t.Errorf("Fake(%q) = %q, want %q", path, got, want)
			}
		})
	}
}

func TestTableRefusesASelectorThatSelectsNoRowOfItsOwn(t *testing.T) {
	f := generatorOfGeoAndCities(t)
	for path, want := range map[string]string{
		"region[99]":                    `"99"`,
		"locality[Sandby]":              "L7, L8",
		"region[12].code[1]":            "not a table",
		"region[]":                      "empty",
		"region[12":                     "]",
		"region[12].municipality[1480]": "not inside",
	} {
		t.Run(path, func(t *testing.T) {
			if _, err := f.Fake(path); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("Fake(%q) = %v, want an error mentioning %s", path, err, want)
			}
		})
	}
}

func TestTableReadsALinkColumnAsItsCell(t *testing.T) {
	f := generatorOfGeoAndCities(t)
	if v := fejktest.Fake(t, f, "municipality[0180].region"); v != "01" {
		t.Fatalf("municipality[0180].region = %q, want the link column's cell", v)
	}
}

func TestTableWithoutAKeyRefusesASelector(t *testing.T) {
	noKey := writeFiles(t, map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv"}`, "t.tsv": "a\nx\ny\n"})
	if _, err := newGenerator(t, noKey).Fake("t[x]"); err == nil || !strings.Contains(err.Error(), "no key") {
		t.Fatalf("Fake(t[x]) = %v, want no column to select by", err)
	}
}

func TestTableDescendsToALinkedTable(t *testing.T) {
	f := newGenerator(t, writeFiles(t, geo()), WithSeed(2))
	fejktest.EachDraw(200, func() string { return fejktest.Fake(t, f, "region[12].municipality.code") }, func(m string) {
		if regionOf[m] != "12" {
			t.Fatalf("region[12].municipality.code = %q, outside 12", m)
		}
		if l := fejktest.Fake(t, f, "region[12].locality.code"); regionOf[municipalityOf[l]] != "12" {
			t.Fatalf("region[12].locality.code = %q, outside 12", l)
		}
		if l := fejktest.Fake(t, f, "municipality[1480].locality"); l != "Göteborg" && l != "Hisingen" {
			t.Fatalf("municipality[1480].locality = %q", l)
		}
		if l := fejktest.Fake(t, f, "region.municipality.locality.name"); l == "" {
			t.Fatal("region.municipality.locality.name rendered empty")
		}
	})
}

func TestTableRecordDescendsToALinkedTable(t *testing.T) {
	f := newGenerator(t, writeFiles(t, geo()), WithSeed(2))
	r, err := f.FakeRecord("region[14].municipality")
	if err != nil {
		t.Fatal(err)
	}
	if line := r.CSVLine(); line != "1480,Göteborg,14,590000" {
		t.Fatalf("record inside region 14 = %q", line)
	}
}

func generatorOfStepUpTemplates(t *testing.T) *Generator {
	t.Helper()
	files := with(geo(), map[string]string{
		"named.json":          `"{/locality as l}{l.code}|{l..municipality.code}|{l..municipality..region.code}"`,
		"named-down.json":     `"{/locality as l}{l.code}|{l..municipality.locality.code}"`,
		"named-twice.json":    `"{/locality as l}{l..municipality.locality.code}|{l..municipality.locality.name}"`,
		"record.json":         `{"columns":{"l":"{/locality as x}{x.code}","m":"{x..municipality.code}"}}`,
		"named-two-down.json": `"{/locality[L4] as l}{l..municipality..region.municipality.code}|{l..municipality..region.municipality.locality.code}"`,
	})
	return newGenerator(t, writeFiles(t, files), WithSeed(4))
}

func TestTableStepsUpToTheRowItLinksTo(t *testing.T) {
	f := generatorOfStepUpTemplates(t)
	for path, want := range map[string]string{
		"locality[L4]..municipality.name":                               "Lund",
		"locality[L4]..municipality":                                    "Lund",
		"locality[L4]..municipality..region.name":                       "Skåne län",
		"municipality[1281]..region.code":                               "12",
		"region[12].municipality[1281].locality[L4]..municipality.code": "1281",
		"locality[L4].municipality":                                     "1281",
	} {
		t.Run(path, func(t *testing.T) {
			if got := fejktest.Fake(t, f, path); got != want {
				t.Errorf("Fake(%q) = %q, want %q", path, got, want)
			}
		})
	}
}

func TestATemplateStepsUpToTheRowATableLinksTo(t *testing.T) {
	f := generatorOfStepUpTemplates(t)
	if got := fejktest.FakeTemplate(t, f, "{/locality[L4]..municipality.name}"); got != "Lund" {
		t.Errorf("{/locality[L4]..municipality.name} = %q, want Lund", got)
	}
}

func TestTableStepUpAndDownDrawsAreSeeded(t *testing.T) {
	f := generatorOfStepUpTemplates(t)
	var got []string
	for i := 0; i < 4; i++ {
		for _, path := range []string{"named", "locality[L4]..municipality.locality.code", "locality[L4]..municipality..region.municipality.code", "named-down", "named-two-down", "named-twice", "locality..municipality..region.municipality.locality.name"} {
			got = append(got, fejktest.Fake(t, f, path))
		}
	}
	want := "L5|1480|14 L4 1280 L4|L7 1280|L3 L2|Solna Hisingen L7|1281|12 L7 1281 L2|L2 1280|L3 L2|Solna Malmö L5|1480|14 L7 1280 L8|L2 1280|L3 L6|Hisingen Hisingen L6|1480|14 L4 1280 L2|L8 1280|L3 L7|Sandby Hisingen"
	if drawn := strings.Join(got, " "); drawn != want {
		t.Errorf("seed 4 drew\n%s\nwant\n%s", drawn, want)
	}
}

type stepUpDraws struct {
	named, down, twoUpDown, namedDown, namedTwoDown, namedTwice string
	downRecord, record                                          []Column
}

func eachRoundOfStepUpDraws(t *testing.T, check func(d stepUpDraws)) {
	t.Helper()
	f := generatorOfStepUpTemplates(t)
	for i := 0; i < 200; i++ {
		var d stepUpDraws
		d.named = fejktest.Fake(t, f, "named")
		d.down = fejktest.Fake(t, f, "locality[L4]..municipality.locality.code")
		d.twoUpDown = fejktest.Fake(t, f, "locality[L4]..municipality..region.municipality.code")
		d.namedDown = fejktest.Fake(t, f, "named-down")
		d.namedTwoDown = fejktest.Fake(t, f, "named-two-down")
		d.namedTwice = fejktest.Fake(t, f, "named-twice")
		d.downRecord = recordDraw(t, f, "locality[L4]..municipality.locality")().Columns()
		d.record = recordDraw(t, f, "record")().Columns()
		check(d)
	}
}

func TestANameStepsUpToItsOwnRowsParentAndGrandparent(t *testing.T) {
	eachRoundOfStepUpDraws(t, func(d stepUpDraws) {
		if parts := strings.Split(d.named, "|"); municipalityOf[parts[0]] != parts[1] || regionOf[parts[1]] != parts[2] {
			t.Fatalf("named = %v, want the locality's own municipality and region", parts)
		}
	})
}

func TestAStepDownAfterAStepUpDrawsInsideTheParentRow(t *testing.T) {
	eachRoundOfStepUpDraws(t, func(d stepUpDraws) {
		if l := d.down; l != "L4" && l != "L7" {
			t.Fatalf("locality[L4]..municipality.locality.code = %q, outside Lund", l)
		}
	})
}

func TestAStepDownAfterTwoStepsUpDrawsInsideTheGrandparentRow(t *testing.T) {
	eachRoundOfStepUpDraws(t, func(d stepUpDraws) {
		if m := d.twoUpDown; regionOf[m] != "12" {
			t.Fatalf("locality[L4]..municipality..region.municipality.code = %q, outside 12", m)
		}
	})
}

func TestAStepDownAfterANamesStepUpDrawsInsideTheParentRowOfTheNamesPick(t *testing.T) {
	eachRoundOfStepUpDraws(t, func(d stepUpDraws) {
		if parts := strings.Split(d.namedDown, "|"); municipalityOf[parts[0]] != municipalityOf[parts[1]] {
			t.Fatalf("named-down = %v, want a locality of the first one's municipality", parts)
		}
	})
}

func TestAFurtherStepDownUnderANameDrawsInsideTheRowTheFirstReadDrew(t *testing.T) {
	eachRoundOfStepUpDraws(t, func(d stepUpDraws) {
		if parts := strings.Split(d.namedTwoDown, "|"); municipalityOf[parts[1]] != parts[0] {
			t.Fatalf("named-two-down = %v, want a locality inside the municipality the first read drew", parts)
		}
	})
}

// TestARowReadWholeAfterANamesStepUpIsTheRowItsCellReads selects L4 for the name, in Lund beside L7,
// so a whole read that printed the name's own row would print L4 each time.
func TestARowReadWholeAfterANamesStepUpIsTheRowItsCellReads(t *testing.T) {
	f := newGenerator(t, writeFiles(t, with(geo(), map[string]string{
		"spot.json": `{"format":"{code} {code}","rows":"spot.tsv","key":"code","parent":"municipality"}`,
		"spot.tsv":  "code\tmunicipality\nS1\t1281\nS2\t1281\nS3\t1280\nS4\t1480\nS5\t0180\nS6\t0184\n",
		"kin.json":  `{"format":"{code} {code}","rows":"locality.tsv","key":"code","parent":"municipality"}`,
	})), WithSeed(4))
	for name, c := range map[string]struct {
		template string
		want     []string
	}{
		"the row, then its cell":                      {"{/locality[L4] as l}{l..municipality.spot}|{l..municipality.spot.code}", []string{"S1 S1|S1", "S2 S2|S2"}},
		"the cell, then its row":                      {"{/locality[L4] as l}{l..municipality.spot.code}|{l..municipality.spot}", []string{"S1|S1 S1", "S2|S2 S2"}},
		"a row of the name's table, then its cell":    {"{/kin[L4] as l}{l..municipality.kin}|{l..municipality.kin.code}", []string{"L4 L4|L4", "L7 L7|L7"}},
		"a cell of the name's table, then its row":    {"{/kin[L4] as l}{l..municipality.kin.code}|{l..municipality.kin}", []string{"L4|L4 L4", "L7|L7 L7"}},
		"the name's own row stays beside the new one": {"{/kin[L4] as l}{l..municipality.kin}|{l.code}|{l}", []string{"L4 L4|L4|L4 L4", "L7 L7|L4|L4 L4"}},
	} {
		t.Run(name, func(t *testing.T) {
			var got []string
			for range 100 {
				got = append(got, fejktest.FakeTemplate(t, f, c.template))
			}
			slices.Sort(got)
			if got = slices.Compact(got); !slices.Equal(got, c.want) {
				t.Errorf("%s printed %q, want %q", c.template, got, c.want)
			}
		})
	}
}

func TestTwoReadsOfOneStepDownUnderANameReadOneRow(t *testing.T) {
	names := map[string]string{"L1": "Stockholm", "L2": "Solna", "L3": "Malmö", "L4": "Lund", "L5": "Göteborg", "L6": "Hisingen", "L7": "Sandby", "L8": "Sandby"}
	eachRoundOfStepUpDraws(t, func(d stepUpDraws) {
		if parts := strings.Split(d.namedTwice, "|"); names[parts[0]] != parts[1] {
			t.Fatalf("named-twice = %v, want both reads of one step down under a name to read one locality", parts)
		}
	})
}

func TestARecordOfAStepDownAfterAStepUpDrawsInsideTheParentRow(t *testing.T) {
	eachRoundOfStepUpDraws(t, func(d stepUpDraws) {
		if c := d.downRecord; c[0].Value != "L4" && c[0].Value != "L7" {
			t.Fatalf("record locality[L4]..municipality.locality = %v, outside Lund", c)
		}
	})
}

func TestARecordColumnStepsUpFromTheNameAnotherColumnBinds(t *testing.T) {
	eachRoundOfStepUpDraws(t, func(d stepUpDraws) {
		if c := d.record; municipalityOf[c[0].Value] != c[1].Value {
			t.Fatalf("record = %v, want the locality's own municipality", c)
		}
	})
}

func TestAStepDownAfterAStepUpDrawsAfresh(t *testing.T) {
	afresh := map[string]bool{}
	eachRoundOfStepUpDraws(t, func(d stepUpDraws) {
		afresh[d.down] = true
		afresh["record "+d.downRecord[0].Value] = true
	})
	if !afresh["L4"] || !afresh["L7"] || !afresh["record L4"] || !afresh["record L7"] {
		t.Fatalf("locality[L4]..municipality.locality.code drew only %v in 200 renders, want a locality of Lund drawn afresh", afresh)
	}
}

func TestAStructTagStepsUpToTheRowATableLinksTo(t *testing.T) {
	f := generatorOfStepUpTemplates(t)
	var tagged struct {
		M string `fake:"locality[L4]..municipality.name"`
	}
	if err := f.FakeStruct(&tagged); err != nil || tagged.M != "Lund" {
		t.Errorf("a struct tag stepping up = %q, %v; want Lund", tagged.M, err)
	}
}

func TestListAdvertisesNoStepUp(t *testing.T) {
	paths := generatorOfStepUpTemplates(t).listed(t)
	if i := slices.IndexFunc(paths, func(p string) bool { return strings.Contains(p, "..") }); i >= 0 {
		t.Fatalf("List() advertises %q; it lists direct descents only", paths[i])
	}
}

func TestTableStepUpRefusals(t *testing.T) {
	for path, want := range map[string]string{
		"locality[L4]..region.name":        "..municipality",
		"region[12]..municipality.name":    "no parent",
		"locality[L4]..":                   "..municipality",
		"locality[L4]..municipality[0180]": "municipality[0180]",
		"locality[L4]..region":             "..municipality..region",
		"locality[L4]...municipality":      "empty segment",
		"locality[L4]..municipality.":      "empty segment",
		"locality[L4].municipality.name":   "..municipality.name",
		"locality[L4].name..municipality":  "column",
		"locality.region.code":             `no column or linked table "region" in locality`,
		"x..y":                             "only from a table's row",
	} {
		t.Run(path, func(t *testing.T) {
			f := newGenerator(t, writeFiles(t, with(geo(), map[string]string{"x.json": `{"format":"{y}","y":"a"}`})))
			if _, err := f.Fake(path); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("Fake(%q) = %v, want an error mentioning %s", path, err, want)
			}
			_, err := New(WithSeed(1), onTestDay, WithDataPath(writeFiles(t, with(geo(), map[string]string{
				"x.json": `{"format":"{y}","y":"a"}`,
				"t.json": strconv.Quote("{/" + path + "}"),
			}))))
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("{/%s}: New = %v, want an error mentioning %s", path, err, want)
			}
		})
	}
}

func TestAStepUpFromAFieldIsRefused(t *testing.T) {
	if _, err := New(WithSeed(1), onTestDay, WithDataPath(writeFiles(t, map[string]string{"s.json": `{"format":"{a..b}","a":{"format":"{b}","b":"x"}}`}))); err == nil || !strings.Contains(err.Error(), "only from a table's row") {
		t.Errorf("{a..b} on a field: New = %v, want an error mentioning only from a table's row", err)
	}
}

func localityMunicipalityAndRegionAmong(codes []string) (l, m, r string) {
	for _, p := range codes {
		switch {
		case strings.HasPrefix(p, "L"):
			l = p
		case len(p) == 4:
			m = p
		default:
			r = p
		}
	}
	if m == "" {
		m = municipalityOf[l]
	}
	return l, m, r
}

func drawsOneConsistentLocalityMunicipalityAndRegion(t *testing.T, name string, draw func() string) {
	t.Helper()
	seen := map[string]bool{}
	fejktest.EachDraw(300, draw, func(got string) {
		parts := strings.Split(got, "|")
		l, m, r := localityMunicipalityAndRegionAmong(parts)
		if municipalityOf[l] != m || regionOf[m] != r {
			t.Fatalf("%s: %v is not one consistent draw", name, parts)
		}
		seen[l] = true
	})
	if len(seen) < 4 {
		t.Fatalf("%s: only %v drawn in 300 renders", name, seen)
	}
}

func TestLinkedTablesDrawConsistently(t *testing.T) {
	for name, addr := range map[string]string{
		"leaf first":        `{"format":"{l}|{m}|{r}","l":"{/locality as x}{x.code}","m":"{x..municipality.code}","r":"{x..municipality..region.code}"}`,
		"root first":        `{"format":"{r}|{m}|{l}","r":"{/region as x}{x.code}","m":"{x.municipality.code}","l":"{x.municipality.locality.code}"}`,
		"skipping one":      `{"format":"{r}|{l}","r":"{/region as x}{x.code}","l":"{x.locality.code}"}`,
		"a skip read first": `{"format":"{l}|{m}|{r}","l":"{/region as x}{x.locality.code}","m":"{x.municipality.code}","r":"{x.code}"}`,
		"nested":            `{"format":"{a}|{l}","a":{"format":"{r}|{m}","r":"{x..municipality..region.code}","m":"{x..municipality.code}"},"l":"{/locality as x}{x.code}"}`,
	} {
		t.Run(name, func(t *testing.T) {
			f := newGenerator(t, writeFiles(t, with(geo(), map[string]string{"addr.json": addr})), WithSeed(5))
			drawsOneConsistentLocalityMunicipalityAndRegion(t, name, func() string { return fejktest.Fake(t, f, "addr") })
		})
	}
}

func TestLinkedTablesDrawConsistentlyInARecord(t *testing.T) {
	addr := `{"columns":{"l":"{/locality as x}{x.code}","m":"{x..municipality.code}","r":"{x..municipality..region.code}"}}`
	f := newGenerator(t, writeFiles(t, with(geo(), map[string]string{"addr.json": addr})), WithSeed(5))
	drawsOneConsistentLocalityMunicipalityAndRegion(t, "a record", func() string {
		r, err := f.FakeRecord("addr")
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(columnValues(r), "|")
	})
}

func aPartDiffersFromTheFirst(parts []string) bool {
	differ := false
	for _, p := range parts[1:] {
		differ = differ || p != parts[0]
	}
	return differ
}

func TestLinkedTablesDrawApartAcrossReadsAndRepeats(t *testing.T) {
	files := with(geo(), map[string]string{
		"groups.json": `"{/locality.code}|{/region.locality.code}"`,
		"many.json":   `{"format":"{x}","x":{"format":"{/locality.code}","repeat":8,"separator":"|"}}`,
	})
	f := newGenerator(t, writeFiles(t, files), WithSeed(9))
	for _, path := range []string{"groups", "many"} {
		t.Run(path, func(t *testing.T) {
			differ := false
			fejktest.EachDraw(100, func() string { return fejktest.Fake(t, f, path) }, func(got string) {
				differ = differ || aPartDiffersFromTheFirst(strings.Split(got, "|"))
			})
			if !differ {
				t.Fatalf("%s: every draw agreed in 100 renders, want reads and repeat iterations drawn apart", path)
			}
		})
	}
}

func generatorOfSiblingTablesAndAnAddress(t *testing.T) *Generator {
	t.Helper()
	files := with(siblings(), map[string]string{
		"addr.json": `{"format":"{s}|{p}|{l}","s":"{/locality as x}{x.street.name}","p":"{x.postal-code.code}","l":"{x.code}"}`,
	})
	return newGenerator(t, writeFiles(t, files), WithSeed(3))
}

func TestSiblingTablesDrawInsideOneAncestor(t *testing.T) {
	f := generatorOfSiblingTablesAndAnAddress(t)
	seen := map[string]bool{}
	fejktest.EachDraw(300, func() string { return fejktest.Fake(t, f, "addr") }, func(got string) {
		parts := strings.Split(got, "|")
		if s, p, l := parts[0], parts[1], parts[2]; !slices.Contains(localityOfStreet[s], l) || localityOfCode[p] != l {
			t.Fatalf("addr = %v, want the street and the postal code inside the locality", parts)
		}
		seen[parts[2]] = true
	})
	if len(seen) < 4 {
		t.Fatalf("only %v drawn in 300 renders", seen)
	}
}

func TestASiblingTableDrawsInsideASelectedAncestor(t *testing.T) {
	f := generatorOfSiblingTablesAndAnAddress(t)
	fejktest.EachDraw(100, func() string { return fejktest.Fake(t, f, "locality[L4].street.name") }, func(s string) {
		if s != "Stora Södergatan" && s != "Klostergatan" {
			t.Fatalf("locality[L4].street.name = %q, outside L4", s)
		}
		if p := fejktest.Fake(t, f, "region[01].postal-code"); localityOfCode[p] != "L1" && localityOfCode[p] != "L2" && localityOfCode[p] != "L8" {
			t.Fatalf("region[01].postal-code = %q, outside region 01", p)
		}
	})
}

func TestASiblingTableWithoutAKeyRefusesASelector(t *testing.T) {
	f := generatorOfSiblingTablesAndAnAddress(t)
	if _, err := f.Fake("street[Avenyn]"); err == nil || !strings.Contains(err.Error(), "no key") {
		t.Fatalf("Fake(street[Avenyn]) = %v, want no column to select by", err)
	}
}

func TestListAdvertisesSiblingTablesUnderTheirAncestors(t *testing.T) {
	paths := generatorOfSiblingTablesAndAnAddress(t).listed(t)
	for _, p := range []string{"locality.postal-code", "locality.street", "region.municipality.locality.street.name"} {
		t.Run(p, func(t *testing.T) {
			if !slices.Contains(paths, p) {
				t.Fatalf("List() lacks %s: %v", p, paths)
			}
		})
	}
}

func geoAndARecordInsideRegion12() map[string]string {
	return with(geo(), map[string]string{
		"x.json": `{"format":"{a} {b} {c}","a":"{/region[12] as x}{x.name}","b":"{x.municipality.code}","c":"{x.locality.code}"}`,
	})
}

func TestTableSelectorInAReferenceDrawsInsideTheSelectedRow(t *testing.T) {
	f := newGenerator(t, writeFiles(t, geoAndARecordInsideRegion12()), WithSeed(1))
	fejktest.EachDraw(100, func() string { return fejktest.Fake(t, f, "x") }, func(got string) {
		parts := strings.Fields(got)
		m, l := parts[len(parts)-2], parts[len(parts)-1]
		if !strings.HasPrefix(fejktest.Fake(t, f, "x"), "Skåne län") || regionOf[m] != "12" || municipalityOf[l] != m {
			t.Fatalf("x = %v, want one draw inside region 12", parts)
		}
	})
}

func TestTableSelectorInAReferenceIsCheckedAtLoad(t *testing.T) {
	files := geoAndARecordInsideRegion12()
	for name, c := range map[string]struct{ json, want string }{
		"unknown row":                    {`"{/region[99].name}"`, `"99"`},
		"ambiguous name":                 {`"{/locality[Sandby].name}"`, "L7, L8"},
		"not inside":                     {`"{/region[12].municipality[0180].name}"`, "not inside"},
		"selector on template":           {`"{/x[1].a}"`, "not a table"},
		"selector on repeating template": {`"{/rep[1]}"`, "not a table"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := New(WithSeed(1), onTestDay, WithDataPath(writeFiles(t, with(files, map[string]string{"bad.json": c.json, "rep.json": `{"format":"x","repeat":2}`}))))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("%s: New = %v, want an error mentioning %q", name, err, c.want)
			}
		})
	}
}

func TestTableReadsBesideEachOtherLoad(t *testing.T) {
	for _, json := range []string{
		`"{/region} {/region.name}"`,
		`"{/region} {/locality.name}"`,
		`"{/region[12].municipality.name} {/municipality.code}"`,
		`"{.region[12].municipality.name} {.municipality.code}"`,
		`"{/region[12].name} {/region[14].name}"`,
		`"{/region[12].name} {/locality.code}"`,
		`"{/region.municipality} {/region.municipality.name}"`,
		`"{/region[12].name} {/region[12].timezone} {/region[12].locality.name}"`,
		`"{/region[12].locality[L4].name} {/region[12].locality[L7].name}"`,
		`"{/region[14].name} {/locality[L4].name}"`,
	} {
		t.Run(json, func(t *testing.T) {
			f, err := New(WithDataPath(writeFiles(t, with(geo(), map[string]string{"x.json": json}))), WithSeed(1), onTestDay)
			if err != nil {
				t.Errorf("%s: New = %v, want each read a draw of its own", json, err)
				return
			}
			fejktest.Fake(t, f, "x")
		})
	}
}

// A selector names one row wherever it is written, so spellings that select the same rows by
// different routes agree.
func TestSelectedRowsAgreeAcrossSpellings(t *testing.T) {
	accepted := map[string]string{
		"skip-level selectors":       `"{/region[12].locality[L4].name}|{/region[12].name}"`,
		"descendant then ancestor":   `"{/locality[L4].name}|{/region[12].name}"`,
		"two selected levels":        `"{/municipality[1281].name}|{/locality[L4].name}"`,
		"nested prefixes":            `"{/region[12].municipality[1281].name}|{/municipality[1281].locality[L4].name}"`,
		"a draw under the selection": `"{/region[12].name}|{/region[12].municipality.locality[L4].name}"`,
	}
	for name, json := range accepted {
		t.Run(name, func(t *testing.T) {
			f, err := New(WithDataPath(writeFiles(t, with(geo(), map[string]string{"x.json": json}))), WithSeed(1), onTestDay)
			if err != nil {
				t.Errorf("%s: New = %v, want it accepted", name, err)
				return
			}
			fejktest.EachDraw(50, func() string { return fejktest.Fake(t, f, "x") }, func(v string) {
				if strings.Contains(v, "Sandby") || strings.Contains(v, "Malmö") || strings.Contains(v, "1280") || !strings.Contains(v, "Lund") && !strings.Contains(v, "Skåne") {
					t.Fatalf("%s: x = %q, want every part inside region 12 and Lund", name, v)
				}
			})
		})
	}
}

func TestATableOfOneRowOrNamedByItsKeyLoads(t *testing.T) {
	f := newGenerator(t, writeFiles(t, map[string]string{
		"one.json": `{"format":"{a}","rows":"one.tsv"}`, "one.tsv": "a\nx\n",
		"kn.json": `{"format":"{a}","rows":"kn.tsv","key":"a","name":"a"}`, "kn.tsv": "a\nx\ny\n",
	}), WithSeed(1), onTestDay)
	if v := fejktest.Fake(t, f, "one"); v != "x" {
		t.Errorf("one = %q, want its one row", v)
	}
	if v := fejktest.Fake(t, f, "kn[y]"); v != "y" {
		t.Errorf("kn[y] = %q, want the row keyed y", v)
	}
}

func TestARowOfWeightZeroIsNeverDrawn(t *testing.T) {
	f := newGenerator(t, writeFiles(t, map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv","weight":"w"}`, "t.tsv": "a\tw\nx\t0\ny\t2\n"}), WithSeed(1))
	fejktest.EachDraw(50, func() string { return fejktest.Fake(t, f, "t") }, func(v string) {
		if v != "y" {
			t.Fatalf("t = %q, want only the row of a positive weight", v)
		}
	})
}

func twoRegions() map[string]string {
	return map[string]string{
		"region.json": `{"format":"{name}","rows":"region.tsv","key":"code","name":"name"}`,
		"region.tsv":  "code\tname\n01\tA\n12\tB\n",
	}
}

func TestTableFences(t *testing.T) {
	base := twoRegions()
	rejected := map[string]struct {
		files map[string]string
		want  string
	}{
		"rows names a missing file":                    {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv"}`}, "t.tsv"},
		"rows outside its folder":                      {with(base, map[string]string{"t.json": `{"format":"{code}","rows":"../region.tsv"}`}), "beside"},
		"rows not a tsv":                               {with(base, map[string]string{"t.json": `{"format":"{code}","rows":"region.txt"}`, "region.txt": "code\n1\n"}), ".tsv"},
		"key names no column":                          {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv","key":"b"}`, "t.tsv": "a\nx\ny\n"}, `"b"`},
		"name names no column":                         {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv","name":"b"}`, "t.tsv": "a\nx\ny\n"}, `"b"`},
		"weight names no column":                       {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv","weight":"b"}`, "t.tsv": "a\nx\ny\n"}, `"b"`},
		"parent names no column":                       {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv","parent":"b"}`, "t.tsv": "a\nx\ny\n"}, `"b"`},
		"duplicate key":                                {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv","key":"a"}`, "t.tsv": "a\nx\nx\n"}, `"x"`},
		"empty key":                                    {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv","key":"a"}`, "t.tsv": "a\tb\n\ty\nx\tz\n"}, "empty"},
		"a bracket in a key":                           {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv","key":"a"}`, "t.tsv": "a\nx[1]\ny\n"}, `"["`},
		"a brace in a name":                            {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv","key":"a","name":"n"}`, "t.tsv": "a\tn\nx\tx{1}\ny\ty\n"}, `"{"`},
		"name without a key":                           {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv","name":"a"}`, "t.tsv": "a\nx\nx\n"}, "key"},
		"a name repeating inside one parent row":       {with(siblings(), map[string]string{"street.json": `{"format":"{name}","rows":"street.tsv","name":"name","parent":"locality"}`, "street.tsv": "name\tlocality\nAvenyn\tL1\nAvenyn\tL1\nStorgatan\tL2\nStorgatan\tL3\nStorgatan\tL4\nStorgatan\tL5\nStorgatan\tL6\nStorgatan\tL7\nStorgatan\tL8\n"}), `"Avenyn"`},
		"a name that is another row's key":             {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv","key":"a","name":"n"}`, "t.tsv": "a\tn\nx\ty\ny\tz\n"}, `"y"`},
		"a descendant named like an ancestor's column": {with(geo(), map[string]string{"region.tsv": "code\tname\tpopulation\tlocality\n01\tStockholms län\t2400000\tx\n12\tSkåne län\t1400000\ty\n14\tVästra Götalands län\t1750000\tz\n"}), `"locality"`},
		"weight not a number":                          {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv","weight":"w"}`, "t.tsv": "a\tw\nx\tmany\ny\t2\n"}, `"many"`},
		"weight negative":                              {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv","weight":"w"}`, "t.tsv": "a\tw\nx\t-1\ny\t2\n"}, "-1"},
		"reserved column name":                         {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv"}`, "t.tsv": "a\tb.c\nx\ty\n"}, `"b.c"`},
		"duplicate column":                             {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv"}`, "t.tsv": "a\ta\nx\ty\n"}, `"a"`},
		"empty column name":                            {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv"}`, "t.tsv": "a\t\nx\ty\n"}, "empty"},
		"short row":                                    {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv"}`, "t.tsv": "a\tb\nx\ty\nz\n"}, "line 3"},
		"no rows":                                      {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv"}`, "t.tsv": "a\n"}, "no rows"},
		"a blank line after the rows":                  {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv"}`, "t.tsv": "a\tb\nx\t1\ny\t2\n\n"}, "line 4"},
		"a blank line in one column":                   {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv"}`, "t.tsv": "a\nx\n\ny\n"}, "line 3"},
		"empty file":                                   {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv"}`, "t.tsv": ""}, "header"},
		"parent is not a table":                        {map[string]string{"p.json": `"x"`, "t.json": `{"format":"{a}","rows":"t.tsv","parent":"p"}`, "t.tsv": "a\tp\nx\tx\ny\tx\n"}, "not a table"},
		"parent does not exist":                        {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv","parent":"p"}`, "t.tsv": "a\tp\nx\tx\ny\tx\n"}, `"p"`},
		"parent in another folder":                     {map[string]string{"g/p.json": `{"format":"{k}","rows":"p.tsv","key":"k"}`, "g/p.tsv": "k\nx\ny\n", "t.json": `{"format":"{a}","rows":"t.tsv","parent":"p"}`, "t.tsv": "a\tp\nx\tx\ny\ty\n"}, `"p"`},
		"parent has no key":                            {map[string]string{"p.json": `{"format":"{k}","rows":"p.tsv"}`, "p.tsv": "k\nx\ny\n", "t.json": `{"format":"{a}","rows":"t.tsv","parent":"p"}`, "t.tsv": "a\tp\nx\tx\ny\ty\n"}, "key"},
		"dangling link":                                {with(base, map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv","parent":"region"}`, "t.tsv": "a\tregion\nx\t01\ny\t99\n"}), `"99"`},
		"childless parent row":                         {with(base, map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv","parent":"region"}`, "t.tsv": "a\tregion\nx\t01\ny\t01\n"}), `"12"`},
		"parent cycle":                                 {map[string]string{"a.json": `{"format":"{k}","rows":"a.tsv","key":"k","parent":"b"}`, "a.tsv": "k\tb\nx\tx\ny\ty\n", "b.json": `{"format":"{k}","rows":"b.tsv","key":"k","parent":"a"}`, "b.tsv": "k\ta\nx\tx\ny\ty\n"}, "cycle"},
		"child named like a column":                    {with(base, map[string]string{"name.json": `{"format":"{a}","rows":"name.tsv","parent":"region"}`, "name.tsv": "a\tregion\nx\t01\ny\t12\n"}), `"name"`},
		"rows nested in a field":                       {map[string]string{"t.json": `{"format":"{x}","x":{"format":"{a}","rows":"x.tsv"}}`, "x.tsv": "a\nx\ny\n"}, "category"},
		"rows in a choice item":                        {map[string]string{"t.json": `[{"format":"{a}","rows":"t.tsv"},"y"]`, "t.tsv": "a\nx\ny\n"}, "category"},
		"unknown table option":                         {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv","fields":"a"}`, "t.tsv": "a\nx\ny\n"}, "a table takes"},
		"repeat on a table":                            {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv","repeat":2}`, "t.tsv": "a\nx\ny\n"}, "a table takes"},
		"option not a string":                          {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv","key":1}`, "t.tsv": "a\nx\ny\n"}, "string"},
		"format names no column":                       {map[string]string{"t.json": `{"format":"{b}","rows":"t.tsv"}`, "t.tsv": "a\nx\ny\n"}, `no column "b"`},
		"format reads into a column":                   {map[string]string{"t.json": `{"format":"{a.x}","rows":"t.tsv"}`, "t.tsv": "a\nx\ny\n"}, `"a"`},
		"a reference into a column":                    {with(base, map[string]string{"t.json": `"{/region.name.x}"`}), "column"},
		"every row under one parent weighing 0":        {map[string]string{"p.json": `{"format":"{k}","rows":"p.tsv","key":"k"}`, "p.tsv": "k\nA\nB\n", "c.json": `{"format":"{n}","rows":"c.tsv","parent":"p","weight":"w"}`, "c.tsv": "n\tp\tw\nx\tA\t0\ny\tB\t1\n"}, `every row under p "A" weighs 0`},
		"weights summing past the largest number":      {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv","weight":"w"}`, "t.tsv": "a\tw\nx\t1e308\ny\t1e308\n"}, "past the largest number"},
		"a category referencing itself":                {map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv"}`, "t.tsv": "a\n{/t.a}\ny\n"}, "cycle"},
	}
	for name, c := range rejected {
		t.Run(name, func(t *testing.T) {
			_, err := New(WithSeed(1), onTestDay, WithDataPath(writeFiles(t, c.files)))
			if err == nil {
				t.Errorf("%s: New = nil error, want it rejected at load", name)
				return
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("%s: New = %v, want it to mention %q", name, err, c.want)
			}
		})
	}
}

func fakesEveryListedPath(t *testing.T, name string, f *Generator) {
	t.Helper()
	for _, path := range f.listed(t) {
		if _, err := f.Fake(path); err != nil {
			t.Errorf("%s: Fake(%s) = %v", name, path, err)
		}
	}
}

func TestTableReadsOfItsFamilyAndOfOtherRowsLoad(t *testing.T) {
	base := twoRegions()
	accepted := map[string]map[string]string{
		"a cell reading its family":                      with(geo(), map[string]string{"locality.tsv": "code\tname\tmunicipality\tnote\nL1\tStockholm\t0180\t{/municipality.code}\nL2\tSolna\t0184\t-\nL3\tMalmö\t1280\t-\nL4\tLund\t1281\t-\nL5\tGöteborg\t1480\t-\n"}),
		"a format reading its family":                    with(geo(), map[string]string{"locality.json": `{"format":"{name} {/region.name}","rows":"locality.tsv","key":"code","name":"name","parent":"municipality"}`}),
		"a format's reference beside a path into it":     map[string]string{"x.json": `{"format":"{v} {/z}","rows":"x.tsv","key":"code"}`, "x.tsv": "code\tv\n1\ta\n2\tb\n", "z.json": `{"format":"{a}","a":["p","q"]}`, "r.json": `"{/x} {/z.a}"`},
		"a selected row's format selecting another row":  map[string]string{"x.json": `{"format":"{v} {/y[1].w}","rows":"x.tsv","key":"code"}`, "x.tsv": "code\tv\n1\ta\n2\tb\n", "y.json": `{"format":"{w}","rows":"y.tsv","key":"k"}`, "y.tsv": "k\tw\n1\tm\n2\tn\n", "r.json": `"{/x[1]} {/y[2].w}"`},
		"a whole table's format selecting another row":   map[string]string{"x.json": `{"format":"{v} {/y[1].w}","rows":"x.tsv","key":"code"}`, "x.tsv": "code\tv\n1\ta\n2\tb\n", "y.json": `{"format":"{w}","rows":"y.tsv","key":"k"}`, "y.tsv": "k\tw\n1\tm\n2\tn\n", "r.json": `"{/x} {/y[2].w}"`},
		"a table reaching its family through a template": with(geo(), map[string]string{"addr.json": `"{/locality.name}"`, "region.tsv": "code\tname\tpopulation\ttimezone\tnote\n01\tStockholms län\t2400000\tEurope/Stockholm\t{/addr}\n12\tSkåne län\t1400000\tEurope/Stockholm\t-\n14\tVästra Götalands län\t1750000\tEurope/Stockholm\t-\n"}),
		"a table reaching its family through a repeat":   with(geo(), map[string]string{"addr.json": `{"format":"{/locality.name} ","repeat":3}`, "region.tsv": "code\tname\tpopulation\ttimezone\tnote\n01\tStockholms län\t2400000\tEurope/Stockholm\t{/addr}\n12\tSkåne län\t1400000\tEurope/Stockholm\t-\n14\tVästra Götalands län\t1750000\tEurope/Stockholm\t-\n"}),
		"a selected row reaching its family's other row": with(geo(), map[string]string{"a.json": `"{/region[01].note}"`, "addr.json": `"{/region[12].name}"`, "region.tsv": "code\tname\tpopulation\ttimezone\tnote\n01\tStockholms län\t2400000\tEurope/Stockholm\t{/addr}\n12\tSkåne län\t1400000\tEurope/Stockholm\t-\n14\tVästra Götalands län\t1750000\tEurope/Stockholm\t-\n"}),
		"a cell repeating a reference":                   with(base, map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv"}`, "t.tsv": "a\nx\n{/region} {/region} {uppercase(/region)}\n"}),
	}
	for name, files := range accepted {
		t.Run(name, func(t *testing.T) {
			f, err := New(WithDataPath(writeFiles(t, files)), WithSeed(1), onTestDay)
			if err != nil {
				t.Errorf("%s: New = %v, want each read a draw of its own", name, err)
				return
			}
			fakesEveryListedPath(t, name, f)
		})
	}
}

func TestTableLoadsFromAnyFS(t *testing.T) {
	if _, err := New(WithSeed(1), onTestDay, WithDataFS(os.DirFS(writeFiles(t, twoRegions())))); err != nil {
		t.Fatalf("New(WithDataFS) = %v, want a table loaded from any fs.FS", err)
	}
}

func TestTableIsRefusedInline(t *testing.T) {
	inline := newGenerator(t, writeFiles(t, twoRegions()))
	if _, _, err := inline.NewTemplate(`{"format":"{a}","rows":"t.tsv"}`); err == nil || !strings.Contains(err.Error(), "inline") {
		t.Fatalf("NewTemplate(rows) = %v, want a table refused inline", err)
	}
}

func TestTableHeaderDropsAByteOrderMark(t *testing.T) {
	bom := newGenerator(t, writeFiles(t, map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv","key":"a"}`, "t.tsv": "\xEF\xBB\xBFa\tb\nx\t1\ny\t2\n"}), WithSeed(1))
	if v := fejktest.Fake(t, bom, "t[x].b"); v != "1" {
		t.Fatalf("t[x].b under a BOM header = %q, want the mark stripped", v)
	}
}

func TestTableRowsDropACarriageReturn(t *testing.T) {
	crlf := newGenerator(t, writeFiles(t, map[string]string{"t.json": `{"format":"{a}","rows":"t.tsv","key":"a"}`, "t.tsv": "a\tb\r\nx\t1\r\ny\t2\r\n"}), WithSeed(1))
	if v := fejktest.Fake(t, crlf, "t[y].b"); v != "2" {
		t.Fatalf("t[y].b in a CRLF file = %q, want the carriage return stripped", v)
	}
}

func TestAFailedFakeLeavesTheSeededStreamWhereItWas(t *testing.T) {
	a, b := newGenerator(t, writeFiles(t, geo()), WithSeed(1)), newGenerator(t, writeFiles(t, geo()), WithSeed(1))
	for _, path := range []string{"region.nope", "region.locality.nope", "region.municipality[9999]", "region[12].locality[L1]"} {
		t.Run(path, func(t *testing.T) {
			if _, err := a.Fake(path); err == nil {
				t.Fatalf("Fake(%s) = nil error", path)
			}
			if _, err := a.FakeRecord(path); err == nil {
				t.Fatalf("FakeRecord(%s) = nil error", path)
			}
		})
	}
	if x, y := fejktest.Fake(t, a, "region.locality.name"), fejktest.Fake(t, b, "region.locality.name"); x != y {
		t.Fatalf("a failed Fake shifted the seeded stream: %q != %q", x, y)
	}
}

func TestTwoCategoriesReadOneTSV(t *testing.T) {
	two := newGenerator(t, writeFiles(t, with(geo(), map[string]string{"capital.json": `{"format":"{timezone}","rows":"region.tsv","key":"code"}`})), WithSeed(1))
	if v := fejktest.Fake(t, two, "capital[12]"); v != "Europe/Stockholm" {
		t.Fatalf("capital[12] over region.tsv = %q, want a second category over one file", v)
	}
}

func TestATableOfAnEmptyFormatRendersEmptyAndKeepsItsColumns(t *testing.T) {
	empty := newGenerator(t, writeFiles(t, map[string]string{"t.json": `{"format":"","rows":"t.tsv","key":"a"}`, "t.tsv": "a\tb\nx\t1\ny\t2\n"}), WithSeed(1))
	if v := fejktest.Fake(t, empty, "t"); v != "" {
		t.Fatalf("a record-only table renders %q, want \"\"", v)
	}
	if v := fejktest.Fake(t, empty, "t[y].b"); v != "2" {
		t.Fatalf("t[y].b = %q", v)
	}
}

func TestTableInAStructTag(t *testing.T) {
	f := newGenerator(t, writeFiles(t, geo()), WithSeed(1))
	var v struct {
		Region   string `fake:"region[12].name"`
		Locality string `fake:"region[12].locality.code"`
		Any      string `fake:"{/region[Skåne län].timezone}-x"` // the row region[12] names, by name
	}
	if err := f.FakeStruct(&v); err != nil {
		t.Fatal(err)
	}
	if v.Region != "Skåne län" || regionOf[municipalityOf[v.Locality]] != "12" || v.Any != "Europe/Stockholm-x" {
		t.Fatalf("FakeStruct = %+v, want the selected rows", v)
	}
}

func currencyTables() map[string]string {
	return map[string]string{
		"cur.json":     `{"format":"{code}","rows":"cur.tsv","key":"code"}`,
		"cur.tsv":      "code\tsym\nEUR\t€\nSEK\tkr\nUSD\t$\n",
		"y.json":       `{"format":"{sym}","rows":"y.tsv","key":"k"}`,
		"y.tsv":        "k\tsym\n1\t{/cur[SEK].sym}\n2\t{/cur[USD].sym}\n",
		"country.json": `{"format":"{name} {money}","rows":"country.tsv","key":"alpha2"}`,
		"country.tsv":  "alpha2\tname\tmoney\nFI\tFinland\t{/cur[EUR].sym}\nSE\tSweden\t{/cur[SEK].sym}\n",
	}
}

func andZWhereDefined(more map[string]string, paths ...string) []string {
	if _, defined := more["z.json"]; defined {
		return append(paths, "z")
	}
	return paths
}

func eachDrawOfEachPath(t *testing.T, g *Generator, n int, paths []string, check func(path, v string)) {
	t.Helper()
	for i := 0; i < n; i++ {
		for _, path := range paths {
			check(path, fejktest.Fake(t, g, path))
		}
	}
}

func distinctMatches(re *regexp.Regexp, v string) int {
	seen := map[string]bool{}
	for _, s := range re.FindAllString(v, -1) {
		seen[s] = true
	}
	return len(seen)
}

func TestACellSelectingARowRendersItsCell(t *testing.T) {
	f := newGenerator(t, writeFiles(t, currencyTables()), WithSeed(1))
	if v := fejktest.Fake(t, f, "country[SE]"); v != "Sweden kr" {
		t.Fatalf("country[SE] = %q", v)
	}
	if v := fejktest.Fake(t, f, "country[FI].money"); v != "€" {
		t.Fatalf("country[FI].money = %q", v)
	}
}

func TestCellsAgreeingOnOneRowRenderOneCurrency(t *testing.T) {
	files := currencyTables()
	accepted := map[string]map[string]string{
		"a cell reaching a table whose rows are alternatives": {"country.tsv": "alpha2\tname\tmoney\nFI\tFinland\t{/y.sym}\nSE\tSweden\t{/cur[SEK].sym}\n"},
		"a cell agreeing with the row it selects":             {"country.tsv": "alpha2\tname\tmoney\nFI\tFinland\t{/y[1].sym} {/cur[SEK].sym}\nSE\tSweden\t{/cur[SEK].sym}\n"},
		"a selected row's cell beside the row it agrees with": {"z.json": `"{/country[SE].money} {/cur[SEK].sym}"`},
		"a selected row beside the row it agrees with":        {"z.json": `"{/country[SE]} {/cur[SEK].sym}"`},
		"a column under a selected ancestor": {
			"city.json": `{"format":"{name} {money}","rows":"city.tsv","key":"name","parent":"country"}`,
			"city.tsv":  "name\tcountry\tmoney\nHelsinki\tFI\t{/cur[EUR].sym}\nMalmö\tSE\t{/cur[SEK].sym}\nLund\tSE\t{/cur[SEK].sym}\n",
			"z.json":    `"{/country[SE].city.money} {/cur[SEK].sym}"`,
		},
	}
	symbols := regexp.MustCompile(`€|kr|\$`)
	for name, more := range accepted {
		t.Run(name, func(t *testing.T) {
			g, err := New(WithDataPath(writeFiles(t, with(files, more))), WithSeed(1), onTestDay)
			if err != nil {
				t.Errorf("%s: New = %v, want it accepted", name, err)
				return
			}
			eachDrawOfEachPath(t, g, 50, andZWhereDefined(more, "country", "country[FI]"), func(path, v string) {
				if distinctMatches(symbols, v) > 1 {
					t.Fatalf("%s: %s = %q, want one currency per render", name, path, v)
				}
			})
		})
	}
}

func TestCellsSelectingTwoRowsLoadAndRender(t *testing.T) {
	files := currencyTables()
	twoRows := map[string]map[string]string{
		"two draws landing on cells selecting two rows": {"z.json": `"{/country}|{/country}"`},
		"one cell selecting two rows":                   {"country.tsv": "alpha2\tname\tmoney\nFI\tFinland\t{/cur[EUR].sym}{/cur[SEK].sym}\nSE\tSweden\t{/cur[SEK].sym}\n"},
		"two tables' cells in one render":               {"z.json": `"{/country.money} {/y.sym}"`},
		"the format beside a cell":                      {"country.json": `{"format":"{money} {/cur[SEK].sym}","rows":"country.tsv","key":"alpha2"}`},
		"two columns of one row":                        {"country.json": `{"format":"{a} {b}","rows":"country.tsv","key":"alpha2"}`, "country.tsv": "alpha2\ta\tb\nFI\t{/cur[SEK].sym}\t{/cur[EUR].sym}\nSE\t{/cur[EUR].sym}\t{/cur[SEK].sym}\n"},
		"a whole read beside a path":                    {"country.json": `{"format":"{a} {b}","rows":"country.tsv","key":"alpha2"}`, "country.tsv": "alpha2\ta\tb\nFI\t{/cur}\t{/cur[EUR].sym}\nSE\t{/cur}\t{/cur[SEK].sym}\n"},
		"a cell reaching another's cells":               {"y.json": `{"format":"{sym}","rows":"y.tsv","key":"k"}`, "y.tsv": "k\tsym\n1\t{/cur[SEK].sym}\n2\t{/cur[USD].sym}\n", "cur.tsv": "code\tsym\nEUR\t€\nSEK\tkr\nUSD\t$\n", "country.tsv": "alpha2\tname\tmoney\nFI\tFinland\t{/y[1].sym} {/cur[EUR].sym}\nSE\tSweden\t{/cur[SEK].sym}\n"},
	}
	for name, more := range twoRows {
		t.Run(name, func(t *testing.T) {
			g, err := New(WithDataPath(writeFiles(t, with(files, more))), WithSeed(1), onTestDay)
			if err != nil {
				t.Errorf("%s: New = %v, want each read a draw of its own", name, err)
				return
			}
			eachDrawOfEachPath(t, g, 50, andZWhereDefined(more, "country"), func(path, v string) {})
		})
	}
}

func TestTableOverridesByLayering(t *testing.T) {
	mine := writeFiles(t, map[string]string{
		"misc/language.json": `{"format":"{name}","rows":"language.tsv","key":"code"}`,
		"misc/language.tsv":  "code\tname\nxx\tNowhere\nyy\tElsewhere\n",
	})
	f, err := New(withShipped(), WithDataPath(mine), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	if v := fejktest.Fake(t, f, "misc.language[xx]"); v != "Nowhere" {
		t.Fatalf("misc.language[xx] = %q, want the layered table", v)
	}
	if paths := f.listed(t); slices.Contains(paths, "misc.language.code3") {
		t.Fatal("List() still offers the shipped table's columns under an overridden category")
	}
}

func TestShippedTablesSelectARowByKeyOrName(t *testing.T) {
	f := newBareModule(t, "misc", WithSeed(1))
	for path, want := range map[string]string{
		"territory[SE]":                         "Sweden",
		"territory[Sweden].alpha3":              "SWE",
		"territory[SE].numeric":                 "752",
		"territory[SE].tld":                     ".se",
		"territory[SE].calling-code":            "46",
		"territory[SE].capital":                 "Stockholm",
		"territory[SE].currency":                "SEK",
		"territory[SE].flag":                    "🇸🇪",
		"territory[SE].sovereign":               "SE",
		"territory[GL]":                         "Greenland",
		"territory[GL].sovereign":               "DK",
		"territory[Åland Islands].sovereign":    "FI",
		"currency[SEK].name":                    "Swedish Krona",
		"currency[SEK].symbol":                  "kr",
		"currency[SEK].numeric":                 "752",
		"currency[SEK].decimals":                "2",
		"currency[Euro].code":                   "EUR",
		"language[sv]":                          "Swedish",
		"language[sv].code3":                    "swe",
		"language[Swedish].code":                "sv",
		"language[nl]":                          "Dutch",
		"httpstatus[200]":                       "200 OK",
		"httpstatus[404]":                       "404 Not Found",
		"httpstatus[404].reason":                "Not Found",
		"httpstatus[451].reason":                "Unavailable For Legal Reasons",
		"httpstatus[500].reason":                "Internal Server Error",
		"mimetype[application/json].ext":        ".json",
		"mimetype[text/markdown].ext":           ".md",
		"mimetype[.jpg]":                        "image/jpeg",
		"mimetype[.mov]":                        "video/quicktime",
		"mimetype[.mp3]":                        "audio/mpeg",
		"mimetype[.mp4]":                        "video/mp4",
		"mimetype[.ogg]":                        "audio/ogg",
		"timezone[Europe/Stockholm]":            "Europe/Stockholm",
		"timezone[Europe/Stockholm].offset":     "+01:00",
		"timezone[Asia/Kathmandu].offset":       "+05:45",
		"timezone[America/New_York].offset":     "-05:00",
		"territory[SE].timezone":                "Europe/Stockholm",
		"httpmethod[GET].safe":                  "true",
		"httpmethod[GET].idempotent":            "true",
		"httpmethod[POST].safe":                 "false",
		"httpmethod[POST].idempotent":           "false",
		"httpmethod[PUT].idempotent":            "true",
		"protocol[TCP].number":                  "6",
		"protocol[UDP].number":                  "17",
		"protocol[ICMP].name":                   "Internet Control Message",
		"port[443]":                             "443",
		"port[443].service":                     "https",
		"port[22].service":                      "ssh",
		"port[3306].service":                    "mysql",
		"port[465].service":                     "urd",
		"port[2049].service":                    "nfs",
		"protocol[Transmission Control].number": "6",
		"tld[.se]":                              ".se",
		"tld[.se].type":                         "country-code",
		"tld[.com].type":                        "generic",
		"tld[.museum].type":                     "sponsored",
		"tld[.arpa].type":                       "infrastructure",
		"tld[.рф]":                              ".xn--p1ai",
		"tld[.xn--p1ai].unicode":                ".рф",
		"territory[NP].timezone.offset":         "+05:45",
		"loglevel[0]":                           "emerg",
		"loglevel[1]":                           "alert",
		"loglevel[2]":                           "crit",
		"loglevel[3]":                           "err",
		"loglevel[4]":                           "warning",
		"loglevel[5]":                           "notice",
		"loglevel[6]":                           "info",
		"loglevel[7]":                           "debug",
		"loglevel[err].code":                    "3",
		"loglevel[6].severity":                  "Informational",
	} {
		t.Run(path, func(t *testing.T) {
			if got := fejktest.Fake(t, f, path); got != want {
				t.Errorf("Fake(%q) = %q, want %q", path, got, want)
			}
		})
	}
}

func TestShippedTableColumnsAreWellFormed(t *testing.T) {
	f := newBareModule(t, "misc", WithSeed(1))
	for p, rx := range map[string]*regexp.Regexp{
		"territory.numeric":      regexp.MustCompile(`^\d{3}$`),
		"territory.tld":          regexp.MustCompile(`^(\.[a-z]{2})?$`),
		"territory.calling-code": regexp.MustCompile(`^\d{1,4}(-\d{3})?$`),
		"territory.capital":      regexp.MustCompile(`\p{L}`),
		"territory.sovereign":    regexp.MustCompile(`^[A-Z]{2}$`),
		"territory.currency":     regexp.MustCompile(`^[A-Z]{3}$`),
		"territory.flag":         regexp.MustCompile(`^[\x{1F1E6}-\x{1F1FF}]{2}$`),
		"territory.languages":    regexp.MustCompile(`^[a-z]{2,3}(-[A-Z]{2})?(,[a-z]{2,3}(-[A-Z]{2})?)*$`),
		"currency.numeric":       regexp.MustCompile(`^\d{3}$`),
		"currency.decimals":      regexp.MustCompile(`^[0-4]$`),
	} {
		t.Run(p, func(t *testing.T) {
			fejktest.EachDraw(100, func() string { return fejktest.Fake(t, f, p) }, func(v string) {
				if !rx.MatchString(v) {
					t.Fatalf("misc %s = %q, want %s", p, v, rx)
				}
			})
		})
	}
}

func TestTerritoryDrawsItsWholeRegister(t *testing.T) {
	f := newBareModule(t, "misc", WithSeed(1))
	count := fejktest.TallyDraws(5000, func() string { return fejktest.Fake(t, f, "territory.alpha2") })
	if len(count) < 200 {
		t.Fatalf("territory draws %d distinct rows in 5000, want the full register", len(count))
	}
}

func TestATimezoneAgreesWithTheTerritoryItStepsUpTo(t *testing.T) {
	f := newBareModule(t, "misc", WithSeed(1))
	fejktest.EachDraw(200, fejktest.DrawTemplate(t, f, `{/timezone as z}{z..territory.alpha2} {z.territory}`), func(got string) {
		if drawn, zone, _ := strings.Cut(got, " "); drawn != zone {
			t.Fatalf("%q: a timezone and the territory it steps up to disagree", got)
		}
	})
}

func TestHTTPMethodFlagsShipAsBooleans(t *testing.T) {
	var row struct {
		Idempotent bool   `fake:"{/misc.httpmethod as m}{m.idempotent}"`
		Method     string `fake:"{m.method}"`
		Safe       bool   `fake:"{m.safe}"`
	}
	if err := shippedGenerator(t, WithSeed(1)).FakeStruct(&row); err != nil {
		t.Fatalf("FakeStruct into a bool = %v, want the register's yes and no shipped as true and false", err)
	}
	want, named := map[string][2]bool{
		"CONNECT": {false, false}, "DELETE": {false, true}, "GET": {true, true},
		"HEAD": {true, true}, "OPTIONS": {true, true}, "PATCH": {false, false},
		"POST": {false, false}, "PUT": {false, true}, "TRACE": {true, true},
	}[row.Method]
	if !named || row.Safe != want[0] || row.Idempotent != want[1] {
		t.Fatalf("%s drew safe=%v idempotent=%v", row.Method, row.Safe, row.Idempotent)
	}
}

func TestUSTimezonesWeighByThePeopleLivingInThem(t *testing.T) {
	f := newBareModule(t, "misc", WithSeed(1))
	zones := fejktest.TallyDraws(2000, func() string { return fejktest.Fake(t, f, "territory[US].timezone") })
	if peopled := zones["America/New_York"] + zones["America/Chicago"] + zones["America/Los_Angeles"] + zones["America/Denver"]; peopled < 1600 {
		t.Fatalf("the four zones most Americans live in take %d of 2000 US draws, want the population weight to favour them", peopled)
	}
}

// TestEveryTerritoryNamesAShippedSovereign proves every sovereign names a row.
func TestEveryTerritoryNamesAShippedSovereign(t *testing.T) {
	header, rows := shippedRows(t, "territory.tsv", "alpha2", "sovereign")
	keys := map[string]bool{}
	eachShippedMiscRow(rows, func(_ int, r []string) { keys[r[header["alpha2"]]] = true })
	eachShippedMiscRow(rows, func(line int, r []string) {
		if c := r[header["sovereign"]]; !keys[c] {
			t.Errorf("territory.tsv line %d: sovereign %q is no alpha2 of the table", line, c)
		}
	})
}

func TestEveryTerritoryTldIsDelegatedSaveEH(t *testing.T) {
	header, rows := shippedRows(t, "territory.tsv", "alpha2", "tld")
	tldHeader, tldRows := shippedRows(t, "tld.tsv", "tld")
	delegated := map[string]bool{}
	eachShippedMiscRow(tldRows, func(_ int, r []string) { delegated[r[tldHeader["tld"]]] = true })
	sawEH := false
	eachShippedMiscRow(rows, func(line int, r []string) {
		alpha2, tld := r[header["alpha2"]], r[header["tld"]]
		sawEH = sawEH || alpha2 == "EH"
		if (tld == "") != (alpha2 == "EH") {
			t.Errorf("territory.tsv line %d: %s has the tld %q, and only EH has none", line, alpha2, tld)
		}
		if tld != "" && !delegated[tld] {
			t.Errorf("territory.tsv line %d: %s names the tld %q, which tld.tsv does not hold", line, alpha2, tld)
		}
	})
	if !sawEH {
		t.Error("territory.tsv has no row EH")
	}
}

// TestEveryUserAgentColumnAgreesWithItsString pins what the column regexes cannot:
// every Chromium fork carries Chrome's token, so a mis-ordered pattern relabels a
// row rather than dropping it.
func TestEveryUserAgentColumnAgreesWithItsString(t *testing.T) {
	header, rows := shippedRows(t, "useragent.tsv", "browser", "device", "os", "ua")
	for _, token := range []struct{ in, browser string }{
		{"Edg", "Edge"}, {"OPR/", "Opera"}, {"SamsungBrowser/", "Samsung Internet"}, {"CriOS/", "Chrome"},
	} {
		t.Run(token.in, func(t *testing.T) {
			eachShippedMiscRow(rows, func(line int, r []string) {
				if strings.Contains(r[header["ua"]], token.in) && r[header["browser"]] != token.browser {
					t.Errorf("useragent.tsv line %d: %q carries %q but is labelled %q", line, r[header["ua"]], token.in, r[header["browser"]])
				}
			})
		})
	}
}

func TestEveryMobileUserAgentRunsAMobileOS(t *testing.T) {
	header, rows := shippedRows(t, "useragent.tsv", "browser", "device", "os", "ua")
	eachShippedMiscRow(rows, func(line int, r []string) {
		if r[header["device"]] == "mobile" && r[header["os"]] != "Android" && r[header["os"]] != "iOS" {
			t.Errorf("useragent.tsv line %d: a mobile row runs %q", line, r[header["os"]])
		}
	})
}

// TestEveryTimezoneRowIsWellFormed scans the file rather than drawing: the draw is
// population-weighted, so it samples the populous zones and leaves most rows unrendered.
func TestEveryTimezoneRowIsWellFormed(t *testing.T) {
	header, rows := shippedRows(t, "timezone.tsv", "offset", "territory", "weight", "zone")
	offset := regexp.MustCompile(`^[+-](0\d|1[0-4]):[0-5]\d$`)
	eachShippedMiscRow(rows, func(line int, r []string) {
		if !offset.MatchString(r[header["offset"]]) {
			t.Errorf("timezone.tsv line %d: offset %q is no ±HH:MM", line, r[header["offset"]])
		}
		if w, err := strconv.Atoi(r[header["weight"]]); err != nil || w < 1 {
			t.Errorf("timezone.tsv line %d: weight %q is not a positive number", line, r[header["weight"]])
		}
	})
}

// TestEveryTldRowSpellsItsKey scans the file rather than drawing: 100 draws leave
// most of 1438 rows unrendered, and the register wraps a right-to-left label in bidi
// marks that belong to its display, not to the label.
func TestEveryTldRowSpellsItsKey(t *testing.T) {
	header, rows := shippedRows(t, "tld.tsv", "tld", "type", "unicode")
	types := map[string]bool{"country-code": true, "generic": true, "generic-restricted": true, "infrastructure": true, "sponsored": true}
	eachShippedMiscRow(rows, func(line int, r []string) {
		key, kind, shown := r[header["tld"]], r[header["type"]], r[header["unicode"]]
		if !types[kind] {
			t.Errorf("tld.tsv line %d: %s is typed %q, which the register assigns no TLD", line, key, kind)
		}
		eachFormatCharacterIn(shown, func(c rune) {
			t.Errorf("tld.tsv line %d: %s displays %q, carrying the format character %U", line, key, shown, c)
		})
		if idn := strings.HasPrefix(key, ".xn--"); idn && shown == key {
			t.Errorf("tld.tsv line %d: the IDN %s displays its A-label, not a Unicode form", line, key)
		} else if !idn && shown != key {
			t.Errorf("tld.tsv line %d: the ASCII TLD %s displays %q", line, key, shown)
		}
	})
}

func eachFormatCharacterIn(s string, found func(c rune)) {
	for _, c := range s {
		if unicode.Is(unicode.Cf, c) {
			found(c)
		}
	}
}

func eachShippedMiscRow(rows [][]string, check func(line int, r []string)) {
	for i, r := range rows {
		check(i+2, r)
	}
}

// shippedRows reads a shipped misc TSV as the loader does, proving it names the
// columns asked for and that every row fills them.
func shippedRows(t *testing.T, file string, want ...string) (map[string]int, [][]string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("data", "misc", file))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	header := map[string]int{}
	for i, name := range strings.Split(lines[0], "\t") {
		header[name] = i
	}
	for _, name := range want {
		if _, ok := header[name]; !ok {
			t.Fatalf("%s columns %v, want %v", file, lines[0], want)
		}
	}
	rows := make([][]string, 0, len(lines)-1)
	for i, line := range lines[1:] {
		cells := strings.Split(line, "\t")
		if len(cells) != len(header) {
			t.Fatalf("%s line %d has %d cells, want %d", file, i+2, len(cells), len(header))
		}
		rows = append(rows, cells)
	}
	return header, rows
}

func generatorOfStreetsNamedInsideTheirLocality(t *testing.T) *Generator {
	t.Helper()
	files := siblings()
	files["street.json"] = `{"format":"{name}","rows":"street.tsv","name":"name","parent":"locality","weight":"segments"}`
	return newGenerator(t, writeFiles(t, files), WithSeed(1))
}

// TestNamedTableWithoutAKeyResolvesInsideItsParent pins a table whose rows are
// told apart only by their parent: a name selects a row inside the parent pinned
// before it, an ambiguous one is listed by its parent's spelling, and a name
// repeating inside one parent row is a load error (see TestTableFences).
func TestNamedTableWithoutAKeyResolvesInsideItsParent(t *testing.T) {
	f := generatorOfStreetsNamedInsideTheirLocality(t)
	for path, want := range map[string]string{
		"street[Avenyn]":                                                   "Avenyn",
		"street[Avenyn].locality":                                          "L5",
		"locality[L7].street[Sandbyvägen]":                                 "Sandbyvägen",
		"locality[L7].street[Sandbyvägen].segments":                        "2",
		"municipality[0184].locality[Sandby].street[Sandbyvägen]":          "Sandbyvägen",
		"municipality[0184].locality[Sandby].street[Sandbyvägen].locality": "L8",
	} {
		t.Run(path, func(t *testing.T) {
			if got := fejktest.Fake(t, f, path); got != want {
				t.Errorf("Fake(%q) = %q, want %q", path, got, want)
			}
		})
	}
}

func TestNamedTableWithoutAKeyRefusesANameItsParentDoesNotSettle(t *testing.T) {
	f := generatorOfStreetsNamedInsideTheirLocality(t)
	for path, want := range map[string]string{
		"street[Sandbyvägen]":         "locality[L7].street[Sandbyvägen]",
		"locality[L1].street[Avenyn]": "not inside",
		"street[Kungsgatan]":          `"Kungsgatan"`,
	} {
		t.Run(path, func(t *testing.T) {
			if _, err := f.Fake(path); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("Fake(%q) = %v, want an error mentioning %s", path, err, want)
			}
		})
	}
}

func TestATemplateSelectsANameInsideAPinnedParent(t *testing.T) {
	f := generatorOfStreetsNamedInsideTheirLocality(t)
	if got := fejktest.FakeTemplate(t, f, `{/locality[L8].name}: {/locality[L8].street[Sandbyvägen].name}`); got != "Sandby: Sandbyvägen" {
		t.Fatalf("a name selected inside a pinned parent = %q", got)
	}
}

func underTheFolder(folder string, files map[string]string) map[string]string {
	out := map[string]string{}
	for name, body := range files {
		out[folder+"/"+name] = body
	}
	return out
}

// TestAmbiguousNameNamesARunnablePath pins what a shell user reads: each row is
// named as the path they can type, from the root, and the rows are listed plainly.
func TestAmbiguousNameNamesARunnablePath(t *testing.T) {
	files := underTheFolder("se", siblings())
	files["se/street.json"] = `{"format":"{name}","rows":"street.tsv","name":"name","parent":"locality","weight":"segments"}`
	f := newGenerator(t, writeFiles(t, files), WithSeed(1))
	_, err := f.Fake("se.street[Sandbyvägen]")
	if err == nil {
		t.Fatal("se.street[Sandbyvägen] resolved, though two rows carry that name")
	}
	for _, want := range []string{"se.locality[L7].street[Sandbyvägen]", "se.locality[L8].street[Sandbyvägen]"} {
		t.Run(want, func(t *testing.T) {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%v does not name %s", err, want)
			}
			if got := fejktest.Fake(t, f, want); got != "Sandbyvägen" {
				t.Errorf("Fake(%q) = %q, want the named path to run", want, got)
			}
		})
	}
	if strings.Contains(err.Error(), "[se.locality") {
		t.Errorf("%v lists the rows as a Go slice; separate them with commas", err)
	}
	if _, err := f.Fake("se.locality[Sandby]"); err == nil || !strings.Contains(err.Error(), "one of L7, L8") {
		t.Fatalf("se.locality[Sandby] = %v, want its keys listed plainly", err)
	}
}

// TestAStepSitsAtTheSegmentItConsumes holds a path's compiled steps to its segments.
func TestAStepSitsAtTheSegmentItConsumes(t *testing.T) {
	f := newGenerator(t, writeFiles(t, geo()), WithSeed(1))
	for _, path := range []string{
		"locality.code",
		"municipality.locality.name",
		"municipality[1281].locality.name",
		"municipality.locality[L4].name",
		"region.municipality.name",
		"region[12].locality[L4].name",
		"region[12].municipality[1281].locality.code",
		"region[12].name",
	} {
		t.Run(path, func(t *testing.T) {
			segs, err := grammar.SplitPath(path)
			if err != nil {
				t.Fatalf("SplitPath(%s) = %v", path, err)
			}
			tail := segs[1:]
			steps, err := load.CallerPathSteps(f.root.Children()[segs[0]], tail, nil)
			if err != nil {
				t.Fatalf("%s: callerPathSteps = %v", path, err)
			}
			eachStepConsumingASegment(steps, func(seg string, at int) {
				if at >= len(tail) || tail[at] != seg {
					t.Errorf("%s: step %q sits at %d, want the segment it consumes", path, seg, at)
				}
			})
		})
	}
}

func eachStepConsumingASegment(steps []tree.PathStep, check func(seg string, at int)) {
	for _, st := range steps {
		switch st.Kind {
		case tree.StepSelect:
			check("["+st.Name+"]", st.At)
		case tree.StepChild, tree.StepColumn:
			check(st.Name, st.At)
		}
	}
}

// TestCellReadsLoadAndRender reads what the TSVs below do not show: region 01's note holds
// {/addr} and 1280's holds {/addr.city}, and each read of a cell draws on its own.
func TestCellReadsLoadAndRender(t *testing.T) {
	cells := with(geo(), map[string]string{
		"addr.json":        `{"format":"{city}","city":["Lund","Malmö"]}`,
		"municipality.tsv": "code\tname\tregion\tpopulation\tnote\n0180\tStockholm\t01\t980000\t-\n0184\tSolna\t01\t85000\t-\n1280\tMalmö\t12\t360000\t{/addr.city}\n1281\tLund\t12\t130000\t-\n1480\tGöteborg\t14\t590000\t-\n",
		"region.tsv":       "code\tname\tpopulation\tnote\n01\tStockholms län\t2400000\t{/addr}\n12\tSkåne län\t1400000\t-\n14\tVästra Götalands län\t1750000\t-\n",
	})
	for _, x := range []string{`"{/region.note} {/municipality.note}"`, `"{/region}|{/municipality}"`} {
		t.Run(x, func(t *testing.T) {
			f, err := New(WithDataPath(writeFiles(t, with(cells, map[string]string{"x.json": x}))), WithSeed(1), onTestDay)
			if err != nil {
				t.Fatalf("New(%s) = %v, want the cells accepted", x, err)
			}
			fejktest.EachDraw(50, func() string { return fejktest.Fake(t, f, "x") }, func(string) {})
		})
	}
}

func TestDatatypeRefusesARowRead(t *testing.T) {
	for _, format := range []string{"{/region}", "{/region[01]}"} {
		t.Run(format, func(t *testing.T) {
			files := with(geo(), map[string]string{"row.json": `{"columns":{"col":{"format":"` + format + `","datatype":"integer"}}}`})
			want := `"{name}" renders a row of region, which is composed text`
			if _, err := New(WithSeed(1), onTestDay, WithDataPath(writeFiles(t, files))); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("%s: New = %v, want an error containing %q", format, err, want)
			}
		})
	}
}

func TestACellErrorNamesItsPathAndLine(t *testing.T) {
	files := map[string]string{
		"g/t.json": `{"format":"{a}","rows":"t.tsv","key":"a"}`,
		"g/t.tsv":  "a\tb\nx\t-\ny\t{/nope}\n",
	}
	want := "g.t.b, line 3: reference {/nope}"
	if _, err := New(WithSeed(1), onTestDay, WithDataPath(writeFiles(t, files))); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("a cell's bad reference: New = %v, want it to contain %q", err, want)
	}
}

func TestATableFormatErrorNamesItsPath(t *testing.T) {
	files := map[string]string{
		"g/t.json": `{"format":"{a} {/nope}","rows":"t.tsv","key":"a"}`,
		"g/t.tsv":  "a\tb\nx\t-\ny\t-\n",
	}
	want := "g.t: reference {/nope}"
	if _, err := New(WithSeed(1), onTestDay, WithDataPath(writeFiles(t, files))); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("a format's bad reference: New = %v, want it to contain %q", err, want)
	}
}

func TestASelectorErrorNamesItsTable(t *testing.T) {
	f := newGenerator(t, writeFiles(t, geo()), WithSeed(1))
	for path, want := range map[string]string{
		"region[99]":       `no row of region has key or name "99"`,
		"locality[Sandby]": `"Sandby" names 2 rows of locality; select one by key, one of L7, L8, or select it inside its municipality`,
	} {
		t.Run(path, func(t *testing.T) {
			if _, err := f.Fake(path); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("Fake(%s) = %v, want it to contain %q", path, err, want)
			}
		})
	}
}

func TestASelectorErrorOnAShippedTableNamesItsNamespace(t *testing.T) {
	shipped, err := New(withShipped(), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	want := `no row of misc.territory has key or name "ZZZ"`
	if _, err := shipped.Fake("misc.territory[ZZZ]"); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("Fake(misc.territory[ZZZ]) = %v, want it to contain %q", err, want)
	}
}
