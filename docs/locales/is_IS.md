# `is_IS`

`is_IS`, Icelandic, carries `first-name`, `kennitala`, `last-name`, `person`, `sex` and `title`. `is_IS.sex` is `kona` and `karl`, and `is_IS.title` is `dr.` and `prófessor`, drawn whatever the sex. `{/is_IS.person}` renders e.g. `Guðný Þórðardóttir`.

`first-name` holds the commonest 101 men's names and the commonest 101 women's, each with the count that [Statistics Iceland](https://statice.is) published for the people living in Iceland on 1 January 2023 (CC BY 4.0), and more names without a published count. A program showing the first names credits "Source: Statistics Iceland". A name spelt in several ways is one row in the tables, and `first-name` keeps its first spelling with the whole count: `Ólafur` weighs 2743 and `Olav` isn't a row. Statistics Iceland publishes no count of a name below its commonest, so every other first name is a language model's recall of a name common in Iceland. The commoner ones are ranked from 102, each weighing the smallest published count times 101 over its rank, and the rarer ones share one weight. These weights are estimates. `Blær` is a name of both sexes and has a row under each. `first-name` has 409 rows for 408 names.
`is_IS.sex` carries Iceland's population on 1 January 2025 from Eurostat's table `demo_pjan`. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026".

## Icelandic last names

Most Icelanders bear a last name made of their father's first name, not a family's: `Jónsson` is a son of a man called `Jón`, and `Jónsdóttir` a daughter of one. No open file counts these, so `last-name` holds a language model's recall of 120 last names ending in `son`, each with its `dóttir` form. The commoner ones are ranked, each weighing 100000 over the square root of its rank, and the rarer ones share one weight. These weights are estimates too.

`last-name` links to `sex`, so a man bears a name ending in `son` and a woman the same name ending in `dóttir`, and the two share one weight. `Sigurðsson` is the one name that changes more than its ending: its `dóttir` form is `Sigurðardóttir`. A last name that is a family's, such as `Blöndal`, isn't drawn.

## Icelandic kennitölur

`is_IS.kennitala` is an Icelandic personal identification number, the kennitala that Registers Iceland (Þjóðskrá) gives each person: 10 digits with no hyphen, such as `1201741429`. Its digits are the date of birth as `DDMMYY`, two digits with no meaning, a check digit, and the century: `8` for the 1800s, `9` for the 1900s and `0` for the 2000s. The check digit is the one that makes the first nine digits, weighted 3, 2, 7, 6, 5, 4, 3, 2 and 1, add up to a multiple of 11. Where no digit does, the number isn't used. From 14 December 2026, Registers Iceland issues kennitölur with no computed check digit. `is_IS.kennitala` keeps it, which the checkers below still require.

A kennitala drawn here is not a real person's. [Registers Iceland's synthetic data](https://www.skra.is/gogn/gervigogn-thjodskrar/) has 14 or 15 as the seventh and eighth digits, and Registers Iceland's page [Um kennitölur](https://www.skra.is/folk/eg-i-thjodskra/um-kennitolur/) says it gives a real person those two digits in order from 20. `is_IS.kennitala` draws 14 or 15 at random, and the other one where the first would leave no check digit. No checker we read refuses it: python-stdnum's `is_.kennitala` and the island.is `kennitala` package check the date and the check digit. python-stdnum refuses a kennitala ending in `8`. `is_IS.kennitala` draws one only for someone born in the 1800s, which takes a `--today` before 2000. A company's kennitala adds 40 to the day, and `is_IS.kennitala` draws none.

The year of birth follows Eurostat's counts of people under 18, 18 to 64 and 65 to 99 in Iceland on 1 January 2025 (table `demo_pjan`), and the day is drawn evenly. A program showing the birth years credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026".

`{kennitala(d)}` prints a whole kennitala from the day of birth that `d` reads, written `YYYYMMDD`. [Date operands](../../README.md#date-operands) says what `d` may read and when the call prints no kennitala. `{/is_IS.kennitala.birth as b}{b} {kennitala(b)}` prints the birth date beside its kennitala, such as `19380409 0904381589`.
