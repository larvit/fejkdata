package fejkdata

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// wordList is a JSON array of n different words, each prefix and a number.
func wordList(prefix string, n int) string {
	words := make([]string, n)
	for i := range words {
		words[i] = strconv.Quote(prefix + strconv.Itoa(i))
	}
	return "[" + strings.Join(words, ",") + "]"
}

// uniqueColumn is a csv run of repeat rows of one column n, which column spells.
func uniqueColumn(column string, repeat int) string {
	return fmt.Sprintf(`{"columns":{"n":%s},"repeat":%d,"output":"csv"}`, column, repeat)
}

// rowsWritten is the lines Write writes for template after the header, by a generator of seed.
func rowsWritten(t *testing.T, seed uint64, template string) []string {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(written(t, emptyGenerator(seed), template), "\n"), "\n")
	return lines[1:]
}

func wantAllDifferent(t *testing.T, rows []string) {
	t.Helper()
	seen := map[string]int{}
	for i, r := range rows {
		if first, dup := seen[r]; dup {
			t.Fatalf("rows %d and %d both hold %q, want every row different", first, i, r)
		}
		seen[r] = i
	}
}

// wantRefusal wants err to name each of parts, {seq()} among them as the fix.
func wantRefusal(t *testing.T, err error, parts ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("no error, want one naming %q", parts)
	}
	for _, part := range append(parts, "{seq()}") {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("error %q does not name %q", err, part)
		}
	}
}

func TestUniqueColumnDealsEveryValueOfASmallPoolOnce(t *testing.T) {
	template := uniqueColumn(`{"format":"{w}","w":`+wordList("name", 1000)+`,"unique":true}`, 1000)
	var want []string
	for i := range 1000 {
		want = append(want, "name"+strconv.Itoa(i))
	}
	slices.Sort(want)
	orders := map[string]bool{}
	for seed := uint64(1); seed <= 3; seed++ {
		rows := rowsWritten(t, seed, template)
		orders[strings.Join(rows, ",")] = true
		if slices.IsSorted(rows) {
			t.Errorf("seed %d writes the pool in sorted order, want a shuffle", seed)
		}
		slices.Sort(rows)
		if !slices.Equal(rows, want) {
			t.Errorf("seed %d writes %d rows that are not the pool's 1000 values, each once", seed, len(rows))
		}
	}
	if len(orders) != 3 {
		t.Errorf("3 seeds deal %d orders, want one each", len(orders))
	}
	if again := rowsWritten(t, 1, template); !orders[strings.Join(again, ",")] {
		t.Error("seed 1 deals another order on its second run, want the same")
	}
}

func TestUniqueColumnCountsThePool(t *testing.T) {
	for name, c := range map[string]struct {
		column string
		pool   int
	}{
		"a choice adds its members":                        {`{"format":"{w}","w":["a","b","c"],"unique":true}`, 3},
		"a weight of 0 is left out":                        {`{"format":"{w}","w":["a","b",{"format":"c","weight":0}],"unique":true}`, 2},
		"a format multiplies its tokens":                   {`{"format":"{a}-{b}","a":["x","y"],"b":["1","2","3"],"unique":true}`, 6},
		"one text on two paths counts once":                {`{"format":"{w}","w":["a","a","b"],"unique":true}`, 2},
		"an empty separator joins two paths into one text": {`{"format":"{a}{b}","a":["x","xx"],"b":["x","xx"],"unique":true}`, 3},
		"a reference counts what it reaches":               {`{"format":"{/letters}{w}","w":["1","2"],"unique":true}`, 8},
		"alternatives add up":                              {`{"format":"{a|b}","a":["x","y"],"b":["1","2","3"],"unique":true}`, 5},
		"a repeat of 0 prints one empty text":              {`{"format":"{seq()}","repeat":0,"unique":true}`, 1},
		"an item of weight 0 is never walked":              {`{"format":"{w}","w":["a","b",{"format":"{int(1,6)}","weight":0}],"unique":true}`, 2},
	} {
		t.Run(name, func(t *testing.T) {
			f := newGenerator(t, writeData(t, map[string]string{"letters": `["a","b","c","d"]`}))
			var out strings.Builder
			if _, err := f.Write(&out, uniqueColumn(c.column, c.pool)); err != nil {
				t.Fatalf("%d rows of a pool of %d: %v", c.pool, c.pool, err)
			}
			rows := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")[1:]
			wantAllDifferent(t, rows)
			if len(rows) != c.pool {
				t.Errorf("wrote %d rows, want %d", len(rows), c.pool)
			}
			out.Reset()
			_, err := f.Write(&out, uniqueColumn(c.column, c.pool+1))
			wantRefusal(t, err, `"n"`, " "+strconv.Itoa(c.pool)+" ", strconv.Itoa(c.pool+1))
			if out.Len() != 0 {
				t.Errorf("wrote %q before the refusal, want nothing", out.String())
			}
		})
	}
}

func TestUniqueColumnDealsByWeight(t *testing.T) {
	template := uniqueColumn(`{"format":"{w}","w":[{"format":"often","weight":50},"seldom"],"unique":true}`, 2)
	first := map[string]int{}
	for seed := uint64(1); seed <= 100; seed++ {
		rows := rowsWritten(t, seed, template)
		wantAllDifferent(t, rows)
		first[rows[0]]++
	}
	if first["often"] < 85 || first["seldom"] == 0 {
		t.Errorf("first rows = %v, want often about 98 times of 100 and seldom at least once", first)
	}
}

func TestUniqueColumnAddsTheWeightsOfOneTextOnSeveralPaths(t *testing.T) {
	template := uniqueColumn(`{"format":"{w}","w":[`+strings.Repeat(`"often",`, 50)+`"seldom"],"unique":true}`, 2)
	often := 0
	for seed := uint64(1); seed <= 100; seed++ {
		if rowsWritten(t, seed, template)[0] == "often" {
			often++
		}
	}
	if often < 85 {
		t.Errorf("often came first %d times of 100, want about 98, as its 50 items weigh together", often)
	}
}

func TestUniqueColumnSharesAnItemsWeightAmongItsAlternatives(t *testing.T) {
	item := `{"format":"{a|b|c|d|e|f|g|h}","a":"1","b":"2","c":"3","d":"4","e":"5","f":"6","g":"7","h":"8"}`
	template := uniqueColumn(`{"format":"{w}","w":["x",`+item+`],"unique":true}`, 2)
	first := 0
	for seed := uint64(1); seed <= 100; seed++ {
		if rowsWritten(t, seed, template)[0] == "x" {
			first++
		}
	}
	if first < 35 {
		t.Errorf("x came first %d times of 100, want about 50: it weighs as much as the other item's eight alternatives together", first)
	}
}

func TestUniqueColumnDrawsARepeatedNameAsOneValue(t *testing.T) {
	template := uniqueColumn(`{"format":"{v as t}{t}{t}","v":["cat","dog"],"unique":true}`, 2)
	for seed := uint64(1); seed <= 20; seed++ {
		rows := rowsWritten(t, seed, template)
		slices.Sort(rows)
		if !slices.Equal(rows, []string{"catcat", "dogdog"}) {
			t.Fatalf("seed %d wrote %q, want catcat and dogdog, as both reads of t print one draw", seed, rows)
		}
	}
}

