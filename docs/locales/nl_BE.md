# `nl_BE`

`nl_BE`, Flemish Dutch, carries `first-name`, `last-name`, `person`, `sex` and `title`. `nl_BE.sex` is `vrouw` and `man`, and `nl_BE.title` is `Dr.`, `Ir.`, `Mr.` and `Prof.`, drawn whatever the sex. `{/nl_BE.person}` renders e.g. `Georges Zutterman`.

## Flemish names

`first-name` holds the first names of the people living in the Flemish Region on 1 January 2026, with the counts of [Statbel](https://statbel.fgov.be/en)'s [open data on first names](https://statbel.fgov.be/en/themes/population/names-and-first-names) (CC BY 4.0). Statbel lists a name only where five or more people of a municipality bear it, and a name has no row where fewer bear it in every municipality. A name weighs the sum of its rows for one sex over the Flemish municipalities. The Brussels-Capital and Walloon Regions are left out, and so is a name that the shipped letters don't fit, such as `Op 't Eynde`. A name that women and men both bear has a row under each sex.

`last-name` holds the names that 105 or more people of the Flemish Region bear, from the Flemish Region column of Statbel's table of the 10,000 commonest family names on 1 January 2026, with its counts, less a name that the shipped letters don't fit.

`nl_BE.sex` carries Belgium's whole population on 1 January 2025 from Eurostat's table `demo_pjan`, so its counts are Belgium's, not Flanders'.

A program showing the names credits "Source: Statbel (Belgium)", links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), links the [page of the datasets](https://statbel.fgov.be/en/themes/population/names-and-first-names), and says the data was changed: the first names are summed per name and sex over the municipalities, and the family names are cut to the Flemish Region's column. A program showing the sex counts credits "Source: Eurostat".
