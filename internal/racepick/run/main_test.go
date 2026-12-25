package main

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/larvit/fejkdata/internal/racepick"
)

func files(sources map[string]string) fstest.MapFS {
	root := fstest.MapFS{}
	for name, source := range sources {
		root[name] = &fstest.MapFile{Data: []byte(source)}
	}
	return root
}

const shared = `package m

import "sync"

var mu sync.Mutex
var once sync.Once
var loaded = sync.OnceValue(func() int { return 1 })

func start() {
	racepick.Workers()
	go work()
}

func locked() {
	mu.Lock()
	defer mu.Unlock()
}

func built() {
	once.Do(work)
}

func work() {}
`

func mistakesIn(t *testing.T, sources map[string]string, profile string, picks ...racepick.Pick) []string {
	t.Helper()
	got, err := check(files(sources), "example.com/m", picks, strings.NewReader(profile))
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func wantMistakes(t *testing.T, got []string, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("check = %q, want %d mistakes about %q", got, len(want), want)
	}
	for i, w := range want {
		if !strings.Contains(got[i], w) {
			t.Errorf("mistake %d = %q, want it to name %q", i, got[i], w)
		}
	}
}

func TestCheckNamesEachGoroutineAndLockTheRunMisses(t *testing.T) {
	got := mistakesIn(t, map[string]string{"a.go": shared}, "mode: set\nexample.com/m/a.go:9.14,12.2 2 0\n")
	wantMistakes(t, got, "a.go:7", "a.go:11", "a.go:15", "a.go:20")
}

func TestCheckPassesAGoroutineAndLockTheRunReaches(t *testing.T) {
	profile := "mode: set\n" +
		"example.com/m/a.go:7.40,7.52 1 1\n" +
		"example.com/m/a.go:9.14,12.2 2 1\n" +
		"example.com/m/a.go:14.15,17.2 2 1\n" +
		"example.com/m/a.go:19.14,21.2 1 0\n" +
		"example.com/m/a.go:19.14,21.2 1 2\n"
	wantMistakes(t, mistakesIn(t, map[string]string{"a.go": shared}, profile))
}

func TestCheckNamesEachGoroutineThatDoesNotCallWorkers(t *testing.T) {
	source := `package m

func one() { go one() }

func two() { group.Go(two) }

var three = func() { go one() }

func four() { racepick.Workers(); go one() }
`
	profile := "mode: set\nexample.com/m/a.go:1.1,10.1 1 1\n"
	got := mistakesIn(t, map[string]string{"a.go": source}, profile)
	wantMistakes(t, got, "a.go:3: call racepick.Workers", "a.go:5: call racepick.Workers", "a.go:7: call racepick.Workers")
}

func TestCheckSkipsWhatTheBuildLeavesOut(t *testing.T) {
	sources := map[string]string{
		"a.go":             "//go:build ignore\n\npackage m\n\nfunc f() { go f() }\n",
		"a_js.go":          "package m\n\nfunc g() { go g() }\n",
		"a_amd64.s":        "// not Go\n",
		"testdata/b.go":    "package b\n\nfunc f() { go f() }\n",
		".claude/c/c.go":   "package c\n\nfunc f() { go f() }\n",
		"_examples/d/d.go": "package d\n\nfunc f() { go f() }\n",
	}
	wantMistakes(t, mistakesIn(t, sources, "mode: set\n"))
}

const testsWithGoroutines = `package m_test

import "testing"

func inTwo(work func()) {
	go work()
	work()
}

func throughAnother(work func()) { inTwo(work) }

func TestDirect(t *testing.T) {
	go func() {}()
}

func TestThroughAHelper(t *testing.T) {
	throughAnother(func() {})
}

func TestThroughAGroup(t *testing.T) {
	var wg sync.WaitGroup
	wg.Go(func() {})
}

func TestAlone(t *testing.T) { _ = t }

var launch = func() { go func() {}() }

var _ = launch

func TestThroughAVariable(t *testing.T) { launch() }

func TestMain(m *testing.M) {}
`

