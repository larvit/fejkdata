package fejkdata

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
)

// runLines writes each emit's records, and returns each template's CSV lines. wrote reports whether the run reached its first write.
func runLines(t *testing.T, files map[string]string, emits ...Emit) (lines map[string][]string, wrote bool, err error) {
	t.Helper()
	lines = map[string][]string{}
	_, err = FakeRun(emits, func(e Emit, fake func() (*Record, error)) error {
		wrote = true
		for range e.Count {
			r, err := fake()
			if err != nil {
				return err
			}
			lines[e.Template] = append(lines[e.Template], r.CSVLine())
		}
		return nil
	}, WithDataPath(writeData(t, files)), WithSeed(7), onTestDay)
	return lines, wrote, err
}

func distinct(lines []string) []string {
	out := slices.Clone(lines)
	slices.Sort(out)
	return slices.Compact(out)
}

// manyPaths prints "aaaaaaaaaaaaaaaaa" along 1<<17 paths, more than a run lists, so a column that
// holds it has its rows drawn again, not dealt.
var manyPaths = strings.Repeat("{/a|/a2}", 17)

const uniqueReadOfParent = `{"columns":{"p":{"format":"{/dataset.parent.id}","unique":true}}}`

func TestUniqueColumnOfAnotherTemplatesRowsHoldsOnlyTheValuesThoseRowsPrinted(t *testing.T) {
	files := map[string]string{
		"parent": `{"columns":{"id":"{/pool}` + manyPaths + `"}}`,
		"child":  uniqueReadOfParent,
		"pool":   `["a","b","c","d","e","f","g","h"]`,
		"a":      `["a"]`,
		"a2":     `["a"]`,
	}
	t.Run("a child of a one-row parent is refused two rows before the first write", func(t *testing.T) {
		_, wrote, err := runLines(t, files, Emit{Template: "parent", Count: 1}, Emit{Template: "child", Count: 2})
		wantRefusal(t, err, "child", `"p"`, "1 value", "2 rows")
		if wrote || errors.Is(err, ErrLoad) {
			t.Errorf("wrote = %v and the error is %v, want the run refused before the first write, as no failed load of data", wrote, err)
		}
	})
	t.Run("the count is the values a seeded run's parent printed", func(t *testing.T) {
		parent, _, err := runLines(t, files, Emit{Template: "parent", Count: 5})
		if err != nil {
			t.Fatal(err)
		}
		printed := distinct(parent["parent"])
		if len(printed) < 2 || len(printed) > 4 {
			t.Fatalf("the parent printed %q, want 2 to 4 values of the pool's 8, some twice: choose another seed", parent["parent"])
		}
		lines, _, err := runLines(t, files, Emit{Template: "parent", Count: 5}, Emit{Template: "child", Count: len(printed)})
		if err != nil {
			t.Fatal(err)
		}
		if got := distinct(lines["child"]); !slices.Equal(got, printed) || len(lines["child"]) != len(printed) {
			t.Errorf("the child holds %q, want each of the parent's %q once", lines["child"], printed)
		}
		_, wrote, err := runLines(t, files, Emit{Template: "parent", Count: 5}, Emit{Template: "child", Count: len(printed) + 1})
		wantRefusal(t, err, "child", `"p"`, plural(len(printed)), string(rune(0x30+len(printed)+1))+" rows")
		if wrote {
			t.Error("the run wrote before it was refused")
		}
		filtered := maps.Clone(files)
		filtered["child"] = `{"columns":{"p":{"format":"{/dataset.parent.id where length 18}","unique":true}}}`
		_, _, err = runLines(t, filtered, Emit{Template: "parent", Count: 5}, Emit{Template: "child", Count: len(printed) + 1})
		wantRefusal(t, err, "child", `"p"`, plural(len(printed)))
	})
	t.Run("an entry with a repeat of 0 is read by no row", func(t *testing.T) {
		lines, _, err := runLines(t, files, Emit{Template: "parent", Count: 0}, Emit{Template: "child", Count: 0})
		if err != nil || len(lines["child"]) != 0 {
			t.Errorf("the run holds %q and fails with %v, want no record and no error", lines["child"], err)
		}
		_, _, err = runLines(t, files, Emit{Template: "parent", Count: 0}, Emit{Template: "child", Count: 2})
		if !errors.Is(err, ErrRun) {
			t.Errorf("a child of two rows fails with %v, want the run refused, since the parent holds no row to read", err)
		}
	})
	t.Run("an entry with a dotted name", func(t *testing.T) {
		dotted := map[string]string{
			"auth/users": files["parent"],
			"child":      strings.ReplaceAll(uniqueReadOfParent, "parent", "auth.users"),
			"pool":       files["pool"],
			"a":          files["a"],
			"a2":         files["a2"],
		}
		_, wrote, err := runLines(t, dotted, Emit{Template: "auth.users", Count: 1}, Emit{Template: "child", Count: 2})
		wantRefusal(t, err, "child", `"p"`, "1 value", "2 rows")
		if wrote {
			t.Error("the run wrote before it was refused")
		}
	})
}