// Seed 17 is one whose second row repeats the first through 99 redraws and differs on the 100th,
// the last: a change to the draws' seeding moves it, and a search over seeds finds the next. The
// column joins two parts in 200 ways, which the load counts as 200 values of even odds, and the
// transform leaves nothing of 198 of them.
func TestUniqueColumnAdmitsARowOnItsLastRedraw(t *testing.T) {
	var marks strings.Builder
	for i := range 99 {
		fmt.Fprintf(&marks, `,"%s"`, strings.Repeat("!", i+1))
	}
	template := uniqueColumn(`{"format":"x{slugify(v)}","v":{"format":"{p}{q}","p":["b"`+marks.String()+`],"q":["!","?"]},"unique":true}`, 2)
	rows := rowsWritten(t, 17, template)
	wantAllDifferent(t, rows)
	if len(rows) != 2 {
		t.Errorf("wrote %q, want two rows", rows)
	}
}

func TestUniqueColumnDealsAPoolOfExactlyTheListedLimit(t *testing.T) {
	column := `{"format":"{a}{b}","a":` + wordList("a", 256) + `,"b":` + wordList("b", 256) + `,"unique":true}`
	rows := rowsWritten(t, 1, uniqueColumn(column, 65536))
	wantAllDifferent(t, rows)
	if len(rows) != 65536 {
		t.Errorf("wrote %d rows, want all 65536 values of the pool, which a dealt column gives", len(rows))
	}
}

// largePool is a column of 90 000 values, too many to list.
func largePool(unique bool) string {
	return `{"format":"{a}{b}","a":` + wordList("a", 300) + `,"b":` + wordList("b", 300) + `,"unique":` + strconv.FormatBool(unique) + `}`
}

func TestUniqueColumnRedrawsALargePool(t *testing.T) {
	plain := rowsWritten(t, 1, uniqueColumn(largePool(false), 20000))
	if seen := map[string]bool{}; !slices.ContainsFunc(plain, func(r string) bool { dup := seen[r]; seen[r] = true; return dup }) {
		t.Fatal("20 000 draws of 90 000 values hold no repeat, so this test proves nothing")
	}
	rows := rowsWritten(t, 1, uniqueColumn(largePool(true), 20000))
	wantAllDifferent(t, rows)
	if len(rows) != 20000 {
		t.Errorf("wrote %d rows, want 20000", len(rows))
	}
	same := 0
	for i := range rows {
		if rows[i] == plain[i] {
			same++
		}
	}
	if same < 15000 {
		t.Errorf("%d of 20 000 rows hold what they hold without unique, want every row that repeats no earlier one", same)
	}
}

func TestUniqueColumnWritesTheSameBytesOnAnyNumberOfCPUs(t *testing.T) {
	for _, template := range []string{
		uniqueColumn(largePool(true), 20000),
		`{"columns":{"id":"{seq()}","n":` + largePool(true) + `},"repeat":20000,"output":"csv"}`,
		uniqueColumn(`{"format":"{w}","w":`+wordList("name", 3000)+`,"unique":true}`, 3000),
	} {
		one := writtenOn(t, 1, template)
		if four := writtenOn(t, 4, template); four != one {
			t.Errorf("4 CPUs write other bytes than 1 for %.60s…", template)
		}
	}
}

func TestUniqueColumnKeepsCountersInStepAcrossARedraw(t *testing.T) {
	lines := strings.Split(strings.TrimSuffix(writtenOn(t, 4, `{"columns":{"id":"{seq()}","n":`+largePool(true)+`},"repeat":20000,"output":"csv"}`), "\n"), "\n")[1:]
	for i, line := range lines {
		if id, _, _ := strings.Cut(line, ","); id != strconv.Itoa(i+1) {
			t.Fatalf("row %d holds id %s, want %d", i, id, i+1)
		}
	}
}

func TestARedrawLeavesTheGeneratorCountingOn(t *testing.T) {
	first := `{"columns":{"id":"{seq()}","n":` + largePool(true) + `},"repeat":20000,"output":"csv"}`
	next := `{"columns":{"id":"{seq()}"},"repeat":2,"output":"csv"}`
	for _, cpus := range []int{1, 4} {
		func() {
			defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(cpus))
			g := emptyGenerator(1)
			written(t, g, first)
			if ids := strings.Fields(written(t, g, next))[1:]; !slices.Equal(ids, []string{"20001", "20002"}) {
				t.Errorf("on %d CPUs, the write after 20 000 rows with redraws writes ids %q, want 20001 and 20002", cpus, ids)
			}
		}()
	}
	g := emptyGenerator(1)
	fake, _, err := g.FakeRows(first)
	if err != nil {
		t.Fatal(err)
	}
	for range 5000 {
		if _, err := fake(); err != nil {
			t.Fatal(err)
		}
	}
	if ids := strings.Fields(written(t, g, next))[1:]; !slices.Equal(ids, []string{"5001", "5002"}) {
		t.Errorf("the write after 5 000 records of FakeRows with redraws writes ids %q, want 5001 and 5002", ids)
	}
}

// Column n counts 600 paths but prints only A, so row 1 is spent. Seed 322 is one whose rows 0 to
// 256 draw {seq()} and whose row 1 draws x on its last redraw: a change to the draws' seeding
// moves it, and a search over seeds finds the next.
func TestASpentRedrawLeavesTheSameCountersOnAnyNumberOfCPUs(t *testing.T) {
	first := `{"columns":{"id":{"format":"{c}","c":[{"format":"{seq()}","weight":257},"x"]},"n":{"format":"{uppercase(w)}","w":[` +
		strings.TrimSuffix(strings.Repeat(`"a",`, 600), ",") + `],"unique":true}},"repeat":300,"output":"csv"}`
	next := `{"columns":{"id":"{seq()}"},"repeat":2,"output":"csv"}`
	ids := map[int]string{}
	for _, cpus := range []int{1, 4} {
		func() {
			defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(cpus))
			g := emptyGenerator(322)
			var out strings.Builder
			if _, err := g.Write(&out, first); !errors.Is(err, ErrTooManyRows) {
				t.Fatalf("on %d CPUs, a run whose row 1 is spent returns %v, want ErrTooManyRows", cpus, err)
			}
			ids[cpus] = strings.Join(strings.Fields(written(t, g, next))[1:], " ")
		}()
	}
	if ids[1] != ids[4] {
		t.Errorf("the write after a spent row writes ids %q on 1 CPU and %q on 4, want the same", ids[1], ids[4])
	}
}

func TestUniqueColumnTakesThreeQuartersOfAnEvenLargePool(t *testing.T) {
	rows := rowsWritten(t, 1, uniqueColumn(largePool(true), 67501))
	wantAllDifferent(t, rows)
	if len(rows) != 67501 {
		t.Errorf("wrote %d rows, want 67501: the 67500 values of earlier rows hold three quarters of a draw", len(rows))
	}
	var out strings.Builder
	_, err := emptyGenerator(1).Write(&out, uniqueColumn(largePool(true), 67502))
	wantRefusal(t, err, `"n"`, "90000", "67501", "67502")
	if out.Len() != 0 {
		t.Errorf("wrote %q before the refusal, want nothing", out.String())
	}
}

// heavyColumn draws a in nearly every draw, so a second row finds b, c or d in about one draw in
// 333 333, and its 101 draws fail.
const heavyColumn = `{"format":"{w where length 1}","w":[{"format":"a","weight":1000000},"b","c","d"],"unique":true}`

