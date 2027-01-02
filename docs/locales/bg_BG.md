# `bg_BG`

`bg_BG`, Bulgarian, carries `egn`, `first-name`, `last-name`, `person`, `phone`, `phone-fixed`, `phone-mobile`, `sex`, `sex-digit` and `title`. `bg_BG.sex` is `жена` and `мъж`, and `bg_BG.title` is `д-р`, `проф.` and `доц.`, drawn whatever the sex. `{/bg_BG.person}` renders e.g. `Георги Иванов`.

## Bulgarian names

The only Bulgarian name counts found are the reports of the National Statistical Institute, which list the commonest names in PDF files under a licence that forbids derivative works. So both name tables are a language model's recall of names common in Bulgaria, in Cyrillic: `first-name` holds 218 female and 205 male first names, and `last-name` 195 family names, each under both sexes. The commoner 80 names of each list are ranked, each weighing 100000 over the square root of its rank, and the rarer ones share the weight of the 80th. These weights are estimates.

A Bulgarian family name has a form for each sex. A name ending in `ов` or `ев` takes an `а` for a woman, and one ending in `ски` ends in `ска`. `last-name` links to `sex`, so a woman bears `Иванова` where a man bears `Иванов`, and `person` draws a last name of its first name's sex.

`bg_BG.sex` carries Bulgaria's population on 1 January 2025 from Eurostat's table `demo_pjan`. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`title` weighs `д-р` three times as much as `проф.` or `доц.`, a weight of ours. The abbreviations are from the Bulgarian Wikipedia's page on abbreviations and the Institute for Bulgarian Language's guide to them, which writes `д-р` without a full stop.

## Bulgarian EGN

`bg_BG.egn` is a Bulgarian personal number, the unified civil number (ЕГН) that Bulgaria assigns each citizen: 10 digits, such as `0452131660`. The first six are the date of birth as `YYMMDD`, with 20 added to the month for the 1800s and 40 for the 2000s. The next three digits are an order number among those born that day in a district, whose last digit is even for a man and odd for a woman. The tenth is the check digit: each of the first nine digits times its weight, 2, 4, 8, 5, 10, 9, 7, 3 and 6, added up, modulo 11, with 10 written as 0. The rules are those of the Wikipedia article ["Unique citizenship number"](https://en.wikipedia.org/wiki/Unique_citizenship_number) and python-stdnum's `bg.egn`, which agree.

A number drawn here may be a living person's. No issuer was found to publish a series for tests or one it never issues, so `bg_BG.egn` draws valid numbers for people born in the last hundred years, weighted by age band, and the ninth digit says the sex of the `bg_BG.sex` row that `{egn(x,d)}` reads, as the template below shows. The weights are Eurostat's counts of people under 18, 18 to 64 and 65 to 99 in Bulgaria on 1 January 2025 (table `demo_pjan`). Each district has its own range of order numbers, and fejkdata doesn't follow them: it draws the first two digits of the order number evenly, from 00 to 99. A `--today` that puts a drawn birth day outside 1800 to 2099 prints no number. A fixture of some eight thousand rows starts to repeat a number, and a `UNIQUE` column needs a category of your own. A program showing the birth years credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`{egn(x,d)}` prints a number for the sex digit `x` reads, `1` for a man or `2` for a woman, and the day `d` reads, written `YYYYMMDD`. `bg_BG.sex-digit` holds the digit of each sex. The template below binds the sex as `s` and the `birth` field of `bg_BG.egn`, a day written `YYYYMMDD`, as `b`, so the name and the number agree on one sex:

```json
{ "format": "{first} {last}, {number}",
  "first": "{/bg_BG.sex as s}{s.first-name}",
  "last": "{s.last-name}",
  "number": "{/bg_BG.egn.birth as b}{egn(s.sex-digit.digit,b)}" }
```

Renders e.g. `Рашко Спасов, 0452131660`.

## Bulgarian phone numbers

`bg_BG.phone` is a mobile number ten times as often as a fixed one, in the national form, such as `087 123 4567` for a mobile and `032 123 456` for a fixed number. Its `national` field is that form, and its `international` field writes it with the country code and without the trunk prefix, such as `+359 87 123 4567`.

A mobile number starts `087`, `088` or `089`. A fixed number is Sofia's `02` with seven digits, such as `02 949 2973`, or a two-digit area code with six. fejkdata draws each area code as often as another and starts the number after it with 2 to 9. These are the ranges of the National Numbering Plan of the Communications Regulation Commission, [decision 91 of 29 January 2009](https://lex.bg/bg/laws/ldoc/2135619546), as amended.

A number is valid, not real: it lies in a range of the plan, and a real subscriber may hold it. So don't call or text a drawn number.

`bg_BG.phone-mobile` draws a mobile number and `bg_BG.phone-fixed` a fixed one, each in the national form. A bound number reads `national` and `international`. A bound `phone-mobile` or `phone-fixed` also reads `e164`, such as `+359871234567`, and `national-number`, such as `871234567`, as the [README](../../README.md#every-shipped-path) defines them.
