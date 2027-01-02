package fejkdata

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode"

	geose "github.com/larvit/fejkdata/data/geo/SE"
	"github.com/larvit/fejkdata/data/sv_SE"
	"github.com/larvit/fejkdata/internal/builtinfunc"
	"github.com/larvit/fejkdata/internal/fejktest"
	"github.com/larvit/fejkdata/internal/shipped"
)

var (
	jsonBlock  = regexp.MustCompile("(?s)```json\n(.*?)```")
	plainBlock = regexp.MustCompile("(?s)```\n(.*?)```")
	tsvBlock   = regexp.MustCompile("(?s)```tsv\n(.*?)```")
	goBlock    = regexp.MustCompile("(?s)```go\n(.*?)```")
	textBlock  = regexp.MustCompile("(?s)```text\n(.*?)```")
	rowsFile   = regexp.MustCompile(`"rows":\s*"([^"]+)"`)
	parentName = regexp.MustCompile(`"parent":\s*"([^"]+)"`)
	headingEnd = regexp.MustCompile(`\n##+ `)
)

// exampleFiles is a README json block as a data directory's files: the category, the
// rows TSV it names, taken from the nearest tsv block above it, and the parent table it
// names, taken from the nearest json block above it whose rows file is the parent's.
func exampleFiles(t *testing.T, src string, at int, body string) map[string]string {
	t.Helper()
	files := map[string]string{"example.json": body}
	if m := rowsFile.FindStringSubmatch(body); m != nil {
		tsv := tsvBlock.FindAllStringSubmatch(src[:at], -1)
		if tsv == nil {
			t.Fatalf("README example names %s with no tsv block above it", m[1])
		}
		files[m[1]] = tsv[len(tsv)-1][1]
	}
	if m := parentName.FindStringSubmatch(body); m != nil {
		blocks := jsonBlock.FindAllStringSubmatchIndex(src[:at], -1)
		for i := len(blocks) - 1; i >= 0; i-- {
			parent := src[blocks[i][2]:blocks[i][3]]
			if strings.Contains(parent, `"rows": "`+m[1]+`.tsv"`) {
				for name, content := range exampleFiles(t, src, blocks[i][0], parent) {
					if name == "example.json" {
						name = m[1] + ".json"
					}
					files[name] = content
				}
				break
			}
		}
	}
	return files
}

func packageDir(t *testing.T) *build.Package {
	t.Helper()
	pkg, err := build.ImportDir(".", 0)
	if err != nil {
		t.Fatalf("read the package directory: %v", err)
	}
	return pkg
}

func readme(t *testing.T) string {
	t.Helper()
	src, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	return string(src)
}

func firstRenderError(f *Generator, path string, n int) error {
	for i := 0; i < n; i++ {
		if _, err := f.Fake(path); err != nil {
			return err
		}
	}
	return nil
}

func readmeLine(src string, at int) string {
	return "line-" + strconv.Itoa(strings.Count(src[:at], "\n")+1)
}

// localePages is each page under docs/locales by file name.
func localePages(t *testing.T) map[string]string {
	t.Helper()
	files, err := filepath.Glob("docs/locales/*.md")
	if err != nil {
		t.Fatal(err)
	}
	pages := map[string]string{}
	for _, file := range files {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		pages[filepath.Base(file)] = string(src)
	}
	return pages
}

func TestReadmeExamplesLoadAndRender(t *testing.T) {
	t.Parallel()
	pages := localePages(t)
	pages["README.md"] = readme(t)
	names := make([]string, 0, len(pages))
	for name := range pages {
		names = append(names, name)
	}
	slices.Sort(names)
	count := 0
	for _, name := range names {
		src := pages[name]
		for _, at := range jsonBlock.FindAllStringSubmatchIndex(src, -1) {
			body := src[at[2]:at[3]]
			if strings.Contains(body, "{/dataset.") || strings.Contains(body, `"dataset"`) || strings.Contains(body, "{/locale ") {
				// Loads only in a run, which cli's TestReadmeShopCommandsPrintWhatTheReadmeShows writes, or beside
				// the table it reads, which TestReadmeLocalePerRowExample writes.
				continue
			}
			count++
			t.Run(name+"-"+readmeLine(src, at[0]), func(t *testing.T) {
				f, err := New(withShipped(), WithDataPath(writeFiles(t, exampleFiles(t, src, at[0], body))), WithSeed(1), onTestDay)
				if err != nil {
					t.Errorf("%s example does not load: %v\n%s", name, err, body)
					return
				}
				if err := firstRenderError(f, "example", 20); err != nil {
					t.Errorf("%s example does not render: %v\n%s", name, err, body)
				}
			})
		}
	}
	if count < 8 {
		t.Fatalf("found only %d json examples in the README and its locale pages", count)
	}
}

var pageHeading = regexp.MustCompile(`(?m)^## (.+)$`)

func TestEachDataFolderHasItsLocalePage(t *testing.T) {
	src, pages := readme(t), localePages(t)
	table := readmeSection(t, src, "### Locale pages")
	entries, err := os.ReadDir("data")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		page := e.Name() + ".md"
		body, ok := pages[page]
		if !ok {
			t.Errorf("docs/locales has no %s for data/%s", page, e.Name())
			continue
		}
		_, after, _ := strings.Cut(table, "| `"+e.Name()+"` |")
		row, _, _ := strings.Cut(after, "\n")
		if !strings.Contains(row, "](docs/locales/"+page+")") {
			t.Errorf("the README's Locale pages table has no row linking docs/locales/%s", page)
		}
		for _, h := range pageHeading.FindAllStringSubmatch(body, -1) {
			if !strings.Contains(row, h[1]) {
				t.Errorf("the README's Locale pages row for %s lacks the heading %q of docs/locales/%s", e.Name(), h[1], page)
			}
		}
		if strings.Contains(src, "\n### `"+e.Name()+"`\n") {
			t.Errorf("the README holds a section for %s, which belongs in docs/locales/%s", e.Name(), page)
		}
	}
}

