# `sk_SK`

`sk_SK`, Slovak, carries `first-name`, `last-name`, `person`, `rodne-cislo`, `sex`, `sex-digit` and `title`. `sk_SK.sex` is `žena` and `muž`, and `sk_SK.title` is `Ing.`, `Mgr.`, `Bc.`, `MUDr.`, `MVDr.`, `JUDr.`, `PhDr.` and `RNDr.`. `{/sk_SK.person}` renders e.g. `Viera Kotľárová`.

## Slovak names

The names and their counts are those of the residents of three towns. Prešov, Trenčín and Zvolen publish their first names by sex, and Prešov and Trenčín their last names by sex too. `first-name` holds 449 female and 307 male names, and `last-name` 3,432 female and 3,362 male ones. A name weighs its count over the towns. A name that fewer than 5 of their residents of one sex bear is left out, since such a name can point at a household. The counts do not cover the whole country, so a name that is common elsewhere in Slovakia may weigh less than it should, or be missing. `person` draws the last name of the first name's sex.

A program showing the first names or their counts credits "Source: Mesto Prešov, Mesto Trenčín and Mesto Zvolen", names and links the datasets [Počet občanov mesta Prešov podľa krstných mien (k aktuálnemu dátumu)](https://data.gov.sk/set/757d6495-220d-480d-9fa5-7abadee2297b), [Počet občanov podľa krstných mien](https://data.gov.sk/set/accd3a38-aa91-4791-b63c-da32ee475b41) and [MU ZV - Počet občanov podľa krstných mien](https://data.gov.sk/set/0927412d1957a8c3f4b3c387726f1d40), links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), and says the data was changed: the counts are summed over the towns, runs of spaces are made one, `’` is written `'`, and labels that are not names and names with fewer than 5 bearers are left out. One showing the last names or their counts credits "Source: Mesto Prešov and Mesto Trenčín", names and links the datasets [Počet občanov mesta Prešov podľa priezvísk (k aktuálnemu dátumu)](https://data.gov.sk/set/72f7ac3b-b6b7-4997-a519-af2d1dcc307d) and [Počet občanov podľa priezvisk](https://data.gov.sk/set/207dbb82-0a00-4aff-bcd7-0f716089b050), links the same licence, and says the same changes.

`sk_SK.sex` carries Slovakia's population on 1 January 2025 from Eurostat's table `demo_pjan`. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 16 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`title` holds eight of the titles that Slovak Wikipedia's page [Akademický titul](https://sk.wikipedia.org/wiki/Akademický_titul) lists as written before a name. `Ing.` and `Mgr.` weigh 6 each, `Bc.` 4, `MUDr.` 2 and the other four 1. The page gives more, and the weights are ours. `person` writes one before about one name in 21.

## Slovak rodné číslo

`sk_SK.rodne-cislo` is a Slovak rodné číslo, the birth number that Slovakia gives each person, written as Czechia writes it: ten digits for a birth from 1954, such as `041213/1676`, and nine for an earlier one, with a slash after the sixth. The first six digits are the date of birth as `YYMMDD`, with 50 added to a woman's month. Three digits of serial number follow. A number of 1954 or later ends in a check digit, the first nine digits modulo 11. A number before 1954 has none. The rules are those of python-stdnum's [`sk.rc`](https://arthurdejong.org/python-stdnum/doc/stdnum.sk.rc), which are those of its `cz.rc`.

A number drawn here may be a living person's. No issuer was found to publish a series for tests or one it never issues, so `sk_SK.rodne-cislo` draws valid numbers for people born in the last hundred years, weighted by age band. The weights are Eurostat's counts of people under 18, 18 to 64 and 65 to 99 in Slovakia on 1 January 2025 (table `demo_pjan`). fejkdata draws the serial number evenly, from 000 to 999, and leaves out each one that would make the remainder 10, which python-stdnum writes as 0 and some checkers refuse, so every number of 1954 or later is divisible by 11. A number's length and two-digit year name a century only for a birth from 1880 to 2053. A template fails to load where the day it reads is fixed, or drawn by a `date` call with fixed bounds, outside those years. Where `--today` puts a day that `born` or a `date` call counted from today draws outside them, `sk_SK.rodne-cislo` prints no number. A program showing the weights credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 16 December 2026", says the single years of age were summed into three bands, and says Eurostat is not responsible for that change.

`{rodnecislo(x,d)}` prints a number for the sex digit `x` reads, `1` for a man or `2` for a woman, and the day `d` reads, written `YYYYMMDD`. `sk_SK.sex-digit` holds the digit of each sex. The template below binds the sex as `s` and the `birth` field of `sk_SK.rodne-cislo`, a day written `YYYYMMDD`, as `b`, so the name and the number agree on one sex:

```json
{ "format": "{first} {last}, {number}",
  "first": "{/sk_SK.sex as s}{s.first-name}",
  "last": "{s.last-name}",
  "number": "{/sk_SK.rodne-cislo.birth as b}{rodnecislo(s.sex-digit.digit,b)}" }
```

Renders e.g. `Jozef Sivulič, 610811/1944`.
