# `hu_HU`

`hu_HU`, Hungarian, carries `first-name`, `last-name`, `person`, `personal-identification-number`, `phone`, `phone-fixed`, `phone-mobile`, `sex`, `sex-digit` and `title`. `hu_HU.sex` is `nő` and `férfi`, and `hu_HU.title` is `dr.`. `{/hu_HU.person}` renders e.g. `Csordás Rebeka`.

## Hungarian names

Hungarian writes the family name first, so `hu_HU.person` prints the last name, then the first. A last name is the same for a woman and a man, so `last-name` has no sex and `person` draws it whatever the first name's sex.

`first-name` holds the 50 commonest boys' names and the 50 commonest girls' names of the children born in Hungary in 2025, with the counts of the [infographic "Nevek 2015-2025"](https://www.ksh.hu/infografika/2026/nevek_2015-2025.pdf) of the Hungarian Central Statistical Office (HCSO), which takes them from the Ministry of the Interior's register. The licence is [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), and a program showing the first names credits "Source: HCSO / ksh.hu" with an active link to [ksh.hu](https://www.ksh.hu) and links the licence. The counts are the newborns' of one year, not those of everyone living.

Every other first name, and every last name, is a language model's recall of names common in Hungary, as the infographic counts no name below its top 50 and no last name. The register's own top-100 files of first names state no licence, so none of their counts is used. The 40 commoner recalled names of each sex and the 80 commoner last names are ranked from the most to the least common. A first name ranked 51st on has the smallest published count times 50 over its rank, and a last name has 100000 over the square root of its rank. The rarer names share the weight of the last ranked name. These weights are estimates.

`hu_HU.sex` carries Hungary's population on 1 January 2025 from Eurostat's table `demo_pjan`. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`title` holds `dr.`, which Hungarian writes before the name of a doctor. It has no source.

## Hungarian personal identification number

`hu_HU.personal-identification-number` is a Hungarian személyi azonosító, once called the személyi szám: 11 digits, such as `29505130162`. The first digit is 1 for a man and 2 for a woman born in 1900 to 1999, and 3 and 4 for 1800 to 1899 or 2000 on. The next six are the date of birth as `YYMMDD`, and three of serial number follow. The last is the check digit: the first ten digits, each times its place from 1 to 10 for a birth up to 31 December 1996, and from 10 to 1 for a birth from 1 January 1997, added and taken modulo 11. The register never issues a number whose remainder is 10. The Hungarian Wikipedia's page [Személyi azonosító](https://hu.wikipedia.org/wiki/Személyi_azonosító) gives these rules.

A number drawn here may be a living person's. No issuer was found to publish a series for tests or one it never issues, so `hu_HU.personal-identification-number` draws valid numbers for people born in the last hundred years, weighted by age band. The weights are Eurostat's counts of people under 18, 18 to 64 and 65 to 99 in Hungary on 1 January 2025 (table `demo_pjan`). fejkdata draws the serial number evenly, from 000 to 999, and leaves out each one that would make the remainder 10. The weights' credit reads "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`{personalidentificationnumber(x,d)}` prints a number for the sex digit `x` reads, `1` for a man or `2` for a woman, and the day `d` reads, written `YYYYMMDD`. `hu_HU.sex-digit` holds the digit of each sex. The template below binds the sex as `s` and the `birth` field of `hu_HU.personal-identification-number`, a day written `YYYYMMDD`, as `b`, so the name and the number agree on one sex:

```json
{ "format": "{last} {first}, {number}",
  "first": "{/hu_HU.sex as s}{s.first-name}",
  "last": "{/hu_HU.last-name.name}",
  "number": "{/hu_HU.personal-identification-number.birth as b}{personalidentificationnumber(s.sex-digit.digit,b)}" }
```

Renders e.g. `Kiss Olívia, 29505130162`.

## Hungarian phone numbers

`hu_HU.phone` is a mobile number ten times as often as a fixed one, in the national form, such as `06 20 123 4567` for a mobile and `06 72 234 567` for a fixed number. Its `national` field is that form, and its `international` field writes it with the country code and without the trunk prefix, such as `+36 20 123 4567`.

A mobile number starts `06 20`, `06 30` or `06 70`. A fixed number is Budapest's `06 1` and seven digits, such as `06 1 234 5678`, or `06`, a two-digit area code and six digits. fejkdata draws each area code as often as another and starts the number after it with 2 to 9. It leaves out area code 55, which the decree keeps for tests. These are the ranges of annex 1 of [decree 14/2020 (XII. 15.) of the National Media and Infocommunications Authority](https://njt.jog.gov.hu/jogszabaly/2020-14-20-3H).

A number is valid, not real: it lies in a range of the plan, and a real subscriber may hold it. So don't call or text a drawn number.

`hu_HU.phone-mobile` draws a mobile number and `hu_HU.phone-fixed` a fixed one, each in the national form. A bound number reads `national` and `international`. A bound `phone-mobile` or `phone-fixed` also reads `e164`, such as `+36201234567`, and `national-number`, such as `201234567`, as the [README](../../README.md#every-shipped-path) defines them.
