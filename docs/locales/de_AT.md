# `de_AT`

`de_AT`, Austrian German, carries `first-name`, `last-name`, `person`, `sex` and `title`. `de_AT.sex` is `Frau` and `Mann`, and `de_AT.title` is `Dr.`, `Mag.`, `Ing.`, `Dipl.-Ing.` and `Prof.`, drawn whatever the sex. `{/de_AT.person}` renders e.g. `Emilia Jandl`.

## Austrian names

`first-name` holds the first given names of the children born in Austria from 2010 to 2025, with the counts of [Statistik Austria](https://www.statistik.at)'s open data [OGDEXT_VORNAMEN_1](https://data.statistik.gv.at/web/meta.jsp?dataset=OGDEXT_VORNAMEN_1) (CC BY 4.0). The file counts the births by year, sex and district, and a name weighs the sum of its rows for one sex over those years and all districts. Before 2010 the file counts only children with Austrian nationality, so those years are left out, and a name only older people bear, such as `Gertrude`, has no row. A name that girls and boys both bear has a row under each sex. A compound such as `Anna-Maria` is one name.

No open register publishes Austria's last names with counts, so `last-name` holds a language model's recall of 211 names common in Austria. The 100 commoner ones are ranked, each weighing 100000 over the square root of its rank, and the rarer ones share the 100th's weight. These weights are estimates.

`de_AT.sex` carries Austria's population on 1 January 2025 from Eurostat's table `demo_pjan`.

A program showing the first names credits "Quelle: STATISTIK AUSTRIA", names the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), links the [dataset](https://data.statistik.gv.at/web/meta.jsp?dataset=OGDEXT_VORNAMEN_1), and says the data was changed: the rows are summed per name and sex. One showing the sex counts credits "Source: Eurostat".
