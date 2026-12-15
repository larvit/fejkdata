package fejkdata

import (
	"github.com/larvit/fejkdata/internal/engine/tree"
	"slices"
	"testing"
)

var lemmyPosts = `{
	"hidden": { "tier": ["hot", "cold"] },
	"columns": {
		"id": "{seq()}",
		"community_id": "{seq()}",
		"path": "0.{seq()}",
		"body": "{upper(40)}"
	}
}`

// heldColumns runs emits up to their first write, and returns the columns the run holds of each row
// template wrote.
func heldColumns(t *testing.T, files map[string]string, template string, emits ...Emit) []string {
	t.Helper()
	c, err := configOf([]Option{WithDataPath(writeData(t, files)), WithSeed(1), onTestDay})
	if err != nil {
		t.Fatal(err)
	}
	r, err := newRun(c, planned(emits), nil)
	if err != nil {
		t.Fatal(err)
	}
	run := r.root.Children()["dataset"].(*tree.Folder)
	return run.Children()[template].(*tree.Table).Rows().Header()
}

func TestFakeRunHoldsOnlyTheFirstColumnAndTheColumnsAChildReadsOfItsParentsRows(t *testing.T) {
	for child, want := range map[string][]string{
		`{ "columns": { "post": "{/dataset.posts as p}{p.community_id}", "tier": "{p.tier}" } }`: {"id", "community_id", "tier"},
		`{ "columns": { "post": "{/dataset.posts}", "path": "{/dataset.posts.path}" } }`:         {"id", "path"},
		`{ "columns": { "post": "{/dataset.posts unique 2 as ps}{ps[2]}" } }`:                    {"id"},
	} {
		files := map[string]string{"posts": lemmyPosts, "comments": child}
		if got := heldColumns(t, files, "posts", Emit{Template: "posts", Count: 3}, Emit{Template: "comments", Count: 5}); !slices.Equal(got, want) {
			t.Errorf("under %s, the run holds %v of each post, want %v", child, got, want)
		}
	}
}

func TestFakeRunHoldsAColumnWhoseNameHoldsATabByTheNameItsTableReads(t *testing.T) {
	files := map[string]string{
		"posts":    `{ "columns": { "id": "{seq()}", "x\ty": "payload", "body": "b" } }`,
		"comments": `{ "columns": { "post": "{/dataset.posts.x y}" } }`,
	}
	if got, want := heldColumns(t, files, "posts", Emit{Template: "posts", Count: 2}, Emit{Template: "comments", Count: 2}), []string{"id", "x y"}; !slices.Equal(got, want) {
		t.Errorf("the run holds %q of each post, want %q", got, want)
	}
}

func TestFakeRunHoldsEveryColumnOfAParentWhoseOnlyColumnAChildReadsMayBeEmpty(t *testing.T) {
	files := map[string]string{
		"posts":    `{ "columns": { "code": [null, ""], "body": "{upper(40)}" } }`,
		"comments": `{ "columns": { "post": "{/dataset.posts}" } }`,
	}
	if got, want := heldColumns(t, files, "posts", Emit{Template: "posts", Count: 3}, Emit{Template: "comments", Count: 5}), []string{"code", "body"}; !slices.Equal(got, want) {
		t.Errorf("the run holds %v of each post, want %v", got, want)
	}
	if _, _, err := fakeRun(t, files, Emit{Template: "posts", Count: 3}, Emit{Template: "comments", Count: 5}); err != nil {
		t.Errorf("FakeRun = %v, want the run written", err)
	}
}

func TestReadSizeCountsEachRowsTextAndItsCellsUpToTheMost(t *testing.T) {
	row := len("a\tbc") + 2*32
	size := readSize{total: 10, most: 10 + 2*row}
	for i := range 2 {
		if !size.add("a\tbc", 2) {
			t.Fatalf("row %d is refused at %d of %d", i+1, size.total, size.most)
		}
	}
	if size.total != size.most {
		t.Errorf("two rows bring the size to %d, want %d", size.total, size.most)
	}
	if size.add("", 1) {
		t.Errorf("a row past the most is taken, at %d of %d", size.total, size.most)
	}
}