func TestUniqueColumnRefusesARunAValueOfMostOfTheOddsWouldStop(t *testing.T) {
	var out strings.Builder
	_, err := emptyGenerator(1).Write(&out, uniqueColumn(heavyColumn, 2))
	wantRefusal(t, err, `"n"`, "at most 4 values", "at most 1,", "2 rows", "likeliest")
	if !errors.Is(err, ErrTooManyRows) {
		t.Errorf("errors.Is(%v, ErrTooManyRows) = false, want the refusal to match it", err)
	}
	if strings.Contains(fmt.Sprint(err), "row 2") || out.Len() != 0 {
		t.Errorf("wrote %q, then %v; want the run refused before its first row", out.String(), err)
	}
	if rows := rowsWritten(t, 1, uniqueColumn(heavyColumn, 1)); len(rows) != 1 {
		t.Errorf("wrote %q, want the one row a run of one row asks for", rows)
	}
}

func TestFakeRunRefusesARunAValueOfMostOfTheOddsWouldStop(t *testing.T) {
	files := map[string]string{"heavy": `{"columns":{"n":` + heavyColumn + `}}`}
	wrote := false
	_, err := FakeRun([]Emit{{Template: "heavy", Count: 2}}, func(Emit, func() (*Record, error)) error {
		wrote = true
		return nil
	}, WithDataPath(writeData(t, files)), WithSeed(1), onTestDay)
	wantRefusal(t, err, "fejkdata: heavy: ", `"n"`, "likeliest")
	if wrote || !errors.Is(err, ErrTooManyRows) || errors.Is(err, ErrLoad) {
		t.Errorf("wrote = %v and the error is %v, want the run refused before the first write, matching ErrTooManyRows", wrote, err)
	}
}

// emailShapedColumn is a column shaped like a locale's email: a form of 300 values drawn in half the
// draws, beside a form of 90 000. Its 300 heavy values and 45 000 light ones hold three quarters of
// a draw, so a run may take 45 301 rows, past half its 90 300 paths.
func emailShapedColumn() string {
	return `{"format":"{w}","w":[{"format":"{s}","s":` + wordList("s", 300) + `},{"format":"{x}{y}","x":` + wordList("x", 300) + `,"y":` + wordList("y", 300) + `}],"unique":true}`
}

func TestUniqueColumnFinishesTheRunItTakesOfAMixedPool(t *testing.T) {
	rows := rowsWritten(t, 1, uniqueColumn(emailShapedColumn(), 45301))
	wantAllDifferent(t, rows)
	if len(rows) != 45301 {
		t.Errorf("wrote %d rows, want 45301", len(rows))
	}
	var out strings.Builder
	_, err := emptyGenerator(1).Write(&out, uniqueColumn(emailShapedColumn(), 45302))
	wantRefusal(t, err, `"n"`, "90300", "45301", "45302")
}

func TestUniqueColumnRefusalNamesEachColumnAValueOfMostOfTheOddsWouldStop(t *testing.T) {
	template := `{"columns":{"m":` + heavyColumn + `,"n":` + strings.Replace(heavyColumn, "where length 1", "where length 1 to 2", 1) +
		`,"light":{"format":"{w where length 1}","w":["a","b","c","d"],"unique":true},"id":{"format":"x{seq()}","unique":true}},"repeat":2,"output":"csv"}`
	var out strings.Builder
	_, err := emptyGenerator(1).Write(&out, template)
	wantRefusal(t, err, `columns "m", "n" and "light" are unique`, "at most 1 of their rows", "2 rows")
	if strings.Contains(fmt.Sprint(err), `"id"`) {
		t.Errorf("error %q names column id, whose {seq()} makes every value new", err)
	}
}

// halfHeavy is a column whose value a holds half of a draw. One such column takes two rows, and two
// take one row together: the values of a first row hold half of a draw in each, which adds up to
// more than three quarters.
const halfHeavy = `{"format":"{w where length 1}","w":[{"format":"a","weight":2},"b","c"],"unique":true}`

func TestUniqueColumnsTakeRowsTogether(t *testing.T) {
	if rows := rowsWritten(t, 1, uniqueColumn(halfHeavy, 2)); len(rows) != 2 {
		t.Fatalf("wrote %q, want the two rows one column takes", rows)
	}
	var out strings.Builder
	_, err := emptyGenerator(1).Write(&out, `{"columns":{"m":`+halfHeavy+`,"n":`+halfHeavy+`},"repeat":2,"output":"csv"}`)
	wantRefusal(t, err, `columns "m" and "n" are unique`, "at most 1 of their rows", "2 rows", "likeliest value")
	if !errors.Is(err, ErrTooManyRows) || out.Len() != 0 {
		t.Errorf("wrote %q, then %v; want the run refused before its first row, matching ErrTooManyRows", out.String(), err)
	}
}

// TestUniqueColumnsTakeThreeQuartersOfTwoEvenLargePoolsTogether runs two columns of 90 000 even
// values each: the 33 750 values of the earlier rows hold three eighths of a draw in each, so
// three quarters added up.
func TestUniqueColumnsTakeThreeQuartersOfTwoEvenLargePoolsTogether(t *testing.T) {
	two := func(rows int) string {
		return `{"columns":{"m":` + largePool(true) + `,"n":` + largePool(true) + `},"repeat":` + strconv.Itoa(rows) + `,"output":"csv"}`
	}
	rows := rowsWritten(t, 1, two(33751))
	if len(rows) != 33751 {
		t.Fatalf("wrote %d rows, want 33751", len(rows))
	}
	for column := range 2 {
		values := make([]string, len(rows))
		for i, r := range rows {
			values[i] = strings.Split(r, ",")[column]
		}
		wantAllDifferent(t, values)
	}
	var out strings.Builder
	wantRefusal(t, onlyError(emptyGenerator(1).Write(&out, two(33752))), `columns "m" and "n" are unique`, "at most 33751 of their rows", "33752 rows")
}

// gappedColumn is a column of ten values that hold 95 % of a draw, a form of a million values that
// holds most of the rest, and a ladder of 290 rare values, each 1.045 times as likely as the next.
// The ladder spans more odds than the load keeps apart, so the load merges some of them. Eight of
// the ten heavy values hold more than three quarters of a draw.
func gappedColumn() string {
	items := make([]string, 0, 301)
	for i := range 10 {
		items = append(items, fmt.Sprintf(`{"format":"h%d","weight":800000000000000}`, i))
	}
	items = append(items, `{"format":"{x}{y}","x":`+wordList("x", 1000)+`,"y":`+wordList("y", 1000)+`,"weight":400000000000000}`)
	for i := range 290 {
		items = append(items, fmt.Sprintf(`{"format":"l%d","weight":%d}`, i, 2*int(0.5e8/math.Pow(1.045, float64(i)))))
	}
	return `{"format":"{v}","v":[` + strings.Join(items, ",") + `],"unique":true}`
}

func TestUniqueColumnTakesWhatTheHeavyValuesOfAGappedPoolLeave(t *testing.T) {
	var out strings.Builder
	wantRefusal(t, onlyError(emptyGenerator(1).Write(&out, uniqueColumn(gappedColumn(), 2000))), `"n"`, "a run takes at most 8,", "2000 rows")
	if rows := rowsWritten(t, 1, uniqueColumn(gappedColumn(), 8)); len(rows) != 8 {
		t.Errorf("wrote %d rows, want 8", len(rows))
	}
}

