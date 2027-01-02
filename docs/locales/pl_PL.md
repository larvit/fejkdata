# `pl_PL`

`pl_PL`, Polish, carries `first-name`, `last-name`, `person`, `pesel`, `sex`, `sex-digit` and `title`. `pl_PL.sex` is `kobieta` and `mężczyzna`. `{/pl_PL.person}` renders e.g. `Roman Tutka`.

## Polish names

The names and their counts are the PESEL register's on 20 January 2026, of the living, from dane.gov.pl's datasets [Lista imion występujących w rejestrze PESEL](https://dane.gov.pl/pl/dataset/1667) and [Nazwiska występujące w rejestrze PESEL](https://dane.gov.pl/pl/dataset/1681), both CC0 1.0. The register holds foreigners with a PESEL number too, so a name such as `Tetiana` is drawn. `first-name` holds 12,272 female and 18,663 male first names, each borne by at least 5 people; second names are left out. `last-name` holds 30,108 female and 29,658 male rows, each a last name at least 100 people of that sex bear, so a woman mostly draws the feminine form, such as `Kowalska`. The register writes names in capitals, so each part of a name takes a capital here, and so does a particle such as `van`.

`pl_PL.sex` carries Poland's population on 1 January 2025 from Eurostat's table `demo_pjan`, which Eurostat marks estimated and provisional. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 16 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`title` holds `mgr`, `mgr inż.`, `inż.`, `lic.`, `dr` and `prof.`, the academic titles written before a name, and `person` writes one before about one name in 21. The titles have no source, and their weights are estimates.

## Polish PESEL

`pl_PL.pesel` is a PESEL, the number of Poland's population register: 11 digits, such as `95090409750`. The first six are the date of birth as `YYMMDD`, with 80 added to the month for the 1800s and 20 for the 2000s. The next four are a serial whose last digit is even for a woman and odd for a man. The eleventh is the check digit: the first ten digits times their weights, 1, 3, 7, 9, 1, 3, 7, 9, 1 and 3, added up, and then ten less that sum's last digit, with 10 written as 0. The rules are those of gov.pl's page [Czym jest numer PESEL](https://www.gov.pl/web/gov/czym-jest-numer-pesel) and python-stdnum's `pl.pesel`, which agree.

A number drawn here may be a living person's. No issuer was found to publish a series for tests or one it never issues, so `pl_PL.pesel` draws valid numbers for people born in the last hundred years, weighted by age band, and the tenth digit says the sex of the `pl_PL.sex` row that `{pesel(x,d)}` reads, as the template below shows. The weights are Eurostat's counts of people under 18, 18 to 64 and 65 to 99 in Poland on 1 January 2025 (table `demo_pjan`), marked estimated and provisional too. The first three digits of the serial are drawn evenly, from 000 to 999. A `--today` that puts a drawn birth day outside 1800 to 2099 prints no number. About four in ten runs of twenty thousand rows repeat a number, and a `UNIQUE` column needs a category of your own. A program showing the birth years credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 16 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`{pesel(x,d)}` prints a number for the sex digit `x` reads, `1` for a man or `2` for a woman, and the day `d` reads, written `YYYYMMDD`. [Date operands](../../README.md#date-operands) says what `d` may read and when the call prints no number. `pl_PL.sex-digit` holds the digit of each sex. The template below binds the sex as `s` and the `birth` field of `pl_PL.pesel`, a day written `YYYYMMDD`, as `b`, so the name and the number agree on one sex:

```json
{ "format": "{first} {last}, {number}",
  "first": "{/pl_PL.sex as s}{s.first-name}",
  "last": "{s.last-name}",
  "number": "{/pl_PL.pesel.birth as b}{pesel(s.sex-digit.digit,b)}" }
```

Renders e.g. `Hubert Stasiak, 61081119458`.
