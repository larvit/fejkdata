package builtinfunc

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/larvit/fejkdata/internal/drawstate"
	"github.com/larvit/fejkdata/internal/grammar"
	"github.com/larvit/fejkdata/internal/invariant"
)

// transforms are the builtins that rewrite one operand's value; they nest, so
// {lowercase(ascii(x))} folds then lowers.
var transforms = map[string]func(string) string{
	"ascii":     asciiFold,
	"lowercase": strings.ToLower,
	"slugify":   slugify,
	"uppercase": strings.ToUpper,
}

func withTransforms(calls map[string]builtin) map[string]builtin {
	for name, fn := range transforms {
		if _, clash := calls[name]; clash {
			panic(invariant.Broken("%s is registered as a builtin and a transform", name))
		}
		calls[name] = builtin{arity: 1, calls: []string{name + "(x)"}, checkArgs: plain(transformArg), prep: transformPrep(fn), operands: transformOperand}
	}
	return calls
}

// unwrapTransform peels nested transform calls off an operand arg, returning the
// field it finally names and the transforms to apply, innermost last.
func unwrapTransform(arg string) (leaf string, chain []func(string) string, err error) {
	for {
		name, args, isCall := grammar.FuncCall(arg)
		if !isCall {
			return arg, chain, nil
		}
		fn, isTransform := transforms[name]
		if !isTransform {
			return "", nil, fmt.Errorf("%s(%s) is not a transform, so it cannot be an operand", name, strings.Join(args, ","))
		}
		if len(args) != 1 {
			return "", nil, fmt.Errorf("%s takes 1 arg, got %d", name, len(args))
		}
		chain = append(chain, fn)
		arg = args[0]
	}
}

// transformArg checks that each call nested in the arg is a transform taking one arg.
func transformArg(a []string) error {
	_, _, err := unwrapTransform(a[0])
	return err
}
func transformOperand(a []string) []string {
	if len(a) != 1 {
		return nil
	}
	leaf, _, err := unwrapTransform(a[0])
	if err != nil {
		return nil
	}
	return []string{leaf}
}
func transformPrep(outer func(string) string) func([]string, parsed) Call {
	return func(a []string, _ parsed) Call {
		rewrite := nestedTransform(outer, a)
		return func(_ *drawstate.State, _ []byte, operands []string) string { return rewrite(operands[0]) }
	}
}

// Transform is what the call of the transform name on args makes of the text its operand prints,
// through each transform nested in args. The load has checked args.
func Transform(name string, args []string) func(string) string {
	return nestedTransform(transforms[name], args)
}

func nestedTransform(outer func(string) string, args []string) func(string) string {
	_, chain, err := unwrapTransform(args[0])
	if err != nil {
		panic(invariant.Broken("transform arg %q was used unvalidated: %v", args[0], err))
	}
	return func(v string) string {
		for i := len(chain) - 1; i >= 0; i-- {
			v = chain[i](v)
		}
		return outer(v)
	}
}