func TestUniqueColumnFilteringAnotherTemplatesRowsCountsEachTextOnce(t *testing.T) {
	for name, column := range map[string]string{
		"a where clause":            `{/dataset.parent.v where length 1}`,
		"a draw bound to a name":    `{/dataset.parent.v where length 1 as x}{x}`,
		"a length that a name sets": `{/one as k}{/dataset.parent.v where length k}`,
	} {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{
				"parent": `{"columns":{"v":"a"}}`,
				"child":  `{"columns":{"p":{"format":"` + column + `","unique":true}}}`,
				"one":    `["1"]`,
			}
			_, wrote, err := runLines(t, files, Emit{Template: "parent", Count: 8}, Emit{Template: "child", Count: 2})
			wantRefusal(t, err, "child", `"p"`, "1 value", "2 rows")
			if wrote || errors.Is(err, ErrLoad) {
				t.Errorf("wrote = %v and the error is %v, want the run refused before the first write, as no failed load of data", wrote, err)
			}
		})
	}
}

func TestUniqueColumnOfAnotherTemplatesRowsAddsTheWeightsOfRowsPrintingOneText(t *testing.T) {
	files := map[string]string{
		"parent": `{"columns":{"id":"{/skewed}"}}`,
		"skewed": `[{"format":"a","weight":9},"b"]`,
		"one":    `["1"]`,
	}
	parent, _, err := runLines(t, files, Emit{Template: "parent", Count: 40})
	if err != nil {
		t.Fatal(err)
	}
	var likeliest int
	for _, line := range parent["parent"] {
		if line == "a" {
			likeliest++
		}
	}
	if len(distinct(parent["parent"])) != 2 || likeliest <= 30 {
		t.Fatalf("the parent printed %q, want two texts, one on more than 30 of the 40 rows: choose another seed", parent["parent"])
	}
	// A run deals a column it can list, and a dealt column reads no weight: reading the bound name
	// makes the plain read's column one it draws again.
	for name, column := range map[string]string{
		"a plain read":   `{/one as k}{k}{/dataset.parent.id}`,
		"a where clause": `{/dataset.parent.id where length 1}`,
	} {
		t.Run(name, func(t *testing.T) {
			files["child"] = `{"columns":{"p":{"format":"` + column + `","unique":true}}}`
			_, wrote, err := runLines(t, files, Emit{Template: "parent", Count: 40}, Emit{Template: "child", Count: 2})
			wantRefusal(t, err, "child", `"p"`)
			if wrote {
				t.Error("the run wrote before it was refused")
			}
		})
	}
}

// TestUniqueColumnReadingANameOfAnotherTemplatesRowTwiceIsWeighedByItsTexts reads a cell of one row
// of a table the run writes, then the row itself, which prints its first column. Most of the 40 rows
// hold one pair of texts, so a second record would rarely find a new value, though each of the 40 is
// a row of its own.
func TestUniqueColumnReadingANameOfAnotherTemplatesRowTwiceIsWeighedByItsTexts(t *testing.T) {
	files := map[string]string{
		"parent": `{"columns":{"a":"{/skewed}","b":"{/skewed}"}}`,
		"skewed": `[{"format":"a","weight":19},"b"]`,
		"child":  `{"columns":{"p":{"format":"{/dataset.parent as q}{q.b}{q}","unique":true}}}`,
	}
	parent, _, err := runLines(t, files, Emit{Template: "parent", Count: 40})
	if err != nil {
		t.Fatal(err)
	}
	counts, likeliest := map[string]int{}, 0
	for _, line := range parent["parent"] {
		counts[line]++
		likeliest = max(likeliest, counts[line])
	}
	if len(counts) < 2 || likeliest <= 30 {
		t.Fatalf("the parent printed %v, want two pairs or more, one on more than 30 of the 40 rows: choose another seed", counts)
	}
	_, wrote, err := runLines(t, files, Emit{Template: "parent", Count: 40}, Emit{Template: "child", Count: 2})
	wantRefusal(t, err, "child", `"p"`)
	if wrote {
		t.Error("the run wrote before it was refused")
	}
}