// weighedName draws a in 7 draws of 10 and b in nearly all the rest, so a name of it read several
// times prints a value of a's odds, then one of b's: three rows find a new value in fewer than one
// draw in a thousand.
const weighedName = `[{"format":"a","weight":700},{"format":"b","weight":299},"c"]`

func TestUniqueColumnWeighsANameReadTwiceAsOneValue(t *testing.T) {
	// A choice of one item is that item, which opens no scope of its own, so c holds a second item
	// a draw never takes.
	c := `"c":[{"format":"{k}{v as j}{j}","v":["x"]},{"format":"never drawn","weight":0}]`
	for name, column := range map[string]string{
		"a name read twice":                     `{"format":"{w as k}{k}{k}","w":` + weighedName + `,"unique":true}`,
		"a field that reads a name, read twice": `{"format":"{x}-{x}","x":{"format":"{w as k}{k}","w":` + weighedName + `},"unique":true}`,
		"a where clause's draw read twice":      `{"format":"{w where length 1 as k}{k}{k}","w":` + weighedName + `,"unique":true}`,
		"a name read again inside a transform":  `{"format":"{w as k}{k}{uppercase(k)}","w":` + weighedName + `,"unique":true}`,
		"a name read again in an item's scope":  `{"format":"{w as k}{k}{c}",` + c + `,"w":` + weighedName + `,"unique":true}`,
		"a name read in an item's scope, again": `{"format":"{w as k}{c}{k}",` + c + `,"w":` + weighedName + `,"unique":true}`,
	} {
		var out strings.Builder
		_, err := emptyGenerator(1).Write(&out, uniqueColumn(column, 3))
		if err == nil || !strings.Contains(err.Error(), "a run takes at most 2,") || out.Len() != 0 {
			t.Errorf("%s: wrote %q, then %v; want the run of 3 rows refused before its first row, as taking at most 2", name, out.String(), err)
		}
		if rows := rowsWritten(t, 1, uniqueColumn(column, 2)); len(rows) != 2 {
			t.Errorf("%s: wrote %q, want 2 rows", name, rows)
		}
	}
}

func TestUniqueColumnRefusesANameOfOneMostlyHeavyValueReadTwice(t *testing.T) {
	column := `{"format":"{w as p}{p}{p}","w":[{"format":"a","weight":40000},` + strings.TrimPrefix(wordList("w", 10000), "[") + `,"unique":true}`
	var out strings.Builder
	wantRefusal(t, onlyError(emptyGenerator(1).Write(&out, uniqueColumn(column, 6877))), `"n"`, "a run takes at most 1,", "its likeliest value")
}

// TestUniqueColumnWeighsTheItemsOfAChoiceEachDrawingItsOwnName reads c twice, and each read draws
// its item's k afresh: the three likeliest values, a-a, a-a! and a!-a, hold 0.37 of a draw. Weighed
// as one draw of k, the second {c} would print the first one's value, and its three likeliest
// values would hold 0.85.
func TestUniqueColumnWeighsTheItemsOfAChoiceEachDrawingItsOwnName(t *testing.T) {
	item := func(format string) string { return `{"format":"` + format + `","w":` + weighedName + `}` }
	column := `{"format":"{c}-{c}","c":[` + item("{w as k}{k}") + `,` + item("{w as k}{k}!") + `],"unique":true}`
	rows := rowsWritten(t, 1, uniqueColumn(column, 4))
	wantAllDifferent(t, rows)
	if len(rows) != 4 {
		t.Errorf("wrote %q, want 4 rows", rows)
	}
}

func TestUniqueColumnWeighsTheMembersOfAUniqueDrawApart(t *testing.T) {
	column := `{"format":"{w where length 1 unique 2 as k}{k[1]}{k[2]}","w":["a","b","c","d"],"unique":true}`
	rows := rowsWritten(t, 1, uniqueColumn(column, 10))
	wantAllDifferent(t, rows)
	if len(rows) != 10 {
		t.Errorf("wrote %d rows, want 10", len(rows))
	}
	var out strings.Builder
	wantRefusal(t, onlyError(emptyGenerator(1).Write(&out, uniqueColumn(column, 11))), `"n"`, "a run takes at most 10,", "11 rows")
}

// TestUniqueColumnWeighsTheFieldsOfANameAsTheirOwnDraws reads two fields of p, each drawing one of
// 300 words: like largePool, the column holds 90 000 even values, so a run takes 67 501 rows.
func TestUniqueColumnWeighsTheFieldsOfANameAsTheirOwnDraws(t *testing.T) {
	column := `{"format":"{x as p}{p.a}{p.b}","x":{"format":"{a}{b}","a":` + wordList("a", 300) + `,"b":` + wordList("b", 300) + `},"unique":true}`
	var out strings.Builder
	wantRefusal(t, onlyError(emptyGenerator(1).Write(&out, uniqueColumn(column, 67502))), `"n"`, "a run takes at most 67501,", "67502 rows")
}

// TestUniqueColumnWeighsAWholeReadOfANameBesideAReadOfOneOfItsFields reads p.x and p whole, in
// either order. Where p.x comes first, the whole read still draws p's y, so in either order the
// column prints 2 000 values evenly.
func TestUniqueColumnWeighsAWholeReadOfANameBesideAReadOfOneOfItsFields(t *testing.T) {
	w := `[{"format":"{x}{y}","x":["a","b"],"y":` + wordList("y", 1000) + `}]`
	for _, format := range []string{"{w as p}{p.x}-{p}", "{w as p}{p}-{p.x}"} {
		rows := rowsWritten(t, 1, uniqueColumn(`{"format":"`+format+`","w":`+w+`,"unique":true}`, 20))
		wantAllDifferent(t, rows)
		if len(rows) != 20 {
			t.Errorf("%s: wrote %d rows, want 20", format, len(rows))
		}
	}
}

// TestUniqueColumnWeighsTheCellsOfANamesRowAsOneDraw reads two cells of the row c holds: the column
// prints one value per row, four in all.
func TestUniqueColumnWeighsTheCellsOfANamesRowAsOneDraw(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"city.json": `{"rows":"city.tsv","format":"{name}"}`,
		"city.tsv":  "name\tcode\nAlfa\t1\nBeta\t2\nGamma\t3\nDelta\t4\n",
	})
	template := func(repeat int) string {
		return uniqueColumn(`{"format":"{/city as c}{c.name}-{c.code}","unique":true}`, repeat)
	}
	rows := strings.Split(strings.TrimSuffix(written(t, newGenerator(t, dir), template(4)), "\n"), "\n")[1:]
	wantAllDifferent(t, rows)
	var out strings.Builder
	wantRefusal(t, onlyError(newGenerator(t, dir).Write(&out, template(5))), `"n"`, "a run takes at most 4,", "5 rows")
	if out.Len() != 0 {
		t.Errorf("wrote %q before the refusal, want nothing", out.String())
	}
}

