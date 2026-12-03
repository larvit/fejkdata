# `en_IE`

`en_IE`, Irish English, carries `first-name`, `last-name`, `person`, `pps-number`, `sex` and `title`. `en_IE.sex` is `female` and `male`, and `en_IE.title` is `Dr`, `Miss`, `Mr`, `Mrs` and `Ms` under the sex that bears it, with `Dr` under both. `{/en_IE.person}` renders e.g. `Eibhlín Wilson`.

## Irish names

`first-name` holds the first names of the babies in Ireland from 1964 to 2025, with the counts of the [Central Statistics Office](https://www.cso.ie/en/)'s tables VSA50 (boys) and VSA60 (girls), under CC BY 4.0. The CSO lists a name in a year only where 3 or more babies bore it. A name's count is the sum of the years it is listed in. A name that boys and girls both bear, such as `Alex`, has a row under each sex. A name that the import refuses for its shape, such as `A J` or `T.J.`, is left out.

`last-name` holds the surnames of the babies in Ireland in 2023, 2024 and 2025, with the counts of the CSO's table VSA110, which lists a surname in a year only where 10 or more babies bore it. A surname weighs the sum of the three years. The import leaves out 4 of the table's 908 names for their shape, such as `O Brien`, so `last-name` has 904. These are the babies' surnames, not the whole population's.

`en_IE.sex` carries Ireland's population on 1 January 2025 from Eurostat's table `demo_pjan`. `en_IE.title` has no source: its shares are ours.

A program showing the names credits "Source: Central Statistics Office, Ireland", links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), and says the data was changed: the counts are summed over the years. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026".

## Irish PPS number

`en_IE.pps-number` is an Irish Personal Public Service number, such as `9137250CA`: seven digits, a check letter and the letter `A`. The check letter comes from the seven digits and the `A`, as python-stdnum's [`ie.pps`](https://arthurdejong.org/python-stdnum/doc/stdnum.ie.pps) computes it: each digit times a weight from 8 down to 2, the `A`, which counts as 1, times 9, the sum modulo 23, and the letter at that place in `WABCDEFGHIJKLMNOPQRSTUV`, where `W` is 0. A PPS number may have another second letter, or none; `en_IE.pps-number` draws only `A`. The number never holds a date or a sex, so `en_IE.pps-number` has no age bands: it draws the seven digits evenly.

A number drawn here may be a living person's. No issuer was found to publish a series for tests or one it never issues. `{ppsnumber()}` prints one.