// asciiFolds maps Latin letters with diacritics or ligatures, and the Bulgarian and Greek alphabets, to ASCII. The Vietnamese rows after ẞ hold Ơ, Ư
// and U+1EA0 to U+1EF9, and the row after them Ǎ, Ǧ, Ș and Ț, each folded to the first letter of its full canonical decomposition in Unicode 17.0.
// The Cyrillic rows are the Streamlined System of the 2009 Law on Transliteration. The Greek rows are ELOT 743's, letter by letter, except that υ is u.
//
// A name that loses letters doesn't look real (goal 4.2), so a row is added rather than a letter dropped. Every row maps a
// letter to letters and comes from one of four sources. Valid while that holds.
//   - ruby-i18n's default transliteration table (lib/i18n/backend/transliterator.rb), for the Latin letters. Its ŉ stays
//     out: it maps to 'n, which carries an apostrophe.
//   - Unicode's decomposition, for letters ruby-i18n lacks, such as Vietnamese ones and Romanian ș, so Nguyễn isn't Nguyn.
//   - Bulgaria's law, for the 30 letters of the Bulgarian alphabet. Other Cyrillic letters, such as ё, are still dropped,
//     since no shipped name holds a Russian or Serbian one. The law writes ия at the end of a word as ia, which a table of
//     letters can't, so Мария is Mariya.
//   - ELOT 743, the Greek standard that ISO 843 matches. Its digraph rules need the next letter, so they are left out: γγ
//     stays gg, and Αυγή is Augi, not Avgi. υ is u where ELOT writes y, so the common ου is ou and Γεωργίου is
//     Georgiou, as Cypriots write it.
//
// A capital that becomes more than one letter keeps the rest lower case, as Zh, Sht, Th and Ps, so ascii(uppercase(x))
// over Желязков gives ZhELYaZKOV. The table holds the Bulgarian and Greek letters so that bg_BG, el_CY and el_GR need no
// romanized column, which would repeat it.
var asciiFolds = map[rune]string{
	'À': "A", 'Á': "A", 'Â': "A", 'Ã': "A", 'Ä': "A", 'Å': "A", 'Æ': "AE", 'Ç': "C",
	'È': "E", 'É': "E", 'Ê': "E", 'Ë': "E", 'Ì': "I", 'Í': "I", 'Î': "I", 'Ï': "I",
	'Ð': "D", 'Ñ': "N", 'Ò': "O", 'Ó': "O", 'Ô': "O", 'Õ': "O", 'Ö': "O", 'Ø': "O",
	'Ù': "U", 'Ú': "U", 'Û': "U", 'Ü': "U", 'Ý': "Y", 'Þ': "Th", 'ß': "ss", 'Œ': "OE",
	'à': "a", 'á': "a", 'â': "a", 'ã': "a", 'ä': "a", 'å': "a", 'æ': "ae", 'ç': "c",
	'è': "e", 'é': "e", 'ê': "e", 'ë': "e", 'ì': "i", 'í': "i", 'î': "i", 'ï': "i",
	'ð': "d", 'ñ': "n", 'ò': "o", 'ó': "o", 'ô': "o", 'õ': "o", 'ö': "o", 'ø': "o",
	'ù': "u", 'ú': "u", 'û': "u", 'ü': "u", 'ý': "y", 'þ': "th", 'ÿ': "y", 'œ': "oe",
	'Ā': "A", 'ā': "a", 'Ă': "A", 'ă': "a", 'Ą': "A", 'ą': "a", 'Ć': "C",
	'ć': "c", 'Ĉ': "C", 'ĉ': "c", 'Ċ': "C", 'ċ': "c", 'Č': "C", 'č': "c", 'Ď': "D",
	'ď': "d", 'Đ': "D", 'đ': "d", 'Ē': "E", 'ē': "e", 'Ĕ': "E", 'ĕ': "e", 'Ė': "E",
	'ė': "e", 'Ę': "E", 'ę': "e", 'Ě': "E", 'ě': "e", 'Ĝ': "G", 'ĝ': "g", 'Ğ': "G",
	'ğ': "g", 'Ġ': "G", 'ġ': "g", 'Ģ': "G", 'ģ': "g", 'Ĥ': "H", 'ĥ': "h", 'Ħ': "H",
	'ħ': "h", 'Ĩ': "I", 'ĩ': "i", 'Ī': "I", 'ī': "i", 'Ĭ': "I", 'ĭ': "i", 'Į': "I",
	'į': "i", 'İ': "I", 'ı': "i", 'Ĳ': "IJ", 'ĳ': "ij", 'Ĵ': "J", 'ĵ': "j", 'Ķ': "K",
	'ķ': "k", 'ĸ': "k", 'Ĺ': "L", 'ĺ': "l", 'Ļ': "L", 'ļ': "l", 'Ľ': "L", 'ľ': "l",
	'Ŀ': "L", 'ŀ': "l", 'Ł': "L", 'ł': "l", 'Ń': "N", 'ń': "n", 'Ņ': "N", 'ņ': "n",
	'Ň': "N", 'ň': "n", 'Ŋ': "NG", 'ŋ': "ng", 'Ō': "O", 'ō': "o", 'Ŏ': "O", 'ŏ': "o",
	'Ő': "O", 'ő': "o", 'Ŕ': "R", 'ŕ': "r", 'Ŗ': "R", 'ŗ': "r", 'Ř': "R", 'ř': "r",
	'Ś': "S", 'ś': "s", 'Ŝ': "S", 'ŝ': "s", 'Ş': "S", 'ş': "s", 'Š': "S", 'š': "s",
	'Ţ': "T", 'ţ': "t", 'Ť': "T", 'ť': "t", 'Ŧ': "T", 'ŧ': "t", 'Ũ': "U", 'ũ': "u",
	'Ū': "U", 'ū': "u", 'Ŭ': "U", 'ŭ': "u", 'Ů': "U", 'ů': "u", 'Ű': "U", 'ű': "u",
	'Ų': "U", 'ų': "u", 'Ŵ': "W", 'ŵ': "w", 'Ŷ': "Y", 'ŷ': "y", 'Ÿ': "Y", 'Ź': "Z",
	'ź': "z", 'Ż': "Z", 'ż': "z", 'Ž': "Z", 'ž': "z", 'Ǫ': "O", 'ǫ': "o", 'Ǭ': "O",
	'ǭ': "o", 'ẞ': "SS",
	'Ơ': "O", 'ơ': "o", 'Ư': "U", 'ư': "u", 'Ạ': "A", 'ạ': "a", 'Ả': "A", 'ả': "a",
	'Ấ': "A", 'ấ': "a", 'Ầ': "A", 'ầ': "a", 'Ẩ': "A", 'ẩ': "a", 'Ẫ': "A", 'ẫ': "a",
	'Ậ': "A", 'ậ': "a", 'Ắ': "A", 'ắ': "a", 'Ằ': "A", 'ằ': "a", 'Ẳ': "A", 'ẳ': "a",
	'Ẵ': "A", 'ẵ': "a", 'Ặ': "A", 'ặ': "a", 'Ẹ': "E", 'ẹ': "e", 'Ẻ': "E", 'ẻ': "e",
	'Ẽ': "E", 'ẽ': "e", 'Ế': "E", 'ế': "e", 'Ề': "E", 'ề': "e", 'Ể': "E", 'ể': "e",
	'Ễ': "E", 'ễ': "e", 'Ệ': "E", 'ệ': "e", 'Ỉ': "I", 'ỉ': "i", 'Ị': "I", 'ị': "i",
	'Ọ': "O", 'ọ': "o", 'Ỏ': "O", 'ỏ': "o", 'Ố': "O", 'ố': "o", 'Ồ': "O", 'ồ': "o",
	'Ổ': "O", 'ổ': "o", 'Ỗ': "O", 'ỗ': "o", 'Ộ': "O", 'ộ': "o", 'Ớ': "O", 'ớ': "o",
	'Ờ': "O", 'ờ': "o", 'Ở': "O", 'ở': "o", 'Ỡ': "O", 'ỡ': "o", 'Ợ': "O", 'ợ': "o",
	'Ụ': "U", 'ụ': "u", 'Ủ': "U", 'ủ': "u", 'Ứ': "U", 'ứ': "u", 'Ừ': "U", 'ừ': "u",
	'Ử': "U", 'ử': "u", 'Ữ': "U", 'ữ': "u", 'Ự': "U", 'ự': "u", 'Ỳ': "Y", 'ỳ': "y",
	'Ỵ': "Y", 'ỵ': "y", 'Ỷ': "Y", 'ỷ': "y", 'Ỹ': "Y", 'ỹ': "y",
	'Ǎ': "A", 'ǎ': "a", 'Ǧ': "G", 'ǧ': "g", 'Ș': "S", 'ș': "s", 'Ț': "T", 'ț': "t",
	'А': "A", 'Б': "B", 'В': "V", 'Г': "G", 'Д': "D", 'Е': "E", 'Ж': "Zh", 'З': "Z",
	'И': "I", 'Й': "Y", 'К': "K", 'Л': "L", 'М': "M", 'Н': "N", 'О': "O", 'П': "P",
	'Р': "R", 'С': "S", 'Т': "T", 'У': "U", 'Ф': "F", 'Х': "H", 'Ц': "Ts", 'Ч': "Ch",
	'Ш': "Sh", 'Щ': "Sht", 'Ъ': "A", 'Ь': "Y", 'Ю': "Yu", 'Я': "Ya",
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ж': "zh", 'з': "z",
	'и': "i", 'й': "y", 'к': "k", 'л': "l", 'м': "m", 'н': "n", 'о': "o", 'п': "p",
	'р': "r", 'с': "s", 'т': "t", 'у': "u", 'ф': "f", 'х': "h", 'ц': "ts", 'ч': "ch",
	'ш': "sh", 'щ': "sht", 'ъ': "a", 'ь': "y", 'ю': "yu", 'я': "ya",
	'Α': "A", 'Β': "V", 'Γ': "G", 'Δ': "D", 'Ε': "E", 'Ζ': "Z", 'Η': "I", 'Θ': "Th",
	'Ι': "I", 'Κ': "K", 'Λ': "L", 'Μ': "M", 'Ν': "N", 'Ξ': "X", 'Ο': "O", 'Π': "P",
	'Ρ': "R", 'Σ': "S", 'Τ': "T", 'Υ': "U", 'Φ': "F", 'Χ': "Ch", 'Ψ': "Ps", 'Ω': "O",
	'Ά': "A", 'Έ': "E", 'Ή': "I", 'Ί': "I", 'Ό': "O", 'Ύ': "U", 'Ώ': "O", 'Ϊ': "I", 'Ϋ': "U",
	'α': "a", 'β': "v", 'γ': "g", 'δ': "d", 'ε': "e", 'ζ': "z", 'η': "i", 'θ': "th",
	'ι': "i", 'κ': "k", 'λ': "l", 'μ': "m", 'ν': "n", 'ξ': "x", 'ο': "o", 'π': "p",
	'ρ': "r", 'σ': "s", 'ς': "s", 'τ': "t", 'υ': "u", 'φ': "f", 'χ': "ch", 'ψ': "ps", 'ω': "o",
	'ά': "a", 'έ': "e", 'ή': "i", 'ί': "i", 'ό': "o", 'ύ': "u", 'ώ': "o", 'ϊ': "i", 'ϋ': "u",
	'ΐ': "i", 'ΰ': "u",
}