func TestCheckNamesEachUnlistedTestThatStartsAGoroutine(t *testing.T) {
	got := mistakesIn(t, map[string]string{"sub/a_test.go": testsWithGoroutines}, "mode: set\n")
	wantMistakes(t, got, "./sub TestDirect", "./sub TestThroughAGroup", "./sub TestThroughAHelper",
		"./sub TestThroughAVariable")
}

func TestCheckPassesListedTestsThatStartAGoroutine(t *testing.T) {
	got := mistakesIn(t, map[string]string{"sub/a_test.go": testsWithGoroutines}, "mode: set\n",
		racepick.Pick{Dir: "./sub", Test: "TestDirect"}, racepick.Pick{Dir: "./sub", Test: "TestThroughAGroup"},
		racepick.Pick{Dir: "./sub", Test: "TestThroughAHelper"}, racepick.Pick{Dir: "./sub", Test: "TestThroughAVariable"})
	wantMistakes(t, got)
}

func TestCheckNamesEachListedTestThatDoesNotExist(t *testing.T) {
	got := mistakesIn(t, map[string]string{"sub/a_test.go": testsWithGoroutines}, "mode: set\n",
		racepick.Pick{Dir: "./sub", Test: "TestDirect"}, racepick.Pick{Dir: "./sub", Test: "TestThroughAGroup"},
		racepick.Pick{Dir: "./sub", Test: "TestThroughAHelper"}, racepick.Pick{Dir: "./sub", Test: "TestThroughAVariable"},
		racepick.Pick{Dir: "./sub", Test: "TestRenamed"}, racepick.Pick{Dir: "./sub", Test: "TestMain"},
		racepick.Pick{Dir: ".", Test: "TestAlone"})
	wantMistakes(t, got, ". TestAlone", "./sub TestMain", "./sub TestRenamed")
}

func TestTestArgsRunTheListedTestsOfTheirPackages(t *testing.T) {
	got := testArgs([]racepick.Pick{{Dir: ".", Test: "TestB"}, {Dir: "./cli", Test: "TestA"}, {Dir: ".", Test: "TestA"}})
	want := []string{"-run", "^(TestA|TestB)$", ".", "./cli"}
	if !slices.Equal(got, want) {
		t.Errorf("testArgs = %q, want %q", got, want)
	}
}

func TestCoverageIsMeasuredInTheFoldersThatHoldAGoroutineOrLock(t *testing.T) {
	got, err := coverFlag(files(map[string]string{
		"a.go":                      shared,
		"internal/plain/a.go":       "package plain\n",
		"internal/rows/a.go":        shared,
		"internal/rows/b.go":        shared,
		"internal/tagged/a.go":      "//go:build never\n\n" + shared,
		"internal/tested/a.go":      "package tested\n",
		"internal/tested/a_test.go": "package tested\n\nfunc TestGo() { go TestGo() }\n",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if want := "-coverpkg=.,./internal/rows"; got != want {
		t.Errorf("coverFlag = %q, want %q", got, want)
	}
}

func TestCheckCountsAOnceWithNoBodyToEnterWhereItIsCalled(t *testing.T) {
	source := `package m

import "sync"

var empty = sync.OnceFunc(func() {})

func named() { sync.OnceFunc(work)() }

func work() {}
`
	wantMistakes(t, mistakesIn(t, map[string]string{"a.go": source}, "mode: set\n"), "a.go:5", "a.go:7")
}

func TestReachedHoldsFromABlocksStartToBeforeItsEnd(t *testing.T) {
	blocks := []block{{fromLine: 2, fromCol: 5, toLine: 4, toCol: 10}}
	for at, want := range map[[2]int]bool{
		{1, 9}: false, {2, 4}: false, {2, 5}: true, {3, 1}: true, {3, 20}: true,
		{4, 9}: true, {4, 10}: false, {5, 1}: false,
	} {
		if got := reached(blocks, site{line: at[0], col: at[1]}); got != want {
			t.Errorf("reached line %d column %d = %t, want %t", at[0], at[1], got, want)
		}
	}
}
