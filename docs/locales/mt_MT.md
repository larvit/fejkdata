# `mt_MT`

`mt_MT`, Maltese, carries `first-name`, `identity-card-number`, `last-name`, `person`, `sex` and `title`. `mt_MT.sex` is `mara` and `raġel`, and `mt_MT.title` is `Dr`. `{/mt_MT.person}` renders e.g. `Maria Borg`.

## Maltese names

No open table of Maltese name counts was found. Identità, which keeps the Public Registry, named the three commonest girls' and boys' names among the births of 2024 in a statement, which [MaltaToday](https://maltatoday.com.mt/news/national/133235/matteo_valentina_were_maltas_most_popular_baby_names_in_2024) reports. The statement gives no count and no last name. So both name tables are a language model's recall of names common in Malta, in the Latin alphabet with the Maltese letters `ċ`, `ġ`, `ħ` and `ż`: `first-name` holds 212 female and 209 male first names, and `last-name` 204 family names. The commoner 80 names of each list are ranked, each weighing 100000 over the square root of its rank, and the rarer ones share the weight of the 80th. These weights are estimates.

A Maltese family name is the same for a woman and a man, so `last-name` has no sex and `person` draws it whatever the first name's sex.

`mt_MT.sex` carries Malta's population on 1 January 2025 from Eurostat's table `demo_pjan`. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`title` holds `Dr`, which Maltese writes before the name of a doctor. It has no source.

## Maltese identity card numbers

`mt_MT.identity-card-number` draws a Maltese identity card number, such as `0123468M`. It is five digits of a birth registration number, the last two digits of the year the birth was registered, and a letter for the island and century: `B` for Malta and `Z` for Gozo in the 1800s, `M` and `G` in the 1900s, and `L` and `H` from 2000. That is the format the [Identity Cards Unit of Identità](https://identita.gov.mt/identity-cards-unit/faqs/) states, which has no check digit. The unit states no range for the registration number, so it is drawn from 00001 to 99999. The year of birth is taken as the year it was registered in. The unit gives no letter to the year 2000, which takes `L` or `H` here.

A number drawn here may be a living person's: Identità was not found to publish a series for tests or one it never issues. `mt_MT.identity-card-number` draws valid numbers for people born in the last hundred years, weighted by age band, on Malta or Gozo by the island's share of the people. The weights are Eurostat's counts for Malta on 1 January 2025 (tables `demo_pjan` and `demo_r_pjanaggr3`). A program showing the islands or birth years credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table and https://ec.europa.eu/eurostat/databrowser/view/demo_r_pjanaggr3/default/table, 16 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`{identitycardnumber(x,d)}` prints a number for the island `x` reads, `Malta` or `Gozo`, and the day `d` reads, written `YYYYMMDD`. [Date operands](../../README.md#date-operands) says what `d` may read and when the call prints no number. For example:

```json
{ "format": "{identitycardnumber(island,birth)}",
  "island": ["Malta", "Gozo"],
  "birth": "{born(18,64,'20060102')}" }
```

Renders e.g. `0123468G`.
