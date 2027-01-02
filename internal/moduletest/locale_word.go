package moduletest

import (
	"cmp"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/larvit/fejkdata"
	"github.com/larvit/fejkdata/internal/fejktest"
)

func WordForms(t *testing.T, fsys fs.FS, part string) map[string]string {
	t.Helper()
	forms := map[string]string{}
	for _, row := range fejktest.TSVRows(t, fsys, "word-"+part+".tsv") {
		for column, form := range row {
			if column != "word" {
				forms[row["word"]] = form
			}
		}
		if _, ok := forms[row["word"]]; !ok {
			forms[row["word"]] = ""
		}
	}
	return forms
}

func WordSets(t *testing.T, fsys fs.FS, part string) (words, forms map[string]bool) {
	t.Helper()
	words, forms = map[string]bool{}, map[string]bool{}
	for word, form := range WordForms(t, fsys, part) {
		words[word] = true
		forms[form] = true
	}
	return words, forms
}

func wordTableColumns(t *testing.T, fsys fs.FS, part string) []string {
	t.Helper()
	raw, err := fs.ReadFile(fsys, "word-"+part+".tsv")
	if err != nil {
		t.Fatal(err)
	}
	header, _, _ := strings.Cut(string(raw), "\n")
	return strings.Split(header, "\t")
}

var partsOfSpeech = []string{"noun", "verb", "adj", "adv"}

func hasWords(l Locale) bool { return l.Words != nil }

// wordPart is one part of speech of a locale's word, with what its table should hold.
type wordPart struct {
	path, part string
	WordTable
}

func everyWordTable(WordTable) bool { return true }

func hasForm(w WordTable) bool { return w.Form != "" }

func hasNoForm(w WordTable) bool { return w.Form == "" }

// tableWith is whether one of l's word tables is one that has picks. A shared test that loops over such
// tables gates on it, so that its home in mutate is a locale where it checks something.
func tableWith(has func(w WordTable) bool) func(l Locale) bool {
	return func(l Locale) bool {
		for _, table := range l.Words {
			if has(table) {
				return true
			}
		}
		return false
	}
}

func hasRudeWords(w WordTable) bool { return len(w.RudeWords) > 0 }

func hasNotHeadwords(w WordTable) bool { return len(w.NotHeadwords) > 0 }

func eachWordPart(t *testing.T, l Locale, has func(w WordTable) bool, test func(t *testing.T, p wordPart)) {
	t.Helper()
	for part, table := range l.Words {
		if has(table) {
			t.Run(part, func(t *testing.T) { test(t, wordPart{l.Namespace + ".word." + part, part, table}) })
		}
	}
}

func assertWordsAbsent(t *testing.T, l Locale, part string, absent []string, why string) {
	t.Helper()
	forms := WordForms(t, l.FS, part)
	for _, word := range absent {
		if _, ok := forms[word]; ok {
			t.Errorf("word-%s holds %q, %s", part, word, why)
		}
	}
}

// The words a sentence pattern writes itself: those outside its references, in every string it holds.
func sentencePatternWords(t *testing.T, fsys fs.FS) map[string]bool {
	t.Helper()
	patterns := ReadJSON[any](t, fsys, "sentence.json")
	words := map[string]bool{}
	references := regexp.MustCompile(`\{[^}]*\}`)
	var walk func(any)
	walk = func(v any) {
		switch v := v.(type) {
		case string:
			for _, w := range strings.FieldsFunc(references.ReplaceAllString(v, " "), sentenceSeparator) {
				words[w] = true
			}
		case []any:
			for _, item := range v {
				walk(item)
			}
		case map[string]any:
			for _, item := range v {
				walk(item)
			}
		}
	}
	walk(patterns)
	return words
}

func sentenceSeparator(r rune) bool { return strings.ContainsRune(" .,!?„“", r) }

// wordsAndForms returns every word and form that the tables of parts hold.
func wordsAndForms(t *testing.T, fsys fs.FS, parts ...string) map[string]bool {
	t.Helper()
	held := map[string]bool{}
	for _, part := range parts {
		words, forms := WordSets(t, fsys, part)
		maps.Copy(held, words)
		maps.Copy(held, forms)
	}
	return held
}

