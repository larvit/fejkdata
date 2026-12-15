package cli

import (
	"encoding/json"
	"maps"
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

func readmeShopJSON(t *testing.T) string {
	t.Helper()
	block := regexp.MustCompile("(?s)```json\n(.*?)```").FindStringSubmatch(readmeUnder(t, "### Linked templates"))
	if block == nil {
		t.Fatal("README lost shop.json")
	}
	return block[1]
}

// readmeShopCategories is each entry of the README's shop.json as a category file, without its repeat.
func readmeShopCategories(t *testing.T) map[string]string {
	t.Helper()
	var shop struct {
		Dataset map[string]struct{ Columns json.RawMessage }
	}
	if err := json.Unmarshal([]byte(readmeShopJSON(t)), &shop); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for name, entry := range shop.Dataset {
		files[name+".json"] = `{"columns":` + string(entry.Columns) + `}`
	}
	return files
}

type runner func(args ...string) (int, string, string)

func pipedRunner(stdin string) runner {
	return func(args ...string) (int, string, string) { return runOut(stdin, args...) }
}

func TestReadmeShopCommandsPrintWhatTheReadmeShows(t *testing.T) {
	shop := pipedRunner(readmeShopJSON(t))
	dir := writeDataFiles(t, readmeShopCategories(t))
	for _, c := range []struct {
		heading, command string
		run              runner
	}{
		{"### Linked templates", "fejkdata --seed 1 --today 2026-11-27 < shop.json", shop},
		{"### Linked templates", "fejkdata --seed 1 --today 2026-11-27 -d ./shop --format sql --emit customers=2 --emit orders=4", runTerminal},
		{"### Children per parent", "fejkdata --seed 1 --today 2026-11-27 --emit orders=2/customers < shop.json", shop},
	} {
		t.Run(c.command, func(t *testing.T) {
			section := readmeUnder(t, c.heading)
			want := regexp.MustCompile("(?s)```sql\n(.*?)```").FindStringSubmatch(section)
			if want == nil || !strings.Contains(section, "\n"+c.command+"\n") {
				t.Fatalf("%q lost the command or what it prints", c.heading)
			}
			args := strings.Fields(strings.TrimSuffix(strings.ReplaceAll(c.command, "./shop", dir), " < shop.json"))[1:]
			if code, out, errb := c.run(args...); code != 0 || out != want[1] {
				t.Errorf("README's %q = %d, stderr %q,\n%s\nREADME prints\n%s", c.command, code, errb, out, want[1])
			}
		})
	}
}

// flagKeys is the key column of the README's flag table, by the flag as the table spells it.
func flagKeys(t *testing.T) map[string][]string {
	t.Helper()
	keys := map[string][]string{}
	for _, row := range regexp.MustCompile("(?m)^\\| (`-[^|]*?) \\| ([^|]*?) \\|").FindAllStringSubmatch(readmeUnder(t, "## CLI"), -1) {
		for _, key := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(row[2], -1) {
			keys[row[1]] = append(keys[row[1]], key[1])
		}
	}
	return keys
}

func holdsKey(t *testing.T, template, path string) bool {
	t.Helper()
	var at any
	if err := json.Unmarshal([]byte(template), &at); err != nil {
		t.Fatal(err)
	}
	for _, name := range strings.Split(path, ".") {
		object, _ := at.(map[string]any)
		at = object[name]
	}
	return at != nil
}

func TestReadmeFlagTableNamesTheKeyEachFlagSets(t *testing.T) {
	// The --emit cases run with no stdin, since --emit refuses a template there that declares no dataset.
	text := pipedRunner("x")
	listed := map[string][]string{}
	for _, c := range []struct {
		flag, key string
		run       runner
		args      []string
	}{
		{"`-n`, `--repeat N`", "repeat", text, []string{"-n", "3"}},
		{"`--separator S`", "separator", text, []string{"--separator", ","}},
		{"`--format F`", "output", text, []string{"--format", "csv"}},
		{"`--emit T=N`", "dataset.T.repeat", runTerminal, []string{"--format", "sql", "--emit", "T=2"}},
		{"`--emit T=N/P`", "dataset.T.per", runTerminal, []string{"--format", "sql", "--emit", "P=1", "--emit", "T=2/P"}},
		{"`--null-text T`", "output.csv.null-text", text, []string{"--format", "csv", "--null-text", "-"}},
		{"`--table T`", "output.sql.table", text, []string{"--format", "sql", "--table", "t"}},
		{"`--table T`", "output.pgcopy.table", text, []string{"--format", "pgcopy", "--table", "t"}},
	} {
		listed[c.flag] = append(listed[c.flag], c.key)
		t.Run(c.flag+" "+c.key, func(t *testing.T) {
			code, out, errb := c.run(append(c.args, "--print-template")...)
			if code != 0 || !holdsKey(t, out, c.key) {
				t.Errorf("%q = %d, stderr %q, does not set %s: %s", c.args, code, errb, c.key, out)
			}
		})
	}
	if keys := flagKeys(t); !maps.EqualFunc(keys, listed, slices.Equal) {
		t.Errorf("README's flag table gives the keys %v, want %v", keys, listed)
	}
}
