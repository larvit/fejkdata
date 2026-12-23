package fejkdata

import (
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

func TestTransforms(t *testing.T) {
	f := emptyGenerator(1)
	for src, want := range map[string]string{
		`{"format":"{uppercase(x)}|{lowercase(x)}|{ascii(x)}","x":"Åsa Ödegård-Nuñez"}`: "ÅSA ÖDEGÅRD-NUÑEZ|åsa ödegård-nuñez|Asa Odegard-Nunez",
		`{"format":"{lowercase(ascii(x))}","x":"Åsa"}`:                                  "asa",
		`{"format":"{ascii(x)}","x":"Ærø ß 日本"}`:                                        "AEro ss ",
		// The letters beyond Latin-1 in ruby-i18n's default transliteration table, less ŉ.
		`{"format":"{ascii(x)}","x":"ẞĀāĂăĄąĆćĈĉĊċČčĎďĐđĒēĔĕĖėĘęĚěĜĝĞğĠġĢģĤĥĦħĨĩĪīĬĭĮįİıĲĳĴĵĶķĸĹĺĻļĽľĿŀŁłŃńŅņŇňŊŋŌōŎŏŐőŔŕŖŗŘřŚśŜŝŞşŠšŢţŤťŦŧŨũŪūŬŭŮůŰűŲųŴŵŶŷŸŹźŻżŽžǪǫǬǭ"}`: "SSAaAaAaCcCcCcCcDdDdEeEeEeEeEeGgGgGgGgHhHhIiIiIiIiIiIJijJjKkkLlLlLlLlLlNnNnNnNGngOoOoOoRrRrRrSsSsSsSsTtTtTtUuUuUuUuUuUuWwYyYZzZzZzOoOo",
		// Vietnamese: Ơ, Ư and U+1EA0 to U+1EF9, which ruby-i18n's table lacks.
		`{"format":"{ascii(x)}","x":"Nguyễn Đặng"}`: "Nguyen Dang",
		`{"format":"{ascii(x)}","x":"ƠơƯưẠạẢảẤấẦầẨẩẪẫẬậẮắẰằẲẳẴẵẶặẸẹẺẻẼẽẾếỀềỂểỄễỆệỈỉỊịỌọỎỏỐốỒồỔổỖỗỘộỚớỜờỞởỠỡỢợỤụỦủỨứỪừỬửỮữỰựỲỳỴỵỶỷỸỹ"}`: "OoUuAaAaAaAaAaAaAaAaAaAaAaAaEeEeEeEeEeEeEeEeIiIiOoOoOoOoOoOoOoOoOoOoOoOoUuUuUuUuUuUuUuYyYyYyYy",
		// Polish name lists also hold Romanian and other letters, which fold to their Unicode base letter.
		`{"format":"{ascii(x)}","x":"ǍǎǦǧȘșȚț"}`: "AaGgSsTt",
		// Bulgarian: the letters of its alphabet, as the Streamlined System of the 2009 Law on Transliteration writes them.
		`{"format":"{ascii(x)}","x":"абвгдежзийклмнопрстуфхцчшщъьюя"}`:        "abvgdezhziyklmnoprstufhtschshshtayyuya",
		`{"format":"{ascii(x)}","x":"АБВГДЕЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЬЮЯ"}`:        "ABVGDEZhZIYKLMNOPRSTUFHTsChShShtAYYuYa",
		`{"format":"{ascii(x)}","x":"Желязков Христо Цонев Щилиянов Йордан"}`: "Zhelyazkov Hristo Tsonev Shtiliyanov Yordan",
		// Greek: each letter of the alphabet and each accented vowel, one letter at a time, as ELOT 743 writes it but for υ, which is always u.
		`{"format":"{ascii(x)}","x":"αβγδεζηθικλμνξοπρστυφχψως"}`:         "avgdezithiklmnxoprstufchpsos",
		`{"format":"{ascii(x)}","x":"ΑΒΓΔΕΖΗΘΙΚΛΜΝΞΟΠΡΣΤΥΦΧΨΩ"}`:          "AVGDEZIThIKLMNXOPRSTUFChPsO",
		`{"format":"{ascii(x)}","x":"άέήίόύώϊϋΐΰ ΆΈΉΊΌΎΏΪΫ"}`:             "aeiiouoiuiu AEIIOUOIU",
		`{"format":"{ascii(x)}","x":"Παπαδόπουλος Γεωργίου Χαραλάμπους"}`: "Papadopoulos Georgiou Charalampous",
	} {
		t.Run(src, func(t *testing.T) {
			if got := mustRender(t, f, src); got != want {
				t.Errorf("render(%s) = %q, want %q", src, got, want)
			}
		})
	}
}

func TestSlugify(t *testing.T) {
	f := emptyGenerator(1)
	for name, want := range map[string]string{
		"Anna Lena":    "anna-lena",
		"Åsa Öberg":    "asa-oberg",
		"O'Brien":      "o-brien",
		"Jean–Luc":     "jean-luc",
		"von Walden":   "von-walden",
		"Ærø ß":        "aero-ss",
		"Ørsted":       "orsted",
		"Wałęsa":       "walesa",
		"  --Bo--  ":   "bo",
		"Bo1 2":        "bo1-2",
		"R0 9":         "r0-9",
		"日本":           "",
		"Anna日本Lena":   "anna-lena",
		"a\u007fb":     "a-b",
		"ŉ":            "",
		"Nguyễn":       "nguyen",
		"Đặng":         "dang",
		"Желязков":     "zhelyazkov",
		"Щилиянов":     "shtiliyanov",
		"Παπαδόπουλος": "papadopoulos",
		"Χριστοδούλου": "christodoulou",
	} {
		t.Run(name, func(t *testing.T) {
			src := `{"format":"{slugify(x)}","x":"` + name + `"}`
			if got := mustRender(t, f, src); got != want {
				t.Errorf("slugify(%q) = %q, want %q", name, got, want)
			}
		})
	}
}

func TestTransformReadsTheNamedDraw(t *testing.T) {
	f := emptyGenerator(2)
	src := `{"format":"{p as q}{q.first}={lowercase(q.first)}","p":[{"format":"{first}","first":"Anna"},{"format":"{first}","first":"Bo"}]}`
	fejktest.EachDraw(50, func() string { return mustRender(t, f, src) }, func(got string) {
		if got != "Anna=anna" && got != "Bo=bo" {
			t.Fatalf("render = %q, want the transform over the same draw", got)
		}
	})
}

func TestTransformOverAReference(t *testing.T) {
	dir := writeData(t, map[string]string{
		"person": `[{"format":"{first} {last}","first":"Åsa","last":"Öberg"},{"format":"{first} {last}","first":"Bo","last":"Ek","born":"1990"}]`,
		"email":  `"{/person as p}{p.first} {p.last} <{lowercase(ascii(p.first))}.{lowercase(ascii(p.last))}@example.com>"`,
	})
	f := newGenerator(t, dir, WithSeed(5))
	fejktest.EachDraw(50, func() string { return fejktest.Fake(t, f, "email") }, func(got string) {
		if got != "Åsa Öberg <asa.oberg@example.com>" && got != "Bo Ek <bo.ek@example.com>" {
			t.Fatalf("email = %q, want a record from one draw", got)
		}
	})
}

func TestTransformArgs(t *testing.T) {
	f := newGenerator(t, writeData(t, map[string]string{"x": `"v"`}))
	for _, bad := range []string{
		`{"format":"{lowercase()}","x":"v"}`,
		`{"format":"{lowercase(nope)}","x":"v"}`,
		`{"format":"{ascii(x,y)}","x":"v","y":"w"}`,
		`{"format":"{slugify()}","x":"v"}`,
		`{"format":"{slugify(x,y)}","x":"v","y":"w"}`,
		`{"format":"{lowercase(hex(2))}","x":"v"}`,
	} {
		t.Run(bad, func(t *testing.T) {
			if _, _, err := f.NewTemplate(bad); err == nil {
				t.Errorf("NewTemplate(%s) = nil error, want it rejected", bad)
			}
		})
	}
}

func TestAsciiKeepsDEL(t *testing.T) {
	if got := mustRender(t, emptyGenerator(1), `{"format":"{ascii(x)}","x":"a\u007fb"}`); got != "a\u007fb" {
		t.Errorf("ascii over DEL = %q, want it kept: DEL is ASCII", got)
	}
}
