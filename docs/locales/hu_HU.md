# `hu_HU`

`hu_HU`, Hungarian, carries `first-name`, `last-name`, `person`, `sex` and `title`. `hu_HU.sex` is `nő` and `férfi`, and `hu_HU.title` is `dr.`. `{/hu_HU.person}` renders e.g. `Csordás Rebeka`.

## Hungarian names

Hungarian writes the family name first, so `hu_HU.person` prints the last name, then the first. A last name is the same for a woman and a man, so `last-name` has no sex and `person` draws it whatever the first name's sex.

`first-name` holds the 50 commonest boys' names and the 50 commonest girls' names of the children born in Hungary in 2025, with the counts of the [infographic "Nevek 2015-2025"](https://www.ksh.hu/infografika/2026/nevek_2015-2025.pdf) of the Hungarian Central Statistical Office (HCSO), which takes them from the Ministry of the Interior's register. The licence is [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), and a program showing the first names credits "Source: HCSO / ksh.hu" with an active link to [ksh.hu](https://www.ksh.hu) and links the licence. The counts are the newborns' of one year, not those of everyone living.

Every other first name, and every last name, is a language model's recall of names common in Hungary, as the infographic counts no name below its top 50 and no last name. The register's own top-100 files of first names and last names state no licence, so none of their counts is used. The 40 commoner recalled names of each sex and the 80 commoner last names are ranked from the most to the least common. A first name ranked 51st on has the smallest published count times 50 over its rank, and a last name has 100000 over the square root of its rank. The rarer names share the weight of the last rank. These weights are estimates.

`hu_HU.sex` carries Hungary's population on 1 January 2025 from Eurostat's table `demo_pjan`. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`title` holds `dr.`, which Hungarian writes before the name of a doctor. It has no source.
