# `hr_HR`

`hr_HR`, Croatian, carries `first-name`, `last-name`, `person`, `sex` and `title`. `hr_HR.sex` is `žena` and `muškarac`, and `hr_HR.title` is `dr. sc.`. `{/hr_HR.person}` renders e.g. `Sofija Vidaković`.

## Croatian names

No open table of Croatian name counts was found. The Croatian Bureau of Statistics' [lookup of the 2021 Census](https://web.dzs.hr/app/imena21/default_en.aspx) answers for one name at a time and shows no count under 10, and its 2011 files on data.gov.hr state no licence. So both name tables are a language model's recall of names common in Croatia, in Croatian's Latin letters: `first-name` holds 214 female and 207 male first names, and `last-name` 201 family names. The commoner 80 names of each list are ranked, each weighing 100000 over the square root of its rank, and the rarer ones share the weight of the 80th. These weights are estimates.

A Croatian family name is the same for a woman and a man, so `last-name` has no sex and `person` draws it whatever the first name's sex.

`hr_HR.sex` carries Croatia's population on 1 January 2025 from Eurostat's table `demo_pjan`. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`title` holds `dr. sc.`, the abbreviation that Article 5 of the [Act on Academic and Professional Titles and Academic Degrees](https://narodne-novine.nn.hr/clanci/sluzbeni/2023_10_123_1695.html) says is written before a doctor of science's name. The act writes `mag.` and `bacc.` after the name, so they are not prefixes, and it doesn't state `prof.`.
