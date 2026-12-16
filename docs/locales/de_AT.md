# `de_AT`

`de_AT`, Austrian German, carries `first-name`, `last-name`, `person`, `sex`, `social-insurance-number` and `title`. `de_AT.sex` is `Frau` and `Mann`, and `de_AT.title` is `Dr.`, `Mag.`, `Ing.`, `Dipl.-Ing.` and `Prof.`, drawn whatever the sex. `{/de_AT.person}` renders e.g. `Emilia Jandl`.

## Austrian names

`first-name` holds the first given names of the children born in Austria from 2010 to 2025, with the counts of [Statistik Austria](https://www.statistik.at)'s open data [OGDEXT_VORNAMEN_1](https://data.statistik.gv.at/web/meta.jsp?dataset=OGDEXT_VORNAMEN_1) (CC BY 4.0). The file counts the births by year, sex and district, and a name weighs the sum of its rows for one sex over those years and all districts. Before 2010 the file counts only children with Austrian nationality, so those years are left out, and a name only older people bear, such as `Gertrude`, has no row. A name that girls and boys both bear has a row under each sex. A compound such as `Anna-Maria` is one name.

No open register publishes Austria's last names with counts, so `last-name` holds a language model's recall of 211 names common in Austria. The 100 commoner ones are ranked, each weighing 100000 over the square root of its rank, and the rarer ones share the 100th's weight. These weights are estimates.

`de_AT.sex` carries Austria's population on 1 January 2025 from Eurostat's table `demo_pjan`.

A program showing the first names credits "Quelle: STATISTIK AUSTRIA", links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), links the [dataset](https://data.statistik.gv.at/web/meta.jsp?dataset=OGDEXT_VORNAMEN_1), and says the data was changed: the rows are summed per name and sex. One showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026".

## Austrian social insurance numbers

`de_AT.social-insurance-number` is an Austrian social insurance number, the Versicherungsnummer that the Austrian social insurance gives each person: 10 digits, such as `1237010180`. Its digits are a serial number from 100 to 999, a check digit, and the date of birth as `DDMMYY`. The check digit is the sum of the other nine digits, weighted 3, 7, 9, 5, 8, 4, 2, 1 and 6, modulo 11. Where that is 10, which is not one digit, the register adds 1 to the serial, and `de_AT.social-insurance-number` draws another serial.

A number drawn here may be a living person's. No publisher of the number was found to keep a series for tests or one it never issues. So `de_AT.social-insurance-number` draws valid numbers for people born in the last hundred years. python-stdnum's `at.vnr` accepts every number drawn. Where every serial of a birth date is taken, the register gives a made-up date, one whose day or month can't exist, such as a day over 31 or a month over 12. `de_AT.social-insurance-number` doesn't draw one, so a parser that must accept such numbers needs a fixture of your own.

The year of birth follows Eurostat's counts of people under 18, 18 to 64 and 65 to 99 in Austria on 1 January 2025 (table `demo_pjan`), and the day is drawn evenly. A program showing the birth years credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026".

`{socialinsurancenumber(d)}` prints a complete social insurance number from the day of birth that `d` reads, written `YYYYMMDD`. A template loads only where `d` is a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call, each written `YYYYMMDD`. Where a `born` call or a `date` call counted from today draws a day outside 1800 to 2099, it prints no number. `{/de_AT.social-insurance-number.birth as b}{b} {socialinsurancenumber(b)}` prints the birth date beside its number, such as `19380409 7869090438`.
