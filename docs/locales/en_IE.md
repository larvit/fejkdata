# `en_IE`

`en_IE`, Irish English, carries `first-name`, `last-name`, `person`, `sex` and `title`. `en_IE.sex` is `female` and `male`, and `en_IE.title` is `Dr`, `Miss`, `Mr`, `Mrs` and `Ms` under the sex that bears it, with `Dr` under both. `{/en_IE.person}` renders e.g. `Eibhlín Wilson`.

## Irish names

`first-name` holds the first names of the babies whose births were registered in Ireland from 1964 to 2025, with the counts of the [Central Statistics Office](https://www.cso.ie/en/)'s tables VSA50 (boys) and VSA60 (girls) (CC BY 4.0). The CSO lists a name only in a year where 3 or more babies bore it, so a name's count is the sum of those years, and a year with fewer adds nothing. A name that boys and girls both bear, such as `Alex`, has a row under each sex. A name that the import refuses for its shape, such as `A J` or `T.J.`, is left out.

`last-name` holds the surnames of the babies whose births were registered in 2023, 2024 and 2025, with the counts of the CSO's table VSA110, which lists a surname only in a year where 10 or more babies bore it. A surname weighs the sum of the three years. These are the babies' surnames, not the whole population's.

`en_IE.sex` carries Ireland's population on 1 January 2025 from Eurostat's table `demo_pjan`. `en_IE.title` has no source: its shares are ours.

A program showing the names credits "Source: Central Statistics Office, Ireland", links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), and says the data was changed: the counts are summed over the years. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026".
