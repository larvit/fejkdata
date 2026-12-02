# `bg_BG`

`bg_BG`, Bulgarian, carries `first-name`, `last-name`, `person`, `sex` and `title`. `bg_BG.sex` is `жена` and `мъж`, and `bg_BG.title` is `д-р`, `проф.` and `доц.`, drawn whatever the sex. `{/bg_BG.person}` renders e.g. `Дарина Иванова`.

## Bulgarian names

No open register publishes Bulgaria's names with counts. The National Statistical Institute lists only its commonest names, under a licence that forbids derivative works. So both name tables are a language model's recall of names common in Bulgaria, in Cyrillic: `first-name` holds 218 girls' names and 205 boys' names, and `last-name` 195 family names, each under both sexes. The commoner 80 of each list are ranked, each weighing 100000 over the square root of its rank, and the rarer ones share the weight of the 80th. These weights are estimates.

A Bulgarian family name has a form for each sex. A name ending in `ов` or `ев` takes an `а` for a woman, and one ending in `ски` ends in `ска`. Any other name is the same for both. `last-name` links to `sex`, so a woman bears `Иванова` where a man bears `Иванов`, and `person` draws a last name of its first name's sex.

`bg_BG.sex` carries Bulgaria's population on 1 January 2025 from Eurostat's table `demo_pjan`. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`title` is `д-р`, drawn three times as often as `проф.` or `доц.`. The abbreviations are from the Bulgarian Wikipedia's page on abbreviations and the Institute for Bulgarian Language's guide to them, which writes `д-р` without a full stop.