var wordTests = []localeTest{
	{"WordTableWithAFormHoldsItsColumnAndWordJSONReadsIt", tableWith(hasForm), func(t *testing.T, l Locale) {
		t.Parallel()
		eachWordPart(t, l, hasForm, func(t *testing.T, p wordPart) {
			if got, want := wordTableColumns(t, l.FS, p.part), []string{"word", p.Form}; !slices.Equal(got, want) {
				t.Errorf("word-%s.tsv holds the columns %q, want %q", p.part, got, want)
			}
			field := ReadJSON[map[string]any](t, l.FS, "word.json")[p.part]
			if fields, _ := field.(map[string]any); fields[p.Form] == nil {
				t.Errorf("word.json's %s is %v, want a field reading the form %q", p.part, field, p.Form)
			}
		})
	}},
	{"WordTableWithoutAFormHoldsItsWordAloneAndWordJSONReadsNoColumn", hasWords, func(t *testing.T, l Locale) {
		t.Parallel()
		eachWordPart(t, l, hasNoForm, func(t *testing.T, p wordPart) {
			if got, want := wordTableColumns(t, l.FS, p.part), []string{"word"}; !slices.Equal(got, want) {
				t.Errorf("word-%s.tsv holds the columns %q, want %q", p.part, got, want)
			}
			field := ReadJSON[map[string]any](t, l.FS, "word.json")[p.part]
			if _, plain := field.(string); !plain {
				t.Errorf("word.json's %s is %v, want a plain format that reads no column", p.part, field)
			}
		})
	}},
	{"NounTablesHoldTheirSourcesNouns", hasWords, func(t *testing.T, l Locale) {
		t.Parallel()
		want := cmp.Or(l.FewestNouns, 20000)
		if n := len(WordForms(t, l.FS, "noun")); n < want {
			t.Errorf("%s word-noun holds %d nouns, want its source's, at least %d", l.Namespace, n, want)
		}
	}},
	{"WordTablesHoldWordsOfLettersAlone", hasWords, func(t *testing.T, l Locale) {
		t.Parallel()
		eachWordPart(t, l, everyWordTable, func(t *testing.T, p wordPart) {
			for word := range WordForms(t, l.FS, p.part) {
				if !p.Spelled.MatchString(word) {
					t.Fatalf("word-%s holds %q, want it spelled %s", p.part, word, p.Spelled)
				}
			}
		})
	}},
	{"WordTablesHoldFormsOfLettersAlone", tableWith(hasForm), func(t *testing.T, l Locale) {
		t.Parallel()
		eachWordPart(t, l, hasForm, func(t *testing.T, p wordPart) {
			for word, form := range WordForms(t, l.FS, p.part) {
				if !p.Spelled.MatchString(form) {
					t.Fatalf("word-%s holds %q with the form %q, want it spelled %s", p.part, word, form, p.Spelled)
				}
			}
		})
	}},
	{"WordPathsDrawTheirPartOfSpeech", hasWords, func(t *testing.T, l Locale) {
		t.Parallel()
		f := l.Generator(t, fejkdata.WithSeed(5))
		eachWordPart(t, l, everyWordTable, func(t *testing.T, p wordPart) {
			words, _ := WordSets(t, l.FS, p.part)
			fejktest.EachDraw(2000, func() string { return fejktest.Fake(t, f, p.path) }, func(got string) {
				if !words[got] {
					t.Fatalf("%s = %q, which its table does not hold", p.path, got)
				}
			})
		})
	}},
	{"WordFormPathsDrawAFormOfTheirPartOfSpeech", tableWith(hasForm), func(t *testing.T, l Locale) {
		t.Parallel()
		f := l.Generator(t, fejkdata.WithSeed(5))
		eachWordPart(t, l, hasForm, func(t *testing.T, p wordPart) {
			_, forms := WordSets(t, l.FS, p.part)
			path := p.path + "." + p.Form
			fejktest.EachDraw(2000, func() string { return fejktest.Fake(t, f, path) }, func(got string) {
				if !forms[got] {
					t.Fatalf("%s = %q, which its table does not hold", path, got)
				}
			})
		})
	}},
	{"BoundWordReadsItsOwnForm", tableWith(hasForm), func(t *testing.T, l Locale) {
		t.Parallel()
		f := l.Generator(t, fejkdata.WithSeed(6))
		eachWordPart(t, l, hasForm, func(t *testing.T, p wordPart) {
			forms := WordForms(t, l.FS, p.part)
			fejktest.EachDraw(200, fejktest.DrawTemplate(t, f, "{/"+p.path+" as w}{w}|{w."+p.Form+"}"), func(got string) {
				word, form, _ := strings.Cut(got, "|")
				if forms[word] != form {
					t.Fatalf("%s %q printed %s %q, want its own, %q", p.path, word, p.Form, form, forms[word])
				}
			})
		})
	}},
	{"WordDrawsNounsAndOtherPartsOfSpeech", hasWords, func(t *testing.T, l Locale) {
		t.Parallel()
		f := l.Generator(t, fejkdata.WithSeed(5))
		nouns, _ := WordSets(t, l.FS, "noun")
		seen := fejktest.TallyDraws(2000, func() string {
			if nouns[fejktest.Fake(t, f, l.Namespace+".word")] {
				return "noun"
			}
			return "other"
		})
		if seen["noun"] == 0 || seen["other"] == 0 {
			t.Errorf("%s.word drew %v, want nouns and other parts of speech", l.Namespace, seen)
		}
	}},
	{"WordWeighsAPartOfSpeechByItsRows", hasWords, func(t *testing.T, l Locale) {
		t.Parallel()
		word := ReadJSON[struct {
			Any []struct {
				Format string `json:"format"`
				Weight int    `json:"weight"`
			} `json:"any"`
		}](t, l.FS, "word.json")
		if len(word.Any) != 4 {
			t.Fatalf("any holds %d parts of speech, want 4", len(word.Any))
		}
		for _, part := range word.Any {
			table := strings.Trim(part.Format, "{.}")
			if rows := len(WordForms(t, l.FS, strings.TrimPrefix(table, "word-"))); part.Weight != rows {
				t.Errorf("%s weighs %d, want its %d rows", table, part.Weight, rows)
			}
		}
	}},
	{"SentenceIsMadeOfItsWordsAndItsPatternsOwn", hasWords, func(t *testing.T, l Locale) {
		t.Parallel()
		f := l.Generator(t, fejkdata.WithSeed(7))
		sentence := regexp.MustCompile(`^\p{Lu}[^.!?]*[.!?]$`)
		held, nouns := wordsAndForms(t, l.FS, partsOfSpeech...), wordsAndForms(t, l.FS, "noun")
		maps.Copy(held, sentencePatternWords(t, l.FS))
		fejktest.EachDraw(200, func() string { return fejktest.Fake(t, f, l.Namespace+".sentence") }, func(s string) {
			if !sentence.MatchString(s) {
				t.Fatalf("%s.sentence = %q, want one sentence, capitalised", l.Namespace, s)
			}
			hasNoun := false
			for _, w := range strings.FieldsFunc(s, sentenceSeparator) {
				if !held[w] {
					t.Fatalf("%s.sentence = %q holds %q, a word neither its tables nor its pattern hold", l.Namespace, s, w)
				}
				hasNoun = hasNoun || nouns[w]
			}
			if !hasNoun {
				t.Fatalf("%s.sentence = %q holds no noun of its table", l.Namespace, s)
			}
		})
	}},
	{"ParagraphDrawsThreeToSixSentences", hasWords, func(t *testing.T, l Locale) {
		t.Parallel()
		f := l.Generator(t, fejkdata.WithSeed(9))
		paragraph := regexp.MustCompile(`^\p{Lu}[^.!?]*[.!?]( \p{Lu}[^.!?]*[.!?]){2,5}$`)
		terminators := regexp.MustCompile(`[.!?]`)
		counts := fejktest.TallyDraws(300, func() string {
			p := fejktest.Fake(t, f, l.Namespace+".paragraph")
			if !paragraph.MatchString(p) {
				t.Fatalf("%s.paragraph = %q, want three to six sentences", l.Namespace, p)
			}
			return strconv.Itoa(len(terminators.FindAllString(p, -1)))
		})
		for _, n := range []string{"3", "4", "5", "6"} {
			if counts[n] == 0 {
				t.Errorf("300 paragraphs never held %s sentences (held %v)", n, counts)
			}
		}
	}},
	{"WordTablesHoldTheirSourcesWordsAndForms", hasWords, func(t *testing.T, l Locale) {
		t.Parallel()
		eachWordPart(t, l, everyWordTable, func(t *testing.T, p wordPart) {
			forms := WordForms(t, l.FS, p.part)
			for word, want := range p.Holds {
				if got, ok := forms[word]; !ok || got != want {
					t.Errorf("word-%s holds %q with form %q (held: %v), want %q", p.part, word, got, ok, want)
				}
			}
		})
	}},
	{"WordTablesDropTheRudeWordsListed", tableWith(hasRudeWords), func(t *testing.T, l Locale) {
		t.Parallel()
		eachWordPart(t, l, everyWordTable, func(t *testing.T, p wordPart) {
			assertWordsAbsent(t, l, p.part, p.RudeWords, "a word on LDNOOBW's list, or whose form is")
		})
	}},
	{"WordTablesHoldOnlyTheirSourcesHeadwords", tableWith(hasNotHeadwords), func(t *testing.T, l Locale) {
		t.Parallel()
		eachWordPart(t, l, everyWordTable, func(t *testing.T, p wordPart) {
			assertWordsAbsent(t, l, p.part, p.NotHeadwords, "a form or variant its source doesn't list as a headword of that part")
		})
	}},
}