func TestReadmeRecordExample(t *testing.T) {
	src := readme(t)
	section := src[strings.Index(src, "### Records"):]
	section = section[:strings.Index(section, "## Library")]
	block := jsonBlock.FindStringSubmatch(section)
	if block == nil {
		t.Fatal("README lost the Records example")
	}
	f, err := New(withShipped(), WithDataPath(writeData(t, map[string]string{"users": block[1]})), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	r, err := f.FakeRecord("users")
	if err != nil {
		t.Fatal(err)
	}
	got := r.Columns()
	if len(got) != 2 || got[0].Name != "first" || got[0].Value != "Bo" || got[1].Name != "last" || got[1].Value != "Lovelace" {
		t.Fatalf("record columns = %v, want first=Bo, last=Lovelace with seed 1", got)
	}
	if r.CSVHeader() != "first,last" || r.CSVLine() != "Bo,Lovelace" {
		t.Fatalf("csv = %q, %q, want first,last / Bo,Lovelace", r.CSVHeader(), r.CSVLine())
	}
	if r.SQLInsert("users") != `INSERT INTO "users" ("first", "last") VALUES ('Bo', 'Lovelace');` {
		t.Fatalf("sql = %q, want the seeded INSERT", r.SQLInsert("users"))
	}
}

// readmeShop is each entry of the dataset in the README's shop.json, as a category without its repeat.
func readmeShop(t *testing.T) map[string]string {
	t.Helper()
	blocks := jsonBlock.FindAllStringSubmatch(readmeSection(t, readme(t), "### Linked templates"), -1)
	if len(blocks) != 1 {
		t.Fatalf("the Linked templates section holds %d json blocks, want shop.json alone", len(blocks))
	}
	var parsed struct {
		Dataset map[string]struct{ Columns json.RawMessage }
	}
	if err := json.Unmarshal([]byte(blocks[0][1]), &parsed); err != nil {
		t.Fatal(err)
	}
	categories := map[string]string{}
	for name, entry := range parsed.Dataset {
		categories[name] = `{"columns":` + string(entry.Columns) + `}`
	}
	return categories
}

func readmeRun(t *testing.T, files map[string]string, emits []Emit) (string, error) {
	t.Helper()
	return readmeRunOver(t, writeData(t, files), emits)
}

// readmeRunOver is what a run of emits over the data directory dir prints under --format sql, with seed 1.
func readmeRunOver(t *testing.T, dir string, emits []Emit) (string, error) {
	t.Helper()
	var got strings.Builder
	_, err := FakeRun(emits, func(e Emit, fake func() (*Record, error)) error {
		for i := 0; i < e.Count; i++ {
			r, err := fake()
			if err != nil {
				return err
			}
			if i == 0 {
				got.WriteString(r.SQLInsertHeader(e.Template) + " ")
			} else {
				got.WriteString(",")
			}
			got.WriteString(r.SQLValues())
		}
		got.WriteString(";\n")
		return nil
	}, withShipped(), WithDataPath(dir), WithSeed(1), onTestDay)
	return got.String(), err
}

var sqlBlock = regexp.MustCompile("(?s)```sql\n(.*?)```")

func TestReadmeLocalePerRowExample(t *testing.T) {
	section := readmeSection(t, readme(t), "### A locale per row")
	blocks, rows, want := jsonBlock.FindAllStringSubmatch(section, -1), tsvBlock.FindStringSubmatch(section), sqlBlock.FindStringSubmatch(section)
	if len(blocks) != 3 || rows == nil || want == nil {
		t.Fatalf("README lost the locale table, its rows, the two templates or what the run prints")
	}
	dir := writeFiles(t, map[string]string{"locale.tsv": rows[1], "locale.json": blocks[0][1], "contacts.json": blocks[1][1], "messages.json": blocks[2][1]})
	emits := []Emit{{Template: "contacts", Count: 3}, {Template: "messages", Count: 4}}
	if got, err := readmeRunOver(t, dir, emits); err != nil || got != want[1] {
		t.Errorf("the README's run with seed 1 = %v,\n%s\nREADME prints\n%s", err, got, want[1])
	}
}

func TestReadmeWeightedParentsExample(t *testing.T) {
	section := readmeSection(t, readme(t), "### Weighted parents")
	blocks := jsonBlock.FindAllStringSubmatch(section, -1)
	want := sqlBlock.FindStringSubmatch(section)
	if len(blocks) != 2 || want == nil {
		t.Fatalf("the section holds %d json blocks and sql block %q, want posts, comments and what the run prints", len(blocks), want)
	}
	files := map[string]string{"posts": blocks[0][1], "comments": blocks[1][1]}
	emits := []Emit{{Template: "posts", Count: 6}, {Template: "comments", Count: 8}}
	if got, err := readmeRun(t, files, emits); err != nil || got != want[1] {
		t.Errorf("the README's run with seed 1 = %v,\n%s\nREADME prints\n%s", err, got, want[1])
	}
}

func TestReadmeSQLExampleOutput(t *testing.T) {
	src := readme(t)
	src = src[strings.Index(src, "### Your own data"):]
	block := jsonBlock.FindStringSubmatch(src)
	want := regexp.MustCompile(`(?m)^# (INSERT .*)$`).FindStringSubmatch(src)
	if block == nil || want == nil {
		t.Fatal("README lost the SQL example or its printed output")
	}
	f, err := New(withShipped(), WithDataPath(writeData(t, map[string]string{"sql": block[1]})), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	if got := fejktest.Fake(t, f, "sql"); got != want[1] {
		t.Errorf("README SQL example with seed 1 = %q, README prints %q", got, want[1])
	}
}

func jsonHoldsColumnAsItsDatatype(m map[string]any, c Column) bool {
	var ok bool
	switch c.DataType {
	case DataTypeBoolean:
		_, ok = m[c.Name].(bool)
	case DataTypeInteger, DataTypeNumber:
		_, ok = m[c.Name].(float64)
	default:
		_, ok = m[c.Name].(string)
	}
	return ok
}

func datatypesOf(cols []Column) map[DataType]bool {
	shown := map[DataType]bool{}
	for _, c := range cols {
		shown[c.DataType] = true
	}
	return shown
}

func TestReadmeDatatypeExample(t *testing.T) {
	src := readme(t)
	i := strings.Index(src, "### Datatype")
	if i < 0 {
		t.Fatal("README lost the Datatype section")
	}
	block := jsonBlock.FindStringSubmatch(src[i:])
	f, err := New(withShipped(), WithDataPath(writeData(t, map[string]string{"order": block[1]})), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	r, err := f.FakeRecord("order")
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(r.JSON()), &m); err != nil {
		t.Fatalf("JSON() = %s: %v", r.JSON(), err)
	}
	for _, c := range r.Columns() {
		t.Run(c.Name, func(t *testing.T) {
			if !jsonHoldsColumnAsItsDatatype(m, c) {
				t.Errorf("column %q, datatype %s, written as %s", c.Name, c.DataType, r.JSON())
			}
		})
	}
	if shown := datatypesOf(r.Columns()); !shown[DataTypeInteger] || !shown[DataTypeNumber] || !shown[DataTypeBoolean] {
		t.Errorf("README Datatype example shows %v, want an integer, a number and a boolean column", shown)
	}
}

func readmeTableExample(t *testing.T) *Generator {
	t.Helper()
	src := readme(t)
	i := strings.Index(src, "### Table")
	if i < 0 {
		t.Fatal("README lost the Table section")
	}
	at := jsonBlock.FindStringSubmatchIndex(src[i:])
	if at == nil {
		t.Fatal("README Table section has no json block")
	}
	body := src[i:][at[2]:at[3]]
	f, err := New(withShipped(), WithDataPath(writeFiles(t, exampleFiles(t, src, i+at[0], body))), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestReadmeTableExampleSelectsARowByKeyOrName(t *testing.T) {
	f := readmeTableExample(t)
	for path, want := range map[string]string{"example[SE]": "Sweden (SE)", "example[Norway].alpha2": "NO"} {
		t.Run(path, func(t *testing.T) {
			if got := fejktest.Fake(t, f, path); got != want {
				t.Errorf("README table example: Fake(%q) = %q, want %q", path, got, want)
			}
		})
	}
}

func TestReadmeTableExampleIsARecord(t *testing.T) {
	r, err := readmeTableExample(t).FakeRecord("example")
	if err != nil || r.CSVHeader() != "alpha2,name,population" {
		t.Fatalf("README table example as a record: %q, %v", r.CSVHeader(), err)
	}
}

func readmeLayoutGoFiles(t *testing.T) map[string]bool {
	t.Helper()
	src := readme(t)
	i := strings.Index(src, "## Layout")
	if i < 0 {
		t.Fatal("README lost the Layout section")
	}
	block := plainBlock.FindStringSubmatch(src[i:])
	if block == nil {
		t.Fatal("README Layout section has no block")
	}
	listed := map[string]bool{}
	for _, line := range strings.Split(block[1], "\n") {
		name, _, _ := strings.Cut(strings.TrimSpace(line), " ")
		if strings.HasSuffix(name, ".go") {
			listed[name] = true
		}
	}
	return listed
}

func namesListedBesides(listed map[string]bool, held []string) []string {
	stale := make([]string, 0, len(listed))
	for name := range listed {
		if !slices.Contains(held, name) {
			stale = append(stale, name)
		}
	}
	slices.Sort(stale)
	return stale
}

func layoutSourceFiles(t *testing.T) []string {
	t.Helper()
	return slices.DeleteFunc(packageDir(t).GoFiles, func(name string) bool { return name == "doc.go" })
}

func TestLayoutNamesEverySourceFile(t *testing.T) {
	listed := readmeLayoutGoFiles(t)
	for _, name := range layoutSourceFiles(t) {
		t.Run(name, func(t *testing.T) {
			if !listed[name] {
				t.Errorf("the README Layout names no %s, so nothing says what it holds", name)
			}
		})
	}
}

func TestLayoutNamesOnlyTheSourceFilesThatNeedALine(t *testing.T) {
	for _, name := range namesListedBesides(readmeLayoutGoFiles(t), layoutSourceFiles(t)) {
		t.Run(name, func(t *testing.T) {
			t.Errorf("the README Layout names %s: the package holds no such file, or it is doc.go, whose name says what it holds", name)
		})
	}
}

func shCommands(src string) []string {
	var commands []string
	for _, block := range regexp.MustCompile("(?s)```sh\n(.*?)```").FindAllStringSubmatch(src, -1) {
		for _, line := range strings.Split(strings.TrimSpace(block[1]), "\n") {
			command, _, _ := strings.Cut(line, "#")
			commands = append(commands, strings.TrimSpace(command))
		}
	}
	return commands
}

func TestDockerhubDescriptionOpensAReadmeSentence(t *testing.T) {
	doc := readme(t)
	description, err := os.ReadFile("dockerhub/description.txt")
	if err != nil {
		t.Fatal(err)
	}
	tagline := strings.TrimSpace(string(description))
	if !regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(tagline) + `[:.]`).MatchString(doc) {
		t.Errorf("dockerhub/description.txt says %q, which no README.md sentence opens with", tagline)
	}
}

func TestDockerhubPageSaysOnlyWhatReadmeSays(t *testing.T) {
	doc := readme(t)
	overview, err := os.ReadFile("dockerhub/overview.md")
	if err != nil {
		t.Fatal(err)
	}
	commands := shCommands(string(overview))
	if len(commands) == 0 {
		t.Fatal("dockerhub/overview.md has no sh block")
	}
	shown := shCommands(doc)
	docker := regexp.MustCompile(`docker run --rm (-i )?larvit/fejkdata`)
	for _, command := range commands {
		t.Run(command, func(t *testing.T) {
			before, after, _ := strings.Cut(command, "docker run")
			reads := strings.Contains(before, "|") || strings.Contains(after, "<")
			if reads != strings.Contains(command, "docker run --rm -i ") {
				t.Errorf("dockerhub/overview.md runs %q, which needs -i exactly when it reads stdin", command)
			}
			if !slices.Contains(shown, docker.ReplaceAllString(command, "fejkdata")) {
				t.Errorf("dockerhub/overview.md runs %q, which no README.md sh line shows", command)
			}
		})
	}
}

// readmeSection is the README from heading to the next heading.
func readmeSection(t *testing.T, src, heading string) string {
	t.Helper()
	i := strings.Index(src, heading+"\n")
	if i < 0 {
		t.Fatalf("README lost the %q section", heading)
	}
	section := src[i+len(heading):]
	if end := headingEnd.FindStringIndex(section); end != nil {
		section = section[:end[0]]
	}
	return section
}

// quickStartPerson is one person as a quick start's columns or fields name it.
type quickStartPerson struct {
	sex, first, last, personnummer, email, street, postalCode, locality string
}

// quickStartSex holds each sex's code in first-name.tsv and the birth number Skatteverket's test series gives it.
var quickStartSex = map[string]struct{ code, birthNumber string }{
	"kvinna": {"f", "238"},
	"man":    {"m", "239"},
}

var (
	asciiFold         = strings.NewReplacer("å", "a", "ä", "a", "ã", "a", "á", "a", "à", "a", "â", "a", "ā", "a", "ö", "o", "ø", "o", "ó", "o", "ò", "o", "ô", "o", "õ", "o", "ő", "o", "é", "e", "è", "e", "ê", "e", "ë", "e", "ę", "e", "ě", "e", "ü", "u", "ú", "u", "ù", "u", "û", "u", "ű", "u", "ů", "u", "í", "i", "ì", "i", "î", "i", "ï", "i", "ı", "i", "ý", "y", "ÿ", "y", "ñ", "n", "ń", "n", "ň", "n", "ç", "c", "ć", "c", "č", "c", "š", "s", "ś", "s", "ş", "s", "ž", "z", "ź", "z", "ż", "z", "ł", "l", "đ", "d", "ð", "d", "ř", "r", "ť", "t", "ğ", "g", "æ", "ae", "ß", "ss", "þ", "th")
	slugRun           = regexp.MustCompile(`[^a-z0-9]+`)
	personnummerShape = regexp.MustCompile(`^(\d{6})[-+](\d{3})(\d)$`)
)

// emailSlug is a name as the quick starts' email slugs it: folded, lower case, every run of other characters one `-`, none at either end.
func emailSlug(name string) string {
	return strings.Trim(slugRun.ReplaceAllString(asciiFold.Replace(strings.ToLower(name)), "-"), "-")
}

// quickStartShipped holds what a quick start's person must agree with: the first names shipped per sex code, and the geo tables fejktest.GeoPlaces reads.
type quickStartShipped struct {
	firstNames map[string]map[string]bool
	places     fejktest.GeoPlaceSet
}

func loadQuickStartShipped(t *testing.T) quickStartShipped {
	t.Helper()
	s := quickStartShipped{firstNames: map[string]map[string]bool{}, places: fejktest.GeoPlaces(t, geose.FS)}
	for _, row := range fejktest.TSVRows(t, svse.FS, "first-name.tsv") {
		if s.firstNames[row["sex"]] == nil {
			s.firstNames[row["sex"]] = map[string]bool{}
		}
		s.firstNames[row["sex"]][row["name"]] = true
	}
	return s
}

// checkPerson says how p's columns fail to agree, or returns nil.
func (s quickStartShipped) checkPerson(p quickStartPerson) error {
	sex, ok := quickStartSex[p.sex]
	if !ok {
		return fmt.Errorf("sex %q is not one the shipped names carry", p.sex)
	}
	if !s.firstNames[sex.code][p.first] {
		return fmt.Errorf("first name %q is not shipped for sex %q", p.first, p.sex)
	}
	want := emailSlug(p.first) + "." + emailSlug(p.last) + "@example.com"
	if p.email != want {
		return fmt.Errorf("email %q, want %q", p.email, want)
	}
	pnr := personnummerShape.FindStringSubmatch(p.personnummer)
	if pnr == nil {
		return fmt.Errorf("personnummer %q is not YYMMDD-NNNC", p.personnummer)
	}
	if pnr[2] != sex.birthNumber {
		return fmt.Errorf("personnummer %q has birth number %s, sex %q takes %s", p.personnummer, pnr[2], p.sex, sex.birthNumber)
	}
	if _, err := time.Parse("060102", pnr[1]); err != nil {
		return fmt.Errorf("personnummer %q holds no calendar date", p.personnummer)
	}
	if !fejktest.LuhnValid(pnr[1] + pnr[2] + pnr[3]) {
		return fmt.Errorf("personnummer %q fails the Luhn check", p.personnummer)
	}
	number := strings.LastIndex(p.street, " ")
	if number < 0 {
		return fmt.Errorf("street %q has no number", p.street)
	}
	if !s.places.Has(p.street[:number], p.postalCode, p.locality, "") {
		return fmt.Errorf("street %q, postal code %q and locality %q do not belong together", p.street, p.postalCode, p.locality)
	}
	return nil
}

// readmeStruct returns the struct the README's Go block declares as Person, with the tags it writes.
func readmeStruct(t *testing.T, block string) reflect.Type {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "README.md", block, 0)
	if err != nil {
		t.Fatalf("README's Go quick start does not parse: %v", err)
	}
	var fields []reflect.StructField
	ast.Inspect(file, func(n ast.Node) bool {
		spec, ok := n.(*ast.TypeSpec)
		if !ok || spec.Name.Name != "Person" {
			return true
		}
		st, ok := spec.Type.(*ast.StructType)
		if !ok {
			t.Fatal("README's Person is not a struct")
		}
		for _, field := range st.Fields.List {
			if id, ok := field.Type.(*ast.Ident); !ok || id.Name != "string" {
				t.Fatal("README's Person has a field that is not a string")
			}
			tag := ""
			if field.Tag != nil {
				tag, _ = strconv.Unquote(field.Tag.Value)
			}
			for _, name := range field.Names {
				fields = append(fields, reflect.StructField{Name: name.Name, Type: reflect.TypeOf(""), Tag: reflect.StructTag(tag)})
			}
		}
		return false
	})
	if fields == nil {
		t.Fatal("README's Go quick start declares no Person struct")
	}
	return reflect.StructOf(fields)
}

func TestReadmeBulkQuickStart(t *testing.T) {
	t.Parallel()
	section := readmeSection(t, readme(t), "### CSV and SQL seed data")
	block := jsonBlock.FindStringSubmatch(section)
	if block == nil {
		t.Fatal("README's bulk quick start has no json record")
	}
	dir := writeData(t, map[string]string{"person": block[1]})
	f, err := New(withShipped(), WithDataPath(dir), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	shipped := loadQuickStartShipped(t)
	eachRecordOf(t, f, "person", 300, func(r *Record) {
		col := valuesByColumn(r)
		p := quickStartPerson{col["sex"], col["first"], col["last"], col["personnummer"], col["email"], col["street"], col["postal-code"], col["locality"]}
		if err := shipped.checkPerson(p); err != nil {
			t.Fatalf("%v: %v", col, err)
		}
	})
}

func TestReadmeBulkQuickStartOutput(t *testing.T) {
	section := readmeSection(t, readme(t), "### CSV and SQL seed data")
	block := jsonBlock.FindStringSubmatch(section)
	out := textBlock.FindStringSubmatch(section)
	if block == nil || out == nil {
		t.Fatal("README's bulk quick start lost its record or its printed output")
	}
	if !strings.Contains(section, "fejkdata --seed 1 --today 2026-01-15 --format csv < person.json") {
		t.Fatal("README's bulk quick start no longer runs the command its output shows")
	}
	f, err := New(withShipped(), WithDataPath(writeData(t, map[string]string{"person": block[1]})), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	r, err := f.FakeRecord("person")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := r.CSVHeader()+"\n"+r.CSVLine(), strings.TrimSpace(out[1]); got != want {
		t.Errorf("README prints %q for --seed 1 --today 2026-01-15 --format csv, it renders %q", want, got)
	}
}

func TestReadmeLeadShowsTheRowItsQuickStartPrints(t *testing.T) {
	doc := readme(t)
	shown := textBlock.FindStringSubmatch(readmeSection(t, doc, "# fejkdata"))
	printed := textBlock.FindStringSubmatch(readmeSection(t, doc, "### CSV and SQL seed data"))
	if shown == nil || printed == nil {
		t.Fatal("README's lead or its CSV and SQL quick start lost its printed output")
	}
	if shown[1] != printed[1] {
		t.Errorf("README's lead shows %q, its CSV and SQL quick start prints %q", shown[1], printed[1])
	}
}

func TestReadmeLeadNamesThePackages(t *testing.T) {
	lead := strings.Join(strings.Fields(readmeSection(t, readme(t), "# fejkdata")), " ")
	for _, want := range []string{"Go library", "Python package", "npm package"} {
		t.Run(want, func(t *testing.T) {
			if !strings.Contains(lead, want) {
				t.Errorf("README's lead doesn't name the %q", want)
			}
		})
	}
}

func TestReadmeJavaScriptSectionSaysWhereCITestsThePackage(t *testing.T) {
	section := strings.Join(strings.Fields(readmeSection(t, readme(t), "### JavaScript and TypeScript tests")), " ")
	for _, want := range []string{"Node 22.3 or later, Bun, Deno", "CI runs the package's tests on Node and Bun", "checks on Deno that it loads and renders"} {
		t.Run(want, func(t *testing.T) {
			if !strings.Contains(section, want) {
				t.Errorf("README's JavaScript section doesn't say %q", want)
			}
		})
	}
}

func TestReadmeVersioningTableHasARowForTheNpmPackage(t *testing.T) {
	row := regexp.MustCompile(`(?m)^\| npm package \| ([^|]+) \| ([^|]+) \|$`).FindStringSubmatch(readmeSection(t, readme(t), "## Versioning"))
	if row == nil {
		t.Fatal("README's Versioning table has no npm package row")
	}
	for _, want := range []string{"remove or rename an export", "change a declared type", "drop a runtime", "raise the lowest supported Node"} {
		t.Run(want, func(t *testing.T) {
			if !strings.Contains(row[1], want) {
				t.Errorf("the npm package row's Major cell doesn't say %q", want)
			}
		})
	}
	if !strings.Contains(row[2], "an export") {
		t.Errorf("the npm package row's Minor cell is %q, want it to name an export", row[2])
	}
}

func TestReadmeLeadQuotesTheErrorItsMistakeRaises(t *testing.T) {
	quoted := regexp.MustCompile("`(\\{[^`]+\\})` fails with\\s+`([^`]+)`").FindStringSubmatch(readmeSection(t, readme(t), "# fejkdata"))
	if quoted == nil {
		t.Fatal("README's lead no longer quotes a mistake and its error")
	}
	f, err := New(withShipped(), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.FakeTemplate(quoted[1]); err == nil || !strings.Contains(err.Error(), quoted[2]) {
		t.Errorf("README's lead says %s fails with %q, it fails with %v", quoted[1], quoted[2], err)
	}
}

var readmeLink = regexp.MustCompile(`\]\(#([^)]+)\)`)

func readmeAnchors(src string) map[string]bool {
	anchors := map[string]bool{}
	fenced := false
	for _, line := range strings.Split(src, "\n") {
		if strings.HasPrefix(line, "```") {
			fenced = !fenced
		}
		if fenced || !strings.HasPrefix(line, "#") {
			continue
		}
		title := strings.ToLower(strings.TrimLeft(line, "# "))
		slug := strings.Map(func(r rune) rune {
			switch {
			case r == ' ':
				return '-'
			case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r):
				return r
			}
			return -1
		}, title)
		anchors[slug] = true
	}
	return anchors
}

func TestReadmeLeadOpensOnWhereEachTaskStarts(t *testing.T) {
	doc := readme(t)
	anchors := readmeAnchors(doc)
	var linked []string
	for _, line := range strings.Split(readmeSection(t, doc, "# fejkdata"), "\n") {
		if !strings.HasPrefix(line, "|") {
			continue
		}
		for _, m := range readmeLink.FindAllStringSubmatch(line, -1) {
			if !anchors[m[1]] {
				t.Errorf("README's where-to-start table links #%s, which no heading spells", m[1])
			}
			linked = append(linked, m[1])
		}
	}
	for _, task := range []string{
		"csv-and-sql-seed-data", "load-into-a-database", "go-tests", "python-tests",
		"javascript-and-typescript-tests", "linked-templates", "every-shipped-path",
		"your-own-data", "your-own-cli", "for-coding-agents", "add-a-locale", "linked-tables",
	} {
		if !slices.Contains(linked, task) {
			t.Errorf("README's where-to-start table doesn't send a reader to #%s", task)
		}
	}
}

func headedRecordLines(t *testing.T, f *Generator, path string, n int, header, line func(r *Record) string) []string {
	t.Helper()
	var got []string
	for i := 0; i < n; i++ {
		r, err := f.FakeRecord(path)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			got = append(got, header(r))
		}
		got = append(got, line(r))
	}
	return got
}

func TestReadmeUniqueColumnOutput(t *testing.T) {
	src := readme(t)
	at := strings.Index(src, "`{seq()}` counts")
	if at < 0 {
		t.Fatal("README's Records section lost its unique-column example")
	}
	block := jsonBlock.FindStringSubmatch(src[at:])
	out := textBlock.FindStringSubmatch(src[at:])
	if block == nil || out == nil || !strings.Contains(src[at:], "fejkdata --seed 1 --format csv --repeat 3 < ids.json") {
		t.Fatal("README's unique-column example lost its record, its command or its printed output")
	}
	f, err := New(withShipped(), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	template := `{"output":"csv","repeat":3,` + strings.TrimPrefix(strings.TrimSpace(block[1]), "{")
	if got, want := written(t, f, template), strings.TrimSpace(out[1])+"\n"; got != want {
		t.Errorf("README prints %q for --seed 1 --format csv --repeat 3, Write renders %q", want, got)
	}
}

func readmeGoQuickStart(t *testing.T) (block, printed string) {
	t.Helper()
	section := readmeSection(t, readme(t), "### Go tests")
	goCode := goBlock.FindStringSubmatch(section)
	person := regexp.MustCompile(`(?m)^\s*// With seed 1, p is (\{.*\})$`).FindStringSubmatch(section)
	if goCode == nil || person == nil {
		t.Fatal("README's Go quick start lost its go block or its printed person")
	}
	return goCode[1], person[1]
}

func readmeGoQuickStartGenerator(t *testing.T) *Generator {
	t.Helper()
	f, err := New(WithDataFS(svse.Modules()...), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func stringField(t *testing.T, ptr reflect.Value, name string) string {
	t.Helper()
	v := ptr.Elem().FieldByName(name)
	if !v.IsValid() {
		t.Fatalf("README's Go quick start has no %s field", name)
	}
	return v.String()
}

func eachReadmePersonFilled(t *testing.T, f *Generator, typ reflect.Type, n int, check func(p quickStartPerson)) {
	t.Helper()
	for i := 0; i < n; i++ {
		ptr := reflect.New(typ)
		if err := f.FakeStruct(ptr.Interface()); err != nil {
			t.Fatal(err)
		}
		field := func(name string) string { return stringField(t, ptr, name) }
		check(quickStartPerson{field("Sex"), field("First"), field("Last"), field("Personnummer"), field("Email"), field("Street"), field("PostalCode"), field("Locality")})
	}
}

func TestReadmeGoQuickStartRunsTheCallsItsTestsRun(t *testing.T) {
	block, _ := readmeGoQuickStart(t)
	if !strings.Contains(block, "fejkdata.New(fejkdata.WithDataFS(svse.Modules()...), fejkdata.WithSeed(1), fejkdata.WithToday(day))") {
		t.Error("README's Go quick start no longer has the New call this test runs")
	}
	if !strings.Contains(block, "f.FakeStruct(&p)") {
		t.Error("README's Go quick start no longer has the FakeStruct call this test runs")
	}
	if !strings.Contains(block, `"github.com/larvit/fejkdata/data/sv_SE"`) {
		t.Error("README's Go quick start no longer imports the data this test loads")
	}
}

func TestReadmeGoQuickStart(t *testing.T) {
	t.Parallel()
	block, printed := readmeGoQuickStart(t)
	typ := readmeStruct(t, block)
	f := readmeGoQuickStartGenerator(t)
	t.Run("prints what the README prints for seed 1", func(t *testing.T) {
		first := reflect.New(typ)
		if err := f.FakeStruct(first.Interface()); err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprintf("%+v", first.Elem().Interface()); got != printed {
			t.Errorf("README prints %s for seed 1, it renders %s", printed, got)
		}
	})
	t.Run("fills 300 people the shipped data holds", func(t *testing.T) {
		shipped := loadQuickStartShipped(t)
		eachReadmePersonFilled(t, f, typ, 300, func(p quickStartPerson) {
			if err := shipped.checkPerson(p); err != nil {
				t.Fatalf("%+v: %v", p, err)
			}
		})
	})
}

type readmeTSVExample struct {
	record, rows, table, orders, printed string
}

func loadReadmeTSVExample(t *testing.T) readmeTSVExample {
	t.Helper()
	src := readme(t)
	at := strings.Index(src, "`--format tsv` writes")
	if at < 0 {
		t.Fatal("README's Records section lost its tsv example")
	}
	rest := src[at:]
	gen := jsonBlock.FindStringSubmatch(rest)
	written := tsvBlock.FindStringSubmatch(rest)
	table := jsonBlock.FindAllStringSubmatch(rest, 2)
	printed := textBlock.FindStringSubmatch(rest)
	orders := `{"columns":{"series_id":"{/series as s}{s.id}","customer":"{s.customer}"}}`
	if gen == nil || written == nil || len(table) < 2 || printed == nil || !strings.Contains(rest, "echo '"+orders+"'") {
		t.Fatal("README's tsv example lost its record, its table, its rows, its second record or its printed output")
	}
	return readmeTSVExample{record: gen[1], rows: written[1], table: table[1][1], orders: orders, printed: printed[1]}
}

func TestReadmeTSVExampleOutput(t *testing.T) {
	example := loadReadmeTSVExample(t)
	f, err := New(withShipped(), WithDataPath(writeData(t, map[string]string{"series": example.record})), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	got := headedRecordLines(t, f, "series", 3, (*Record).TSVHeader, (*Record).TSVLine)
	if want := strings.TrimSpace(example.rows); strings.Join(got, "\n") != want {
		t.Fatalf("README shows %q as the first run's rows, --seed 1 --format tsv -n 3 renders %q", want, strings.Join(got, "\n"))
	}
}

func TestReadmeTSVExampleSecondRunOutput(t *testing.T) {
	example := loadReadmeTSVExample(t)
	dir := writeFiles(t, map[string]string{"series.tsv": example.rows, "series.json": example.table, "orders.json": example.orders})
	f, err := New(withShipped(), WithDataPath(dir), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	got := headedRecordLines(t, f, "orders", 4, (*Record).CSVHeader, (*Record).CSVLine)
	if want := strings.TrimSpace(example.printed); strings.Join(got, "\n") != want {
		t.Errorf("README prints %q for the second run, it renders %q", want, strings.Join(got, "\n"))
	}
}

func threeRecordsAsTheCLIWritesThem(t *testing.T, f *Generator, path string, csv bool) []string {
	t.Helper()
	var got []string
	for i := 0; i < 3; i++ {
		r, err := f.FakeRecord(path)
		if err != nil {
			t.Fatal(err)
		}
		switch {
		case csv && i == 0:
			got = append(got, r.CSVHeader(), r.CSVLine())
		case csv:
			got = append(got, r.CSVLine())
		default:
			got = append(got, r.JSON())
		}
	}
	return got
}

func TestReadmeHiddenAndNameReadExamplesOutput(t *testing.T) {
	src := readme(t)
	for _, c := range []struct {
		after, name, command string
		seed                 uint64
		csv                  bool
	}{
		{"`hidden` is an option holding fields that write no column", "ride", "fejkdata --seed 2 --format csv --repeat 3 < ride.json", 2, true},
		{"`sched.json` shows it", "sched", "fejkdata --seed 1 --format ndjson --repeat 3 < sched.json", 1, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			at := strings.Index(src, c.after)
			if at < 0 {
				t.Fatalf("README lost the paragraph %q", c.after)
			}
			block, out := jsonBlock.FindStringSubmatch(src[at:]), textBlock.FindStringSubmatch(src[at:])
			if block == nil || out == nil || !strings.Contains(src[at:], c.command) {
				t.Fatalf("README's %s example lost its record, its command or its printed output", c.name)
			}
			f, err := New(WithDataPath(writeData(t, map[string]string{c.name: block[1]})), WithSeed(c.seed), onTestDay)
			if err != nil {
				t.Fatal(err)
			}
			got := threeRecordsAsTheCLIWritesThem(t, f, c.name, c.csv)
			if want := strings.TrimSpace(out[1]); strings.Join(got, "\n") != want {
				t.Errorf("README prints %q for %s, it renders %q", want, c.command, strings.Join(got, "\n"))
			}
		})
	}
}

func callsInFunctionsTable(section string) []string {
	var listed []string
	for _, row := range regexp.MustCompile("(?m)^\\| `\\{.*$").FindAllString(section, -1) {
		cell := strings.SplitN(row, "|", 3)[1]
		for _, m := range regexp.MustCompile("`\\{([a-z0-9]+\\([^`]*\\))\\}`").FindAllStringSubmatch(cell, -1) {
			listed = append(listed, m[1])
		}
	}
	slices.Sort(listed)
	return listed
}

func TestReadmeFunctionsTableListsEveryBuiltin(t *testing.T) {
	src := readme(t)
	start := strings.Index(src, "\n### Functions\n")
	if start < 0 {
		t.Fatal("README has no Functions section")
	}
	section := src[start+1:]
	section = section[:headingEnd.FindStringIndex(section[1:])[0]+1]
	listed := callsInFunctionsTable(section)
	if want := Builtins(); !slices.Equal(listed, want) {
		t.Fatalf("README's Functions table lists %v, want each builtin's calls: %v", listed, want)
	}
}

func TestReadmeFunctionsTableRowsFollowTheBuiltinsNames(t *testing.T) {
	var names []string
	for _, row := range regexp.MustCompile("(?m)^\\| `\\{([a-z0-9]+)\\(").FindAllStringSubmatch(readmeSection(t, readme(t), "### Functions"), -1) {
		names = append(names, row[1])
	}
	if len(names) < 2 {
		t.Fatalf("README's Functions table has %d rows a builtin opens, want the whole table", len(names))
	}
	if !slices.IsSorted(names) {
		t.Errorf("README's Functions table orders its rows %v, want them sorted by the first builtin's name", names)
	}
}

func readmeRatioAndRuleExamples(t *testing.T) (section, ratio, rule string) {
	t.Helper()
	section = readmeSection(t, readme(t), "### Ratios and rules")
	blocks := jsonBlock.FindAllStringSubmatch(section, -1)
	if len(blocks) != 2 {
		t.Fatalf("README's Ratios and rules section has %d json examples, want a ratio and a rule", len(blocks))
	}
	return section, blocks[0][1], blocks[1][1]
}

func readmeExampleDraw(t *testing.T, block string) func() string {
	t.Helper()
	f, err := New(withShipped(), WithDataPath(writeData(t, map[string]string{"example": block})), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	return func() string {
		s, err := f.Fake("example")
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
}

func TestReadmeRatiosAndRulesSaysTheWordsAReaderSearchesFor(t *testing.T) {
	section, _, _ := readmeRatioAndRuleExamples(t)
	for _, word := range []string{"ratio", "percent", "`if`"} {
		t.Run(word, func(t *testing.T) {
			if !strings.Contains(section, word) {
				t.Errorf("README's Ratios and rules section never says %s, so a search for it finds nothing", word)
			}
		})
	}
}

func TestReadmeRatioExamplePrintsOnlyActiveOrInactive(t *testing.T) {
	_, ratio, _ := readmeRatioAndRuleExamples(t)
	fejktest.EachDraw(5000, readmeExampleDraw(t, ratio), func(s string) {
		if s != "active" && s != "inactive" {
			t.Fatalf("the ratio example prints %q, want active or inactive", s)
		}
	})
}

func TestReadmeRatioExamplePrintsActiveFourTimesInFive(t *testing.T) {
	_, ratio, _ := readmeRatioAndRuleExamples(t)
	active := fejktest.TallyDraws(5000, readmeExampleDraw(t, ratio))["active"]
	if share := float64(active) / 5000; share < 0.77 || share > 0.83 {
		t.Errorf("the ratio example prints active %.3f of the time, want about 0.80", share)
	}
}

func TestReadmeRuleExamplePrintsACountryBesideItsOwnCurrency(t *testing.T) {
	_, _, rule := readmeRatioAndRuleExamples(t)
	currency := map[string]string{"SE": "SEK", "NO": "NOK", "DK": "DKK"}
	const draws = 3000
	seen := map[string]int{}
	fejktest.EachDraw(draws, readmeExampleDraw(t, rule), func(s string) {
		var country, code string
		if n, _ := fmt.Sscanf(s, "%s pays in %s", &country, &code); n != 2 || currency[country] != code {
			t.Fatalf("the rule example prints %q, want a country beside its own currency", s)
		}
		seen[country]++
	})
	if len(seen) != len(currency) {
		t.Errorf("the rule example drew only %v of %d countries", seen, len(currency))
	}
	if share := float64(seen["SE"]) / draws; share < 0.45 || share > 0.55 {
		t.Errorf("the rule example prints SE %.3f of the time, the README says three in six", share)
	}
}

var codeSpan = regexp.MustCompile("`([^`]+)`")

const summaryLead = "The main paths of each module:\n\n"

// summaryLines is the README's list of each module's main paths, by module namespace.
func summaryLines(t *testing.T) map[string]string {
	t.Helper()
	_, list, found := strings.Cut(readmeSection(t, readme(t), "### Every shipped path"), summaryLead)
	if !found {
		t.Fatalf("the README's Every shipped path lost the line %q", strings.TrimSpace(summaryLead))
	}
	lines := map[string]string{}
	for _, line := range strings.Split(list, "\n") {
		if !strings.HasPrefix(line, "- ") {
			break
		}
		name, _, _ := strings.Cut(strings.TrimPrefix(line, "- `"), "`:")
		if _, twice := lines[name]; twice {
			t.Errorf("the README's list of main paths has two lines for %s", name)
		}
		lines[name] = line
	}
	return lines
}

func TestEachModuleHasASummaryLine(t *testing.T) {
	raw, err := os.ReadFile(shipped.PathsFile)
	if err != nil {
		t.Fatal(err)
	}
	var listed []shipped.Path
	if err := json.Unmarshal(raw, &listed); err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, l := range listed {
		known[l.Path] = true
	}
	lines := summaryLines(t)
	for _, m := range shippedModules(t) {
		t.Run(m.namespace, func(t *testing.T) {
			line, found := lines[m.namespace]
			if !found {
				t.Fatalf("the README's list of main paths has no line starting - `%s`:", m.namespace)
			}
			delete(lines, m.namespace)
			spans := codeSpan.FindAllStringSubmatch(line, -1)[1:]
			if len(spans) == 0 {
				t.Error("the line names no path in backticks")
			}
			for _, s := range spans {
				if !known[s[1]] || !strings.HasPrefix(s[1], m.namespace+".") {
					t.Errorf("the line names %s, which is not a path of %s that --list prints", s[1], m.namespace)
				}
			}
		})
	}
	for name := range lines {
		t.Errorf("the README's list of main paths has a line for %s, which ships no module", name)
	}
}

func TestReadmeMySQLLoadExample(t *testing.T) {
	section := readmeSection(t, readme(t), "#### CSV into MySQL")
	category := jsonBlock.FindStringSubmatch(section)
	printed := regexp.MustCompile("(?s)```csv\n(.*?)```").FindStringSubmatch(section)
	if category == nil || printed == nil {
		t.Fatal("README's MySQL section lost its category or its printed rows")
	}
	f, err := New(withShipped(), WithDataPath(writeData(t, map[string]string{"files": category[1]})), WithSeed(1), onTestDay)
	if err != nil {
		t.Fatal(err)
	}
	var got strings.Builder
	w := NewRecordWriter(&got, CSV{NullText: "NULL"})
	for i := 0; i < 3; i++ {
		r, err := f.FakeRecord("files")
		if err != nil {
			t.Fatal(err)
		}
		if err := w.Write(r); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if want := strings.TrimSpace(printed[1]); strings.TrimSpace(got.String()) != want {
		t.Errorf("README prints %q as the first three rows of its command, which renders %q", want, got.String())
	}
	for _, want := range []string{"--seed 1", "--format csv", "--null-text NULL", "ESCAPED BY ''", "LOAD DATA LOCAL INFILE", "local_infile"} {
		if !strings.Contains(section, want) {
			t.Errorf("README's MySQL section lost %q", want)
		}
	}
}

func TestReadmeFunctionsTableGivesEachBuiltinARowOfItsOwn(t *testing.T) {
	row := regexp.MustCompile("^\\| (`\\{[a-z0-9]+\\(.*?) \\|")
	name := regexp.MustCompile("`\\{([a-z0-9]+)\\(")
	rows := 0
	for _, line := range strings.Split(readmeSection(t, readme(t), "### Functions"), "\n") {
		if m := row.FindStringSubmatch(line); m != nil {
			rows++
			calls := name.FindAllStringSubmatch(m[1], -1)
			for _, c := range calls[1:] {
				if c[1] != calls[0][1] {
					t.Errorf("README's Functions table's row for %s also lists %s, want one builtin per row so each is found by its name", calls[0][1], c[1])
				}
			}
		}
	}
	if rows < 40 {
		t.Fatalf("README's Functions table holds %d rows, want every builtin", rows)
	}
}

func TestReadmeStatesTheDateOperandRuleOnce(t *testing.T) {
	src := readme(t)
	section := readmeSection(t, src, "### Date operands")
	for _, fact := range []string{"`YYYYMMDD`", "1800 to 2099", "`date` call between fixed days", "`date` call counted from today", "`born` call", "1880 to 2053"} {
		if !strings.Contains(strings.Join(strings.Fields(section), " "), fact) {
			t.Errorf("README's Date operands does not state %q", fact)
		}
	}
	var calls []string
	for _, call := range Builtins() {
		name, _, _ := strings.Cut(call, "(")
		if !slices.Contains(builtinfunc.Needs(name), builtinfunc.NeedsDate) {
			continue
		}
		calls = append(calls, "{"+name+"(")
		row := regexp.MustCompile("(?m)^\\| `\\{" + name + "\\(.*$").FindString(readmeSection(t, src, "### Functions"))
		if !strings.Contains(row, "](#date-operands)") || strings.Contains(row, "counted from today") {
			t.Errorf("README's Functions row for %s must link to Date operands, not restate its rule", name)
		}
	}
	if len(calls) == 0 {
		t.Fatal("no builtin takes a date")
	}
	pages, err := filepath.Glob("docs/locales/*.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, page := range pages {
		text, err := os.ReadFile(page)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(text), "counted from today") {
			t.Errorf("%s restates the rule README's Date operands states", page)
		}
		documents := slices.ContainsFunc(calls, func(call string) bool { return strings.Contains(string(text), call) })
		if documents && !strings.Contains(string(text), "](../../README.md#date-operands)") {
			t.Errorf("%s does not link to README's Date operands", page)
		}
	}
}
