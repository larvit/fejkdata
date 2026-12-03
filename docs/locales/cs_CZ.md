# `cs_CZ`

`cs_CZ`, Czech, carries `first-name`, `last-name`, `person`, `sex` and `title`. `cs_CZ.sex` is `žena` and `muž`, and `cs_CZ.title` is `Ing.`, `Mgr.`, `Bc.`, `MUDr.`, `MVDr.`, `JUDr.`, `PhDr.` and `RNDr.`. `{/cs_CZ.person}` renders e.g. `Eva Nováková`.

## Czech names

No open table of Czech name counts was found. The Ministry of the Interior published the counts of its population register in 2017 and later stopped: its page says the Ministry may not publish statistics, and the open-data catalogue marks the requests for them "cannot be published". The 2017 files and the copies of older ones state no licence, and the Czech Statistical Office has no table of names. So both name tables are a language model's recall of names common in Czechia, in Czech letters and not checked against a register: `first-name` holds 202 female and 209 male first names, and `last-name` 178 family names. The commoner 80 names of each list are ranked, each weighing 100000 over the square root of its rank, and the rarer ones share the weight of the 80th. These weights are estimates.

A last name has a feminine form, and `last-name` holds both under the matching sex. A name that ends in `-ý` ends in `-á` for a woman, one that ends in `-ek` in `-ková`, and one that ends in `-a` in `-ová` in place of the `-a`. A name that ends in `-í`, such as `Krejčí`, is the same for both sexes, and any other name ending in a consonant takes `-ová`. The one that differs is `Němec`, which is `Němcová`. `person` draws the last name of the first name's sex, so `Jana Nováková` and `Jan Novák` can be drawn, and `Jana Novák` never is.

`cs_CZ.sex` carries Czechia's population on 1 January 2025 from Eurostat's table `demo_pjan`. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`title` holds the abbreviations that §45 and §46 of the [Act on Higher Education Institutions](https://www.zakonyprolidi.cz/cs/1998-111) (No. 111/1998 Coll.) say are written before the name of a bachelor, a master and a doctor of the fields it lists: `Bc.`, `Ing.`, `Mgr.`, `MUDr.`, `MVDr.`, `JUDr.`, `PhDr.` and `RNDr.`, weighing 4, 6, 6, 2, 1, 1, 1 and 1. The weights are ours. `person` writes one before a name about once in twenty draws.
