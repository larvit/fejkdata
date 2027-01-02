package fejkdata

import (
	"cmp"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// poolGrammar writes columns from a small grammar of reads over poolTables, each from rng's
// draws: lists, weights, repeats, where clauses, names and tables.
type poolGrammar struct {
	rng   *rand.Rand
	names int // the reads written so far: each read numbers its fields and its name by it
}

// fieldReads read the field $f, and some the field $g or the name $k.
var fieldReads = []string{
	`{$f}`,
	`{$f|$g}`,
	`{$f where length 1}`,
	`{$f where length 1 to 2}`,
	`{$f where not 'a'}`,
	`{$f where not 'a' else 'z'}`,
	`{$f where not containing 'a'}`,
	`{$f as $k}{$k}`,
	`{$f as $k}{$k}{$k}`,
	`{$f as $k}{$g where not $k else 'z'}`,
	`{$f as $k}{$g where not containing $k else 'z'}`,
	`{$f as $k}{$k}{$g where not containing $k else 'z'}`,
	`{$f where length 1 as $k}{$k}`,
}

// tableReads read a category of poolTables, and some bind the name $k.
var tableReads = []string{
	`{/letters}`,
	`{/letters unique 2 as $k}{$k[1]}{$k[2]}`,
	`{/plain}`,
	`{/plain.code}`,
	`{/plain where length 6}`,
	`{/plain as $k}{$k.name}{$k.code}`,
	`{/lettered}`,
	`{/foreign}`,
	`{/cells}`,
	`{/cells.code}`,
	`{/cells as $k}{$k}{$k.code}`,
	`{/unread}`,
	`{/twice}`,
	`{/weighed}`,
	`{/weighed.code}`,
	`{/weighed as $k}{$k}`,
	`{/idle}`,
	`{/idle.code}`,
	`{/idle as $k}{$k}`,
	`{/picked[Beta].code}`,
	`{/self}`,
	`{/either}`,
}

func (g *poolGrammar) pick(of ...string) string { return of[g.rng.IntN(len(of))] }

// read is the tokens of one read, and the fields it reads, each spelled as `,"name":value`.
func (g *poolGrammar) read(depth int) (tokens, fields string) {
	g.names++
	n := strconv.Itoa(g.names)
	shape := g.pick(tableReads...)
	if g.rng.IntN(2) == 0 {
		shape = g.pick(fieldReads...)
	}
	for _, field := range []string{"f", "g"} {
		if strings.Contains(shape, "$"+field) {
			fields += `,"` + field + n + `":` + g.list(depth)
		}
	}
	return strings.NewReplacer("$f", "f"+n, "$g", "g"+n, "$k", "k"+n).Replace(shape), fields
}

// list is a list of one to five items, the first of them unweighted, so that one can be drawn.
func (g *poolGrammar) list(depth int) string {
	items := []string{g.value(depth)}
	for range g.rng.IntN(3) {
		items = append(items, `{"format":`+g.text()+`,"weight":`+g.pick("0", "1", "3")+`}`, g.value(depth))
	}
	return "[" + strings.Join(items[:1+g.rng.IntN(len(items))], ",") + "]"
}

// value is a list's item: a text, one of tableReads, or above depth 0 a template.
func (g *poolGrammar) value(depth int) string {
	switch n := g.rng.IntN(6); {
	case n == 0 && depth > 0:
		return g.template(depth - 1)
	case n == 1:
		g.names++
		return `"` + strings.ReplaceAll(g.pick(tableReads...), "$k", "k"+strconv.Itoa(g.names)) + `"`
	}
	return g.text()
}

// text is one of a few short texts, so that two paths often print one text.
func (g *poolGrammar) text() string { return g.pick(`"a"`, `"b"`, `"ab"`, `"ba"`, `"c"`) }

// template is a template of one or two reads. One template in three carries a repeat.
func (g *poolGrammar) template(depth int) string {
	format, fields := g.read(depth)
	if g.rng.IntN(2) == 0 {
		tokens, more := g.read(depth)
		format, fields = format+g.pick("", "-")+tokens, fields+more
	}
	repeat := g.pick("", "", "", "", "", "", `,"repeat":0`, `,"repeat":1`, `,"repeat":2,"separator":"+"`)
	return `{"format":"` + format + `"` + fields + repeat + `}`
}

// csvRows is the lines of a csv run after its header.
func csvRows(out string) []string {
	lines := strings.Split(out, "\n")
	return lines[1 : len(lines)-1]
}

// rowSet is the different lines of a csv run after its header.
func rowSet(out string) map[string]bool {
	set := map[string]bool{}
	for _, row := range csvRows(out) {
		set[row] = true
	}
	return set
}

// poolCounted is the refusal of a unique run of too many rows, with the count it names.
var poolCounted = regexp.MustCompile(`prints (at most )?(\d+) values`)

// checkPool compares column's pool as a unique column with what 2000 seeded draws of it print
// without "unique". It fails where the count is below the values printed. Where the load lists
// the pool, it also fails where a draw prints a value the listing lacks, or the listing holds a
// value no draw printed. It returns how the load took the column: "listed", "counted", "refused"
// where the load cannot count it, or "unloaded" where the grammar wrote a where clause no load
// takes: one over values not fixed at load, or one that no value passes.
func checkPool(t *testing.T, dir, column string) string {
	t.Helper()
	g := newGenerator(t, dir, WithSeed(7))
	var draws strings.Builder
	if _, err := g.Write(&draws, uniqueColumn(column, 2000)); err != nil {
		if !strings.Contains(err.Error(), "where clause") {
			t.Errorf("%s: %v, want it to load, or a where clause refused", column, err)
		}
		return "unloaded"
	}
	printed := rowSet(draws.String())
	unique := strings.TrimSuffix(column, "}") + `,"unique":true}`
	_, err := g.Write(io.Discard, uniqueColumn(unique, 1<<22))
	m := poolCounted.FindStringSubmatch(fmt.Sprint(err))
	if m == nil {
		if !strings.Contains(fmt.Sprint(err), "the load cannot count") {
			t.Errorf("%s: a unique run of %d rows: %v, want a refusal that names the count or says the load cannot count", column, 1<<22, err)
		}
		return "refused"
	}
	count, _ := strconv.Atoi(m[2])
	if count < len(printed) {
		t.Errorf("%s: counts %d values, and seeded draws print %d", column, count, len(printed))
	}
	if m[1] != "" {
		return "counted"
	}
	wantListed(t, column, rowSet(written(t, g, uniqueColumn(unique, count))), printed)
	return "listed"
}

// wantListed wants listed, every value a unique column deals, to be the values printed.
func wantListed(t *testing.T, column string, listed, printed map[string]bool) {
	t.Helper()
	for row := range listed {
		if !printed[row] {
			t.Errorf("%s: lists %q, which no seeded draw prints", column, row)
		}
	}
	for row := range printed {
		if !listed[row] {
			t.Errorf("%s: a seeded draw prints %q, which the listing lacks", column, row)
		}
	}
}

func TestUniqueColumnCountsAndListsWhatSeededDrawsPrint(t *testing.T) {
	t.Parallel()
	dir := poolTables(t)
	g := &poolGrammar{rng: rand.New(rand.NewPCG(1, 2))}
	took := map[string]int{}
	for range 300 {
		took[checkPool(t, dir, g.template(2))]++
	}
	t.Logf("of 300 columns: %v", took)
	for _, how := range []string{"listed", "counted"} {
		if took[how] < 50 {
			t.Errorf("%d of 300 columns were %s, want at least 50: the grammar no longer reaches that side of the pool", took[how], how)
		}
	}
}

// oddsTables is a data folder of the tables whose reads the load weighs: with weights, with a
// column the format doesn't read, with a cell read twice, with a format that reads its row beside
// another category, with a format that reads two columns of its row beside one, with a format that
// reads a column of its row through a transform or in an alternative beside another category, with
// a row a selector picks, linked to a parent, and weighted under a weighted parent, both with a row
// of weight 0 whose cell draws a number. Of the 20 areas, the one under zone Y weighs ten times any
// of the 19 under zone Z, and each area holds one spot.
func oddsTables(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	areas, spots := "code\tzone\tw\nA0\tY\t10\n", "name\tarea\nS0\tA0\n"
	for i := 1; i <= 19; i++ {
		areas += fmt.Sprintf("A%d\tZ\t1\n", i)
		spots += fmt.Sprintf("S%d\tA%d\n", i, i)
	}
	for name, content := range map[string]string{
		"letters.json":        `["a","b","c","d"]`,
		"heavy.json":          `{"rows":"heavy.tsv","format":"{code}","weight":"w"}`,
		"sized.json":          `{"rows":"sized.tsv","format":"{code}","weight":"w"}`,
		"sized.tsv":           "code\tsize\tw\nA\t1\t5\nB\t2\t1\nC\t3\t1\nD\t3\t1\n",
		"heavy.tsv":           "code\tw\nX\t7\nY\t3\nZ\t0\n",
		"spare.json":          `{"rows":"spare.tsv","format":"{code}","weight":"w"}`,
		"spare.tsv":           "code\tnote\tw\nX\t{int(1,9)}\t7\nY\t2\t3\n",
		"twice.json":          `{"rows":"twice.tsv","format":"{code}{code}"}`,
		"twice.tsv":           "name\tcode\nAlfa\t{/letters}\nBeta\tZ\n",
		"lettered-heavy.json": `{"rows":"heavy.tsv","format":"{code} {/letters}","weight":"w"}`,
		"paired.json":         `{"rows":"paired.tsv","format":"{code}{name} {/letters}","weight":"w"}`,
		"paired.tsv":          "code\tname\tw\nX\tx\t7\nY\ty\t3\n",
		"slugged.json":        `{"rows":"paired.tsv","format":"{slugify(name)}{code}"}`,
		"slugged-heavy.json":  `{"rows":"paired.tsv","format":"{slugify(name)}{code}","key":"code","weight":"w"}`,
		"spelled.json":        `{"rows":"paired.tsv","format":"{name|/letters}","weight":"w"}`,
		"spelled-code.json":   `{"rows":"paired.tsv","format":"{name|/letters} {code}","weight":"w"}`,
		"picked.json":         `{"rows":"picked.tsv","format":"{code}","key":"name","weight":"w"}`,
		"picked.tsv":          "name\tcode\tw\nAlfa\t1\t1\nBeta\t{/letters}\t0\n",
		"region.json":         `{"rows":"region.tsv","format":"{code}","key":"code","weight":"w"}`,
		"region.tsv":          "code\tw\nA\t9\nB\t1\n",
		"town.json":           `{"rows":"town.tsv","format":"{name}","parent":"region"}`,
		"town.tsv":            "name\tregion\na1\tA\nb1\tB\nb2\tB\nb3\tB\nb4\tB\nb5\tB\nb6\tB\nb7\tB\nb8\tB\nb9\tB\n",
		"post.json":           `{"rows":"post.tsv","format":"{slugify(name)}{code}","parent":"region"}`,
		"post.tsv":            "name\tcode\tregion\na\t1\tA\nb\t2\tB\nc\t3\tB\nd\t4\tB\n",
		"duplex.json":         `{"rows":"duplex.tsv","format":"{one}{two}","key":"code","weight":"w"}`,
		"duplex.tsv":          "code\tone\ttwo\tw\nP\ta\tx\t9\nQ\td\t7\t1\n",
		"tail.json":           `{"rows":"tail.tsv","format":"{one}{two}","parent":"region","weight":"w"}`,
		"tail.tsv":            "one\ttwo\tregion\tw\nx\ty\tA\t5\na\tx\tB\t3\nd\t7\tB\t1\n",
		"tip.json":            `{"rows":"tip.tsv","format":"{one}{/end}","parent":"region"}`,
		"tip.tsv":             "one\tregion\na\tA\nd\tB\nb\tB\n",
		"tailed.json":         `{"rows":"tailed.tsv","format":"{one}{/end}","weight":"w"}`,
		"tailed.tsv":          "one\tw\na\t3\nb\t1\n",
		"end.json":            `["x","Z"]`,
		"hop.json":            `{"rows":"hop.tsv","format":"{code}","key":"code"}`,
		"hop.tsv":             "code\tto\tend\nP\t{/hop[Q].end}x\tb\nQ\ty\ta\n",
		"zone.json":           `{"rows":"zone.tsv","format":"{code}","key":"code","weight":"w"}`,
		"zone.tsv":            "code\tw\nY\t1\nZ\t1\n",
		"area.json":           `{"rows":"area.tsv","format":"{code}","key":"code","parent":"zone","weight":"w"}`,
		"area.tsv":            areas,
		"spot.json":           `{"rows":"spot.tsv","format":"{name}","parent":"area"}`,
		"spot.tsv":            spots,
		"grp.json":            `{"rows":"grp.tsv","format":"{code}","key":"code"}`,
		"duo.json":            `{"rows":"mem.tsv","format":"{name}{grp} {/letters}","key":"name","parent":"grp"}`,
		"grp.tsv":             "code\nG1\nG2\n",
		"mem.json":            `{"rows":"mem.tsv","format":"{name}","key":"name","parent":"grp"}`,
		"wk.json":             `{"rows":"wk.tsv","format":"{name}","parent":"mem","weight":"w"}`,
		"wk.tsv":              "name\tmem\tw\nq1\tm1\t100\nq2\tm1\t1\nq3\tm2\t1\nq4\tm2\t0\nq5\tm2\t10\nq6\tm3\t1\nq7\tm4\t1\nq8\tm5\t1\n",
		"sib.json":            `{"rows":"sib.tsv","format":"{name}","key":"name","parent":"grp"}`,
		"sib.tsv":             "name\tgrp\ns1\tG1\ns2\tG1\ns3\tG2\n",
		"sk.json":             `{"rows":"sk.tsv","format":"{name}","parent":"sib"}`,
		"sk.tsv":              "name\tsib\nx1\ts1\nx2\ts2\nx3\ts3\n",
		"sl.json":             `{"rows":"sl.tsv","format":"{name}","parent":"sib"}`,
		"sl.tsv":              "name\tsib\ny1\ts1\ny2\ts2\ny3\ts3\n",
		"mem.tsv":             "name\tgrp\nm1\tG1\nm2\tG1\nm3\tG2\nm4\tG2\nm5\tG2\n",
		"kid.json":            `{"rows":"kid.tsv","format":"{name}","parent":"mem"}`,
		"kid.tsv":             "name\tmem\nk1\tm1\nk2\tm2\nk3\tm2\nk4\tm3\nk5\tm3\nk6\tm4\nk7\tm4\nk8\tm5\nk9\tm5\n",
		"wp.json":             `{"rows":"wp.tsv","format":"{name}","key":"code","weight":"w"}`,
		"wp.tsv":              "code\tname\tw\nP1\tp1\t3\nP2\tp2\t1\nP3\t{int(1,9)}\t0\n",
		"wc.json":             `{"rows":"wc.tsv","format":"{name}","parent":"wp","weight":"w"}`,
		"wc.tsv":              "name\twp\tw\nc1\tP1\t1\nc2\tP1\t1\n{int(1,9)}\tP1\t0\nc3\tP2\t1\nc4\tP3\t1\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// likeliestPrinted is how many of the likeliest texts of rows hold share of them, the last one
// counted by the part of it within share.
func likeliestPrinted(rows []string, share float64) float64 {
	counts := map[string]int{}
	for _, r := range rows {
		counts[r]++
	}
	odds := make([]float64, 0, len(counts))
	for _, c := range counts {
		odds = append(odds, float64(c)/float64(len(rows)))
	}
	slices.SortFunc(odds, func(a, b float64) int { return cmp.Compare(b, a) })
	held := 0.0
	for i, o := range odds {
		if held+o > share {
			return float64(i) + (share-held)/o
		}
		held += o
	}
	return math.Inf(1)
}

// runTaken is the refusal of a unique run of too many rows, with the rows it takes.
var runTaken = regexp.MustCompile(`takes at most (\d+)`)

// weighed is how many of the likeliest values of read hold three quarters of its draws, as the
// load weighs them: the rows a unique run of read beside largePool's 90 000 even values takes,
// over 90 000.
func weighed(t *testing.T, dir, read, fields string) float64 {
	t.Helper()
	_, err := newGenerator(t, dir).Write(io.Discard, uniqueColumn(besideALargePool(read, fields), 1<<22))
	m := runTaken.FindStringSubmatch(fmt.Sprint(err))
	if m == nil {
		t.Fatalf("a unique run of %d rows: %v, want a refusal that names the rows a run takes", 1<<22, err)
	}
	rows, _ := strconv.Atoi(m[1])
	return float64(rows-1) / 90000
}

// It doesn't call t.Parallel, so its parallel cases run before the package's parallel tests.
// Among them, the cases would wait for a CPU and it would take over three seconds. Valid while
// its cases call t.Parallel.
func TestUniqueColumnWeighsEachKindOfReadAsSeededDrawsPrintIt(t *testing.T) {
	dir := oddsTables(t)
	weighted := `[{"format":"x","weight":7},{"format":"y","weight":2},"z"]`
	people := `,"v":[{"format":"{first} {last}","first":["a"],"last":["x"]},{"format":"{first} {last}","first":["b","c"],"last":["y","z"]}]`
	nested := `,"u":[[{"format":"-","first":["a"],"last":["x"]},{"format":"-","first":["b"],"last":["y"]}],[{"format":"-","first":["c"],"last":["z"]},{"format":"-","first":["d"],"last":["w"]}]]`
	nestedMid := strings.ReplaceAll(nested, `"last"`, `"mid":["1","2"],"last"`)
	sexes := `,"v":[{"format":"{first}","sex":["m","f"],"first":["a"]}]`
	sixSexes := `,"v":[{"format":"{first}","sex":["1","2","3","4","5","6"],"first":["a","b"]}]`
	for name, c := range map[string]struct {
		read, fields string
		// exact is set where the load weighs the read's values as a draw does, and bound where
		// it weighs them as a draw does or less evenly. Where neither is set, the load weighs them
		// as a draw does or more evenly.
		exact, bound bool
	}{
		"an item's weight":                                                                                                          {`{w}`, `,"w":` + weighted, true, false},
		"a repeat of 0 prints one text":                                                                                             {`{t}{w}`, `,"t":[{"format":"{v}","v":["p","q"],"repeat":0}],"w":` + weighted, true, false},
		"an item of weight 0 is never drawn":                                                                                        {`{w}`, `,"w":["x","y",{"format":"z","weight":0},{"format":"u","weight":4}]`, true, false},
		"a table's row weights":                                                                                                     {`{/heavy}`, ``, true, false},
		"a column the format doesn't read":                                                                                          {`{/spare}`, ``, true, false},
		"a template cell read twice draws twice":                                                                                    {`{/twice}`, ``, true, false},
		"a name's bind prints where it is read":                                                                                     {`{w as k}{k}`, `,"w":` + weighted, true, false},
		"a name read twice prints one value twice":                                                                                  {`{w as k}{k}{k}`, `,"w":` + weighted, true, false},
		"a format reads its row beside a category":                                                                                  {`{/lettered-heavy}`, ``, true, false},
		"a table row read through a name":                                                                                           {`{/heavy as r}{r}`, ``, true, false},
		"alternatives are drawn evenly":                                                                                             {`{v|w}`, `,"v":["a","b"],"w":["x","y","z"]`, true, false},
		"a where clause keeps the odds it passes":                                                                                   {`{w where length 1}`, `,"w":[{"format":"x","weight":7},{"format":"y","weight":2},"z","zz"]`, true, false},
		"a where clause that reads a name":                                                                                          {`{m as k}{w where length 1 to k}`, `,"m":["1"],"w":` + weighted, false, false},
		"a where clause's fallback":                                                                                                 {`{v as k}{w where not k else 'none'}`, `,"v":["x","y"],"w":` + weighted, false, true},
		"a unique draw's second member":                                                                                             {`{w where length 1 unique 2 as k}{k[2]}`, `,"w":` + weighted, false, true},
		"a selected row":                                                                                                            {`{/picked[Beta].code}`, ``, true, false},
		"a name bound to a selected row":                                                                                            {`{/picked[Beta] as r}{r.code}`, ``, true, false},
		"a linked row under its parent":                                                                                             {`{/region.town}`, ``, true, false},
		"a linked row under a name's parent row":                                                                                    {`{/town as t}{t..region.town}`, ``, true, false},
		"a where clause that leaves out a name":                                                                                     {`{v as k}{w where not k}`, `,"v":["x","y"],"w":` + weighted, false, true},
		"a where clause that leaves out a part":                                                                                     {`{v as k}{w where not containing k}`, `,"v":["x","y"],"w":` + weighted, false, false},
		"a where clause that leaves out a name of several copies":                                                                   {`{v as k}{w where not k}`, `,"v":["a","z"],"w":["a","a","a","b","c","d"]`, false, true},
		"a unique draw's second member of many":                                                                                     {`{/letters unique 2 as k}{k[2]}`, ``, false, true},
		"a unique draw's third member":                                                                                              {`{w unique 3 as k}{k[3]}`, `,"w":` + weighted, false, true},
		"a read that lands on two variants":                                                                                         {`{v.name}`, `,"v":[{"format":"{name}","name":["a"],"weight":3},{"format":"{name}","name":["x","y","z"]}]`, true, false},
		"a read that passes two choices":                                                                                            {`{v.p.name}`, `,"v":[{"format":"{p.name}","p":[{"format":"{name}","name":["x"]},{"format":"{name}","name":["y"]},{"format":"{name}","name":["z"]}]},{"format":"{p.name}","p":[{"format":"{name}","name":["a"]}],"weight":3}]`, true, false},
		"a read that passes two weighted choices":                                                                                   {`{v.p.name}`, `,"v":[{"format":"{p.name}","p":[{"format":"{name}","name":["x"],"weight":2},{"format":"{name}","name":["y"]},{"format":"{name}","name":["z"]}]},{"format":"{p.name}","p":[{"format":"{name}","name":["a"]}],"weight":3}]`, true, false},
		"a weighted row under a name's parent row":                                                                                  {`{/area as r}{r..zone.area}`, ``, true, false},
		"a name's parent row":                                                                                                       {`{/area as r}{r..zone.code}`, ``, true, false},
		"a row under a selected row's parent row":                                                                                   {`{/area[A3]..zone.area}`, ``, true, false},
		"a row under a drawn row's parent row":                                                                                      {`{/town..region.town}`, ``, true, false},
		"a row under a weighted drawn row's parent row":                                                                             {`{/area..zone.area}`, ``, true, false},
		"a drawn row's parent row's parent row":                                                                                     {`{/spot..area..zone.code}`, ``, true, false},
		"a row under a drawn row's parent row's parent row":                                                                         {`{/spot..area..zone.area}`, ``, true, false},
		"a format reads two columns of its row":                                                                                     {`{/paired}`, ``, true, false},
		"a transform of a column beside another column of its row":                                                                  {`{/slugged}`, ``, true, false},
		"a transform of a column beside another column of a weighted row":                                                           {`{/slugged-heavy}`, ``, true, false},
		"a transform of a column beside another column of a selected row":                                                           {`{/slugged-heavy[Y]}`, ``, true, false},
		"a transform of a column beside another column of a row under its parent row":                                               {`{/region.post}`, ``, true, false},
		"a transform of a column beside another column of a row under a selected row":                                               {`{/region[B].post}`, ``, true, false},
		"an alternative of a column of its row and another category":                                                                {`{/spelled}`, ``, true, false},
		"an alternative of a column of its row and another category beside another column":                                          {`{/spelled-code}`, ``, true, false},
		"an only child under a drawn parent":                                                                                        {`{/area.spot}`, ``, true, false},
		"a row two generations down":                                                                                                {`{/zone.spot}`, ``, true, false},
		"a row two generations below a name":                                                                                        {`{/zone as z}{z.spot}`, ``, true, false},
		"a row down two links":                                                                                                      {`{/zone.area.spot}`, ``, true, false},
		"a linked table drawn whole":                                                                                                {`{/town}`, ``, true, false},
		"two fields of a name's variant":                                                                                            {`{v as p}{p.first}{p.last}`, people, true, false},
		"two fields of a name's weighted variant":                                                                                   {`{v as p}{p.first}{p.last}`, `,"v":[{"format":"{first}","first":["a","b"],"last":["x","y"],"weight":3},{"format":"{first}","first":["c"],"last":["z"]},{"format":"{first}","first":["q"],"last":["q"],"weight":0}]`, true, false},
		"a whole read of a name after a read of its field":                                                                          {`{v as p}{p.sex}{p}`, `,"v":[{"format":"{first}","sex":["m"],"first":["a"]},{"format":"{first}","sex":["f"],"first":["b","c"]}]`, true, false},
		"a whole read of a name after a read of a field it prints":                                                                  {`{w as p}{p.first}{p}`, `,"w":[{"format":"{first}{last}","first":["a","b"],"last":["x","y"]}]`, true, false},
		"a name's field read in an item of a choice":                                                                                {`{v as p}{p.first}{w}`, people + `,"w":[{"format":"{p.last}"},{"format":"-{p.last}"}]`, true, false},
		"a name's field read in one of two alternatives":                                                                            {`{v as p}{p.first}{p.last|p.first}`, people, true, false},
		"two fields of each of two names":                                                                                           {`{v as p}{v as q}{p.first}{q.first}{p.last}{q.last}`, people, true, false},
		"a row among several under a name's parent row after a cell of the name's row":                                              {`{/mem as t}{t.name}{t..grp.mem}`, ``, true, false},
		"a cell of a name's row after a row among several under its parent row":                                                     {`{/mem as t}{t..grp.mem}{t.name}`, ``, true, false},
		"a row among several under a name's parent row":                                                                             {`{/mem as t}{t..grp.mem}`, ``, true, false},
		"a row under a name's parent row, then its cell":                                                                            {`{/mem as t}{t..grp.sib}{t..grp.sib.name}`, ``, true, false},
		"a cell of a row under a name's parent row, then the row":                                                                   {`{/mem as t}{t..grp.sib.name}{t..grp.sib}`, ``, false, true},
		"a row under a name of a parent row, then its cell":                                                                         {`{/mem..grp as t}{t.sib}{t.sib.name}`, ``, true, false},
		"a cell of a row under a name of a parent row, then the row":                                                                {`{/mem..grp as t}{t.sib.name}{t.sib}`, ``, false, true},
		"a row under a selected row's parent row, then its cell":                                                                    {`{/mem[m2] as t}{t..grp.mem}{t..grp.mem.name}`, ``, true, false},
		"a cell of a row under a selected row's parent row, then the row":                                                           {`{/mem[m2] as t}{t..grp.mem.name}{t..grp.mem}`, ``, false, true},
		"a selected row's cell, then a row under its parent row and that row's cell":                                                {`{/mem[m2] as t}{t.name}{t..grp.mem}{t..grp.mem.name}`, ``, true, false},
		"a row among several under the parent row of a name's linked row, after its cell":                                           {`{/grp.mem as t}{t.name}{t..grp.mem}`, ``, true, false},
		"a cell of a name's row after a cell two rows above it":                                                                     {`{/kid as k}{k.name}{k..mem..grp.code}`, ``, true, false},
		"a cell one row above a name's row after a row drawn under the row two above":                                               {`{/kid as k}{k..mem.name}{k..mem..grp.mem}`, ``, true, false},
		"a row two tables under a name's row after a cell of the name's row":                                                        {`{/grp as g}{g.code}{g.mem.kid}`, ``, true, false},
		"a row under a name's row and a row under that one":                                                                         {`{/grp as g}{g.mem}{g.mem.kid}`, ``, true, false},
		"a cell of a row under a name's row, a row under that one and the name's own cell":                                          {`{/grp as g}{g.mem.name}{g.mem.kid}{g.code}`, ``, true, false},
		"two fields of a name's one variant beside a whole read after a field it prints":                                            {`{u as p}{p.first}{p.last}{p.sub.x}{p.sub}`, `,"u":[{"format":"-","first":["a","b"],"last":["x","y"],"sub":[{"format":"{x}","x":["m","n"]}]}]`, true, false},
		"a field of a name's variant beside a field of an item under it":                                                            {`{u as p}{p.first}{p.box.last}`, `,"u":[{"format":"-","first":["a"],"box":[{"format":"-","last":["x"],"size":["1"]},{"format":"-","last":["y"],"size":["2"]}]},{"format":"-","first":["b"],"box":[{"format":"-","last":["z"],"size":["3"]},{"format":"-","last":["w"],"size":["4"]}]}]`, true, false},
		"two fields of an item under a name's variant before a field of the variant":                                                {`{u as p}{p.box.last}{p.box.size}{p.first}`, `,"u":[{"format":"-","first":["a"],"box":[{"format":"-","last":["x"],"size":["1"]},{"format":"-","last":["y"],"size":["2"]}]},{"format":"-","first":["b"],"box":[{"format":"-","last":["z"],"size":["3"]},{"format":"-","last":["w"],"size":["4"]}]}]`, true, false},
		"a row under a name's linked row after a cell of the name's row":                                                            {`{/grp.mem as t}{t.name}{t.kid}`, ``, true, false},
		"a row under the row a name holds under a selected row, after its cell":                                                     {`{/grp[G2].mem as t}{t.name}{t.kid}`, ``, true, false},
		"a row under the selected parent row of a name's row, after its cell":                                                       {`{/grp[G2].mem as t}{t.name}{t..grp.mem}`, ``, true, false},
		"a row under the row a name draws anew under its parent row, after its cell":                                                {`{/mem..grp.mem as t}{t.name}{t.kid}`, ``, true, false},
		"a weighted row two tables under a name's row after a cell of the name's row":                                               {`{/grp as g}{g.code}{g.mem.wk}`, ``, true, false},
		"two items under a name's variant, each read at two levels":                                                                 {`{u as p}{p.a.x}{p.a.c}{p.b.x}{p.b.c}`, `,"u":[{"format":"-","a":[{"format":"-","x":["1"],"c":["i","j"]},{"format":"-","x":["2"],"c":["k","l"]}],"b":[{"format":"-","x":["3"],"c":["m","n"]},{"format":"-","x":["4"],"c":["o","q"]}]}]`, false, true},
		"a row under the row a selector gives a name, after a cell of it":                                                           {`{/mem[m3] as t}{t.name}{t.kid}`, ``, true, false},
		"a row under a selected name's row beside a row under its parent row":                                                       {`{/mem[m3] as t}{t.kid}{t..grp.mem}`, ``, true, false},
		"a row whose format reads two cells and a category, under a name's row after a cell of it":                                  {`{/grp as g}{g.code}{g.duo}`, ``, true, false},
		"a cell of a name's row after a row whose format reads two cells and a category, under its parent row":                      {`{/duo as d}{d..grp.duo}{d.name}`, ``, true, false},
		"two rows under one row under a name's row beside a row under another":                                                      {`{/grp as g}{g.mem.kid}{g.mem.wk}{g.sib.sk}`, ``, true, false},
		"a field of an item under a name's variant before a field of the variant, where the variants hold 3 items and 1":            {`{u as p}{p.box.last}{p.first}`, `,"u":[{"format":"-","first":["a","b","c","d"],"box":[{"format":"-","last":["x"]},{"format":"-","last":["y"]},{"format":"-","last":["z"]}]},{"format":"-","first":["e"],"box":[{"format":"-","last":["w"]}]}]`, true, false},
		"two rows at two levels under the row a selector gives a name":                                                              {`{/grp[G1] as g}{g.mem.name}{g.mem.kid}`, ``, false, true},
		"two rows under a row drawn anew under a name's parent row":                                                                 {`{/mem as t}{t..grp.mem.name}{t..grp.mem.kid}`, ``, false, true},
		"two rows under each of two rows under a name's row":                                                                        {`{/grp as g}{g.mem.kid}{g.mem.wk}{g.sib.sk}{g.sib.sl}`, ``, false, true},
		"a row under a name's parent row after a cell of the name's row":                                                            {`{/region.town as t}{t.name}{t..region.town}`, ``, true, false},
		"a cell of a name's row after a row under its parent row":                                                                   {`{/region.town as t}{t..region.town}{t.name}`, ``, true, false},
		"a cell of a name's parent row's parent row after a cell of the name's row":                                                 {`{/spot as s}{s.name}{s..area..zone.code}`, ``, true, false},
		"a row under a name's row after a cell of the row":                                                                          {`{/zone as z}{z.code}{z.area}`, ``, true, false},
		"a row two tables under a name's row after a cell of the row between them":                                                  {`{/zone as z}{z.area.code}{z.spot}`, ``, true, false},
		"two cells of a row under a name's row":                                                                                     {`{/zone as z}{z.area.code}{z.area.zone}`, ``, false, true},
		"two rows under a name's row":                                                                                               {`{/zone as z}{z.area}{z.spot}`, ``, true, false},
		"a name's row read whole after a cell of its parent row":                                                                    {`{/mem as t}{t..grp.code}{t}`, ``, true, false},
		"a name's row read whole after a row under its parent row":                                                                  {`{/mem as t}{t..grp.mem}{t}`, ``, true, false},
		"a name's row read whole after a row under it":                                                                              {`{/mem as t}{t.kid}{t}`, ``, true, false},
		"a name's top row read whole after a row under it":                                                                          {`{/grp as g}{g.mem}{g}`, ``, true, false},
		"a name's top row read whole before a row under it":                                                                         {`{/grp as g}{g}{g.mem}`, ``, true, false},
		"a name's row read whole between a row under it and a cell it prints":                                                       {`{/grp as g}{g.mem}{g}{g.code}`, ``, true, false},
		"a name's row read whole after a weighted row under its parent row":                                                         {`{/kid as k}{k..mem.wk}{k}`, ``, true, false},
		"two fields of a name's variant of a choice nested in a choice":                                                             {`{u as p}{p.first}{p.last}`, nested, true, false},
		"three fields of a name's variant of a nested choice, one of them a choice":                                                 {`{u as p}{p.first}{p.last}{p.mid}`, nestedMid, true, false},
		"a name read whole after a field its format doesn't print":                                                                  {`{v as p}{p.sex}{p}`, sexes, true, false},
		"a field a name's format doesn't print after the name read whole":                                                           {`{v as p}{p}{p.sex}`, sexes, true, false},
		"a name read whole after a field of six values its format doesn't print":                                                    {`{v as p}{p.sex}{p}`, sixSexes, true, false},
		"a field of six values a name's format doesn't print after the name read whole":                                             {`{v as p}{p}{p.sex}`, sixSexes, true, false},
		"two rows of two tables under a name's parent row":                                                                          {`{/mem as t}{t..grp.mem}{t..grp.sib}`, ``, true, false},
		"two rows of two tables under a name's parent row, then a cell of the name's row":                                           {`{/mem as t}{t..grp.mem}{t..grp.sib}{t.name}`, ``, true, false},
		"a cell of a name's row, then two rows of two tables under its parent row":                                                  {`{/mem as t}{t.name}{t..grp.mem}{t..grp.sib}`, ``, true, false},
		"rows under a name's grandparent row and parent row, then a cell of the name's row":                                         {`{/kid as k}{k..mem..grp.sib}{k..mem.wk}{k.name}`, ``, true, false},
		"a cell of a name's row, then rows under its grandparent row and parent row":                                                {`{/kid as k}{k.name}{k..mem..grp.sib}{k..mem.wk}`, ``, true, false},
		"a name's top row read whole before a cell of a row under it and a row under that one":                                      {`{/grp as g}{g}{g.mem.name}{g.mem.kid}`, ``, true, false},
		"a name's top row read whole after a cell of a row under it and a row under that one":                                       {`{/grp as g}{g.mem.name}{g.mem.kid}{g}`, ``, true, false},
		"a name's row read whole after a cell of its parent row and the parent row read whole":                                      {`{/mem as t}{t..grp.code}{t..grp}{t}`, ``, true, false},
		"a name's row read whole after its parent row read whole and a weighted row under it":                                       {`{/kid as k}{k..mem}{k..mem.wk}{k}`, ``, true, false},
		"a name's row read whole before its grandparent row and a weighted row under its parent":                                    {`{/kid as k}{k}{k..mem..grp}{k..mem.wk}`, ``, true, false},
		"a name bound to a drawn row's parent row, read whole after a cell of it":                                                   {`{/mem..grp as t}{t.code}{t}`, ``, false, true},
		"a cell of the row a selector gives a name, then two rows at two levels under it":                                           {`{/grp[G1] as g}{g.code}{g.mem.name}{g.mem.kid}`, ``, false, true},
		"two rows at two levels under the row a selector gives a name, then a cell of that row":                                     {`{/grp[G1] as g}{g.mem.name}{g.mem.kid}{g.code}`, ``, false, true},
		"the row a selector gives a name read whole, then two rows at two levels under it":                                          {`{/grp[G1] as g}{g}{g.mem.name}{g.mem.kid}`, ``, false, true},
		"a cell of a row under the row a selector gives a name, then that row under it read whole":                                  {`{/grp[G1] as g}{g.mem.name}{g.mem}`, ``, false, true},
		"a name's row read whole, then two rows under a row drawn anew under its parent row":                                        {`{/mem as t}{t}{t..grp.mem.name}{t..grp.mem.kid}`, ``, false, true},
		"a seq in a rare item":                                                                                                      {`{w}`, `,"w":[{"format":"x","weight":9},{"format":"{seq()}","weight":1}]`, true, false},
		"a repeat of a seq":                                                                                                         {`{w}`, `,"w":[{"format":"x","weight":9},{"format":"{seq()}","weight":1,"repeat":2,"separator":"-"}]`, true, false},
		"a field of each of two items under a name's one record":                                                                    {`{u as p}{p.a.x}{p.b.x}`, `,"u":{"format":"-","a":[{"format":"-","x":["1"]},{"format":"-","x":["2"]}],"b":[{"format":"-","x":["3"]},{"format":"-","x":["4"]}]}`, true, false},
		"a field a name's weighted variant doesn't print after the name read whole":                                                 {`{v as p}{p}{p.sex}`, `,"v":[{"format":"{first}","sex":["m"],"first":["a"],"weight":2},{"format":"{first}","sex":["f","g"],"first":["b"]}]`, true, false},
		"a field a name's weighted variant doesn't print after the name read whole, beside items of weight 0 that draw":             {`{v as p}{p}{p.sex}`, `,"v":[{"format":"{first}","sex":["m",{"format":"{int(1,9)}","weight":0}],"first":["a"],"weight":2},{"format":"{first}","sex":["f","g"],"first":["b"]},{"format":"{int(1,9)}","sex":["h"],"first":["c"],"weight":0}]`, true, false},
		"a row under a name's row reached by a step down and back up, after a cell of the name's row":                               {`{/grp as g}{g.code}{g.mem..grp.sib}`, ``, false, true},
		"a weighted row under a name's weighted row after a cell of it, beside rows of weight 0 that draw":                          {`{/wp as t}{t.name}{t.wc}`, ``, true, false},
		"two fields of a name's variant at two levels, in a column printed twice, where one variant of five prints a seq":           {`{u as p}{p.first}{p.box.last}`, `,"repeat":2,"separator":"-","u":[{"format":"-","first":["a"],"box":[{"format":"-","last":["w"]}],"weight":2},{"format":"-","first":["b"],"box":[{"format":"-","last":["x"]}],"weight":2},{"format":"-","first":["c"],"box":[{"format":"-","last":["y"]}],"weight":2},{"format":"-","first":["d"],"box":[{"format":"-","last":["z"]}],"weight":2},{"format":"-","first":[{"format":"{seq()}"}],"box":[{"format":"-","last":["v"]}],"weight":1}]`, false, false},
		"a field of a name's variant printed twice by a repeat, beside a field of an item under it, where one variant prints a seq": {`{u as p}{t}{p.box.last}`, `,"t":{"format":"{p.first}","repeat":2,"separator":"-"},"u":[{"format":"-","first":["a","b"],"box":[{"format":"-","last":["x"]},{"format":"-","last":["y"]}],"weight":9},{"format":"-","first":[{"format":"{seq()}"}],"box":[{"format":"-","last":["z"]}],"weight":1}]`, false, false},
		"a field that reads a name's variant at two levels, before the column reads the name again":                                 {`{u as p}{t}{p.first}`, `,"t":{"format":"{p.first}{p.box.last}"},"u":[{"format":"-","first":["a"],"box":[{"format":"-","last":["w"]}]},{"format":"-","first":["b"],"box":[{"format":"-","last":["x"]}]},{"format":"-","first":["c"],"box":[{"format":"-","last":["y"]}]},{"format":"-","first":["d"],"box":[{"format":"-","last":["z"]}]}]`, true, false},
		"two rows under the parent row two reads step back up to from one row under a name's row":                                   {`{/grp as g}{g.mem..grp.sib}{g.mem..grp.mem}`, ``, false, true},
		"two rows under the parent row two reads step back up to from one row under a name's row, in the other order":               {`{/grp as g}{g.mem..grp.mem}{g.mem..grp.sib}`, ``, false, true},
		"two rows two levels under the parent row two reads step back up to from one row under a name's row":                        {`{/grp as g}{g.mem..grp.sib.sk}{g.mem..grp.mem.kid}`, ``, false, true},
		"two rows under the grandparent row two reads step back up to from one row two levels under a name's row":                   {`{/grp as g}{g.mem.kid..mem..grp.sib}{g.mem.kid..mem..grp.mem}`, ``, false, true},
		"two rows under a row under a name's row, which two reads step back up to from one row under it":                            {`{/grp as g}{g.mem.kid..mem.wk}{g.mem.kid..mem.kid}`, ``, false, true},
		"two rows under a name's row, which two reads step back up to from one row under it":                                        {`{/mem as t}{t.kid..mem.wk}{t.kid..mem.kid}`, ``, false, true},
		"a row under a name's row and one under its parent row, each read by a step back up from one row under the name's":          {`{/mem as t}{t.kid..mem.wk}{t.kid..mem..grp.sib}`, ``, false, true},
		"a row and a row under it, each drawn anew under the row two reads step back up to from one row under a name's row":         {`{/zone as z}{z.area..zone.area}{z.area..zone.spot}`, ``, false, true},
		"a row under a name bound to a weighted drawn row's parent row, then a cell of the name's parent row":                       {`{/wk..mem as t}{t.kid}{t..grp.code}`, ``, false, true},
		"a row under a name bound to a weighted drawn row's parent row, then a row under the name's parent row":                     {`{/wk..mem as t}{t.kid}{t..grp.sib}`, ``, false, true},
		"a row under a name bound to a weighted drawn row's parent row, then a row drawn anew under the name's parent row":          {`{/wk..mem as t}{t.kid}{t..grp.mem}`, ``, false, true},
		"a cell of a name bound to a weighted drawn row's parent row, then a row under the name's parent row":                       {`{/wk..mem as t}{t.name}{t..grp.sib}`, ``, false, true},
		"a cell of the parent row of a name bound to a weighted drawn row's parent row, then the name's row whole":                  {`{/wk..mem as t}{t..grp.code}{t}`, ``, false, true},
		"two rows of two tables under the parent row of a name bound to a weighted drawn row's parent row":                          {`{/wk..mem as t}{t..grp.mem}{t..grp.sib}`, ``, true, false},
		"a row two levels under a name's parent row, then the row between them":                                                     {`{/mem as t}{t..grp.kid}{t..grp.mem}`, ``, false, true},
		"a row drawn anew under a name's parent row, then a weighted row two levels under the parent row":                           {`{/mem as t}{t..grp.mem}{t..grp.wk}`, ``, false, true},
		"a row under a name's parent row, then a row two levels under the parent row and under that table":                          {`{/mem as t}{t..grp.sib}{t..grp.sk}`, ``, false, true},
		"two rows two levels under a name's parent row, under two tables":                                                           {`{/mem as t}{t..grp.kid}{t..grp.sk}`, ``, true, false},
		"a row drawn anew under the parent row of a name drawn under a selected row, then a row two levels under it":                {`{/grp[G1].mem as t}{t..grp.mem}{t..grp.wk}`, ``, false, true},
		"a row under the row a selector gives a name, then a row two levels under it":                                               {`{/grp[G1] as t}{t.mem}{t.kid}`, ``, false, true},
		"two rows two levels under the row a selector gives a name, under one table":                                                {`{/grp[G2] as t}{t.kid}{t.wk}`, ``, false, true},
		"a row two levels under the row a selector gives a name, read by two steps and then by one":                                 {`{/grp[G2] as t}{t.mem.kid}{t.kid}`, ``, false, true},
		"two rows of two tables under the row a selector gives a name":                                                              {`{/grp[G1] as t}{t.mem}{t.sib}`, ``, true, false},
		"two rows two levels under the row a selector gives a name, under two tables":                                               {`{/grp[G2] as t}{t.kid}{t.sk}`, ``, true, false},
		"a name's parent row read by a step down and back up, then the row above it":                                                {`{/kid as t}{t..mem.wk..mem}{t..mem..grp}`, ``, true, false},
		"a name's row read by two steps down and back up through each of two tables under it":                                       {`{/grp as t}{t.mem.kid..mem.wk..mem..grp.code}{t.sib.sk..sib.sl..sib..grp.code}`, ``, true, false},
		"two rows of two tables under a row a selector gives under a row a selector gives":                                          {`{/grp[G1].mem[m2] as t}{t.wk}{t.kid}`, ``, true, false},
		"a length end read from a name of one text":                                                                                 {`{v as k}{w where length k to 4}`, `,"v":["1"],"w":[{"format":"a","weight":8},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, true, false},
		"a length's upper end read from a name":                                                                                     {`{v as k}{w where length 1 to k}`, `,"v":[{"format":"1","weight":6},"2","3"],"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, true, false},
		"a length's lower end read from a name":                                                                                     {`{v as k}{w where length k to 4}`, `,"v":[{"format":"1","weight":6},"2","3"],"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, true, false},
		"a length read from a name":                                                                                                 {`{v as k}{w where length k}`, `,"v":[{"format":"1","weight":6},"2","3"],"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, true, false},
		"a length read from a name, beside the name":                                                                                {`{v as k}{k}{w where length k}`, `,"v":[{"format":"1","weight":6},"2","3"],"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, true, false},
		"the name of a length, after the text it filters":                                                                           {`{v as k}{w where length 1 to k}{k}`, `,"v":[{"format":"1","weight":6},"2","3"],"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, true, false},
		"both length ends read from two names":                                                                                      {`{v as k}{u as m}{w where length k to m}`, `,"v":["1",{"format":"2","weight":3}],"u":["3","4"],"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, true, false},
		"two texts whose lengths one name sets":                                                                                     {`{v as k}{w where length k}{w where length 1 to k}`, `,"v":[{"format":"1","weight":6},"2","3"],"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, true, false},
		"a length read from a name, with a string left out and a fallback":                                                          {`{v as k}{w where length k and not containing 'x' else 'none'}`, `,"v":[{"format":"1","weight":6},"2","3"],"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, true, false},
		"the texts containing a name left out":                                                                                      {`{v as k}{w where not containing k}`, `,"v":[{"format":"x","weight":6},"a","g"],"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, true, false},
		"the texts containing a name left out, beside the name":                                                                     {`{v as k}{w where not containing k}{k}`, `,"v":[{"format":"x","weight":6},"a","g"],"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, true, false},
		"the texts containing a name left out, with a fallback that never prints":                                                   {`{v as k}{w where not containing k else 'none'}`, `,"v":[{"format":"x","weight":6},"a","g"],"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, true, false},
		"the texts containing a name left out, with a fallback that prints":                                                         {`{v as k}{w where not containing k else 'none'}`, `,"v":[{"format":"a","weight":6},"b"],"w":["aa",{"format":"ab","weight":4},"ac"]`, true, false},
		"the texts containing a name left out, with the name as the fallback":                                                       {`{v as k}{w where not containing k else k}`, `,"v":[{"format":"a","weight":6},"b"],"w":["aa",{"format":"ab","weight":4},"ac"]`, true, false},
		"the texts containing an empty name left out":                                                                               {`{v as k}{w where not containing k}`, `,"v":["","a"],"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, true, false},
		"a length and the texts containing a name left out, both read from names":                                                   {`{v as k}{u as m}{w where length 1 to k and not containing m}`, `,"v":[{"format":"1","weight":6},"2","3"],"u":["a","b"],"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, true, false},
		"a length read from a table's row through a name":                                                                           {`{/sized.size as k}{w where length k}{k}`, `,"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, true, false},
		"a length end read from a name whose text the load can't list":                                                              {`{v as k}{w where length 1 to k}`, `,"v":["{int(1,3)}"],"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, false, true},
		"a length end read from a name in a field that holds the filtered draw":                                                     {`{v as k}{k}{u}`, `,"v":[{"format":"1","weight":6},"2","3"],"u":{"format":"{w where length k}","w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]}`, true, false},
		"a field of a name, beside the texts containing the name left out":                                                          {`{v as k}{k.b}{w where not containing k}`, `,"v":[{"format":"{a}","a":[{"format":"x","weight":6},"a"],"b":["1",{"format":"2","weight":3}]}],"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, false, true},
		"a field of a name of several fields, beside the texts containing the name left out":                                        {`{v as k}{k.first}{w where not containing k}`, people + `,"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, false, true},
		"a field a name's text shows, beside the texts containing the name left out":                                                {`{v as k}{k.first}{w where not containing k}{k.sex}`, sixSexes + `,"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, false, true},
		"the second member of a unique draw whose length a name sets":                                                               {`{v as k}{w where length k to 3 unique 2 as m}{m[2]}`, `,"v":["1",{"format":"2","weight":4}],"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, false, true},
		"a length read from a name whose text the load can't list":                                                                  {`{v as k}{w where length k and not containing 'b' else 'none'}`, `,"v":["{int(1,3)}"],"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, false, true},
		"the texts containing a name whose text the load can't list left out":                                                       {`{v as k}{w where not containing k else 'none'}`, `,"v":["{int(1,3)}"],"w":["1",{"format":"12","weight":4},"33","4"]`, false, true},
		"a length's lower end read from a name whose text the load can't list":                                                      {`{v as k}{w where length k to 4}`, `,"v":["{int(1,3)}"],"w":["a","bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, false, true},
		"the texts containing a cell the load can only bound left out":                                                              {`{v as k}{w where not containing k}`, `,"v":["{/wp.wc..wp.code}"],"w":["P1a","P1b","P1c","P1d","P1e","P2"]`, false, true},
		"the texts containing a name that prints after the clause, whose likeliest item prints two texts":                           {`{v as k}{w where not containing k}{k}`, `,"v":[{"format":"{a|b}","weight":8,"a":"1","b":"2"},"3"],"w":["1x","2y"]`, false, true},
		"a length read from a name one of whose texts the load can't list":                                                          {`{v as k}{w where length k}`, `,"v":["1","{int(1,3)}"],"w":["a","bb","ccc"]`, false, true},
		"a length read from a name whose text the load can't list, whose middle length has no text":                                 {`{v as k}{u as m}{w where length k and not containing m else 'z'}`, `,"u":"b","v":["{int(1,3)}"],"w":["a","bb","ccc"]`, false, true},
		"a length read from a name whose text the load can't list, whose last length has no text":                                   {`{v as k}{u as m}{w where length k and not containing m else 'z'}`, `,"u":"q","v":["{int(1,2)}"],"w":["a","b","c","d","e","f","g","h","i","j","k","l","m","n","o","p","q1"]`, false, true},
		"the texts containing two members of one name left out, with a fallback that prints":                                        {`{v unique 2 as k}{w where not containing k[1] and not containing k[2] else 'z'}`, `,"v":["1","2","3"],"w":["1a","2b"]`, false, true},
		"a length read from a name that prints one of two fields":                                                                   {`{v as k}{w where length k}`, `,"v":[{"format":"{a|b}","weight":6,"a":"1","b":["1","2"]},"3"],"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, true, false},
		"a length read from a name that prints an earlier name":                                                                     {`{u as q}{q}{v as k}{w where length k}`, `,"u":["1",{"format":"2","weight":6},"3"],"v":["{q}"],"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, false, true},
		"a length read from a name of a filtered draw":                                                                              {`{v where not '2' as k}{w where length k}`, `,"v":["1",{"format":"2","weight":6},"3"],"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, false, true},
		"the texts containing a name of a filtered draw left out":                                                                   {`{v where not '2' as k}{w where not containing k else 'none'}`, `,"v":["1",{"format":"2","weight":6},"3"],"w":["1",{"format":"12","weight":4},"33","4"]`, false, true},
		"the texts containing the second member of a unique draw left out":                                                          {`{v unique 2 as k}{w where not containing k[2] else 'none'}`, `,"v":["1",{"format":"2","weight":6}],"w":["1",{"format":"12","weight":4},"33","4"]`, false, true},
		"the texts containing two names left out, after the names":                                                                  {`{v as k}{u as m}{k}{m}{w where not containing k and not containing m else 'none'}`, `,"v":["a","b"],"u":["d",{"format":"e","weight":4}],"w":[{"format":"a","weight":20},"bb","cc","ddd","eee",{"format":"fffx","weight":6},"gggx"]`, false, true},
		"the texts containing a name left out, whose text holds a draw between fixed text":                                          {`{v as k}{w where not containing k}`, `,"v":[{"format":"{a}x","a":["a","b"],"weight":6},{"format":"{b}y","b":["c","x"]}],"w":[{"format":"ax","weight":20},"bx","cy","xy","yX",{"format":"aZ","weight":6},"d7"]`, true, false},
		"the texts containing a name left out, whose text joins two draws":                                                          {`{v as k}{w where not containing k}`, `,"v":{"format":"{a}{b}","a":[{"format":"a","weight":4},"b"],"b":["x","Z"]},"w":[{"format":"ax","weight":20},"bx","cy","xy","yX",{"format":"aZ","weight":6},"d7"]`, true, false},
		"the texts containing a name left out, whose text may be null":                                                              {`{v as k}{w where not containing k}`, `,"v":[{"format":"a","weight":2},null],"w":[{"format":"ax","weight":20},"bx","cy","xy","yX",{"format":"aZ","weight":6},"d7"]`, true, false},
		"the texts containing a name left out, which prints two columns of a selected row":                                          {`{v as k}{w where not containing k}`, `,"v":["{/duplex[P]}",{"format":"{/duplex[Q]}","weight":3}],"w":[{"format":"ax","weight":20},"bx","cy","xy","yX",{"format":"aZ","weight":6},"d7"]`, true, false},
		"the texts containing a name left out, which prints two columns of a row drawn under another":                               {`{/region[B].tail as k}{w where not containing k}`, `,"w":[{"format":"ax","weight":20},"bx","cy","xy","yX",{"format":"aZ","weight":6},"d7"]`, true, false},
		"the texts containing a name left out, which prints a row's column beside another draw":                                     {`{/tailed as k}{w where not containing k}`, `,"w":[{"format":"ax","weight":20},"bx","cy","xy","yX",{"format":"aZ","weight":6},"d7"]`, true, false},
		"the texts containing a name left out, which prints a drawn row's column beside another draw, under another row":            {`{/region[B].tip as k}{w where not containing k}`, `,"w":[{"format":"ax","weight":20},"bx","cy","xy","yX",{"format":"aZ","weight":6},"d7"]`, true, false},
		"the texts containing a name left out, bound to a field that weighted items hold":                                           {`{v.x as k}{w where not containing k}`, `,"v":[{"format":"q","x":"a","weight":5},{"format":"q","x":"x","weight":2},{"format":"q","x":"Z"}],"w":[{"format":"ax","weight":20},"bx","cy","xy","yX",{"format":"aZ","weight":6},"d7"]`, true, false},
		"the texts containing a name left out, whose cell reads another row of its table":                                           {`{/hop[P].to as k}{w where not containing k}`, `,"w":[{"format":"ax","weight":20},"bx","cy","xy","yX",{"format":"aZ","weight":6},"d7"]`, true, false},
		"the texts containing a name left out, which prints two columns of a row beside another draw":                               {`{/paired as k}{w where not containing k}`, `,"w":[{"format":"ax","weight":20},"bx","cy","xy","yX",{"format":"aZ","weight":6},"d7"]`, false, true},
		"the texts containing a name left out, one of whose values binds a name nothing prints":                                     {`{v as k}{w where not containing k}`, `,"v":[{"format":"{a as q}{u}","a":["p","q"],"u":{"format":"{q}","repeat":0}},"a"],"w":["ax","b"]`, false, true},
		"two clauses of one name that both can fall back":                                                                           {`{v as k}{w where not containing k else 'none'}{w where not containing k else 'none'}`, `,"v":["a",{"format":"b","weight":3}],"w":["a","ab",{"format":"b","weight":4}]`, false, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var out strings.Builder
			if _, err := newGenerator(t, dir, WithSeed(7)).Write(&out, `{"columns":{"n":{"format":"`+c.read+`"`+c.fields+`}},"repeat":8000,"output":"csv"}`); err != nil {
				t.Fatal(err)
			}
			printed := likeliestPrinted(csvRows(out.String()), 0.75)
			got := weighed(t, dir, c.read, c.fields)
			if !c.bound && got < 0.9*printed-0.1 || (c.exact || c.bound) && got > 1.1*printed+0.1 {
				t.Errorf("the load weighs %.3f values as holding three quarters of the draws, and seeded draws print %.3f", got, printed)
			}
		})
	}
}

// TestUniqueColumnTakesTheWorstCaseOfANameWhoseRowsAreTooMany reads a cell of a name's row beside a
// row under it, of a table of 70 000 even rows that each hold two rows under them. A draw prints
// 140 000 values evenly, so three quarters of them would make 105 000 rows. The load counts the two
// reads once for each row the name can hold, up to 65 536 rows. Past that it weighs the second read
// as certain, the worst case, so it finds three quarters of the draws in 52 500 of the 70 000 rows.
func TestUniqueColumnTakesTheWorstCaseOfANameWhoseRowsAreTooMany(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	var wide, leaf strings.Builder
	wide.WriteString("code\n")
	leaf.WriteString("name\twide\n")
	for i := range 70000 {
		fmt.Fprintf(&wide, "W%d\n", i)
		fmt.Fprintf(&leaf, "a%d\tW%d\nb%d\tW%d\n", i, i, i, i)
	}
	for name, content := range map[string]string{
		"wide.json": `{"rows":"wide.tsv","format":"{code}","key":"code"}`,
		"wide.tsv":  wide.String(),
		"leaf.json": `{"rows":"leaf.tsv","format":"{name}","parent":"wide"}`,
		"leaf.tsv":  leaf.String(),
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	column := `{"format":"{/wide as r}{r.code}{r.leaf}{a}","a":` + wordList("a", 30) + `,"unique":true}`
	_, err := newGenerator(t, dir).Write(io.Discard, uniqueColumn(column, 1<<22))
	m := runTaken.FindStringSubmatch(fmt.Sprint(err))
	if m == nil {
		t.Fatalf("a unique run of %d rows: %v, want a refusal that names the rows a run takes", 1<<22, err)
	}
	rows, _ := strconv.Atoi(m[1])
	if got := float64(rows-1) / 30; got < 0.9*52500 || got > 1.1*52500 {
		t.Errorf("the load weighs %.0f values as holding three quarters of the draws, want the worst case, 52500", got)
	}
}