// asciiFold rewrites s to ASCII: a letter in asciiFolds becomes its fold, any other
// non-ASCII rune is dropped.
func asciiFold(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r <= unicode.MaxASCII {
			b.WriteRune(r)
		} else {
			b.WriteString(asciiFolds[r])
		}
	}
	return b.String()
}

// slug writes a-z and 0-9 as given and each run of any other runes as one dash, never at the start.
type slug struct {
	b         strings.Builder
	afterChar bool
}

func (s *slug) add(c rune) {
	switch {
	case c >= 'a' && c <= 'z', c >= '0' && c <= '9':
		s.b.WriteRune(c)
		s.afterChar = true
	case s.afterChar:
		s.b.WriteByte('-')
		s.afterChar = false
	}
}

// slugify makes a name fit an email or a URL, as python-slugify and Rails' parameterize do. The
// shipped names keep their compounds, such as Anna Lena, and a template slugs one where it builds an
// address. A non-ASCII letter with no entry in asciiFolds becomes a dash, so a name written wholly
// in such letters slugs to the empty string: a locale whose names need such letters is to ship a
// romanized column to slug instead. Goal 4. Valid while every non-ASCII letter of a shipped first or
// last name has an entry in asciiFolds, which TestAsciiFoldsEveryShippedNameLetter checks.
func slugify(in string) string {
	var s slug
	for _, r := range in {
		switch fold := asciiFolds[r]; {
		case r <= unicode.MaxASCII:
			s.add(unicode.ToLower(r))
		case fold == "":
			s.add('-')
		default:
			for _, c := range fold {
				s.add(unicode.ToLower(c))
			}
		}
	}
	return strings.TrimSuffix(s.b.String(), "-")
}