func plural(n int) string {
	return string(rune('0'+n)) + " values"
}

func TestUniqueColumnOfAPerEntryReadsItsParentsRow(t *testing.T) {
	for name, paths := range map[string]string{"a parent whose values a run lists": "", "a parent whose values a run draws again": manyPaths} {
		t.Run(name, func(t *testing.T) { uniqueColumnOfAPerEntryReadsItsParentsRow(t, paths) })
	}
}

func uniqueColumnOfAPerEntryReadsItsParentsRow(t *testing.T, paths string) {
	files := map[string]string{
		"parent": `{"columns":{"id":{"format":"{/pool}` + paths + `","unique":true},"kind":"{/kind}` + paths + `"}}`,
		"one":    `{"columns":{"p":{"format":"{/dataset.parent.id}","unique":true}}}`,
		"kinds":  `{"columns":{"p":{"format":"{/dataset.parent.kind}","unique":true}}}`,
		"more":   `{"columns":{"p":{"format":"{/dataset.parent.id}-{/pool}","unique":true}}}`,
		"after":  `{"columns":{"p":{"format":"{/pool}-{/dataset.parent.id}","unique":true}}}`,
		"whole":  `{"columns":{"p":{"format":"{/dataset.parent}","unique":true}}}`,
		"pool":   `["a","b","c","d","e","f","g","h"]`,
		"kind":   `["x"]`,
		"a":      `["a"]`,
		"a2":     `["a"]`,
	}
	t.Run("one record for each parent prints each parent's value, in the parents' order", func(t *testing.T) {
		lines, _, err := runLines(t, files, Emit{Template: "parent", Count: 6}, Emit{Template: "one", Count: 1, Per: "parent"})
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range lines["one"] {
			if id, _, _ := strings.Cut(lines["parent"][i], ","); line != id {
				t.Errorf("record %d of one holds %q, want its parent's %q", i+1, line, id)
			}
		}
		if len(lines["one"]) != 6 {
			t.Errorf("one holds %d records, want 6", len(lines["one"]))
		}
	})
	t.Run("one record for each parent prints each parent's first column where it reads the rows whole", func(t *testing.T) {
		lines, _, err := runLines(t, files, Emit{Template: "parent", Count: 6}, Emit{Template: "whole", Count: 1, Per: "parent"})
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range lines["whole"] {
			if id, _, _ := strings.Cut(lines["parent"][i], ","); line != id {
				t.Errorf("record %d of whole holds %q, want its parent's %q", i+1, line, id)
			}
		}
		if len(lines["whole"]) != 6 {
			t.Errorf("whole holds %d records, want 6", len(lines["whole"]))
		}
	})
	t.Run("two records for each parent are refused where the column prints the parent's value alone", func(t *testing.T) {
		_, wrote, err := runLines(t, files, Emit{Template: "parent", Count: 6}, Emit{Template: "one", Count: 2, Per: "parent"})
		wantRefusal(t, err, "one", `"p"`, "ask for fewer records per parent")
		if strings.Contains(err.Error(), "make the parent's") {
			t.Errorf("error %q asks for a unique parent column, and the parent's is unique", err)
		}
		if wrote {
			t.Error("the run wrote before it was refused")
		}
	})
	t.Run("two parents that print one value are refused a record each", func(t *testing.T) {
		_, wrote, err := runLines(t, files, Emit{Template: "parent", Count: 2}, Emit{Template: "kinds", Count: 1, Per: "parent"})
		wantRefusal(t, err, "kinds", `"p"`, `make the parent's "kind" unique`)
		if strings.Contains(err.Error(), "fewer records per parent") {
			t.Errorf("error %q asks for fewer records per parent, and the run asks for one", err)
		}
		if wrote {
			t.Error("the run wrote before it was refused")
		}
	})
	t.Run("two records for each parent keep the parent's value beside a draw of their own", func(t *testing.T) {
		lines, _, err := runLines(t, files, Emit{Template: "parent", Count: 6}, Emit{Template: "more", Count: 2, Per: "parent"})
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range lines["more"] {
			if id, _, _ := strings.Cut(lines["parent"][i/2], ","); !strings.HasPrefix(line, id+"-") {
				t.Errorf("record %d of more holds %q, want it to open with its parent's %q", i+1, line, id)
			}
		}
		if len(distinct(lines["more"])) != 12 {
			t.Errorf("more holds %q, want 12 values, each once", lines["more"])
		}
	})
	t.Run("two records for each parent keep the parent's value after a draw of their own", func(t *testing.T) {
		lines, _, err := runLines(t, files, Emit{Template: "parent", Count: 6}, Emit{Template: "after", Count: 2, Per: "parent"})
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range lines["after"] {
			if id, _, _ := strings.Cut(lines["parent"][i/2], ","); !strings.HasSuffix(line, "-"+id) {
				t.Errorf("record %d of after holds %q, want it to end with its parent's %q", i+1, line, id)
			}
		}
		if len(distinct(lines["after"])) != 12 {
			t.Errorf("after holds %q, want 12 values, each once", lines["after"])
		}
	})
	t.Run("a column that may print something else than its parent's value is judged against every earlier record", func(t *testing.T) {
		for name, format := range map[string]string{
			"an alternative":                 "{/dataset.parent.id|/kind}",
			"a name":                         "{/dataset.parent as r}{r.id}",
			"a where clause before its kind": "{/dataset.parent.id where length 1 to 99}{/dataset.parent.kind}",
		} {
			files := maps.Clone(files)
			files["other"] = `{"columns":{"p":{"format":"` + format + `","unique":true}}}`
			_, wrote, err := runLines(t, files, Emit{Template: "parent", Count: 8}, Emit{Template: "other", Count: 1, Per: "parent"})
			if !errors.Is(err, ErrTooManyRows) || wrote {
				t.Errorf("%s: the run of %s gave the error %v and wrote: %t, want it refused for its rows before it wrote", name, format, err, wrote)
			}
		}
	})
}