// TestUniqueColumnWeighsARowDrawnUnderTheParentRowANameHolds draws a family name under the sex of
// the given name g holds, as a locale's person does. Under each sex, the heavy family name is drawn
// in 9 draws of 10. The load weighs each family name by its share under its own sex, whichever sex
// g holds, so each given name beside a heavy family name weighs 0.0015 of a draw, and 500 of them
// hold three quarters.
func TestUniqueColumnWeighsARowDrawnUnderTheParentRowANameHolds(t *testing.T) {
	given, family := "name\tsex\n", "name\tsex\tw\n"
	for _, sex := range []string{"f", "m"} {
		for i := range 300 {
			given += fmt.Sprintf("g%s%d\t%s\n", sex, i, sex)
		}
		family += fmt.Sprintf("heavy-%s\t%s\t90\n", sex, sex)
		for i := range 10 {
			family += fmt.Sprintf("f%s%d\t%s\t1\n", sex, i, sex)
		}
	}
	dir := writeFiles(t, map[string]string{
		"sex.json":    `{"rows":"sex.tsv","format":"{code}","key":"code"}`,
		"sex.tsv":     "code\nf\nm\n",
		"given.json":  `{"rows":"given.tsv","format":"{name}","parent":"sex"}`,
		"given.tsv":   given,
		"family.json": `{"rows":"family.tsv","format":"{name}","parent":"sex","weight":"w"}`,
		"family.tsv":  family,
	})
	template := func(repeat int) string {
		return uniqueColumn(`{"format":"{/given as g}{g.name} {g..sex.family.name}","unique":true}`, repeat)
	}
	var out strings.Builder
	wantRefusal(t, onlyError(newGenerator(t, dir).Write(&out, template(502))), `"n"`, "a run takes at most 501,", "502 rows")
	rows := strings.Split(strings.TrimSuffix(written(t, newGenerator(t, dir), template(501)), "\n"), "\n")[1:]
	wantAllDifferent(t, rows)
}

// TestUniqueColumnWeighsALinkedRowOfAWeightNearTheEndsOfANumber draws a town under a region, and
// draws a1 in 9 draws of 10. Each weight is near the largest number or near 0, so that a weight
// times another would pass the largest number or fall to 0.
func TestUniqueColumnWeighsALinkedRowOfAWeightNearTheEndsOfANumber(t *testing.T) {
	for _, exponent := range []string{"199", "-200"} {
		t.Run(exponent, func(t *testing.T) {
			dir := writeFiles(t, map[string]string{
				"region.json": `{"rows":"region.tsv","format":"{code}","key":"code","weight":"w"}`,
				"region.tsv":  "code\tw\nA\t9e" + exponent + "\nB\t1e" + exponent + "\n",
				"town.json":   `{"rows":"town.tsv","format":"{name}","parent":"region","weight":"w"}`,
				"town.tsv":    "name\tregion\tw\na1\tA\t1e" + exponent + "\nb1\tB\t1e" + exponent + "\n",
			})
			var out strings.Builder
			_, err := newGenerator(t, dir).Write(&out, uniqueColumn(`{"format":"{/region.town}","unique":true}`, 2))
			wantRefusal(t, err, `"n"`, "a run takes at most 1,", "2 rows")
			if out.Len() != 0 {
				t.Errorf("wrote %q before the refusal, want nothing", out.String())
			}
		})
	}
}

func TestUniqueColumnWeighsARepeatThatOnlySometimesPrintsASeq(t *testing.T) {
	column := `{"format":"{c}","repeat":2,"c":[{"format":"a","weight":1000000},"{seq()}"],"unique":true}`
	var out strings.Builder
	_, err := emptyGenerator(1).Write(&out, uniqueColumn(column, 3))
	wantRefusal(t, err, `"n"`, "a run takes at most 1 of its values", "3 rows")
	if strings.Contains(fmt.Sprint(err), "row 2") || out.Len() != 0 {
		t.Errorf("wrote %q, then %v; want the run refused before its first row", out.String(), err)
	}
}

// filtered is a column whose where clause keeps a and b, so it is counted and never listed: its
// pool is 2 × v's members.
func filtered(v string) string {
	return `{"format":"{w where length 1}{v}","w":["a","b","cc"],"v":` + v + `,"unique":true}`
}

func TestUniqueColumnCountsWhatAWhereClausePasses(t *testing.T) {
	wantAllDifferent(t, rowsWritten(t, 1, uniqueColumn(filtered(`["1","2"]`), 4)))
	var out strings.Builder
	wantRefusal(t, onlyError(emptyGenerator(1).Write(&out, uniqueColumn(filtered(`["1","2"]`), 5))), `"n"`, "4", "5")
}

func TestUniqueColumnStopsAtARowNoRedrawMakesDifferent(t *testing.T) {
	var out strings.Builder
	_, err := emptyGenerator(1).Write(&out, uniqueColumn(`{"format":"{w where length 1 to 2}{v}","w":["a","aa","aaa"],"v":["a","aa"],"unique":true}`, 4))
	wantRefusal(t, err, `"n"`, "row 4", "each of 101 draws")
	if !errors.Is(err, ErrTooManyRows) {
		t.Errorf("errors.Is(%v, ErrTooManyRows) = false, want the stop to match it", err)
	}
	if rows := strings.Count(out.String(), "\n") - 1; rows > 3 {
		t.Errorf("wrote %d rows before the error, want no more than the 3 that differ", rows)
	}
}

func TestUniqueColumnRefusesAPoolItCannotCount(t *testing.T) {
	for _, token := range []string{"{float(0,1,2)}", "{date(2000-01-01,2000-12-31,'2006-01-02')}", "{calc(1+1)}", "{int(1,6)}"} {
		_, _, err := emptyGenerator(1).FakeRecordTemplate(`{"columns":{"n":{"format":"x` + token + `","unique":true}}}`)
		wantRefusal(t, err, "unique", token)
	}
	_, _, err := emptyGenerator(1).FakeRecordTemplate(`{"columns":{"n":{"format":"{w}","w":["a","b"],"repeat":2,"unique":true}}}`)
	wantRefusal(t, err, "unique", "repeat")
	_, _, err = emptyGenerator(1).FakeRecordTemplate(`{"columns":{"n":{"format":"{w unique 2 joined '-' as k}{uppercase(k)}","w":["a","b","c"],"unique":true}}}`)
	wantRefusal(t, err, "unique", "joined")
}

func TestUniqueColumnRefusalNamesEachColumnItCannotCount(t *testing.T) {
	_, _, err := emptyGenerator(1).FakeRecordTemplate(`{"columns":{` +
		`"a":{"format":"{int(1,9)}","unique":true},` +
		`"b":{"format":"{int(1,9)}","unique":true},` +
		`"c":{"format":"{w}","w":["x"],"unique":true}}}`)
	wantRefusal(t, err, `column "a"`, `column "b"`)
	if strings.Contains(err.Error(), `column "c"`) {
		t.Errorf("error %q names column c, whose values the load counts", err)
	}
	dir := writeData(t, map[string]string{
		"one": `{"columns":{"a":{"format":"{int(1,9)}","unique":true}}}`,
		"two": `{"columns":{"b":{"format":"{int(1,9)}","unique":true}}}`,
	})
	_, err = New(WithDataPath(dir), WithSeed(1), onTestDay)
	wantRefusal(t, err, `one: column "a"`, `two: column "b"`)
}

func TestUniqueColumnWithASeqNeverRunsOut(t *testing.T) {
	rows := rowsWritten(t, 1, uniqueColumn(`{"format":"{w}{seq()}","w":["","1"],"unique":true}`, 300))
	wantAllDifferent(t, rows)
	if len(rows) != 300 {
		t.Errorf("wrote %d rows, want 300", len(rows))
	}
}

