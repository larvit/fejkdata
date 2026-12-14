package fejkdata

import (
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"
)

var conversations = `{ "columns": { "opened": "{date(2025-01-01,2025-12-31,'2006-01-02')}", "id": "{seq()}", "created": "{date(2026-01-01,2026-12-31,'2006-01-02')}", "seats": "{int(2,9)}" } }`

func TestFakeRunAChildAddsDaysToADateColumnOfItsParentRow(t *testing.T) {
	files := map[string]string{
		"conv": conversations,
		"msg":  `{ "columns": { "conv": "{/dataset.conv as c}{c.id}", "created": "{c.created}", "sent": "{adddays(c.created,3)}", "seats": { "format": "{calc(n + 1, 0)}", "n": "{c.seats}", "datatype": "integer" }, "of": "{c.seats}", "opened": "{c.opened}", "next": "{adddays(c.opened,1)}" } }`,
	}
	lines, _, err := fakeRun(t, files, Emit{Template: "conv", Count: 5}, Emit{Template: "msg", Count: 20})
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range lines["msg"] {
		cells := strings.Split(l, ",")
		created, err := time.Parse("2006-01-02", cells[1])
		if err != nil {
			t.Fatal(err)
		}
		of, err := strconv.Atoi(cells[4])
		if err != nil {
			t.Fatal(err)
		}
		opened, err := time.Parse("2006-01-02", cells[5])
		if err != nil {
			t.Fatal(err)
		}
		if want := opened.AddDate(0, 0, 1).Format("2006-01-02"); cells[6] != want {
			t.Fatalf("msg %q, want next %s, the day after its conversation opened, read from its parent's first column", l, want)
		}
		if want := created.AddDate(0, 0, 3).Format("2006-01-02"); cells[2] != want || cells[3] != strconv.Itoa(of+1) {
			t.Fatalf("msg %q, want sent %s, three days after its conversation, and seats %d", l, want, of+1)
		}
	}
}

func TestFakeRunAChildsAddDaysFailsToLoadOverAParentColumnNotProvenADate(t *testing.T) {
	for name, created := range map[string]string{
		"that may be null":                `["{date(2026-01-01,2026-12-31,'2006-01-02')}", null]`,
		"whose layout a table cell loses": `"{date(2026-01-01,2026-12-31,'2006-01-02\t15')}"`,
		"that is text":                    `"{upper(4)}"`,
	} {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{
				"conv": `{ "columns": { "id": "{seq()}", "created": ` + created + ` } }`,
				"msg":  `{ "columns": { "conv": "{/dataset.conv as c}{c.id}", "sent": "{adddays(c.created,3)}" } }`,
			}
			lines, _, err := fakeRun(t, files, Emit{Template: "conv", Count: 5}, Emit{Template: "msg", Count: 20})
			if !errors.Is(err, ErrLoad) || !strings.Contains(err.Error(), "c.created is not proven a date") || len(lines) != 0 {
				t.Errorf("FakeRun = %v, after %v, want an ErrLoad saying c.created is not proven a date, before any record", err, lines)
			}
		})
	}
}

func TestFakeRunAChildsTypedCalcFailsToLoadOverAParentColumnNotProvenANumber(t *testing.T) {
	for name, n := range map[string]string{
		"that may be null":                   `["{int(1,9)}", null]`,
		"that reads a list holding one text": `"{/zip}"`,
	} {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{
				"zip":    `["11111", "22222", "33333", "44444", "55555", "abcde"]`,
				"orders": `{ "columns": { "id": "{seq()}", "n": ` + n + ` } }`,
				"lines":  `{ "columns": { "order": "{/dataset.orders as o}{o.id}", "c": { "format": "{calc(q*2,0)}", "q": "{o.n}", "datatype": "integer" } } }`,
			}
			lines, _, err := fakeRun(t, files, Emit{Template: "orders", Count: 1}, Emit{Template: "lines", Count: 3})
			if !errors.Is(err, ErrLoad) || !strings.Contains(err.Error(), `operand "q"`) || len(lines) != 0 {
				t.Errorf("FakeRun = %v, after %v, want an ErrLoad naming the operand \"q\" before any record, though no order drew the value that is not a number", err, lines)
			}
		})
	}
}