func TestUniqueColumnOfAPerEntryIsCappedOnlyWhereEqualValuesMeanEqualParentCells(t *testing.T) {
	parent := `{"columns":{"id":{"format":"{/ids}","unique":true},"kind":"{/kind}"}}`
	child := func(format string) string { return `{"columns":{"p":{"format":"` + format + `","unique":true}}}` }
	t.Run("a run whose parents' values may run into the text beside them is refused before the first write", func(t *testing.T) {
		grown := `["x","xx","xxx","xxxx","xxxxx","xxxxxx","xxxxxxx","xxxxxxxx"]`
		dashed := `["a","a-a","b","b-a","c","c-a","d","d-a"]`
		for name, c := range map[string]struct{ ids, q, format string }{
			"a draw of any length before the value":       {grown, `["x","xx"]`, "{/q}{/dataset.parent.id}"},
			"a draw of any length after the value":        {grown, `["x","xx"]`, "{/dataset.parent.id}{/q}"},
			"a separator after the value that it holds":   {dashed, `["a","a-a"]`, "{/dataset.parent.id}-{/q}"},
			"a separator before the value that it holds":  {dashed, `["a","a-a"]`, "{/q}-{/dataset.parent.id}"},
			"a value between two draws":                   {grown, `["a","b"]`, "{/q}-{/dataset.parent.id}-{/q}"},
			"a value of any length before another column": {grown, `["x"]`, "{/dataset.parent.id}{/dataset.parent.kind}{/q}{/q}"},
		} {
			files := map[string]string{"parent": parent, "child": child(c.format), "ids": c.ids, "q": c.q, "kind": `["x","xx"]`}
			_, wrote, err := runLines(t, files, Emit{Template: "parent", Count: 8}, Emit{Template: "child", Count: 1, Per: "parent"})
			if !errors.Is(err, ErrTooManyRows) || wrote {
				t.Errorf("%s: the run of %s gave the error %v and wrote: %t, want it refused for its rows before it wrote", name, c.format, err, wrote)
			}
		}
	})
	t.Run("two records for each parent keep a value whose end is certain", func(t *testing.T) {
		for name, c := range map[string]struct{ format, opens, ends string }{
			"values of one length before a draw":        {"{/dataset.parent.id}{/pool}", "", ""},
			"values of one length after a draw":         {"{/pool}{/dataset.parent.id}", "", ""},
			"a literal, the value, a separator, a draw": {"id {/dataset.parent.id}-{/pool}{/pool}", "id ", ""},
			"a draw, a separator, the value, a literal": {"{/pool}{/pool}-{/dataset.parent.id}.", "", "."},
		} {
			files := map[string]string{"parent": parent, "child": child(c.format), "ids": `["a","b","c","d","e","f","g","h"]`, "pool": `["a","b","c","d","e","f","g","h"]`, "kind": `["x"]`}
			lines, _, err := runLines(t, files, Emit{Template: "parent", Count: 6}, Emit{Template: "child", Count: 2, Per: "parent"})
			if err != nil {
				t.Errorf("%s: the run of %s fails with %v", name, c.format, err)
				continue
			}
			for i, line := range lines["child"] {
				id, _, _ := strings.Cut(lines["parent"][i/2], ",")
				if !strings.HasPrefix(line, c.opens) || !strings.HasSuffix(line, c.ends) || !strings.Contains(line, id) {
					t.Errorf("%s: record %d holds %q, want its parent's %q between %q and %q", name, i+1, line, id, c.opens, c.ends)
				}
			}
			if len(distinct(lines["child"])) != 12 {
				t.Errorf("%s: the child holds %q, want 12 values, each once", name, lines["child"])
			}
		}
	})
	t.Run("a column that holds two of its parent's is judged by the one that tells more parents apart", func(t *testing.T) {
		for _, format := range []string{"{/dataset.parent.kind}-{/dataset.parent.id}", "{/dataset.parent.id}-{/dataset.parent.kind}"} {
			files := map[string]string{"parent": parent, "child": child(format), "ids": `["a","b","c","d","e","f","g","h"]`, "kind": `["x"]`}
			lines, _, err := runLines(t, files, Emit{Template: "parent", Count: 6}, Emit{Template: "child", Count: 1, Per: "parent"})
			if err != nil {
				t.Errorf("the run of %s fails with %v", format, err)
				continue
			}
			for i, line := range lines["child"] {
				id, _, _ := strings.Cut(lines["parent"][i], ",")
				if want := strings.NewReplacer("{/dataset.parent.kind}", "x", "{/dataset.parent.id}", id).Replace(format); line != want {
					t.Errorf("record %d of %s holds %q, want %q", i+1, format, line, want)
				}
			}
			if len(lines["child"]) != 6 {
				t.Errorf("the run of %s holds %d records, want 6", format, len(lines["child"]))
			}
		}
	})
	t.Run("a column of another entry's rows is no column of the parent's", func(t *testing.T) {
		files := map[string]string{
			"other":  `{"columns":{"kind":"{/kind}"}}`,
			"parent": parent,
			"child":  child("{/dataset.other.kind}{/pool}-{/dataset.parent.id}"),
			"ids":    `["a","b","c","d","e","f","g","h"]`,
			"pool":   `["a","b","c","d","e","f","g","h"]`,
			"kind":   `["x"]`,
		}
		lines, _, err := runLines(t, files, Emit{Template: "other", Count: 8}, Emit{Template: "parent", Count: 6}, Emit{Template: "child", Count: 2, Per: "parent"})
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range lines["child"] {
			if id, _, _ := strings.Cut(lines["parent"][i/2], ","); !strings.HasSuffix(line, "-"+id) {
				t.Errorf("record %d holds %q, want it to end with its parent's %q", i+1, line, id)
			}
		}
		if len(distinct(lines["child"])) != 12 {
			t.Errorf("the child holds %q, want 12 values, each once", lines["child"])
		}
		files["child"] = child("{/dataset.other.kind}-{/q}{/dataset.parent.id}")
		files["ids"], files["q"] = `["x","xx","xxx","xxxx","xxxxx","xxxxxx","xxxxxxx","xxxxxxxx"]`, `["x","xx"]`
		_, wrote, err := runLines(t, files, Emit{Template: "other", Count: 1}, Emit{Template: "parent", Count: 8}, Emit{Template: "child", Count: 1, Per: "parent"})
		if !errors.Is(err, ErrTooManyRows) || wrote {
			t.Errorf("a run that holds the other entry's one row gave the error %v and wrote: %t, want it refused for its rows before it wrote", err, wrote)
		}
	})
}

