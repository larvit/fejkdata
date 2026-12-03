# `it_IT`

`it_IT`, Italian, carries `first-name`, `last-name`, `person`, `sex` and `title`. `it_IT.sex` is `donna` and `uomo`, and `it_IT.title` is `Dott.`, `Dott.ssa`, `Prof.`, `Prof.ssa`, `Avv.`, `Arch.` and `Ing.`. `{/it_IT.person}` renders e.g. `Emilio Zito`.

## Italian names

No open table of Italian name counts was found. The Italian National Institute of Statistics (ISTAT) offers a name counter. The counter answers for one first name at a time and offers no file to download, so a rebuild would have to scrape an interactive page. ISTAT has no counter for surnames. So both name tables are a language model's recall of names common in Italy, in Latin letters: `first-name` holds 208 female and 202 male first names, and `last-name` 229 family names. The commoner 80 names of each list are ranked, each weighing 100000 over the square root of its rank, and the rarer ones share the weight of the 80th. These weights are estimates.

An Italian family name is the same for a woman and a man, so `last-name` has no sex and `person` draws it whatever the first name's sex. A family name written in two words, such as `De Luca`, is not in the table, since the import reads one word to a name. A name with an apostrophe, such as `D'Angelo`, is.

`it_IT.sex` carries Italy's population on 1 January 2025 from Eurostat's table `demo_pjan`. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`title` is a table under `sex`, so `person` writes `Dott.ssa` and `Prof.ssa` before a woman's name and `Dott.` and `Prof.` before a man's. `Avv.`, `Arch.` and `Ing.` go before either. The words and their weights are ours. `person` draws a title for about one person in 21.