var hiddenContacts = `{
	"format": "{inbox as i}",
	"hidden": { "inbox": ["a", "b", "c", "d"], "due": "{date(2026-01-01,2026-06-30,'2006-01-02')}", "code": "{upper(4)}" },
	"id": "{seq()}",
	"tag": "{i}"
}`

func TestFakeRunAChildReadsAHiddenFieldOfItsParentThatWritesNoColumnForIt(t *testing.T) {
	files := map[string]string{
		"contacts": hiddenContacts,
		"links":    `{ "columns": { "contact": "{/dataset.contacts as c}{c.id}", "inbox": "{c.inbox}", "code": "{c.code}", "due": "{c.due}", "after": "{adddays(c.due,3)}" } }`,
	}
	lines, _, err := fakeRun(t, files, Emit{Template: "contacts", Count: 6}, Emit{Template: "links", Count: 30})
	if err != nil {
		t.Fatal(err)
	}
	tagOf := map[string]string{}
	for _, l := range lines["contacts"] {
		cells := strings.Split(l, ",")
		if len(cells) != 2 {
			t.Fatalf("contact %q, want its two columns, id and tag, and none for a hidden field", l)
		}
		tagOf[cells[0]] = cells[1]
	}
	codeOf := map[string]string{}
	for _, l := range lines["links"] {
		cells := strings.Split(l, ",")
		if tag, exists := tagOf[cells[0]]; !exists || cells[1] != tag {
			t.Fatalf("link %q, want the inbox its contact drew, of %v", l, tagOf)
		}
		if code, seen := codeOf[cells[0]]; len(cells[2]) != 4 || seen && code != cells[2] {
			t.Fatalf("link %q, want its contact's one code of four letters, after %v", l, codeOf)
		}
		codeOf[cells[0]] = cells[2]
		due, err := time.Parse("2006-01-02", cells[3])
		if err != nil {
			t.Fatal(err)
		}
		if want := due.AddDate(0, 0, 3).Format("2006-01-02"); cells[4] != want {
			t.Fatalf("link %q, want after %s, three days after its contact's hidden due", l, want)
		}
	}
}

func TestFakeRunKeepsATemplatesRowsWhetherOrNotAChildReadsItsHiddenFields(t *testing.T) {
	files := map[string]string{
		"contacts": hiddenContacts,
		"links":    `{ "columns": { "contact": "{/dataset.contacts as c}{c.id}", "code": "{c.code}" } }`,
	}
	alone, _, err := fakeRun(t, files, Emit{Template: "contacts", Count: 6})
	if err != nil {
		t.Fatal(err)
	}
	read, _, err := fakeRun(t, files, Emit{Template: "contacts", Count: 6}, Emit{Template: "links", Count: 3})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Join(read["contacts"], "\n"), strings.Join(alone["contacts"], "\n"); got != want {
		t.Errorf("contacts beside a child that reads a hidden field:\n%s\nwant as without it:\n%s", got, want)
	}
}

func TestFakeRunDrawsHiddenFieldsAfterTheColumnsInNameOrder(t *testing.T) {
	files := map[string]string{
		"p": `{ "columns": { "id": "{seq()}" }, "hidden": { "n": "{seq()}", "m": "{seq()}" } }`,
		"k": `{ "columns": { "id": "{/dataset.p as p}{p.id}", "m": "{p.m}", "n": "{p.n}" } }`,
	}
	lines, _, err := fakeRun(t, files, Emit{Template: "p", Count: 3}, Emit{Template: "k", Count: 12})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(lines["p"], " "); got != "1 4 7" {
		t.Fatalf("p = %q, want ids 1 4 7: each record counts its id first, then its two hidden fields", got)
	}
	for _, l := range lines["k"] {
		if l != "1,2,3" && l != "4,5,6" && l != "7,8,9" {
			t.Fatalf("k %q, want an id, then its m and n counted after it in name order", l)
		}
	}
}

