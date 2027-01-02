# `ro_RO`

`ro_RO`, Romanian, carries `cnp`, `first-name`, `last-name`, `person`, `sex`, `sex-digit` and `title`. `ro_RO.sex` is `femeie` and `bărbat`, and `ro_RO.title` is `Dr.`, `Prof.` and `Ing.`, drawn whatever the sex. `{/ro_RO.person}` renders e.g. `Sabina Stoica`.

## Romanian names

No open file of Romanian name counts was found that can be downloaded whole, so both name tables are a language model's recall of names common in Romania: `first-name` holds 264 female and 290 male first names, and `last-name` 318 family names, the same for both sexes. The commoner names of each list are ranked, each weighing 100000 over the square root of its rank, and the rarer ones share the weight of the last rank. These weights are estimates.

`ro_RO.sex` carries Romania's population on 1 January 2025 from Eurostat's table `demo_pjan`. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 16 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`title` weighs `Dr.` three times as much as `Prof.` or `Ing.`, a weight of ours.

## Romanian CNP

`ro_RO.cnp` is a Romanian personal number, the *cod numeric personal* (CNP): 13 digits, such as `1610811105351`. The first is the sex and century of birth, `1` for a man and `2` for a woman born in the 1900s, `3` and `4` in the 1800s, and `5` and `6` in the 2000s. The next six are the date of birth as `YYMMDD`. Two digits of county and three of serial follow. The last is the check digit: each of the first twelve digits times its weight, 2, 7, 9, 1, 4, 6, 3, 5, 8, 2, 7 and 9, added up, modulo 11, with 10 written as 1. The rules are those of python-stdnum's `ro.cnp` and the Wikipedia article ["National identification number"](https://en.wikipedia.org/wiki/National_identification_number).

A number drawn here may be a living person's. No issuer was found to publish a series for tests or one it never issues, so `ro_RO.cnp` draws valid numbers for people born in the last hundred years, weighted by age band. The weights are Eurostat's counts of people under 18, 18 to 64 and 65 to 99 in Romania on 1 January 2025 (table `demo_pjan`). The county is drawn evenly from 01 to 46, 51 and 52, and the serial from 001 to 999. A report from 2024 says newer numbers carry county 70, which `ro_RO.cnp` never draws. A `--today` that puts a drawn birth day outside 1800 to 2099 prints no number. A program showing the birth years credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 16 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`{cnp(x,d)}` prints a number for the sex digit `x` reads, `1` for a man or `2` for a woman, and the day `d` reads, written `YYYYMMDD`. [Date operands](../../README.md#date-operands) says what `d` may read and when the call prints no number. `ro_RO.sex-digit` holds the digit of each sex. The template below binds the sex as `s` and the `birth` field of `ro_RO.cnp`, a day written `YYYYMMDD`, as `b`, so the name and the number agree on one sex:

```json
{ "format": "{first} {last}, {number}",
  "first": "{/ro_RO.sex as s}{s.first-name}",
  "last": "{/ro_RO.last-name}",
  "number": "{/ro_RO.cnp.birth as b}{cnp(s.sex-digit.digit,b)}" }
```

Renders e.g. `Emanoil Radu, 1610811105351`.
