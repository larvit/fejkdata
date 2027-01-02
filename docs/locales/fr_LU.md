# `fr_LU`

`fr_LU`, French as written in Luxembourg, carries `first-name`, `last-name`, `national-identification-number`, `person`, `phone`, `phone-fixed`, `phone-mobile`, `sex` and `title`. `fr_LU.sex` is `femme` and `homme`, and `fr_LU.title` is `Dr`, `M.` and `Mme` under the sex that bears it, with `Dr` under both. `{/fr_LU.person}` renders e.g. `Mme Ella Mangen`.

## Luxembourg names

`first-name` holds the names that the national register's list [Prénoms les plus donnés au Luxembourg](https://data.public.lu/fr/datasets/prenoms-les-plus-donnes-au-luxembourg/) gives as the most given in 2020, 49 men's and 54 women's entries, under CC0. They are the names given in 2020, so they lean young. The list publishes no count, only the order. Every other first name is a language model's recall of a name common in Luxembourg. A name that men and women both bear, such as `Lou`, has a row under each sex.

`last-name` is a language model's recall of names common in Luxembourg: no open file of them was found. They are German, Luxembourgish, Portuguese, French and Italian, as the people living there are.

The register's names come first, in its order, each sex's among that sex's, and the commoner recalled names rank on after them. A name ranked `r` weighs 100000 over the square root of `r`. The rarer recalled names share the last rank's weight. The names are listed `real`; only the weights are estimates.

`fr_LU.sex` carries Luxembourg's population on 1 January 2025 from Eurostat's table `demo_pjan`. `fr_LU.title` has no source: its shares are ours.

A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). The register's list needs no credit.

## Luxembourg national identification numbers

`fr_LU.national-identification-number` is the 13-digit identification number that Luxembourg gives each person in its registers, such as `1976031328160`. The first eight digits are the date of birth as `YYYYMMDD`. The next three tell apart the people born that day. The 12th is the Luhn check digit and the 13th the Verhoeff check digit, each over the first 11. The layout is the one [Luxembourg's tax administration](https://impotsdirects.public.lu/fr/salpens/fiche/date_naiss.html) gives, and the check digits follow [OECD's sheet on Luxembourg's tax identification numbers](https://web.archive.org/web/20211117125131/https://www.oecd.org/tax/automatic-exchange/crs-implementation-and-assistance/tax-identification-numbers/Luxembourg-TIN.pdf).

A number drawn here may be a living person's. No issuer was found to publish a series for tests or one it never issues, so `fr_LU.national-identification-number` draws valid numbers for people born in the last hundred years. The year of birth follows Eurostat's counts of people under 18, 18 to 64 and 65 to 99 in Luxembourg on 1 January 2025 (table `demo_pjan`), and the day is drawn evenly. fejkdata draws the three digits after the date evenly, from 000 to 999. A fixture of a few thousand rows starts to repeat a number, and a `UNIQUE` column needs a category of your own. A program showing the birth years credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 8 December 2026".

`{nationalidentificationnumber(d)}` prints a complete number from the day of birth that `d` reads, written `YYYYMMDD`. A template loads only where `d` is a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call, each written `YYYYMMDD`. Where a `born` call or a `date` call counted from today draws a day outside 1800 to 2099, it prints no number. `{/fr_LU.national-identification-number.birth as b}{b} {nationalidentificationnumber(b)}` prints the birth date beside its number, such as `19501203 1950120315124`.

## Luxembourg phone numbers

`fr_LU.phone` is a mobile number ten times as often as a fixed one, in the national form, such as `621 123 456` for a mobile and `26 12 34 56` for a fixed number. Its `national` field is that form, and its `international` field writes it with the country code, such as `+352 621 123 456`.

Luxembourg has no area codes. A mobile number starts 621, 651, 655, 656, 661, 671, 681, 691 or 692, and a fixed number 26 or 27. The plan allots other fixed ranges too, which fejkdata doesn't draw. The ranges are from the Institut Luxembourgeois de Régulation's [E.164 number ranges in use](https://www.ilr.lu/wp-content/uploads/ilr-telecom-E.164-Number-Ranges-in-use-in-Luxembourg_new.pdf) of May 2026.

A number is valid, not real: it lies in a range of the plan, and a real subscriber may hold it. So don't call or text a drawn number.

`fr_LU.phone-mobile` draws a mobile number and `fr_LU.phone-fixed` a fixed one, each in the national form. A bound number reads `national` and `international`. A bound `phone-mobile` or `phone-fixed` also reads `e164`, such as `+352621123456`, and `national-number`, such as `621123456`, as the [README](../../README.md#every-shipped-path) defines them.