func TestUniqueColumnOfAPerEntryHoldsItsParentsValueWhateverTheParentsNameAndRows(t *testing.T) {
	files := map[string]string{
		"auth/users": `{"columns":{"id":{"format":"{/pool}","unique":true}}}`,
		"codes":      `{"columns":{"p":{"format":"{/dataset.auth.users.id}-{/pool}","unique":true}}}`,
		"pool":       `["a","b","c","d","e","f","g","h"]`,
	}
	t.Run("a parent with a dotted name", func(t *testing.T) {
		lines, _, err := runLines(t, files, Emit{Template: "auth.users", Count: 6}, Emit{Template: "codes", Count: 2, Per: "auth.users"})
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range lines["codes"] {
			if id := lines["auth.users"][i/2]; !strings.HasPrefix(line, id+"-") {
				t.Errorf("record %d of codes holds %q, want its parent's %q first", i+1, line, id)
			}
		}
		if got := len(distinct(lines["codes"])); got != 12 {
			t.Errorf("codes holds %d values in %q, want 12", got, lines["codes"])
		}
	})
	t.Run("a parent of no rows gets no record", func(t *testing.T) {
		lines, _, err := runLines(t, files, Emit{Template: "auth.users", Count: 0}, Emit{Template: "codes", Count: 2, Per: "auth.users"})
		if err != nil || len(lines["codes"]) != 0 {
			t.Errorf("the run holds %q and fails with %v, want no record and no error", lines["codes"], err)
		}
	})
}

