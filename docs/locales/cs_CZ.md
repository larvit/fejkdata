# `cs_CZ`

`cs_CZ`, Czech, carries `first-name`, `last-name`, `person`, `phone`, `phone-fixed`, `phone-mobile`, `rodne-cislo`, `sex`, `sex-digit` and `title`. `cs_CZ.sex` is `žena` and `muž`, and `cs_CZ.title` is `Ing.`, `Mgr.`, `Bc.`, `MUDr.`, `MVDr.`, `JUDr.`, `PhDr.` and `RNDr.`. `{/cs_CZ.person}` renders e.g. `Michaela Kratochvílová`.

## Czech names

No open table of Czech name counts was found. The Ministry of the Interior's 2017 counts of its population register state no licence, and the Czech Statistical Office has no table of names. So both name tables are a language model's recall of names common in Czechia, in Czech letters and not checked against a register: `first-name` holds 202 female and 209 male first names, and `last-name` 178 family names. The commoner 80 names of each list are ranked, each weighing 100000 over the square root of its rank, and the rarer ones share the weight of the 80th. These weights are estimates.

A last name has a feminine form, and `last-name` holds both under the matching sex. A name that ends in `-ý` ends in `-á` for a woman, one that ends in `-ek` in `-ková`, and one that ends in `-a` in `-ová` in place of the `-a`. A name that ends in `-í`, such as `Krejčí`, is the same for both sexes, and any other name ending in a consonant takes `-ová`. `Vaněk` and `Staněk` are `Vaňková` and `Staňková`, and `Němec` is `Němcová`. `person` draws the last name of the first name's sex, so `Jana Nováková` and `Jan Novák` can be drawn, and `Jana Novák` never is.

`cs_CZ.sex` carries Czechia's population on 1 January 2025 from Eurostat's table `demo_pjan`. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`title` holds eight of the abbreviations that §45 and §46 of the [Act on Higher Education Institutions](https://www.zakonyprolidi.cz/cs/1998-111) (No. 111/1998 Coll.) say are written before the name of a bachelor, a master and a doctor: `Ing.`, `Mgr.`, `Bc.`, `MUDr.`, `MVDr.`, `JUDr.`, `PhDr.` and `RNDr.`, weighing 6, 6, 4, 2, 1, 1, 1 and 1. The Act gives more, and the weights are ours. `person` writes one before a name about once in twenty draws.

## Czech rodné číslo

`cs_CZ.rodne-cislo` is a Czech rodné číslo, the birth number that Czechia gives each person: ten digits for a birth from 1954, such as `710319/2745`, and nine for an earlier one, with a slash after the sixth. The first six digits are the date of birth as `YYMMDD`, with 50 added to a woman's month. Three digits of serial number follow. A number of 1954 or later ends in a check digit, the first nine digits modulo 11. A number before 1954 has none. The rules are those of python-stdnum's [`cz.rc`](https://arthurdejong.org/python-stdnum/doc/stdnum.cz.rc).

A number drawn here may be a living person's. No issuer was found to publish a series for tests or one it never issues, so `cs_CZ.rodne-cislo` draws valid numbers for people born in the last hundred years, weighted by age band. The weights are Eurostat's counts of people under 18, 18 to 64 and 65 to 99 in Czechia on 1 January 2025 (table `demo_pjan`). fejkdata draws the serial number evenly, from 000 to 999, and leaves out each one that would make the remainder 10, which python-stdnum writes as 0 and some checkers refuse, so every number of 1954 or later is divisible by 11. A number's length and two-digit year name a century only for a birth from 1880 to 2053. A template fails to load where the day it reads is fixed, or drawn by a `date` call with fixed bounds, outside those years. Where `--today` puts a day that `born` or a `date` call counted from today draws outside them, `cs_CZ.rodne-cislo` prints no number. The weights' credit reads "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`{rodnecislo(x,d)}` prints a number for the sex digit `x` reads, `1` for a man or `2` for a woman, and the day `d` reads, written `YYYYMMDD`. `cs_CZ.sex-digit` holds the digit of each sex. The template below binds the sex as `s` and the `birth` field of `cs_CZ.rodne-cislo`, a day written `YYYYMMDD`, as `b`, so the name and the number agree on one sex:

```json
{ "format": "{first} {last}, {number}",
  "first": "{/cs_CZ.sex as s}{s.first-name}",
  "last": "{s.last-name}",
  "number": "{/cs_CZ.rodne-cislo.birth as b}{rodnecislo(s.sex-digit.digit,b)}" }
```

Renders e.g. `Denisa Jirásková, 626014/4055`.

## Czech phone numbers

`cs_CZ.phone` is a mobile number ten times as often as a fixed one, in the national form, such as `601 123 456` for a mobile and `212 345 678` for a fixed number. Its `national` field is that form, and its `international` field writes it with the country code, such as `+420 601 123 456`.

Czechia has no trunk prefix, so a number is dialled as it stands. A mobile number starts 601 to 608, 702 to 705, 72, 73, 77 or 79. A fixed number starts 2, for Prague, or with one of the area codes 31 to 59 of the regions. These are the ranges of decree 117/2007 Sb. on numbering plans, [in the version of 1 January 2024](https://www.zakonyprolidi.cz/cs/2007-117).

A number is valid, not real: it lies in a range of the plan, and a real subscriber may hold it. So don't call or text a drawn number.

`cs_CZ.phone-mobile` draws a mobile number and `cs_CZ.phone-fixed` a fixed one, each in the national form. A bound number reads `national` and `international`. A bound `phone-mobile` or `phone-fixed` also reads `e164`, such as `+420601123456`, and `national-number`, such as `601123456`, as the [README](../../README.md#every-shipped-path) defines them.
