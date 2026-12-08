package fejkdata

import (
	"strings"
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

// invalidRows is every row of an invalid table over many draws: its value, the column naming what
// the value is, and the rule it breaks.
func invalidRows(t *testing.T, f *Generator, path, column string) map[string][2]string {
	t.Helper()
	rows := map[string][2]string{}
	for range 600 {
		got := fejktest.FakeTemplate(t, f, `"{/`+path+` as r}{r}\t{r.`+column+`}\t{r.breaks}"`)
		parts := strings.Split(got, "\t")
		if len(parts) != 3 || parts[2] == "" {
			t.Fatalf("%s drew %q, want a value, its %s and the rule it breaks", path, got, column)
		}
		rows[parts[0]] = [2]string{parts[1], parts[2]}
	}
	return rows
}

func TestMiscInvalidIBANBreaksTheCheckOrTheLengthOfEachTestIBAN(t *testing.T) {
	testIBANs := map[string]string{
		"BE": "BE62510007547061", "DE": "DE89370400440532013000", "DK": "DK5000400440116243",
		"ES": "ES0700120345030000067890", "FI": "FI2112345600000785", "NO": "NO9386011117947",
		"SE": "SE3550000000054910000003",
	}
	rows := invalidRows(t, shippedGenerator(t), "misc.invalid-iban", "country")
	if len(rows) != 2*len(testIBANs) {
		t.Errorf("misc.invalid-iban drew %d IBANs, want a bad check and a wrong length for each of %d countries", len(rows), len(testIBANs))
	}
	badCheck, wrongLength := map[string]bool{}, map[string]bool{}
	for iban, row := range rows {
		country := row[0]
		if !strings.HasPrefix(iban, country) {
			t.Errorf("misc.invalid-iban drew %s under country %s", iban, country)
		}
		switch {
		case len(iban) == len(testIBANs[country]) && !ibanValid(iban):
			badCheck[country] = true
		case len(iban) != len(testIBANs[country]) && ibanValid(iban):
			wrongLength[country] = true
		default:
			t.Errorf("misc.invalid-iban drew %s, which breaks both or neither of the mod-97 check and %s's length of %d", iban, country, len(testIBANs[country]))
		}
	}
	for country := range testIBANs {
		if !badCheck[country] || !wrongLength[country] {
			t.Errorf("misc.invalid-iban drew a bad check for %s: %v, and a wrong length: %v; want both", country, badCheck[country], wrongLength[country])
		}
	}
}

func TestMiscInvalidCreditcardBreaksTheLuhnCheckOrTheLengthOfEachTestCard(t *testing.T) {
	testCards := map[string]string{
		"amex": "378282246310005", "diners": "3056930009020004", "discover": "6011111111111117",
		"jcb": "3566002020360505", "mastercard": "5555555555554444", "unionpay": "6200000000000005",
		"visa": "4242424242424242",
	}
	rows := invalidRows(t, shippedGenerator(t), "misc.invalid-creditcard", "brand")
	if len(rows) != 2*len(testCards) {
		t.Errorf("misc.invalid-creditcard drew %d numbers, want a bad check and a wrong length for each of %d brands", len(rows), len(testCards))
	}
	badCheck, tooLong := map[string]bool{}, map[string]bool{}
	for number, row := range rows {
		brand := row[0]
		if !strings.HasPrefix(number, testCards[brand][:4]) {
			t.Errorf("misc.invalid-creditcard drew %s under brand %s, whose test card opens %s", number, brand, testCards[brand][:4])
		}
		switch {
		case len(number) == len(testCards[brand]) && !fejktest.LuhnValid(number):
			badCheck[brand] = true
		case len(number) == 20 && fejktest.LuhnValid(number):
			tooLong[brand] = true
		default:
			t.Errorf("misc.invalid-creditcard drew %s, want either the length of %s's test card and a bad Luhn check, or 20 digits and a good one", number, brand)
		}
	}
	for brand := range testCards {
		if !badCheck[brand] || !tooLong[brand] {
			t.Errorf("misc.invalid-creditcard drew a bad check for %s: %v, and 20 digits: %v; want both", brand, badCheck[brand], tooLong[brand])
		}
	}
}

func validHenkilotunnus(s string) bool {
	if len(s) != 11 {
		return false
	}
	n := 0
	for _, c := range s[:6] + s[7:10] {
		if c < '0' || c > '9' {
			return false
		}
		n = n*10 + int(c-'0')
	}
	return s[10] == "0123456789ABCDEFHJKLMNPRSTUVWXY"[n%31]
}

func TestMiscInvalidIDBreaksTheCheckOrTheLengthOfAShippedID(t *testing.T) {
	checks := map[string]func(string) bool{
		"sv_SE.personnummer":  func(s string) bool { return len(s) == 11 && fejktest.LuhnValid(s[:6]+s[7:]) },
		"nb_NO.fodselsnummer": fejktest.ValidFnr,
		"fi_FI.henkilotunnus": validHenkilotunnus,
		"fr_FR.nir":           fejktest.ValidNir,
	}
	f := shippedGenerator(t)
	rows := invalidRows(t, f, "misc.invalid-id", "path")
	if len(rows) != 2*len(checks) {
		t.Errorf("misc.invalid-id drew %d ids, want a bad check and a wrong length for each of %d paths", len(rows), len(checks))
	}
	badCheck, wrongLength := map[string]bool{}, map[string]bool{}
	for id, row := range rows {
		path := row[0]
		check, ok := checks[path]
		if !ok {
			t.Errorf("misc.invalid-id drew %s under %s, a path this test has no check for", id, path)
			continue
		}
		valid := fejktest.FakeTemplate(t, f, `"{/`+path+`}"`)
		if !check(valid) {
			t.Fatalf("%s drew %s, which this test's check refuses", path, valid)
		}
		if check(id) {
			t.Errorf("misc.invalid-id drew %s under %s, which passes its check", id, path)
		}
		if len(id) == len(valid) {
			badCheck[path] = true
		} else {
			wrongLength[path] = true
		}
	}
	for path := range checks {
		if !badCheck[path] || !wrongLength[path] {
			t.Errorf("misc.invalid-id drew a bad check for %s: %v, and a wrong length: %v; want both", path, badCheck[path], wrongLength[path])
		}
	}
}

func TestOnlyAPathNamedInvalidDrawsAnInvalidRow(t *testing.T) {
	f := shippedGenerator(t)
	invalid := map[string]bool{}
	for _, table := range []string{"misc.invalid-iban", "misc.invalid-creditcard", "misc.invalid-id"} {
		for range 300 {
			invalid[fejktest.FakeTemplate(t, f, `"{/`+table+`}"`)] = true
		}
	}
	for _, path := range []string{"misc.iban-test", "misc.creditcard-test", "misc.creditcard", "sv_SE.personnummer", "nb_NO.fodselsnummer", "fi_FI.henkilotunnus", "fr_FR.nir"} {
		for range 300 {
			if got := fejktest.FakeTemplate(t, f, `"{/`+path+`}"`); invalid[got] {
				t.Fatalf("%s drew %s, a row of an invalid table", path, got)
			}
		}
	}
}
