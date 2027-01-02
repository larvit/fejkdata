# `nl_BE`

`nl_BE`, Flemish Dutch, carries `first-name`, `last-name`, `national-register-number`, `person`, `sex`, `sex-digit` and `title`. `nl_BE.sex` is `vrouw` and `man`, and `nl_BE.title` is `Dr.`, `Ir.`, `Mr.` and `Prof.`, drawn whatever the sex. `{/nl_BE.person}` renders e.g. `Georges Zutterman`.

## Belgian national register numbers

`nl_BE.national-register-number` is a Belgian national register number, the rijksregisternummer that the National Register gives each person registered in Belgium: 11 digits with no dots or hyphen, such as `85073003328`. It passes the check digits but is not synthetic: no issuer was found to publish a test series, so a number may be a living person's. Its digits are the date of birth as `YYMMDD`, a serial number and two check digits. The serial is odd for a man, from 001 to 997, and even for a woman, from 002 to 998. The check digits are 97 minus the remainder of the first nine digits divided by 97, and for someone born from 2000 on, 2,000,000,000 is added to those nine digits first. fejkdata takes the serial's parity from [python-stdnum](https://arthurdejong.org/python-stdnum/doc/stdnum.be.nn)'s `be.nn`, and the serial's ranges and the check digits from [Dutch Wikipedia](https://nl.wikipedia.org/wiki/Rijksregisternummer).

fejkdata draws the year of birth by Eurostat's counts of people under 18, 18 to 64 and 65 to 99 in Belgium on 1 January 2025 (table `demo_pjan`), the day evenly and the serial evenly. A fixture of some five thousand rows starts to repeat a number, and a `UNIQUE` column needs a category of your own. A program showing the birth years credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026".

`{nationalregisternumber(x,d)}` prints the whole number, check digits included, since its serial depends on the sex. The number holds no century, so a `d` in the 1800s prints the digits of the 1900s. [Date operands](../../README.md#date-operands) says what `d` may read and when the call prints no number. The template below binds the sex as `s` and the `birth` field of `nl_BE.national-register-number`, a day written `YYYYMMDD`, as `b`. The call's operands are the digit of `nl_BE.sex-digit` under `s`, which is `1` for a man and `2` for a woman, and `b`:

```json
{ "format": "{first} {last}, {number}",
  "first": "{/nl_BE.sex as s}{s.first-name}",
  "last": "{/nl_BE.last-name}",
  "number": "{/nl_BE.national-register-number.birth as b}{nationalregisternumber(s.sex-digit.digit,b)}" }
```

Renders e.g. `Charlotte Diallo, 62101423439`.

## Flemish names

`first-name` holds the first names of the people living in the Flemish Region on 1 January 2026, with the counts of [Statbel](https://statbel.fgov.be/en)'s [open data on first names](https://statbel.fgov.be/en/themes/population/names-and-first-names) (CC BY 4.0). Statbel lists a name only where five or more people of a municipality bear it, and a name has no row where fewer bear it in every municipality. A name weighs the sum of its rows for one sex over the Flemish municipalities. The Brussels-Capital and Walloon Regions are left out, and so is a name that the import refuses for its shape, such as `Op 't Eynde`. A name that women and men both bear has a row under each sex.

`last-name` holds the names that 105 or more people of the Flemish Region bear, from the Flemish Region column of Statbel's table of the 10,000 commonest family names on 1 January 2026, with its counts, less a name that the import refuses for its shape.

`nl_BE.sex` carries Belgium's whole population on 1 January 2025 from Eurostat's table `demo_pjan`, so its counts are Belgium's, not Flanders'.

A program showing the names credits "Source: Statbel", links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), and says the data was changed: the first names are summed per name and sex over the municipalities, and the family names are cut to the Flemish Region's column. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026".
