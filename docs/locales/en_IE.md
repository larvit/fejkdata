# `en_IE`

`en_IE`, Irish English, carries `first-name`, `last-name`, `person`, `phone`, `phone-fixed`, `phone-mobile`, `pps-number`, `sex` and `title`. `en_IE.sex` is `female` and `male`, and `en_IE.title` is `Dr`, `Miss`, `Mr`, `Mrs` and `Ms` under the sex that bears it, with `Dr` under both. `{/en_IE.person}` renders e.g. `Eibhlín Wilson`.

## Irish names

`first-name` holds the first names of the babies in Ireland from 1964 to 2025, with the counts of the [Central Statistics Office](https://www.cso.ie/en/)'s tables VSA50 (boys) and VSA60 (girls), under CC BY 4.0. The CSO lists a name in a year only where 3 or more babies bore it. A name's count is the sum of the years it is listed in. A name that boys and girls both bear, such as `Alex`, has a row under each sex. A name that the import refuses for its shape, such as `A J` or `T.J.`, is left out.

`last-name` holds the surnames of the babies in Ireland in 2023, 2024 and 2025, with the counts of the CSO's table VSA110, which lists a surname in a year only where 10 or more babies bore it. A surname weighs the sum of the three years. The import leaves out 4 of the table's 908 names for their shape, such as `O Brien`, so `last-name` has 904. These are the babies' surnames, not the whole population's.

`en_IE.sex` carries Ireland's population on 1 January 2025 from Eurostat's table `demo_pjan`. `en_IE.title` has no source: its shares are ours.

A program showing the names credits "Source: Central Statistics Office, Ireland", links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), and says the data was changed: the counts are summed over the years. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026".

## Irish PPS number

`en_IE.pps-number` is an Irish Personal Public Service number, such as `9137250CA`: seven digits, a check letter and the letter `A`. The check letter comes from the seven digits and the `A`, as python-stdnum's [`ie.pps`](https://arthurdejong.org/python-stdnum/doc/stdnum.ie.pps) computes it: each digit times a weight from 8 down to 2, the `A`, which counts as 1, times 9, the sum modulo 23, and the letter at that place in `WABCDEFGHIJKLMNOPQRSTUV`, where `W` is 0. A PPS number may have another second letter, or none; `en_IE.pps-number` draws only `A`. The number never holds a date or a sex, so `en_IE.pps-number` has no age bands: it draws the seven digits evenly.

A number drawn here may be a living person's. No issuer was found to publish a series for tests or one it never issues. `{ppsnumber()}` prints one.

## Irish phone numbers

`en_IE.phone` is a mobile number ten times as often as a fixed one, in the national form, such as `089 011 0123` for a mobile and `020 123 4567` for a fixed number. Its `national` field is that form, and its `international` field writes it with the country code and without the trunk prefix, such as `+353 89 011 0123`.

Every number lies in a range that the Commission for Communications Regulation (ComReg) reserves for drama, so none rings a real phone: a mobile number from `089 011 0000` to `089 011 0999`, and a fixed number under `020`. The ranges are from appendix 10 of ComReg's [Numbering Conditions of Use](https://www.comreg.ie/media/2024/04/ComReg-15136R4.pdf), 15/136R4 of 3 April 2024. Google's libphonenumber (9.0.46) calls nearly all the fixed ones invalid.

`en_IE.phone-mobile` draws a mobile number and `en_IE.phone-fixed` a fixed one, each in the national form. A bound number reads `national` and `international`. A bound `phone-mobile` or `phone-fixed` also reads `e164`, such as `+353890110123`, and `national-number`, such as `890110123`, as the [README](../../README.md#every-shipped-path) defines them.