func TestUniqueColumnOfAPerEntryIsJudgedByItsParentsColumn(t *testing.T) {
	files := map[string]string{
		"parent": `{"columns":{"id":{"format":"{/size}","unique":true},"kind":"x","sort":"y","brace":{"format":"{{{/size}","unique":true}}}`,
		"dashed": `{"columns":{"p":{"format":"{/dataset.parent.id}-{/q}","unique":true}}}`,
		"braced": `{"columns":{"p":{"format":"{/dataset.parent.brace}-{/q}","unique":true}}}`,
		"tied":   `{"columns":{"p":{"format":"{/dataset.parent.kind}-{/dataset.parent.sort}","unique":true}}}`,
		"size":   `["x","xx","xxx","xxxx","xxxxx","xxxxxx","xxxxxxx","xxxxxxxx"]`,
		"q":      `["a","b"]`,
	}
	for _, name := range []string{"dashed", "braced"} {
		t.Run(name+": a value of any length before a dash that no value holds keeps its record", func(t *testing.T) {
			lines, _, err := runLines(t, files, Emit{Template: "parent", Count: 8}, Emit{Template: name, Count: 1, Per: "parent"})
			if err != nil {
				t.Fatal(err)
			}
			if got := len(distinct(lines[name])); got != 8 {
				t.Errorf("%s holds %d values in %q, want 8", name, got, lines[name])
			}
		})
	}
	t.Run("of two columns that tell as few parents apart, the refusal names the first", func(t *testing.T) {
		_, _, err := runLines(t, files, Emit{Template: "parent", Count: 2}, Emit{Template: "tied", Count: 1, Per: "parent"})
		wantRefusal(t, err, "tied", `its parent's "kind"`)
	})
	t.Run("two records each for parents that share a value are refused with both fixes", func(t *testing.T) {
		_, _, err := runLines(t, files, Emit{Template: "parent", Count: 2}, Emit{Template: "tied", Count: 2, Per: "parent"})
		wantRefusal(t, err, "tied", `make the parent's "kind" unique, ask for fewer records per parent, or`)
	})
}
