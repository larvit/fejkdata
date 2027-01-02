# `sl_SI`

`sl_SI`, Slovene, carries `emso`, `first-name`, `last-name`, `person`, `sex`, `sex-digit` and `title`. `sl_SI.sex` is `ženska` and `moški`, and `sl_SI.title` is `dr.`, `mag.` and `prof.`, drawn whatever the sex. `{/sl_SI.person}` renders e.g. `Silva Virtič`.

## Slovenian names

The counts are the Statistical Office of Slovenia's (SURS), of the people bearing each name on 1 January 2026, from its SiStat tables 05X1005S, 05X1010S and 05X1015S to 05X1018S. A name fewer than 5 people bear is not published. `first-name` holds 4435 female and 4252 male first names, and `last-name` 30410 family names, the same for both sexes. Each is drawn by its count.

A program showing these names credits "Source: SURS, https://pxweb.stat.si/SiStatData/pxweb/en/Data/, names on 1 January 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`sl_SI.sex` carries Slovenia's population on 1 January 2025 from Eurostat's table `demo_pjan`. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 16 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`title` weighs `dr.` three times as much as `mag.` or `prof.`, a weight of ours.

## Slovenian EMŠO

`sl_SI.emso` is a Slovenian personal number, the *enotna matična številka občana* (EMŠO): 13 digits, such as `1108961500973`. The first seven are the date of birth, the day, the month and the last three digits of the year. `50` follows, the register of numbers issued in Slovenia, then a serial of three digits, `000` to `499` for a man and `500` to `999` for a woman. The last is the check digit: each of the first twelve digits times its weight, 7, 6, 5, 4, 3, 2, 7, 6, 5, 4, 3 and 2, added up, modulo 11. A remainder of 0 gives 0, any other gives 11 less the remainder, and a remainder of 1 gives no number. The rules are those of python-stdnum's `si.emso` and the decree published in Uradni list 8/99 and 43/24.

A number drawn here may be a living person's. No issuer was found to publish a series for tests or one it never issues, so `sl_SI.emso` draws valid numbers for people born in the last hundred years, weighted by age band. The weights are Eurostat's counts of people under 18, 18 to 64 and 65 to 99 in Slovenia on 1 January 2025 (table `demo_pjan`). A `--today` that puts a drawn birth day outside 1800 to 2099 prints no number. A program showing the birth years credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 16 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`{emso(x,d)}` prints a number for the sex digit `x` reads, `1` for a man or `2` for a woman, and the day `d` reads, written `YYYYMMDD`. [Date operands](../../README.md#date-operands) says what `d` may read and when the call prints no number. `sl_SI.sex-digit` holds the digit of each sex. The template below binds the sex as `s` and the `birth` field of `sl_SI.emso`, a day written `YYYYMMDD`, as `b`, so the name and the number agree on one sex:

```json
{ "format": "{first} {last}, {number}",
  "first": "{/sl_SI.sex as s}{s.first-name}",
  "last": "{/sl_SI.last-name}",
  "number": "{/sl_SI.emso.birth as b}{emso(s.sex-digit.digit,b)}" }
```

Renders e.g. `Elbasan Sterle, 1108961500973`.
