package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestPrintTemplatePrintsTheTemplateStdinAndTheFlagsMake(t *testing.T) {
	for _, c := range []struct {
		name, stdin string
		args        []string
		want        string
	}{
		{"text is a format", "{/sv_SE.email}\n", nil, `{"format":"{/sv_SE.email}\n"}`},
		{"-n and --separator", "{/sv_SE.word}", []string{"-n", "3", "--separator", ", "}, `{"format":"{/sv_SE.word}","repeat":3,"separator":", "}`},
		{"--format and --table", "{/users}\n", []string{"--format", "sql", "--table", "auth.users"}, `{"format":"{/users}","output":{"sql":{"table":"auth.users"}}}`},
		{"--null-text", "{/users}\n", []string{"--format", "csv", "--null-text", "NULL", "-n", "2"}, `{"format":"{/users}","repeat":2,"output":{"csv":{"null-text":"NULL"}}}`},
		{"a JSON string is a format", `"a {int(1,2)}"`, []string{"-n", "2"}, `{"format":"a {int(1,2)}","repeat":2}`},
		{"a number is a format", "5\n", nil, `{"format":"5\n"}`},
		{"a flag replaces an object's key", `{"format":"{seq()}","repeat":3}`, []string{"-n", "2"}, `{"format":"{seq()}","repeat":2}`},
		{"an object with no flag stays as written", `{ "format": "{seq()}" }`, nil, `{ "format": "{seq()}" }`},
		{"an array is a field the format reads", `["a","b"]`, []string{"-n", "2"}, `{"format":"{stdin}","stdin":["a","b"],"repeat":2}`},
		{"a flag prints nested values compacted", `{"format": "{x}", "x": [ "a", "b" ]}`, []string{"-n", "2"}, `{"format":"{x}","x":["a","b"],"repeat":2}`},
	} {
		code, out, errb := runOut(c.stdin, append(c.args, "--print-template")...)
		if code != 0 || out != c.want+"\n" {
			t.Errorf("%s: %q with %v = %d, %q, stderr %q; want %q", c.name, c.stdin, c.args, code, out, errb, c.want)
		}
	}
}

func TestPrintTemplateLoadsNoData(t *testing.T) {
	code, out, errb := runOut("{/nothing.here}", "--print-template", "-d", filepath.Join(t.TempDir(), "missing"))
	if want := `{"format":"{/nothing.here}"}` + "\n"; code != 0 || out != want {
		t.Errorf("run = %d, %q, stderr %q; want %q", code, out, errb, want)
	}
}

func TestPrintTemplateRefusesAFlagTheTemplateCannotTake(t *testing.T) {
	code, out, errb := runOut("{/sv_SE.email}", "--print-template", "--null-text", "NULL")
	if code != 2 || out != "" || !strings.Contains(errb, "--null-text") {
		t.Errorf("run = %d, %q, stderr %q; want exit 2 naming --null-text", code, out, errb)
	}
}

func TestAnArrayOnStdinDrawsTheSameWithAndWithoutAFlag(t *testing.T) {
	_, plain, _ := runOut(`["a","b","c","d","e","f","g","h"]`)
	_, flagged, _ := runOut(`["a","b","c","d","e","f","g","h"]`, "-n", "1")
	if plain == "" || plain != flagged {
		t.Errorf("an array draws %q, and %q under -n 1; want one value", plain, flagged)
	}
}

func TestAnArrayOfNumbersAndBooleansOnStdinPrintsEachAsText(t *testing.T) {
	for stdin, wants := range map[string][]string{
		`[1.50]`:             {"1.50"},
		`[true]`:             {"true"},
		`[[7]]`:              {"7"},
		"[ 5 , [ 5 ] ]":      {"5"},
		`[false,false]`:      {"false"},
		`[[-2,-2],"-2"]`:     {"-2"},
		`[null,null]`:        {""},
		`[{"format":"x"},3]`: {"x", "3"},
	} {
		for _, flags := range [][]string{nil, {"-n", "1"}} {
			code, out, errb := runOut(stdin, flags...)
			if code != 0 || !slices.Contains(wants, out) {
				t.Errorf("%s under %q: run = %d, %q, stderr %q; want exit 0 and one of %q", stdin, flags, code, out, errb, wants)
			}
			_, printed, _ := runOut(stdin, append([]string{"--print-template"}, flags...)...)
			if _, again, _ := runOut(printed); again != out {
				t.Errorf("%s under %q: its printed template %s renders %q, want %q", stdin, flags, printed, again, out)
			}
		}
	}
}

func TestAnArrayOfNumbersOnStdinRendersUnderARepeatOfTwo(t *testing.T) {
	flags := []string{"-n", "2", "--separator", ","}
	code, out, errb := runOut(`[1,2]`, flags...)
	if code != 0 || !slices.Contains([]string{"1,1", "1,2", "2,1", "2,2"}, out) {
		t.Errorf("run = %d, %q, stderr %q; want exit 0 and two of 1 and 2", code, out, errb)
	}
	_, printed, _ := runOut(`[1,2]`, append([]string{"--print-template"}, flags...)...)
	if _, again, _ := runOut(printed); again != out {
		t.Errorf("the printed template %s renders %q, want %q", printed, again, out)
	}
}

