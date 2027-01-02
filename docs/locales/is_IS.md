# `is_IS`

`is_IS`, Icelandic, carries `first-name`, `kennitala`, `last-name`, `person`, `phone`, `phone-fixed`, `phone-mobile`, `sex` and `title`. `is_IS.sex` is `kona` and `karl`, and `is_IS.title` is `dr.` and `prófessor`, drawn whatever the sex. `{/is_IS.person}` renders e.g. `Guðný Þórðardóttir`.

`first-name` holds the commonest 101 men's names and the commonest 101 women's, each with the count that [Statistics Iceland](https://statice.is) published for the people living in Iceland on 1 January 2023 (CC BY 4.0), and more names without a published count. A program showing the first names credits "Source: Statistics Iceland". A name spelt in several ways is one row in the tables, and `first-name` keeps its first spelling with the whole count: `Ólafur` weighs 2743 and `Olav` isn't a row. Statistics Iceland publishes no count of a name below its commonest, so every other first name is a language model's recall of a name common in Iceland. The commoner ones are ranked from 102, each weighing the smallest published count times 101 over its rank, and the rarer ones share one weight. These weights are estimates. `Blær` is a name of both sexes and has a row under each. `first-name` has 409 rows for 408 names.
`is_IS.sex` carries Iceland's population on 1 January 2025 from Eurostat's table `demo_pjan`. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026".

## Icelandic last names

Most Icelanders bear a last name made of their father's first name, not a family's: `Jónsson` is a son of a man called `Jón`, and `Jónsdóttir` a daughter of one. No open file counts these, so `last-name` holds a language model's recall of 120 last names ending in `son`, each with its `dóttir` form. The commoner ones are ranked, each weighing 100000 over the square root of its rank, and the rarer ones share one weight. These weights are estimates too.

`last-name` links to `sex`, so a man bears a name ending in `son` and a woman the same name ending in `dóttir`, and the two share one weight. `Sigurðsson` is the one name that changes more than its ending: its `dóttir` form is `Sigurðardóttir`. A last name that is a family's, such as `Blöndal`, isn't drawn.

## Icelandic kennitölur

`is_IS.kennitala` is an Icelandic personal identification number, the kennitala that Registers Iceland (Þjóðskrá) gives each person: 10 digits with no hyphen, such as `1201741429`. Its digits are the date of birth as `DDMMYY`, two digits with no meaning, a check digit, and the century: `8` for the 1800s, `9` for the 1900s and `0` for the 2000s. The check digit is the one that makes the first nine digits, weighted 3, 2, 7, 6, 5, 4, 3, 2 and 1, add up to a multiple of 11. Where no digit does, the number isn't used. From 14 December 2026, Registers Iceland issues kennitölur with no computed check digit. `is_IS.kennitala` keeps it, which the checkers below still require.

A kennitala drawn here is not a real person's. [Registers Iceland's synthetic data](https://www.skra.is/gogn/gervigogn-thjodskrar/) has 14 or 15 as the seventh and eighth digits, and Registers Iceland's page [Um kennitölur](https://www.skra.is/folk/eg-i-thjodskra/um-kennitolur/) says it gives a real person those two digits in order from 20. `is_IS.kennitala` draws 14 or 15 at random, and the other one where the first would leave no check digit. No checker we read refuses it: python-stdnum's `is_.kennitala` and the island.is `kennitala` package check the date and the check digit. python-stdnum refuses a kennitala ending in `8`. `is_IS.kennitala` draws one only for someone born in the 1800s, which takes a `--today` before 2000. A company's kennitala adds 40 to the day, and `is_IS.kennitala` draws none.

The year of birth follows Eurostat's counts of people under 18, 18 to 64 and 65 to 99 in Iceland on 1 January 2025 (table `demo_pjan`), and the day is drawn evenly. A program showing the birth years credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026".

`{kennitala(d)}` prints a whole kennitala from the day of birth that `d` reads, written `YYYYMMDD`. A template loads only where `d` is a fixed day of 1800 to 2099, a `date` call between fixed days of those years, a `date` call counted from today or a `born` call, each written `YYYYMMDD`. Where a `born` call or a `date` call counted from today draws a day outside 1800 to 2099, it prints no kennitala. `{/is_IS.kennitala.birth as b}{b} {kennitala(b)}` prints the birth date beside its kennitala, such as `19380409 0904381589`.

## Icelandic phone numbers

`is_IS.phone` is a mobile number ten times as often as a fixed one, in the national form, such as `611 5500` for a mobile and `426 5500` for a fixed number. Its `national` field is that form, and its `international` field writes it with the country code, such as `+354 611 5500`.

Iceland has no area codes or trunk prefix, so every number has seven digits. A mobile number starts with 6, 7 or 8, and a fixed number with 4 or 5. fejkdata draws from blocks that the regulator Fjarskiptastofa has allocated, under its [rules 960/2023](https://island.is/stjornartidindi/nr/2131800b-0311-448c-9888-3ab507b838be) and its [list of numbers](https://island.is/s/fjarskiptastofa/numer-og-vistfong). It leaves out some blocks that are only partly open, and 885.

A number is valid, not real: it lies in a range of the plan, and a real subscriber may hold it. So don't call or text a drawn number.

`is_IS.phone-mobile` draws a mobile number and `is_IS.phone-fixed` a fixed one, each in the national form. A bound number reads `national` and `international`. A bound `phone-mobile` or `phone-fixed` also reads `e164`, such as `+3546115500`, and `national-number`, such as `6115500`, as the [README](../../README.md#every-shipped-path) defines them.
