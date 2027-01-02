# `hr_HR`

`hr_HR`, Croatian, carries `first-name`, `last-name`, `oib`, `person`, `phone`, `phone-fixed`, `phone-mobile`, `sex` and `title`. `hr_HR.sex` is `žena` and `muškarac`, and `hr_HR.title` is `dr. sc.` and `dr. art.`. `{/hr_HR.person}` renders e.g. `Dušan Kasumović`.

## Croatian names

No open table of Croatian name counts was found. The Croatian Bureau of Statistics' [lookup of the 2021 Census](https://web.dzs.hr/app/imena21/default_en.aspx) answers for one name at a time and shows no count under 10, and neither the lookup nor the Bureau's 2011 files on data.gov.hr state a licence. So both name tables are a language model's recall of names common in Croatia, in the Latin alphabet: `first-name` holds 213 female and 206 male first names, and `last-name` 201 family names. The commoner 80 names of each list are ranked, each weighing 100000 over the square root of its rank, and the rarer ones share the weight of the 80th. These weights are estimates.

A Croatian family name is the same for a woman and a man, so `last-name` has no sex and `person` draws it whatever the first name's sex.

`hr_HR.sex` carries Croatia's population on 1 January 2025 from Eurostat's table `demo_pjan`. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`title` holds `dr. sc.` and `dr. art.`, weighing 9 and 1. The weights are ours. They are the abbreviations that Article 5(2) of the [Act on Academic and Professional Titles and Academic Degrees](https://narodne-novine.nn.hr/clanci/sluzbeni/2023_10_123_1695.html) says are written before the name of a doctor of science and of a doctor of arts.

## Croatian OIB

`hr_HR.oib` is a Croatian personal identification number, the OIB (osobni identifikacijski broj) that Croatia gives each person and company: 11 digits, such as `12345678903`. The first ten are random and hold no date or sex. The last is the control digit of ISO 7064 MOD 11,10 over them, the check of [python-stdnum](https://arthurdejong.org/python-stdnum/doc/stdnum.hr.oib). [Wikipedia](https://en.wikipedia.org/wiki/National_identification_number) gives the length and says the ten are random.

A number drawn here may be a living person's or a company's. No issuer was found to publish a series for tests or one it never issues, so `hr_HR.oib` draws any ten digits and the control digit that goes with them. python-stdnum accepts every number drawn. Ten digits allow about ten billion numbers, so a fixture of 100,000 rows has about a 40% chance of repeating one, and a `UNIQUE` column needs a category of your own.

`hr_HR.oib` renders the builtin `{oib()}`, which a template can call with no locale loaded.

## Croatian phone numbers

`hr_HR.phone` is a mobile number ten times as often as a fixed one, in the national form, such as `091 234 5678` for a mobile and `021 333 000` for a fixed number. Its `national` field is that form, and its `international` field writes it with the country code and without the trunk prefix, such as `+385 91 234 5678`.

A mobile number starts `091`, `092`, `095`, `098` or `099`. A fixed number is Zagreb's `01` with seven digits, such as `01 2345 678`, or a two-digit area code with six. fejkdata draws each area code as often as another and starts the number after it with 2 to 9. These are the ranges of HAKOM's numbering plan, [Narodne novine 45/2023](https://narodne-novine.nn.hr/clanci/sluzbeni/2023_04_45_783.html).

A number is valid, not real: it lies in a range of the plan, and a real subscriber may hold it. So don't call or text a drawn number.

`hr_HR.phone-mobile` draws a mobile number and `hr_HR.phone-fixed` a fixed one, each in the national form. A bound number reads `national` and `international`. A bound `phone-mobile` or `phone-fixed` also reads `e164`, such as `+385912345678`, and `national-number`, such as `912345678`, as the [README](../../README.md#every-shipped-path) defines them.
