# `el_GR`

`el_GR`, Greek as written in Greece, carries `amka`, `first-name`, `last-name`, `person`, `phone`, `phone-fixed`, `phone-mobile`, `sex`, `sex-digit` and `title`. `el_GR.sex` is `γυναίκα` and `άνδρας`, and `el_GR.title` is `Δρ.`. `{/el_GR.person}` renders e.g. `Γεωργία Ιωακειμίδου`.

## Greek names

No open table of Greek name counts was found. The Hellenic Statistical Authority's 2021 census release ranks the 20 commonest first names of each birth year, according to [a news report](https://www.aftodioikisi.gr/koinonia/elstat-ta-dimofilestera-ellinika-onomata-ta-teleytaia-80-chronia/). The ranks are shares of that year's births, so they are no table of counts. Both name tables are therefore a language model's recall of names common in Greece, in Greek letters, and the names were not checked against a register. `first-name` holds 202 female and 209 male first names, each in its full form, such as `Γεώργιος` and not `Γιώργος`. `last-name` holds 167 family names. The commoner 80 names of each list are ranked, each weighing 100000 over the square root of its rank, and the rarer ones share the weight of the 80th. These weights are estimates.

A last name has a feminine form where Greek writes one, and `last-name` holds both under the matching sex. For a woman, a name's ending changes as follows:

- `-όπουλος` becomes `-οπούλου`.
- `-ιδης` or `-αδης` becomes `-ιδου` or `-αδου`.
- Any other `-ος` becomes `-ου`.
- `-ης` becomes `-η`.
- `-ας` becomes `-α`.

An accented ending keeps its accent, so `-ίδης` becomes `-ίδου`, `-ός` becomes `-ού`, `-ής` becomes `-ή` and `-άς` becomes `-ά`. A name in the genitive, such as `Γεωργίου`, is the same for both sexes. `person` draws the last name of the first name's sex, so `Ελένη Παπαδοπούλου` and `Γεώργιος Παπαδόπουλος` can be drawn, and `Ελένη Παπαδόπουλος` never is.

`el_GR.sex` carries Greece's population on 1 January 2025 from Eurostat's table `demo_pjan`. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`title` holds `Δρ.`, which `person` writes before a name about once in twenty draws. It is the abbreviation of a doctor's title in Greek. A web search found no rule on how a title is written in Greece, so the word and its weight are ours.

## Greek AMKA

`el_GR.amka` is a Greek AMKA, the Αριθμός Μητρώου Κοινωνικής Ασφάλισης that Greece gives each person for social security: 11 digits, such as `01013099997`. The first six are the date of birth as `DDMMYY`. The next four are a serial number, whose last digit is odd for a man and even for a woman. The eleventh is the Luhn check digit over the first ten. The rules are those of python-stdnum's [`gr.amka`](https://arthurdejong.org/python-stdnum/doc/stdnum.gr.amka).

A number drawn here may be a living person's. No issuer was found to publish a series for tests or one it never issues, so `el_GR.amka` draws valid numbers for people born in the last hundred years, weighted by age band. The weights are Eurostat's counts of people under 18, 18 to 64 and 65 to 99 in Greece on 1 January 2025 (table `demo_pjan`). fejkdata draws the first three digits of the serial number evenly, from 000 to 999, and the tenth by the sex it draws. `el_GR.amka` prints no number where `--today` puts a drawn birth day outside 1800 to 2099. A fixture of some twenty thousand rows starts to repeat a number, and a `UNIQUE` column needs a category of your own. A program showing the birth years credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`{amka(x,d)}` prints a number for the sex digit `x` reads, `1` for a man or `2` for a woman, and the day `d` reads, written `YYYYMMDD`. The number holds only the two digits of the year, and python-stdnum reads them as 19YY, or as 20YY where that day doesn't exist in 19YY. So a birth in the 1800s or the 2000s prints the digits of the same day in the 1900s, and python-stdnum reads it there. `el_GR.sex-digit` holds the digit of each sex. The template below binds the sex as `s` and the `birth` field of `el_GR.amka`, a day written `YYYYMMDD`, as `b`, so the name and the number agree on one sex:

```json
{ "format": "{first} {last}, {number}",
  "first": "{/el_GR.sex as s}{s.first-name}",
  "last": "{s.last-name}",
  "number": "{/el_GR.amka.birth as b}{amka(s.sex-digit.digit,b)}" }
```

Renders e.g. `Ανθή Θεοδωρίδου, 14106223440`.

## Greek phone numbers

`el_GR.phone` is a mobile number ten times as often as a fixed one, in the national form, such as `694 123 4567` for a mobile and `2310 123456` for a fixed number. Its `national` field is that form, and its `international` field writes it with the country code, such as `+30 694 123 4567`.

Greece has no trunk prefix, so a number is dialled as it stands. A mobile number starts 690, 691, 693, 694, 695, 697, 698 or 699. A fixed number is in Athens, such as `210 123 4567`, or in one of the areas 231, 241, 251, 261, 271 and 281. The plan has many longer area codes, which fejkdata doesn't draw. These are ranges of the National Numbering Plan, [decision 26634/924/2007](https://www.eett.gr/wp-content/uploads/2021/10/FEK_768_B_2007_ESA.pdf), and of the Hellenic Telecommunications and Post Commission's [notice to the ITU](https://www.itu.int/dms_pub/itu-t/oth/02/02/T02020000550002PDFE.pdf) of 2021.

A number is valid, not real: it lies in a range of the plan, and a real subscriber may hold it. So don't call or text a drawn number.

`el_GR.phone-mobile` draws a mobile number and `el_GR.phone-fixed` a fixed one, each in the national form. A bound number reads `national` and `international`. A bound `phone-mobile` or `phone-fixed` also reads `e164`, such as `+306941234567`, and `national-number`, such as `6941234567`, as the [README](../../README.md#every-shipped-path) defines them.
