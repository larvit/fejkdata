# `en_GB`

`en_GB`, British English, carries `first-name`, `last-name`, `national-insurance-number`, `person`, `phone`, `phone-fixed`, `phone-fixed-prefix`, `phone-mobile`, `phone-mobile-prefix`, `sex` and `title`. `en_GB.sex` is `female` and `male`, and `en_GB.title` is `Dr`, `Miss`, `Mr`, `Mrs` and `Ms` under the sex that bears it, with `Dr` under both. `{/en_GB.person}` renders e.g. `Esther Young`.

## British names

`first-name` holds the first names of the babies born in England and Wales from 1996 to 2025, with the counts of the [Office for National Statistics](https://www.ons.gov.uk/)' dataset [Baby names in England and Wales: from 1996](https://www.ons.gov.uk/peoplepopulationandcommunity/birthsdeathsandmarriages/livebirths/datasets/babynamesinenglandandwalesfrom1996), under the Open Government Licence v3.0. The ONS writes `[x]` for a year in which 2 or fewer babies bore the name, and the import counts that year as 0. A name's count is the sum of its years. A name that boys and girls both bear, such as `Alex`, has a row under each sex. A name that the import refuses for its shape, such as `A.J.` or `J.`, is left out.

`last-name` holds the 2,071 surnames with 10 or more entries in Scotland's 2025 registers of births, marriages and deaths, with the counts of [National Records of Scotland](https://www.nrscotland.gov.uk/)' [Most common surnames 2025](https://nrscotland.gov.uk/publications/most-common-surnames-2025/), under the Open Government Licence v3.0. These are Scotland's surnames, so Scottish surnames such as `Macdonald` weigh more than their share of the United Kingdom. The NRS folds case and writes `Mcdonald` and `O'brien`; the import writes them `McDonald` and `O'Brien`.

`en_GB.sex` carries the United Kingdom's population on 30 June 2025 from the ONS's mid-2025 population estimates, sheet MYE1. `en_GB.title` has no source: its shares are ours.

A program showing the first names or the sex counts credits "Source: Office for National Statistics licensed under the Open Government Licence v3.0", and one showing the last names credits "Source: National Records of Scotland, © Crown copyright 2026. Contains public sector information licensed under the Open Government Licence v3.0.". Each links the licence's [text](https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/).

## British national insurance number

`en_GB.national-insurance-number` is a national insurance number, such as `NK 61 68 05 B`: two prefix letters, six digits and a suffix letter from `A` to `D`, spaced as HMRC writes it. The prefix is one of `BG`, `GB`, `KN`, `NK`, `NT` and `ZZ`, which HMRC's [National Insurance Manual, NIM39110](https://www.gov.uk/hmrc-internal-manuals/national-insurance-manual/nim39110), says are not to be used, so none is a person's. The manual lists `TN` too, but employers and the DWP once used it for temporary numbers, so `en_GB.national-insurance-number` leaves it out. The six digits and the suffix are drawn evenly.

The npm package [`stdnum`](https://github.com/koblas/stdnum-js) applies HMRC's prefix rules, so it refuses every one of these numbers. A checker of the shape alone accepts them. python-stdnum has no check for national insurance numbers.

A program showing where the prefixes come from credits "Contains public sector information licensed under the Open Government Licence v3.0." and links the licence's [text](https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/).

## British phone numbers

`en_GB.phone` draws a mobile number 10 times in 11, and a fixed one otherwise. Every number lies in a range that [Ofcom](https://www.ofcom.org.uk/) keeps for [use in drama](https://www.ofcom.org.uk/phones-and-broadband/phone-numbers/numbers-for-drama), so none rings a real phone:

- fixed: `0113 496 0xxx`, `0114 496 0xxx`, `0115 496 0xxx`, `0116 496 0xxx`, `0117 496 0xxx`, `0118 496 0xxx`, `0121 496 0xxx`, `0131 496 0xxx`, `0141 496 0xxx`, `0151 496 0xxx`, `0161 496 0xxx`, `020 7946 0xxx`, `0191 498 0xxx`, `028 9649 6xxx`, `029 2018 0xxx` and `01632 960xxx`, the last with no area;
- mobile: `07700 900xxx`.

Each kind draws its ranges evenly. A number's `national` field writes it with the trunk `0`, such as `07700 900524`, and its `international` field with `+44` and without the `0`, such as `+44 7700 900379`. A bound `phone-mobile` or `phone-fixed` also reads `e164`, the international form without its spaces, such as `+447700900502`, and `national-number`, the digits after the country code, without the trunk `0`, `7700900502`. A row of `en_GB.phone-fixed-prefix` holds its range without the `0` in `ndc`, such as `113 496`, and again without the space in `ndc-digits`, `113496`. Ofcom's freephone, premium-rate and UK-wide ranges for drama are left out, since they are neither fixed nor mobile.

Ofcom's page states no licence. Ofcom offers the ranges to anyone for use in drama, and this project reads that offer as also letting it ship them as test data.
