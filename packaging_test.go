package fejkdata

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	archiveFiles  = regexp.MustCompile(`(?m)^      - (?:src: )?(\S+)$`)
	packagingPath = regexp.MustCompile(`packaging=\$\(changed ([^)]*)\)`)
	codePath      = regexp.MustCompile(`code=\$\(changed ([^)]*)\)`)
	// copiedMarkdown is what GoReleaser only copies into its archives. An edit can't break the packaging, so it starts
	// no dry run. A removal can, so CI runs the Go tests for one.
	copiedMarkdown = []string{"CHANGELOG.md", "README.md", "docs/locales/*.md"}
)

func TestEachFileAnArchiveShipsIsCheckedWhenItChanges(t *testing.T) {
	goreleaser, err := os.ReadFile("release-tooling/goreleaser.yaml")
	if err != nil {
		t.Fatal(err)
	}
	archives, _, _ := strings.Cut(string(goreleaser), "\nchecksum:")
	_, archives, _ = strings.Cut(archives, "    files:\n")
	dryRun, tests := testWorkflowPaths(t, packagingPath), testWorkflowPaths(t, codePath)
	shipped := archiveFiles.FindAllStringSubmatch(archives, -1)
	if len(shipped) < 4 {
		t.Fatalf("found only %d archive files in goreleaser.yaml", len(shipped))
	}
	for _, m := range shipped {
		if !slices.Contains(copiedMarkdown, m[1]) {
			if !coveredBy(m[1], dryRun) {
				t.Errorf("an archive ships %s, which test.yml's packaging filter %v does not cover, so a change to it skips the Packages dry run", m[1], dryRun)
			}
			continue
		}
		if found, err := filepath.Glob(m[1]); err != nil || len(found) == 0 {
			t.Errorf("an archive ships %s, which matches no file", m[1])
		}
		folder := strings.TrimSuffix(m[1], "/*.md")
		if !coveredBy(folder, tests) {
			t.Errorf("an archive ships %s, which test.yml's code filter %v does not cover, so removing it runs no test", m[1], tests)
		}
		if coveredBy(folder, dryRun) {
			t.Errorf("test.yml's packaging filter %v covers %s, which the archives only copy, so an edit starts a dry run for nothing", dryRun, m[1])
		}
	}
}

// The wheels and the npm package are each built with their own README.
func TestTheDryRunCoversEachPackagesREADME(t *testing.T) {
	dryRun := testWorkflowPaths(t, packagingPath)
	for _, file := range []string{"npm-package/README.md", "python-package/README.md"} {
		if !coveredBy(file, dryRun) {
			t.Errorf("a package is built with %s, which test.yml's packaging filter %v does not cover", file, dryRun)
		}
	}
}

// The Dockerfile copies LICENSE, and decisions_test.go reads the decision log.
func TestTheTestsRunWhenAFileTheyReadChanges(t *testing.T) {
	tests := testWorkflowPaths(t, codePath)
	for _, file := range []string{"LICENSE", "docs/decisions.md"} {
		if !coveredBy(file, tests) {
			t.Errorf("the build reads %s, which test.yml's code filter %v does not cover, so a change to it runs no test", file, tests)
		}
	}
}

func testWorkflowPaths(t *testing.T, filter *regexp.Regexp) []string {
	t.Helper()
	workflow, err := os.ReadFile(".github/workflows/test.yml")
	if err != nil {
		t.Fatal(err)
	}
	match := filter.FindStringSubmatch(string(workflow))
	if match == nil {
		t.Fatalf("test.yml sets no filter matching %s", filter)
	}
	return strings.Fields(strings.ReplaceAll(match[1], "'", ""))
}

func coveredBy(file string, paths []string) bool {
	for _, p := range paths {
		if file == p || strings.HasPrefix(file, p+"/") {
			return true
		}
		if strings.HasPrefix(p, "*.") && strings.HasSuffix(file, p[1:]) {
			return true
		}
	}
	return false
}

// noticeSurfaces is each file that names what a release channel carries, and how many of its
// lists must name every notice file.
var noticeSurfaces = []struct {
	file     string
	lists    int
	baseName bool
}{
	{file: "release-tooling/goreleaser.yaml", lists: 3},
	{file: "release-tooling/image.Dockerfile", lists: 1},
	{file: "Dockerfile", lists: 1},
	{file: ".github/workflows/test.yml", lists: 1},
	{file: "npm-package/package.json", lists: 1, baseName: true},
	{file: ".github/workflows/packages.yml", lists: 1, baseName: true},
}

func TestEveryReleaseChannelCarriesEachNoticeFile(t *testing.T) {
	list, err := os.ReadFile("release-tooling/notice-files.txt")
	if err != nil {
		t.Fatal(err)
	}
	notices := strings.Fields(string(list))
	if len(notices) < 3 {
		t.Fatalf("release-tooling/notice-files.txt names %d files, want LICENSE, DATA-LICENSES.md and each dataset's own notice", len(notices))
	}
	for _, surface := range noticeSurfaces {
		text, err := os.ReadFile(surface.file)
		if err != nil {
			t.Fatal(err)
		}
		for _, notice := range notices {
			name := notice
			if surface.baseName {
				name = path.Base(notice)
			}
			named := regexp.MustCompile(`(^|[\s"'])` + regexp.QuoteMeta(name) + `($|[\s"',])`)
			if got := len(named.FindAllIndex(text, -1)); got < surface.lists {
				t.Errorf("%s names %s %d times, want %d: release-tooling/notice-files.txt lists it, so every channel ships it", surface.file, name, got, surface.lists)
			}
		}
	}
}

var (
	readmeLead      = regexp.MustCompile(`(?m)^(Fake data for tests\. [^.\n]*\.)`)
	descriptionLine = regexp.MustCompile(`(?m)^    description: &description (.*)$`)
)

func TestPackageDescriptionsKeepTheREADMEsLead(t *testing.T) {
	m := readmeLead.FindStringSubmatch(readme(t))
	if m == nil {
		t.Fatal("the README has no line opening with two sentences, the first \"Fake data for tests.\"")
	}
	lead := strings.ToLower(m[1])
	goreleaser, err := os.ReadFile("release-tooling/goreleaser.yaml")
	if err != nil {
		t.Fatal(err)
	}
	description := descriptionLine.FindSubmatch(goreleaser)
	if description == nil {
		t.Fatal("goreleaser.yaml has no nfpms `description: &description` line")
	}
	doc, err := os.ReadFile("doc.go")
	if err != nil {
		t.Fatal(err)
	}
	firstLine, _, _ := strings.Cut(string(doc), "\n")
	for name, text := range map[string]string{
		"the description in release-tooling/goreleaser.yaml, which brew, scoop, apt, dnf and apk show": string(description[1]),
		"the first line of doc.go, which pkg.go.dev shows":                                             firstLine,
	} {
		if !strings.Contains(strings.ToLower(text), lead) {
			t.Errorf("%s does not hold the README's lead, so a reader there meets older words; copy %q from README.md", name, m[1])
		}
	}
}