// TestUniqueColumnWithASeqInAFieldThatReadsANameAgainNeverRunsOut reads k, then a field that reads
// k again beside a {seq()}, which makes every value of the field new.
func TestUniqueColumnWithASeqInAFieldThatReadsANameAgainNeverRunsOut(t *testing.T) {
	column := `{"format":"{w as k}{k}{t}","w":["a","b"],"t":{"format":"{k}{seq()}"},"unique":true}`
	rows := rowsWritten(t, 1, uniqueColumn(column, 1000))
	wantAllDifferent(t, rows)
	if len(rows) != 1000 {
		t.Errorf("wrote %d rows, want 1000", len(rows))
	}
}

func TestUniqueColumnWithASeqCountsBesideACallItCannotCount(t *testing.T) {
	rows := rowsWritten(t, 1, uniqueColumn(`{"format":"{int(1,6)}-{seq()}","unique":true}`, 300))
	wantAllDifferent(t, rows)
	if len(rows) != 300 {
		t.Errorf("wrote %d rows, want 300", len(rows))
	}
	_, _, err := emptyGenerator(1).FakeRecordTemplate(`{"columns":{"n":{"format":"{pick}","pick":["{int(1,6)}","{seq()}"],"unique":true}}}`)
	wantRefusal(t, err, "unique", "{int(1,6)}")
}

func TestUniqueIsAnOptionOfARecordColumnOnly(t *testing.T) {
	for name, template := range map[string]string{
		"on a field under a column":  `{"columns":{"n":{"format":"{w}","w":{"format":"a","unique":true}}}}`,
		"on an item of a choice":     `{"columns":{"n":[{"format":"a","unique":true},"b"]}}`,
		"on the record":              `{"columns":{"n":"a"},"unique":true}`,
		"on a template of no record": `{"format":"{w}","w":["a"],"repeat":2,"unique":true}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := emptyGenerator(1).NewTemplate(template)
			if err == nil || !strings.Contains(err.Error(), "unique") || !strings.Contains(err.Error(), "column") {
				t.Errorf("NewTemplate = %v, want an error saying unique marks a record's column", err)
			}
		})
	}
	if rows := rowsWritten(t, 1, uniqueColumn(`{"format":"{w}","w":["a"],"unique":false}`, 3)); !slices.Equal(rows, []string{"a", "a", "a"}) {
		t.Errorf("unique false writes %q, want a three times", rows)
	}
	var s struct {
		N string `fake:"{\"format\":\"{w}\",\"w\":[\"a\",\"b\"],\"unique\":true}"`
	}
	if err := emptyGenerator(1).FakeStruct(&s); err == nil || !strings.Contains(err.Error(), "unique") || !strings.Contains(err.Error(), "FakeRows") {
		t.Errorf("FakeStruct = %v, want an error saying a struct's field takes no unique, and that FakeRows draws such rows", err)
	}
}

func TestUniqueColumnRedrawsTheWholeRow(t *testing.T) {
	dir := writeData(t, map[string]string{"pair": `[` +
		`{"columns":{"low":"a","high":"A"}},{"columns":{"low":"b","high":"B"}},{"columns":{"low":"c","high":"C"}},` +
		`{"columns":{"low":"d","high":"D"}},{"columns":{"low":"e","high":"E"}},{"columns":{"low":"f","high":"F"}}]`})
	template := `{"columns":{"high":"{p.high}","low":{"format":"{p.low}","unique":true}},"hidden":{"bound":"{/pair as p}"},"repeat":3,"output":"csv"}`
	for seed := uint64(1); seed <= 20; seed++ {
		out := written(t, newGenerator(t, dir, WithSeed(seed), onTestDay), template)
		rows := strings.Split(strings.TrimSuffix(out, "\n"), "\n")[1:]
		wantAllDifferent(t, rows)
		for _, r := range rows {
			if high, low, _ := strings.Cut(r, ","); strings.ToLower(high) != low {
				t.Fatalf("seed %d writes %q, want both columns of one pair", seed, r)
			}
		}
	}
}

func TestFakeRowsKeepsAUniqueColumnApartAndSaysWhenThePoolIsSpent(t *testing.T) {
	template := `{"columns":{"n":{"format":"{w}","w":["a","b","c"],"unique":true}}}`
	next, _, err := emptyGenerator(1).FakeRows(template)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for range 3 {
		r, err := next()
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, r.Columns()[0].Value)
	}
	if want := rowsWritten(t, 1, strings.TrimSuffix(template, "}")+`,"repeat":3,"output":"csv"}`); !slices.Equal(got, want) {
		t.Errorf("FakeRows draws %q, want the rows Write writes, %q", got, want)
	}
	_, err = next()
	wantRefusal(t, err, `"n"`, "3", "row 4")
	if !errors.Is(err, ErrTooManyRows) {
		t.Errorf("errors.Is(%v, ErrTooManyRows) = false, want a column with no value left to match it", err)
	}
}

func TestNewRecordTemplateRefusesAUniqueColumn(t *testing.T) {
	template := `{"columns":{"n":{"format":"{w}","w":["a","b"],"unique":true}}}`
	_, _, err := emptyGenerator(1).NewRecordTemplate(template)
	if err == nil || !strings.Contains(err.Error(), "FakeRows") || !strings.Contains(err.Error(), `"n"`) {
		t.Errorf("NewRecordTemplate = %v, want an error naming the column and FakeRows", err)
	}
	if _, _, err := emptyGenerator(1).FakeRecordTemplate(template); err != nil {
		t.Errorf("FakeRecordTemplate: %v, want one record, which no other can repeat", err)
	}
}

func TestNewRecordTemplateNamesEachUniqueColumn(t *testing.T) {
	template := `{"columns":{"m":{"format":"{w}","w":["a","b"],"unique":true},"n":{"format":"{w}","w":["c","d"],"unique":true}}}`
	_, _, err := emptyGenerator(1).NewRecordTemplate(template)
	if err == nil || !strings.Contains(err.Error(), `"m"`) || !strings.Contains(err.Error(), `"n"`) {
		t.Errorf("NewRecordTemplate = %v, want an error naming both unique columns", err)
	}
}

func TestFakeRunKeepsEachTemplatesUniqueColumnOnItsOwn(t *testing.T) {
	files := map[string]string{
		"first":  `{"columns":{"n":{"format":"{/pool}","unique":true}}}`,
		"second": `{"columns":{"n":{"format":"{/pool}","unique":true}}}`,
		"pool":   `["a","b","c"]`,
	}
	lines, _, err := fakeRun(t, files, Emit{Template: "first", Count: 3}, Emit{Template: "second", Count: 3})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"first", "second"} {
		rows := slices.Clone(lines[name])
		slices.Sort(rows)
		if strings.Join(rows, ",") != "a,b,c" {
			t.Errorf("%s holds %q, want a, b and c, each once", name, lines[name])
		}
	}
	wrote := false
	_, err = FakeRun([]Emit{{Template: "first", Count: 2}, {Template: "second", Count: 4}}, func(Emit, func() (*Record, error)) error {
		wrote = true
		return nil
	}, WithDataPath(writeData(t, files)), WithSeed(1), onTestDay)
	wantRefusal(t, err, "second", `"n"`, "3", "4")
	if wrote || errors.Is(err, ErrLoad) {
		t.Errorf("wrote = %v and the error is %v, want the run refused before the first write, as no failed load of data", wrote, err)
	}
	_, err = FakeRun([]Emit{{Template: "first", Count: 3}}, func(_ Emit, fake func() (*Record, error)) error {
		for range 4 {
			if _, err := fake(); err != nil {
				return err
			}
		}
		return nil
	}, WithDataPath(writeData(t, files)), WithSeed(1), onTestDay)
	wantRefusal(t, err, "fejkdata: first: ", `"n"`, "3", "row 4")
	if !errors.Is(err, ErrTooManyRows) {
		t.Errorf("errors.Is(%v, ErrTooManyRows) = false, want a fourth record of three values to match it", err)
	}
}

func TestUniqueColumnRefusalNamesEachColumnWithTooFewValues(t *testing.T) {
	template := `{"columns":{` +
		`"a":{"format":"{w}","w":["x","y"],"unique":true},` +
		`"b":{"format":"{w}","w":["x","y","z"],"unique":true},` +
		`"c":{"format":"{w}","w":["x","y","z","å"],"unique":true},` +
		`"d":{"format":"{w as k}{k}","w":["x","y"],"unique":true},` +
		`"e":{"format":"{w as q}{q}","w":["x","y","z"],"unique":true}},"repeat":4,"output":"csv"}`
	var out strings.Builder
	_, err := emptyGenerator(1).Write(&out, template)
	wantRefusal(t, err, `"a"`, `"b"`, `"d"`, `"e"`)
	if !errors.Is(err, ErrTooManyRows) {
		t.Errorf("error %q does not match ErrTooManyRows", err)
	}
	if strings.Contains(err.Error(), `"c"`) {
		t.Errorf("error %q names column c, which holds a value for each row", err)
	}
}

func TestUniqueColumnOfARecordThatALoneReferenceNames(t *testing.T) {
	dir := writeData(t, map[string]string{"row": `{"columns":{"n":{"format":"{w}","w":["a","b","c"],"unique":true}}}`})
	rows := strings.Split(strings.TrimSuffix(written(t, newGenerator(t, dir), `{"format":"{/row}","repeat":3,"output":"csv"}`), "\n"), "\n")[1:]
	slices.Sort(rows)
	if !slices.Equal(rows, []string{"a", "b", "c"}) {
		t.Errorf("wrote %q, want each of a, b and c once", rows)
	}
	var out strings.Builder
	_, err := newGenerator(t, dir).Write(&out, `{"format":"{/row}","repeat":4,"output":"csv"}`)
	wantRefusal(t, err, `"n"`, "3", "4")
}

func TestUniqueColumnCountsATableColumnAndATransform(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"city.json": `{"rows":"city.tsv","format":"{name}"}`,
		"city.tsv":  "name\tcode\nAlfa\t1\nBeta\t2\nGamma\t3\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, column := range []string{`{/city.name}`, `{/city}`, `{uppercase(/city.name)}`} {
		template := func(repeat int) string {
			return uniqueColumn(`{"format":"`+column+`","unique":true}`, repeat)
		}
		rows := strings.Split(strings.TrimSuffix(written(t, newGenerator(t, dir), template(1)), "\n"), "\n")[1:]
		if len(rows) != 1 {
			t.Errorf("%s: wrote %q, want one row", column, rows)
		}
		var out strings.Builder
		_, err := newGenerator(t, dir).Write(&out, template(4))
		wantRefusal(t, err, `"n"`, "3", "4")
	}
}

func TestUniqueColumnRefusalNamesTheFirstRowsCellItCannotCount(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"city.json": `{"rows":"city.tsv","format":"{name} {code}"}`,
		"city.tsv":  "name\tcode\n{int(1,6)}\t{upper(3)}\n{lower(2)}\tB\nx{int(7,9)}\tC\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, column := range []string{`{/city.name}`, `{/city}`} {
		for range 40 {
			var out strings.Builder
			_, err := newGenerator(t, dir).Write(&out, uniqueColumn(`{"format":"`+column+`","unique":true}`, 1))
			if err == nil || !strings.Contains(err.Error(), "{int(1,6)}") {
				t.Fatalf("%s: error %v, want it to name {int(1,6)}, the first row's cell the load cannot count, on every load", column, err)
			}
		}
	}
}

func TestUniqueIsRefusedOnAHiddenField(t *testing.T) {
	_, _, err := emptyGenerator(1).NewTemplate(`{"columns":{"n":"a"},"hidden":{"h":{"format":"a","unique":true}}}`)
	if err == nil || !strings.Contains(err.Error(), "unique") || !strings.Contains(err.Error(), "hidden") {
		t.Errorf("NewTemplate = %v, want an error saying a hidden field takes no unique", err)
	}
}

func TestAFieldNamedUniqueOutsideAColumnIsRefusedWhateverItHolds(t *testing.T) {
	for _, value := range []string{"true", "false", `"kept"`, "7"} {
		_, _, err := emptyGenerator(1).NewTemplate(`{"format":"{unique}","unique":` + value + `}`)
		for _, part := range []string{`"unique" is an option`, "column", "another name"} {
			if err == nil || !strings.Contains(err.Error(), part) {
				t.Errorf("unique %s: error %v does not name %q", value, err, part)
			}
		}
	}
}

func TestUniqueIsNeverAFieldAColumnOrANameWhateverItHolds(t *testing.T) {
	for name, template := range map[string]string{
		"a top-level list":       `{"format":"{unique}","unique":["a"]}`,
		"a field under a column": `{"columns":{"n":{"format":"{f}","f":{"format":"a","unique":"x"}}}}`,
		"a column":               `{"columns":{"unique":"x"}}`,
		"a hidden field":         `{"columns":{"n":"a"},"hidden":{"unique":"x"}}`,
		"a name":                 `{"format":"{x as unique}{unique}","x":"a"}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := emptyGenerator(1).NewTemplate(template)
			if err == nil || !strings.Contains(err.Error(), `"unique" is an option`) {
				t.Errorf("NewTemplate = %v, want an error saying unique is an option", err)
			}
		})
	}
}