func TestFakeRunAOneColumnParentWithAHiddenFieldMayDrawAnEmptyColumn(t *testing.T) {
	files := map[string]string{
		"p": `{ "columns": { "note": "" }, "hidden": { "n": "{seq()}" } }`,
		"k": `{ "columns": { "n": "{/dataset.p as p}{p.n}", "note": "{p.note}" } }`,
	}
	lines, _, err := fakeRun(t, files, Emit{Template: "p", Count: 2}, Emit{Template: "k", Count: 4})
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range lines["k"] {
		if l != `1,""` && l != `2,""` {
			t.Fatalf("k %q, want its parent's hidden count and an empty note", l)
		}
	}
}

func TestFakeRunAChildsTypedCalcFailsToLoadOverAParentFieldBoundToAJoinedUniqueDraw(t *testing.T) {
	for name, fields := range map[string]string{
		"a column":       `"n": ["1", "2", "3"]`,
		"a hidden field": `"hidden": { "n": ["1", "2", "3"] }`,
	} {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{
				"orders": `{ "format": "{n unique 2 joined ',' as q}", "id": "{seq()}", ` + fields + ` }`,
				"lines":  `{ "columns": { "order": "{/dataset.orders as o}{o.id}", "c": { "format": "{calc(q*2,0)}", "q": "{o.n}", "datatype": "integer" } } }`,
			}
			lines, _, err := fakeRun(t, files, Emit{Template: "orders", Count: 1}, Emit{Template: "lines", Count: 3})
			if !errors.Is(err, ErrLoad) || !strings.Contains(err.Error(), `operand "q"`) || len(lines) != 0 {
				t.Errorf("FakeRun = %v, after %v, want an ErrLoad naming the operand \"q\" before any record: orders prints two of its n joined by a comma, which is no number", err, lines)
			}
		})
	}
}

func TestFakeRunAChildsTypedCalcFailsToLoadOverAParentFieldBoundToAWhereClauseThatMayFallBack(t *testing.T) {
	for name, orders := range map[string]string{
		"a hidden field with an else": `"format": "{t as u}{n where not u else 'none' as q}", "hidden": { "n": ["1"] }`,
		"a column with an else":       `"format": "{t as u}{n where not u else 'none' as q}", "n": ["1"]`,
		"a column without an else":    `"format": "{t as u}{n where not u as q}", "n": ["1"]`,
	} {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{
				"orders": `{ ` + orders + `, "id": "{seq()}", "t": ["1", "2"] }`,
				"lines":  `{ "columns": { "order": "{/dataset.orders as o}{o.id}", "c": { "format": "{calc(q*2,0)}", "q": "{o.n}", "datatype": "integer" } } }`,
			}
			lines, _, err := fakeRun(t, files, Emit{Template: "orders", Count: 6}, Emit{Template: "lines", Count: 6})
			if !errors.Is(err, ErrLoad) || !strings.Contains(err.Error(), `operand "q"`) || len(lines) != 0 {
				t.Errorf("FakeRun = %v, after %v, want an ErrLoad naming the operand \"q\" before any record: where t draws 1, no n passes the where clause, and orders prints its fallback or an empty text, which is no number", err, lines)
			}
		})
	}
}

func TestFakeRunAChildsTypedCalcLoadsOverAParentFieldBoundToAWhereClauseThatNeverFallsBack(t *testing.T) {
	files := map[string]string{
		"orders": `{ "format": "{n where not '1' as q}", "id": "{seq()}", "n": ["1", "2"] }`,
		"lines":  `{ "columns": { "order": "{/dataset.orders as o}{o.id}", "c": { "format": "{calc(q*2,0)}", "q": "{o.n}", "datatype": "integer" } } }`,
	}
	lines, _, err := fakeRun(t, files, Emit{Template: "orders", Count: 2}, Emit{Template: "lines", Count: 2})
	if err != nil {
		t.Fatalf("FakeRun = %v, want no error: the where clause leaves out a quoted text, so orders always prints an n, which is a number", err)
	}
	for _, line := range lines["lines"] {
		if !strings.HasSuffix(line, ",4") {
			t.Errorf("lines wrote %q, want c to be 4: the only n that passes the where clause is 2", line)
		}
	}
}
