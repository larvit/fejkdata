package fejkdata

import (
	"strconv"
	"strings"
	"testing"

	"github.com/larvit/fejkdata/internal/fejktest"
)

// invalidRows is every row of an invalid table over many draws: its value, then the columns asked for.
func invalidRows(t *testing.T, f *Generator, path string, columns ...string) map[string][]string {
	t.Helper()
	template := "{/" + path + " as r}{r}"
	for _, c := range columns {
		template += `\t{r.` + c + "}"
	}
	rows := map[string][]string{}
	for range 600 {
		parts := strings.Split(fejktest.FakeTemplate(t, f, `"`+template+`"`), "\t")
		if len(parts) != len(columns)+1 || parts[len(parts)-1] == "" {
			t.Fatalf("%s drew %q, want a value and its %v", path, parts, columns)
		}
		rows[parts[0]] = parts[1:]
	}
	return rows
}

func namesCheck(breaks string) bool {
	return strings.Contains(breaks, "check") || strings.Contains(breaks, "key")
}

func TestMiscIBANInvalidBreaksTheCheckOrTheLengthOfEachTestIBAN(t *testing.T) {
	testIBANs := map[string]string{
		"BE": "BE62510007547061", "DE": "DE89370400440532013000", "DK": "DK5000400440116243",
		"ES": "ES0700120345030000067890", "FI": "FI2112345600000785", "NO": "NO9386011117947",
		"SE": "SE3550000000054910000003",
	}
	rows := invalidRows(t, shippedGenerator(t), "misc.iban-invalid", "country", "breaks")
	if len(rows) != 2*len(testIBANs) {
		t.Errorf("misc.iban-invalid drew %d IBANs, want a bad check and a wrong length for each of %d countries", len(rows), len(testIBANs))
	}
	badCheck, wrongLength := map[string]bool{}, map[string]bool{}
	for iban, row := range rows {
		country, breaks := row[0], row[1]
		want := testIBANs[country]
		if !strings.HasPrefix(iban, country) {
			t.Errorf("misc.iban-invalid drew %s under country %s", iban, country)
		}
		switch {
		case len(iban) == len(want) && !ibanValid(iban) && namesCheck(breaks):
			badCheck[country] = true
		case len(iban) != len(want) && ibanValid(iban) && strings.Contains(breaks, " "+country+" ") && strings.Contains(breaks, strconv.Itoa(len(want))):
			wrongLength[country] = true
		default:
			t.Errorf("misc.iban-invalid drew %s, breaking %q, want a bad mod-97 check with a breaks column naming the check, or a length other than %s's %d and a good check with a breaks column naming that length", iban, breaks, country, len(want))
		}
	}
	for country := range testIBANs {
		if !badCheck[country] || !wrongLength[country] {
			t.Errorf("misc.iban-invalid drew a bad check for %s: %v, and a wrong length: %v; want both", country, badCheck[country], wrongLength[country])
		}
	}
}

func TestMiscCreditcardInvalidBreaksTheLuhnCheckOrTheLengthOfEachTestCard(t *testing.T) {
	testCards := map[string]string{
		"amex": "378282246310005", "diners": "3056930009020004", "discover": "6011111111111117",
		"jcb": "3566002020360505", "mastercard": "5555555555554444", "unionpay": "6200000000000005",
		"visa": "4242424242424242",
	}
	rows := invalidRows(t, shippedGenerator(t), "misc.creditcard-invalid", "brand", "breaks")
	if len(rows) != 2*len(testCards) {
		t.Errorf("misc.creditcard-invalid drew %d numbers, want a bad check and a wrong length for each of %d brands", len(rows), len(testCards))
	}
	badCheck, tooLong := map[string]bool{}, map[string]bool{}
	for number, row := range rows {
		brand, breaks := row[0], row[1]
		if !strings.HasPrefix(number, testCards[brand][:4]) {
			t.Errorf("misc.creditcard-invalid drew %s under brand %s, whose test card opens %s", number, brand, testCards[brand][:4])
		}
		switch {
		case len(number) == len(testCards[brand]) && !fejktest.LuhnValid(number) && namesCheck(breaks):
			badCheck[brand] = true
		case len(number) == 20 && fejktest.LuhnValid(number) && strings.Contains(breaks, "19 digits"):
			tooLong[brand] = true
		default:
			t.Errorf("misc.creditcard-invalid drew %s, breaking %q, want the length of %s's test card and a bad Luhn check with a breaks column naming the check, or 20 digits and a good check with a breaks column naming 19 digits", number, breaks, brand)
		}
	}
	for brand := range testCards {
		if !badCheck[brand] || !tooLong[brand] {
			t.Errorf("misc.creditcard-invalid drew a bad check for %s: %v, and 20 digits: %v; want both", brand, badCheck[brand], tooLong[brand])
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

func digitCount(s string) int {
	n := 0
	for _, c := range s {
		if c >= '0' && c <= '9' {
			n++
		}
	}
	return n
}

func TestAnIDsInvalidPathBreaksItsCheckOrItsLength(t *testing.T) {
	checks := map[string]func(string) bool{
		"sv_SE.personnummer":  func(s string) bool { return len(s) == 11 && fejktest.LuhnValid(s[:6]+s[7:]) },
		"nb_NO.fodselsnummer": fejktest.ValidFnr,
		"fi_FI.henkilotunnus": validHenkilotunnus,
		"fr_FR.nir":           fejktest.ValidNir,
	}
	f := shippedGenerator(t)
	for path, check := range checks {
		valid := fejktest.FakeTemplate(t, f, `"{/`+path+`}"`)
		if !check(valid) {
			t.Fatalf("%s drew %s, which this test's check refuses", path, valid)
		}
		length := []string{strconv.Itoa(len(valid)), strconv.Itoa(digitCount(valid))}
		rows := invalidRows(t, f, path+"-invalid", "breaks")
		if len(rows) != 2 {
			t.Errorf("%s-invalid drew %d ids, want a bad check and a wrong length", path, len(rows))
		}
		badCheck, wrongLength := false, false
		for id, row := range rows {
			breaks := row[0]
			switch {
			case check(id):
				t.Errorf("%s-invalid drew %s, which passes its check", path, id)
			case len(id) == len(valid) && namesCheck(breaks):
				badCheck = true
			case len(id) != len(valid) && !namesCheck(breaks) && (strings.Contains(breaks, length[0]) || strings.Contains(breaks, length[1])):
				wrongLength = true
			default:
				t.Errorf("%s-invalid drew %s, breaking %q, want the length of %s and a bad check with a breaks column naming the check, or another length with a breaks column naming %s", path, id, breaks, valid, length)
			}
		}
		if !badCheck || !wrongLength {
			t.Errorf("%s-invalid drew a bad check: %v, and a wrong length: %v; want both", path, badCheck, wrongLength)
		}
	}
}