func TestUniqueColumnTakesTrueOrFalseOnly(t *testing.T) {
	for _, value := range []string{`"yes"`, "1", "null", "[true]"} {
		_, _, err := emptyGenerator(1).NewTemplate(`{"columns":{"n":{"format":"a","unique":` + value + `}}}`)
		for _, part := range []string{`"unique" is an option`, "true or false"} {
			if err == nil || !strings.Contains(err.Error(), part) {
				t.Errorf("unique %s: error %v does not name %q", value, err, part)
			}
		}
	}
}

func TestUniqueColumnPrintsANullItemAsAnEmptyTextInOneRow(t *testing.T) {
	template := uniqueColumn(`{"format":"{w}","w":["a","b","c","d","e","f","g",null,null],"unique":true}`, 5)
	empty := 0
	for seed := uint64(1); seed <= 20; seed++ {
		rows := rowsWritten(t, seed, template)
		wantAllDifferent(t, rows)
		if slices.Contains(rows, `""`) || slices.Contains(rows, "") {
			empty++
		}
	}
	if empty == 0 {
		t.Error("no seed of 20 wrote an empty text, want most to: the nulls hold two draws of nine")
	}
}

func TestUniqueColumnCountsANullAndAnEmptyTextAsOneValue(t *testing.T) {
	var out strings.Builder
	_, err := emptyGenerator(1).Write(&out, uniqueColumn(`{"format":"{w}","w":["a","b","",null],"unique":true}`, 4))
	wantRefusal(t, err, `"n"`, "3", "4 rows")
}