// readmeData holds a category for each path that a README command reads from ./mydata or ./gen.
var readmeData = map[string]string{
	"sql.json":     `{"format":"INSERT INTO users VALUES({name});","name":["'pixelfox'","'snork'"]}`,
	"users.json":   `{"format":"{first} {last}","first":["Ada","Bo"],"last":["Lovelace","Ek"]}`,
	"files.json":   `{"columns":{"id":{"format":"{seq()}","datatype":"integer"},"note":[null,"ok"],"path":["C:\\temp","D:\\data"]}}`,
	"series.json":  `{"columns":{"id":"{seq()}","name":["a","b"]}}`,
	"country.tsv":  "alpha2\tname\tpopulation\nDK\tDenmark\t5900000\nNO\tNorway\t5500000\nSE\tSweden\t10500000\n",
	"country.json": `{"format":"{name} ({alpha2})","rows":"country.tsv","key":"alpha2","name":"name","weight":"population"}`,
	"city.tsv":     "name\tcountry\tpopulation\nCopenhagen\tDK\t660000\nGöteborg\tSE\t600000\nOslo\tNO\t710000\nStockholm\tSE\t990000\n",
	"city.json":    `{"format":"{name}","rows":"city.tsv","key":"name","parent":"country","weight":"population"}`,
}

var readmeCommand = regexp.MustCompile(`(?m)^(echo|printf '%s') '([^']*)' \| fejkdata( .*)?$`)

// shellWords splits a command's flags at the spaces outside single quotes, and stops at a
// comment, a pipe or a redirect.
func shellWords(flags string) []string {
	var out []string
	for i, part := range strings.Split(flags, "'") {
		if i%2 == 1 {
			out = append(out, part)
			continue
		}
		for _, w := range strings.Fields(part) {
			if w == "#" || w == "|" || w == ">" {
				return out
			}
			out = append(out, w)
		}
	}
	return out
}

// withoutKeyFlags is args without each flag that sets a key of the template, and its value.
func withoutKeyFlags(args []string) []string {
	var kept []string
	for i := 0; i < len(args); i++ {
		if slices.Contains([]string{"-n", "--repeat", "--separator", "--format", "--table", "--null-text", "--emit"}, args[i]) {
			i++
			continue
		}
		kept = append(kept, args[i])
	}
	return kept
}

