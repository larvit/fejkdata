# `fr_LU`

`fr_LU`, French as written in Luxembourg, carries `first-name`, `last-name`, `person`, `sex` and `title`. `fr_LU.sex` is `femme` and `homme`, and `fr_LU.title` is `Dr`, `M.` and `Mme` under the sex that bears it, with `Dr` under both. `{/fr_LU.person}` renders e.g. `Mme Ella Mangen`.

## Luxembourg names

`first-name` holds the names that the national register's list [Prénoms les plus donnés au Luxembourg](https://data.public.lu/fr/datasets/prenoms-les-plus-donnes-au-luxembourg/) gives as the most given in 2020, 49 men's and 54 women's entries, under CC0. They are the names given in 2020, so they lean young. The list publishes no count, only the order. Every other first name is a language model's recall of a name common in Luxembourg. A name that men and women both bear, such as `Lou`, has a row under each sex.

`last-name` is a language model's recall of names common in Luxembourg: no open file of them was found. They are German, Luxembourgish, Portuguese, French and Italian, as the people living there are.

The register's names come first, in its order, each sex's among that sex's, and the commoner recalled names rank on after them. A name ranked `r` weighs 100000 over the square root of `r`. The rarer recalled names share the last rank's weight. The names are listed `real`; only the weights are estimates.

`fr_LU.sex` carries Luxembourg's population on 1 January 2025 from Eurostat's table `demo_pjan`. `fr_LU.title` has no source: its shares are ours.

A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). The register's list needs no credit.