func TestUniqueColumnWithASeqCountsUnderARepeat(t *testing.T) {
	rows := rowsWritten(t, 1, uniqueColumn(`{"format":"{w}{seq()}","w":["a","b"],"repeat":2,"unique":true}`, 50))
	wantAllDifferent(t, rows)
	if len(rows) != 50 {
		t.Errorf("wrote %d rows, want 50", len(rows))
	}
}

func TestHashSetHoldsWhatWasAdded(t *testing.T) {
	var s hashSet
	if s.has(0) || s.has(7) {
		t.Fatal("an empty set holds a hash")
	}
	for h := uint64(0); h < 5000; h += 2 {
		s.add(h * 0x9e3779b97f4a7c15)
		s.add(h * 0x9e3779b97f4a7c15)
	}
	for h := uint64(0); h < 5000; h++ {
		if s.has(h*0x9e3779b97f4a7c15) != (h%2 == 0) {
			t.Fatalf("has(%d) = %v after adding the even ones", h, h%2 != 0)
		}
	}
	if s.held != 2499 || len(s.slots) != 4096 {
		t.Errorf("the set holds %d hashes in %d slots, want 2499 in 4096: at most three slots in four full, each hash once", s.held, len(s.slots))
	}
}

func TestReadmeUniqueExample(t *testing.T) {
	section := readme(t)
	section = section[strings.Index(section, "\n### Unique\n"):]
	template := jsonBlock.FindStringSubmatch(section)
	text := regexp.MustCompile("(?s)```text\n(.*?)```").FindAllStringSubmatch(section, 2)
	if template == nil || len(text) < 2 {
		t.Fatal("README lost the Unique example")
	}
	run := func(repeat int) (string, error) {
		var out strings.Builder
		entry := fmt.Sprintf(`{"repeat":%d,"output":"csv",`, repeat) + strings.TrimPrefix(strings.TrimSpace(template[1]), "{")
		_, err := emptyGenerator(1).Write(&out, entry)
		return out.String(), err
	}
	if got, err := run(6); err != nil || got != text[0][1] {
		t.Fatalf("six rows = %q, %v, want what the README prints, %q", got, err, text[0][1])
	}
	if got, err := run(7); err == nil || got != "" || err.Error()+"\n" != text[1][1] {
		t.Fatalf("seven rows = %q, %v, want nothing and the README's refusal, %q", got, err, text[1][1])
	}
}

func TestADealtAndARedrawnUniqueColumnShareARecord(t *testing.T) {
	template := func(repeat int) string {
		return fmt.Sprintf(`{"columns":{"few":{"format":"{w}","w":["a","b","c"],"unique":true},"many":%s},"repeat":%d,"output":"csv"}`, largePool(true), repeat)
	}
	rows := rowsWritten(t, 1, template(3))
	few, many := map[string]bool{}, map[string]bool{}
	for _, row := range rows {
		cells := strings.Split(row, ",")
		few[cells[0]], many[cells[1]] = true, true
	}
	if len(few) != 3 || len(many) != 3 {
		t.Errorf("wrote %q, want three different values in each column", rows)
	}
	var out strings.Builder
	wantRefusal(t, onlyError(emptyGenerator(1).Write(&out, template(4))), `"few"`, "3", "4")
}

func TestAMisplacedUniqueIsRefusedOnEachFieldAtOnce(t *testing.T) {
	template := `{"columns":{"a":[{"format":"x","unique":true},"b"],"c":{"format":"{w}","w":{"format":"d","unique":true}}},"hidden":{"h":{"format":"x","unique":true}}}`
	_, _, err := emptyGenerator(1).NewTemplate(template)
	if err == nil {
		t.Fatal("NewTemplate: want an error")
	}
	for _, field := range []string{`field "a"`, `field "c"`, `field "h"`} {
		t.Run(field, func(t *testing.T) {
			if !strings.Contains(err.Error(), field) {
				t.Errorf("NewTemplate = %v, want it to name %s", err, field)
			}
		})
	}
}

func TestAStructWithTwoUniqueTagsNamesBoth(t *testing.T) {
	var s struct {
		M string `fake:"{\"format\":\"{w}\",\"w\":[\"a\",\"b\"],\"unique\":true}"`
		N string `fake:"{\"format\":\"{w}\",\"w\":[\"a\",\"b\"],\"unique\":true}"`
	}
	err := emptyGenerator(1).FakeStruct(&s)
	if err == nil || !strings.Contains(err.Error(), `"M"`) || !strings.Contains(err.Error(), `"N"`) {
		t.Errorf("FakeStruct = %v, want an error naming both fields", err)
	}
	for _, line := range strings.Split(strings.TrimPrefix(err.Error(), "fejkdata: "), "\n") {
		if !strings.HasPrefix(line, "struct: ") {
			t.Errorf("line %q of %v lacks the struct's label", line, err)
		}
	}
}

func TestEachMistakeOfANestedFieldNamesTheFieldsAboveIt(t *testing.T) {
	template := `{"columns":{"c":{"format":"{w}{x}","w":{"format":"d","unique":true},"x":{"format":"e","unique":true}}}}`
	_, _, err := emptyGenerator(1).NewTemplate(template)
	if err == nil {
		t.Fatal("NewTemplate: want an error")
	}
	lines := strings.Split(err.Error(), "\n")
	if len(lines) != 2 {
		t.Fatalf("NewTemplate = %v, want one line for each of the two mistakes", err)
	}
	for _, line := range lines {
		if !strings.Contains(line, `field "c": field `) {
			t.Errorf("line %q lacks the field above it", line)
		}
	}
}

func TestAChoiceNamesEachItemItRefuses(t *testing.T) {
	template := `{"columns":{"a":[{"format":"x","unique":true},"b",{"format":"y","unique":true}]}}`
	_, _, err := emptyGenerator(1).NewTemplate(template)
	if err == nil {
		t.Fatal("NewTemplate: want an error")
	}
	lines := strings.Split(err.Error(), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], "item 1: ") || !strings.Contains(lines[1], "item 3: ") {
		t.Errorf("NewTemplate = %v, want one line for item 1 and one for item 3", err)
	}
}

func TestAFieldWrittenTwiceIsNamedWhereItsFirstWritingFails(t *testing.T) {
	template := `{"format":"{w}","w":{"format":"x","unique":true},"hidden":{"w":"y"}}`
	_, _, err := emptyGenerator(1).NewTemplate(template)
	if err == nil || !strings.Contains(err.Error(), "write it once") {
		t.Errorf("NewTemplate = %v, want it to say field w is written twice", err)
	}
}

func TestMistakesOfWrittenAndHiddenFieldsComeInNameOrder(t *testing.T) {
	template := `{"format":"{b}{a}","b":{"format":"x","unique":true},"hidden":{"a":{"format":"y","unique":true}}}`
	_, _, err := emptyGenerator(1).NewTemplate(template)
	if err == nil {
		t.Fatal("NewTemplate: want an error")
	}
	if a, b := strings.Index(err.Error(), `field "a"`), strings.Index(err.Error(), `field "b"`); a < 0 || b < 0 || a > b {
		t.Errorf("NewTemplate = %v, want field a before field b", err)
	}
}

func TestAChoiceNamesTheItemWhoseWeightItRefuses(t *testing.T) {
	_, _, err := emptyGenerator(1).NewTemplate(`["a",{"format":"b","weight":-1}]`)
	if err == nil || !strings.Contains(err.Error(), "item 2: ") {
		t.Errorf("NewTemplate = %v, want an error naming item 2", err)
	}
}