// TestReadmeCommandsRenderTheSameFromTheirPrintedTemplate runs each command the README pipes a
// template into, and then the template --print-template prints for it with none of the flags that
// set a key. readmeData stands in for the data folders the README builds: the test compares two
// runs over one folder, whatever it holds.
func TestReadmeCommandsRenderTheSameFromTheirPrintedTemplate(t *testing.T) {
	readme, err := os.ReadFile(filepath.Join("..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	dir := writeDataFiles(t, readmeData)
	commands := readmeCommand.FindAllStringSubmatch(string(readme), -1)
	if len(commands) < 40 {
		t.Fatalf("README pipes a template into fejkdata %d times, want 40 or more", len(commands))
	}
	for _, m := range commands {
		stdin := m[2]
		if m[1] == "echo" {
			stdin += "\n"
		}
		args := shellWords(m[3])
		for i, a := range args {
			if a == "./mydata" || a == "./gen" {
				args[i] = dir
			}
		}
		wantCode := 0
		if strings.Contains(m[3], "# exit 2") {
			wantCode = 2
		}
		code, out, errb := runOut(stdin, args...)
		if code != wantCode {
			t.Errorf("%s = exit %d, stderr %q; want exit %d", m[0], code, errb, wantCode)
			continue
		}
		printCode, template, errb := runOut(stdin, append(args, "--print-template")...)
		if printCode != 0 {
			t.Errorf("%s --print-template = exit %d, stderr %q", m[0], printCode, errb)
			continue
		}
		again, printed, _ := runOut(strings.TrimSuffix(template, "\n"), withoutKeyFlags(args)...)
		if again != code || printed != out {
			t.Errorf("%s = %d, %q; its printed template %s = %d, %q", m[0], code, out, template, again, printed)
		}
	}
}

// readmeRunData holds a category for each template that a README command names with --emit,
// standing in for ./shop, ./forum and ./crm.
var readmeRunData = map[string]string{
	"customers.json": `{"columns":{"id":"{seq()}","name":["Ada","Bo"]}}`,
	"orders.json":    `{"columns":{"id":"{seq()}","customer_id":"{/dataset.customers.id}"}}`,
	"posts.json":     `{"columns":{"id":"{seq()}"},"hidden":{"activity":["1","500"]},"weight":"activity"}`,
	"comments.json":  `{"columns":{"id":"{seq()}","post_id":"{/dataset.posts.id}"}}`,
	"contacts.json":  `{"columns":{"id":"{seq()}","country":["SE","US"]}}`,
	"messages.json":  `{"columns":{"id":"{seq()}","country":"{/dataset.contacts as c}{c.country}"}}`,
}

var readmeEmitCommand = regexp.MustCompile(`(?m)^fejkdata( .*--emit .*)$`)

func TestReadmeEmitCommandsRenderTheSameFromTheirPrintedTemplate(t *testing.T) {
	readme, err := os.ReadFile(filepath.Join("..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	dir := writeDataFiles(t, readmeRunData)
	ran := 0
	for _, m := range readmeEmitCommand.FindAllStringSubmatch(string(readme), -1) {
		args := shellWords(m[1])
		if slices.Contains(args, "--print-template") {
			continue
		}
		ran++
		for i, a := range args {
			if a == "./shop" || a == "./forum" || a == "./crm" {
				args[i] = dir
			}
		}
		stdin := ""
		if n := len(args); n > 2 && args[n-2] == "<" && args[n-1] == "shop.json" {
			args, stdin = args[:n-2], readmeShopJSON(t)
		}
		code, out, errb := runOut(stdin, args...)
		if code != 0 || out == "" {
			t.Errorf("%s = exit %d, %q, stderr %q; want rows", m[0], code, out, errb)
			continue
		}
		_, template, _ := runOut(stdin, append(args, "--print-template")...)
		again, printed, errb := runOut(strings.TrimSuffix(template, "\n"), withoutKeyFlags(args)...)
		if again != 0 || printed != out {
			t.Errorf("%s = %q; its printed template %s = %d, %q, stderr %q", m[0], out, template, again, printed, errb)
		}
	}
	if ran < 4 {
		t.Fatalf("README runs fejkdata with --emit %d times, want 4 or more", ran)
	}
}

func TestReadmePrintTemplateEmitExamplePrintsWhatItShows(t *testing.T) {
	readme, err := os.ReadFile(filepath.Join("..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, section, found := strings.Cut(string(readme), "\n### Print the template\n")
	m := regexp.MustCompile("(?s)```sh\nfejkdata( [^\n]*--emit[^\n]*)\n```\n\n```text\n(.*?)```").FindStringSubmatch(section)
	if !found || m == nil {
		t.Fatal("README's Print the template lost its --emit command or the text it prints")
	}
	code, out, errb := runOut("", shellWords(m[1])...)
	if code != 0 || out != m[2] {
		t.Errorf("%s = %d, %q, stderr %q; README shows %q", m[1], code, out, errb, m[2])
	}
}

func TestRepeatFlagRefusesACountFrom2To53WhateverStdinHolds(t *testing.T) {
	const want = `--repeat needs an integer from 0 to 9007199254740991, got "9007199254740992"`
	for _, args := range [][]string{
		{"x", "-n", "9007199254740992"},
		{"{sv_SE.address}", "-n", "9007199254740992", "--format", "csv"},
		{`{"format":"x"}`, "-n", "9007199254740992"},
	} {
		code, out, errb := runOut(args[0], args[1:]...)
		if code != 2 || out != "" || !strings.Contains(errb, want) {
			t.Errorf("%q: run = %d, %q, stderr %q; want exit 2 and %q", args, code, out, errb, want)
		}
	}
}

func TestAnArrayOrNullUnderARecordFormatIsRefused(t *testing.T) {
	for _, stdin := range []string{`["a","b"]`, "null"} {
		if code, out, _ := runOut(stdin, "--format", "csv"); code != 2 || out != "" {
			t.Errorf("%s under csv: run = %d, %q; want exit 2 and no output", stdin, code, out)
		}
	}
}

func TestPrintTemplateKeepsTheRepeatOverAnOutputTheCLICannotRead(t *testing.T) {
	const want = `{"format":"x","output":"xml","repeat":3}` + "\n"
	if code, out, _ := runOut(`{"format":"x","output":"xml"}`, "-n", "3", "--print-template"); code != 0 || out != want {
		t.Errorf("run = %d, %q; want %q", code, out, want)
	}
}

func TestReadmePrintTemplateExamplePrintsWhatItShows(t *testing.T) {
	readme, err := os.ReadFile(filepath.Join("..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, section, found := strings.Cut(string(readme), "\n### Print the template\n")
	m := regexp.MustCompile("(?s)```sh\nprintf '%s' '([^']*)' \\| fejkdata( [^\n]*)\n```\n\n```text\n(.*?)```").FindStringSubmatch(section)
	if !found || m == nil {
		t.Fatal("README's Print the template lost its command or the text it prints")
	}
	code, out, errb := runOut(m[1], shellWords(m[2])...)
	if code != 0 || out != m[3] {
		t.Errorf("%s = %d, %q, stderr %q; README shows %q", m[2], code, out, errb, m[3])
	}
}

func TestListFailsWhereADataFolderIsMissing(t *testing.T) {
	code, out, errb := runTerminal("--list", "-d", filepath.Join(t.TempDir(), "missing"))
	if code != 1 || out != "" || !strings.Contains(errb, "missing") {
		t.Errorf("run = %d, %q, stderr %q; want exit 1 naming the folder", code, out, errb)
	}
}
