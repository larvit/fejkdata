package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func readmeUnder(t *testing.T, heading string) string {
	t.Helper()
	readme, err := os.ReadFile(filepath.Join("..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, section, found := strings.Cut(string(readme), "\n"+heading+"\n")
	if !found {
		t.Fatalf("README lost %q", heading)
	}
	return regexp.MustCompile(`\n##+ `).Split(section, 2)[0]
}

// readmeShopJSON is the README's shop.json.
func readmeShopJSON(t *testing.T) string {
	t.Helper()
	block := regexp.MustCompile("(?s)```json\n(.*?)```").FindStringSubmatch(readmeUnder(t, "### Linked templates"))
	if block == nil {
		t.Fatal("README lost shop.json")
	}
	return block[1]
}

func TestReadmeShopCommandsPrintWhatTheReadmeShows(t *testing.T) {
	written := readmeShopJSON(t)
	var shop struct {
		Dataset map[string]struct{ Columns json.RawMessage }
	}
	if err := json.Unmarshal([]byte(written), &shop); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for name, entry := range shop.Dataset {
		files[name+".json"] = `{"columns":` + string(entry.Columns) + `}`
	}
	dir := writeDataFiles(t, files)
	for heading, commands := range map[string]int{"### Linked templates": 2, "### Children per parent": 1} {
		section := readmeUnder(t, heading)
		want := regexp.MustCompile("(?s)```sql\n(.*?)```").FindStringSubmatch(section)
		lines := regexp.MustCompile(`(?m)^fejkdata .*$`).FindAllString(section, -1)
		if want == nil || len(lines) != commands {
			t.Fatalf("%q holds %d commands and sql block %q, want %d and what they print", heading, len(lines), want, commands)
		}
		for _, line := range lines {
			t.Run(line, func(t *testing.T) {
				command, piped := strings.CutSuffix(strings.ReplaceAll(line, "./shop", dir), " < shop.json")
				args := strings.Fields(command)[1:]
				run := func() (int, string, string) { return runTerminal(args...) }
				if piped {
					run = func() (int, string, string) { return runOut(written, args...) }
				}
				if code, out, errb := run(); code != 0 || out != want[1] {
					t.Errorf("README's %q = %d, stderr %q,\n%s\nREADME prints\n%s", line, code, errb, out, want[1])
				}
			})
		}
	}
}

// flagKeys is the key column of the README's flag table, by the flag as the table spells it.
func flagKeys(t *testing.T) map[string]string {
	t.Helper()
	keys := map[string]string{}
	for _, row := range regexp.MustCompile("(?m)^\\| (`-[^|]*?) \\| ([^|]*?) \\|").FindAllStringSubmatch(readmeUnder(t, "## CLI"), -1) {
		if key := strings.Trim(row[2], "`"); strings.HasPrefix(row[2], "`") {
			keys[row[1]] = key
		}
	}
	return keys
}

func TestReadmeFlagTableNamesTheKeyEachFlagSets(t *testing.T) {
	want := []struct {
		flag, key string
		args      []string
		set       []string
	}{
		{"`-n`, `--repeat N`", "repeat", []string{"-n", "3"}, []string{"repeat"}},
		{"`--separator S`", "separator", []string{"--separator", ","}, []string{"separator"}},
		{"`--format F`", "output", []string{"--format", "csv"}, []string{"output"}},
		{"`--emit T=N`", "dataset.T.repeat", []string{"--format", "sql", "--emit", "T=2"}, []string{"dataset.T.repeat"}},
		{"`--emit T=N/P`", "dataset.T.per", []string{"--format", "sql", "--emit", "P=1", "--emit", "T=2/P"}, []string{"dataset.T.per"}},
		{"`--null-text T`", "output.csv.null-text", []string{"--format", "csv", "--null-text", "-"}, []string{"output.csv.null-text"}},
		{"`--table T`", "output.sql.table", []string{"--format", "sql", "--table", "t"}, []string{"output.sql.table"}},
	}
	keys := flagKeys(t)
	var listed []string
	for _, w := range want {
		listed = append(listed, w.flag)
		t.Run(w.flag, func(t *testing.T) {
			if keys[w.flag] != w.key {
				t.Errorf("README's flag table gives %s the key %q, want %q", w.flag, keys[w.flag], w.key)
			}
			args := append(slices.Clone(w.args), "--print-template")
			// --emit refuses a template on stdin that declares no dataset.
			run := func() (int, string, string) { return runOut("x", args...) }
			if slices.Contains(args, "--emit") {
				run = func() (int, string, string) { return runTerminal(args...) }
			}
			code, out, errb := run()
			if code != 0 {
				t.Fatalf("--print-template = %d, stderr %q", code, errb)
			}
			for _, path := range w.set {
				var at any
				if err := json.Unmarshal([]byte(out), &at); err != nil {
					t.Fatal(err)
				}
				for _, name := range strings.Split(path, ".") {
					object, _ := at.(map[string]any)
					at = object[name]
				}
				if at == nil {
					t.Errorf("%q does not set %s: %s", w.args, path, out)
				}
			}
		})
	}
	for flag := range keys {
		if !slices.Contains(listed, flag) {
			t.Errorf("README's flag table gives %s a key this test does not check", flag)
		}
	}
}
