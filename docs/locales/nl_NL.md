# `nl_NL`

`nl_NL`, Dutch, carries `bsn`, `first-name`, `last-name`, `person`, `sex` and `title`. `nl_NL.sex` is `vrouw` and `man`, and `nl_NL.title` is `bc.`, `dr.`, `drs.`, `ing.`, `ir.`, `mr.` and `prof.`, drawn whatever the sex. A title's share is an estimate. `{/nl_NL.person}` renders e.g. `Lia Beurskens`.

## Dutch citizen service numbers

`nl_NL.bsn` is a burgerservicenummer (BSN), the number the Netherlands gives each person in its personal records database: 9 digits, such as `999996769`. It passes the elfproef: its digits weighted by 9, 8, 7, 6, 5, 4, 3, 2 and -1 sum to a multiple of 11.

It draws one of the 906 numbers that begin with `99999` and pass the elfproef in the [test data set](https://www.rvig.nl/sites/default/files/2023-05/Testdataset%20testnummers%20inclusief%20omnummertabel%20GBA-V.ods) of the Netherlands identity data agency (RvIG). No real person holds one: [developer.overheid.nl](https://developer.overheid.nl/kennisbank/leidraad/privacy/bsn) says the test BSNs RvIG publishes are never issued to a person. We know of no checker that refuses one; python-stdnum's `nl.bsn`, for one, checks the digits, the length and the elfproef.

A fixture of some 35 rows starts to repeat a number, and a unique column takes at most 906 rows.

## Dutch names

`first-name` and `last-name` hold the names of the candidates in the municipal elections of 2022 and 2026, each with the number of candidates who bear it, from the candidate lists of the Electoral Council (Kiesraad), which are CC0. Rows with the same initials, last name and town count as one candidate, so a person who moved between the two elections counts twice. A first name is the name the candidate goes by, so it may be a short form such as `Jo`. Candidates are adults who stood for a council, and more of them are men than women. A name has no row where fewer than five candidates bear it, counted per sex for a first name, so a name may have a row for women, one for men, or both.

A last name is written as it follows a first name, such as `van Loo` or `de Bruijne`. Dutch capitalises the first word of a surname that follows no first name or initials, as in `mevrouw De Vries`. The last name `{p.last}` of a person bound with `{/nl_NL.person as p}` prints `de Vries` even there, and no transform capitalises it.

`nl_NL.sex` carries the Netherlands' population on 1 January 2025 from Eurostat's table `demo_pjan`. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 16 December 2026".
