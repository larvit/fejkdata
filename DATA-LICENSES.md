# Data licenses

Every shipped dataset, its source, its licence and the attribution it asks for. A
`data-import/` script rebuilds each sourced table, run as the README's
[Development](README.md#development) section says; a curated one is hand-written.

A heading names a dataset's first file, and a `Files:` line lists them all where they don't fit a
heading. `Rebuild:` names the script, or says the table is hand-written or curated.

Every other category is hand-written under [`data/`](data), MIT like the code.

## `bg_BG/egn.json`

- Source: the weights of its three age bands: [Eurostat](https://ec.europa.eu/eurostat)'s table
  [demo_pjan](https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table), "Population
  on 1 January by age and sex", for Bulgaria in 2025: 6,436,921 people aged 0 to 99, 1,103,110 of them
  under 18, 3,790,005 aged 18 to 64 and 1,543,806 aged 65 to 99, read on 2 December 2026
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), as Eurostat's [copyright
  notice](https://ec.europa.eu/eurostat/help/copyright-notice) states
- Attribution: "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026"
- Rebuild: hand-written

## `bg_BG/first-name.tsv`, `last-name.tsv`

- Source: a language model's recall of names common in Bulgaria. The National Statistical Institute's
  [website](https://www.nsi.bg/en) lists only the commonest names, under a licence that
  forbids derivative works, so none of its counts is used. The commoner 80 names of each list are
  ranked from the most to the least common, each with an estimated count of 100000 over the square
  root of its rank, then the rarer ones, sharing the count of the last rank. A woman's last name is
  the masculine one with an `а` added where it ends in `ов` or `ев`, and with its last letter
  changed to `а` where it ends in `ски`
- Licence: the project's own [LICENSE](LICENSE)
- Attribution: none required
- Rebuild: `data-import/names-bg.py`

## `da_DK/company.json`, `company-coined.json`, `company-word.json`

- Source: the weights of the legal forms of `company.json`: [Statistics
  Denmark](https://www.dst.dk/en/)'s table [GF15](https://www.statbank.dk/GF15), "General enterprise
  statistics", the enterprises of 2024: 132,403 sole proprietorships, 218,208 private limited
  companies (`ApS`), 30,750 public limited companies (`A/S`) and 11,679 partnerships and limited
  partnerships, which the table doesn't split, so `I/S` and `K/S` weigh 5,840 and 5,839; the name
  shapes and the two other files are a language model's recall, as no open bulk file of Danish
  company names was found, and weigh evenly
- Licence: the weights: [CC BY
  4.0](https://www.dst.dk/en/Statistik/brug-statistikken/kildeangivelse); the rest: the project's
  own [LICENSE](LICENSE)
- Attribution: "Kilde: Danmarks Statistik"
- Rebuild: hand-written

## `da_DK/first-name.tsv`, `last-name.tsv`

- Source: [Statistics Denmark](https://www.dst.dk/en/)'s ["Names in the entire
  population"](https://www.dst.dk/en/Statistik/emner/borgere/navne/navne-i-hele-befolkningen) for
  the top 20 girls' names, boys' names and last names, counts of 1 January 2026; every other name is
  a language model's recall of a name common in Denmark, as no good online source of Danish name
  counts was found: the commoner ones from the most to the least common, each with an estimated
  count of the twentieth's count times 20 over its rank, then the rarer ones in no order, sharing
  the count of the last rank
- Licence: the top 20 counts: [CC BY
  4.0](https://www.dst.dk/en/Statistik/brug-statistikken/kildeangivelse); the rest: the project's
  own [LICENSE](LICENSE)
- Attribution: "Kilde: Danmarks Statistik"
- Rebuild: `data-import/names-dk.py`

## `da_DK/month.tsv` and 19 more

- Files: `da_DK/month.tsv`, `de_DE/month.tsv`, `en_US/month.tsv`, `et_EE/month.tsv`,
  `fi_FI/month.tsv`, `fr_FR/month.tsv`, `lt_LT/month.tsv`, `lv_LV/month.tsv`, `nb_NO/month.tsv`,
  `nn_NO/month.tsv` and each `weekday.tsv` beside them
- Source: [Unicode CLDR](https://github.com/unicode-org/cldr) 48.0.0, the Danish, German, English,
  Estonian, Finnish, French, Lithuanian, Latvian, Norwegian Bokmål and Nynorsk stand-alone full
  month and weekday names, through [cldr-json](https://github.com/unicode-org/cldr-json)
- Licence: [Unicode License v3](https://www.unicode.org/license.txt)
- Attribution: "Copyright © 2015-2024 Unicode, Inc."
- Rebuild: `data-import/cldr.py`

## `da_DK/phone-fixed-prefix.tsv`, `phone-mobile-prefix.tsv`

- Source: Annex 1 of the Danish [Executive Order No. 1883 of 7 December 2020 on the Overall Danish
  Numbering
  Plan](https://en.digst.dk/media/tztputvv/executive-order-on-the-overall-danish-numbering-plan.pdf),
  in force from 21 December 2020: each three-digit prefix with a third digit other than 0, in a
  range the plan calls mainly mobile or mainly fixed; the prefixes its note lists as mobile inside
  fixed ranges are in the mobile table
- Licence: none stated, facts only; an executive order is a public act, which § 9(1) of the Danish
  Copyright Act (ophavsretsloven) excludes from copyright
- Attribution: none required
- Rebuild: `data-import/phone-dk.py`

## `da_DK/word.json` and 4 more

- Files: `da_DK/word.json`, `word-noun.tsv`, `word-verb.tsv`, `word-adj.tsv`, `word-adv.tsv` and the
  words `da_DK/sentence.json` reads
- Source: [COR₁ 1.5.1.0](https://ordregister.dk/files/cor1.5.1.0.tsv), [Dansk
  Sprognævn](https://dsn.dk/)'s central word register of Retskrivningsordbogen, less the words on
  [LDNOOBW](https://github.com/LDNOOBW/List-of-Dirty-Naughty-Obscene-and-Otherwise-Bad-Words)'s
  Danish list (CC BY 4.0)
- Licence: CC0
- Attribution: none required
- Rebuild: `data-import/word-dk.py`

## `de_AT/first-name.tsv`, `last-name.tsv`

- Source: first names: [Statistik Austria](https://www.statistik.at)'s open data
  [OGDEXT_VORNAMEN_1](https://data.statistik.gv.at/web/meta.jsp?dataset=OGDEXT_VORNAMEN_1),
  the first given names of the children born in Austria in 2010 to 2025, each name and sex with the
  sum of its rows over the years and the political districts, less the label `Mädchen`, German for
  "girl". Last names: a language model's recall of names common in Austria, as no open register
  publishes Austrian surname counts. The commoner ones come from the most to the least common, each
  with an estimated count of 100000 over the square root of its rank. The rarer ones come in no
  order and share the count of the last rank
- Licence: the first names: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), as the
  dataset's metadata page says; the last names: the project's own [LICENSE](LICENSE)
- Attribution: the first names: "Quelle: STATISTIK AUSTRIA", the licence's name with a link to its
  text, a link to the dataset, and that the rows are summed per name and sex; the last names: none
  required
- Rebuild: `data-import/names-at.py`

## `de_AT/social-insurance-number.json`

- Source: the weights of its three age bands: [Eurostat](https://ec.europa.eu/eurostat)'s table
  [demo_pjan](https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table), "Population
  on 1 January by age and sex", for Austria in 2025: 9,195,525 people aged 0 to 99, 1,580,505 of them
  under 18, 5,757,031 aged 18 to 64 and 1,857,989 aged 65 to 99
- Licence: reuse with acknowledgement of the source, as Eurostat's [copyright
  notice](https://ec.europa.eu/eurostat/help/copyright-notice) allows for statistical data, under
  the European Commission's [reuse policy](https://eur-lex.europa.eu/eli/dec/2011/833/oj)
- Attribution: "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026"
- Rebuild: hand-written

## `de_DE/company.json`, `company-coined.json`, `company-word.json`

- Source: the weights of the legal forms of `company.json`: [Destatis](https://www.destatis.de/)'
  [Statistisches Unternehmensregister, Rechtliche Einheiten nach zusammengefassten
  Rechtsformen](https://www.destatis.de/DE/Themen/Branchen-Unternehmen/Unternehmen/Unternehmensregister/Tabellen/unternehmen-rechtsformen-wz08.html),
  the legal units of 2024: 2,062,752 sole proprietors, 440,951 partnerships and 861,720
  corporations; the table doesn't split a group, so `KG` and `OHG` weigh 220,476 and 220,475, and
  `GmbH`, `UG (haftungsbeschränkt)` and `AG` weigh 287,240 each; the 178,442 units of other legal
  forms, such as associations and foundations, aren't drawn; the name shapes and the two other files
  are a language model's recall, as no open bulk file of German company names was found, and weigh
  evenly
- Licence: the weights: [Datenlizenz Deutschland – Namensnennung
  2.0](https://www.govdata.de/dl-de/by-2-0) (`dl-de/by-2-0`); the rest: the project's own
  [LICENSE](LICENSE)
- Attribution: "© Statistisches Bundesamt (Destatis), 2025", with the licence's name and link, and
  that the groups are split and the counts reduced to six legal forms
- Rebuild: hand-written

## `de_DE/first-name.tsv`, `last-name.tsv`

- Source: first names: the city of Munich's open data ["Vornamen von
  Neugeborenen"](https://opendata.muenchen.de/dataset/vornamen-von-neugeborenen), the files for 2013
  to 2025, each name and sex with the sum of the counts they publish for it; a file gives a count
  below 5 (2025: below 6) as a phrase, and a name never published as a number has no row. Last
  names: a language model's recall of names common in Germany, as no open register publishes German
  surname counts: the commoner ones from the most to the least common, each with an estimated count
  of 700000 over the square root of its rank, then the rarer ones in no order, sharing the count of
  the last rank
- Licence: the first names: [Datenlizenz Deutschland – Namensnennung
  2.0](https://www.govdata.de/dl-de/by-2-0); the last names: the project's own [LICENSE](LICENSE)
- Attribution: the first names: "Datenquelle: Landeshauptstadt München, Statistisches Amt", the
  licence's name `dl-de/by-2-0` with a link to its text, a link to the dataset, and that the files
  are summed per name and sex; the last names: none required
- Rebuild: `data-import/names-de.py`

## `de_DE/phone-fixed-prefix.tsv`, `phone-mobile-prefix.tsv`

- Source: the Bundesnetzagentur's [Zugeteilte Rufnummernblöcke (Mobile
  Dienste)](https://www.bundesnetzagentur.de/DE/Fachthemen/Telekommunikation/Nummerierung/MobileDienste/RNB_csv.csv),
  one row for each block it lists, and its
  [Vorwahlverzeichnis](https://www.bundesnetzagentur.de/DE/Fachthemen/Telekommunikation/Nummerierung/ONRufnr/_DL/Vorwahlverzeichnis_ONB.zip.zip)
  of 2022-07-27, one row for each Ortsnetzkennzahl it marks active, with its Ortsnetz; a subscriber
  number's length follows section 2.3 of Verfügung 25/2006 and sections 2.3 and 2.4 of the
  Nummernplan Mobile Dienste
- Licence: [Datenlizenz Deutschland – Namensnennung 2.0](https://www.govdata.de/dl-de/by-2-0), which
  the Bundesnetzagentur's [Impressum](https://www.bundesnetzagentur.de/impressum) gives the data it
  publishes as .xls, .xlsx and .csv
- Attribution: "Datenquelle: Bundesnetzagentur", the licence's name and link, a link to both lists,
  and that the data was changed: the lists' blocks and codes are rewritten as rows
- Rebuild: `data-import/phone-de.py`

## `de_DE/word.json` and 4 more

- Files: `de_DE/word.json`, `word-noun.tsv`, `word-verb.tsv`, `word-adj.tsv`, `word-adv.tsv` and the
  words `de_DE/sentence.json` reads
- Source: [Wikidata's
  lexemes](https://dumps.wikimedia.org/wikidatawiki/entities/latest-lexemes.json.gz), those in
  German, as the dump of 11 November 2026 held them, less the words on
  [LDNOOBW](https://github.com/LDNOOBW/List-of-Dirty-Naughty-Obscene-and-Otherwise-Bad-Words)'s
  German list (CC BY 4.0)
- Licence: CC0
- Attribution: none required
- Rebuild: `data-import/word-de.py`

## `cs_CZ/first-name.tsv`, `last-name.tsv`

- Source: a language model's recall of names common in Czechia, written in Czech letters. The
  Ministry of the Interior's population-register counts of 2017 state no licence, so none of them
  is used. The Ministry's page now says it may not publish statistics. The Czech Statistical Office
  has no table of names. The commoner 80 names of each list are ranked from the most to the least
  common, each with an estimated count of 100000 over the square root of its rank. The rarer ones
  share the count of the last rank. A last name has a row under each sex, as
  `data-import/names-cz.py` writes them. A name in `-ý` ends in `-á` for a woman, one in `-něk` in
  `-ňková`, one in `-ek` in `-ková`, and one in `-a` in `-ová` in place of the `-a`. A name in `-í`
  is the same for both. `Němec` is `Němcová`, and any other name in a consonant takes `-ová`
- Licence: the project's own [LICENSE](LICENSE)
- Attribution: none required
- Rebuild: `data-import/names-cz.py`

## `cs_CZ/rodne-cislo.json`

- Source: the weights of its three age bands: [Eurostat](https://ec.europa.eu/eurostat)'s table
  [demo_pjan](https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table), "Population
  on 1 January by age and sex", for Czechia in 2025: 10,908,523 people aged 0 to 99, 2,070,933 of them
  under 18, 6,582,680 aged 18 to 64 and 2,254,910 aged 65 to 99, read on 3 December 2026
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), as Eurostat's [copyright
  notice](https://ec.europa.eu/eurostat/help/copyright-notice) states
- Attribution: "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026"
- Rebuild: hand-written

## `el_CY/first-name.tsv`, `last-name.tsv`

- Source: a language model's recall of names common among Greek Cypriots, written in Greek letters.
  The project found no open bulk file of name counts from the Statistical Service of Cyprus, so none
  is used. The commoner 80 names of each list are ranked from the most to the least common, each with
  an estimated count of 100000 over the square root of its rank, then the rarer ones, sharing the
  count of the last rank. A last name has a row under each sex: a name that ends in `-όπουλος`,
  `-ιδης`, `-αδης` (with or without an accent) or `-άκης` has a feminine form, written by
  `data-import/greek_last_names.py`, and any other name that doesn't end in `ς`, or ends in `ους`,
  such as `Γεωργίου`, is the same for both sexes
- Licence: the project's own [LICENSE](LICENSE)
- Attribution: none required
- Rebuild: `data-import/names-cy.py`

## `el_GR/amka.json`

- Source: the weights of its three age bands: [Eurostat](https://ec.europa.eu/eurostat)'s table
  [demo_pjan](https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table), "Population
  on 1 January by age and sex", for Greece in 2025: 10,367,866 people aged 0 to 99, 1,667,140 of them
  under 18, 6,244,535 aged 18 to 64 and 2,456,191 aged 65 to 99, read on 3 December 2026
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), as Eurostat's [copyright
  notice](https://ec.europa.eu/eurostat/help/copyright-notice) states
- Attribution: "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026"
- Rebuild: hand-written

## `el_GR/first-name.tsv`, `last-name.tsv`

- Source: a language model's recall of names common in Greece, written in Greek letters.
  The project found no table of Greek name counts under an open licence, so none is used.
  The commoner 80 names of each list are ranked from the most to the least common, each with an
  estimated count of 100000 over the square root of its rank, then the rarer ones, sharing the count
  of the last rank. A last name has a row under each sex: a name that ends in `-ος`,
  `-ης` or `-ας` (with or without an accent) has a feminine form, written by
  `data-import/greek_last_names.py`, and any other name that doesn't end in `ς`, or ends in `ους`,
  such as `Γεωργίου`, is the same for both sexes
- Licence: the project's own [LICENSE](LICENSE)
- Attribution: none required
- Rebuild: `data-import/names-gr.py`

## `en_GB/first-name.tsv`, `last-name.tsv`

- Source: first names: the [Office for National Statistics](https://www.ons.gov.uk/)' dataset
  [Baby names in England and Wales: from 1996](https://www.ons.gov.uk/peoplepopulationandcommunity/birthsdeathsandmarriages/livebirths/datasets/babynamesinenglandandwalesfrom1996),
  its Table_1 (girls) and Table_2 (boys), summed per name and sex over the years 1996 to 2025. A
  year the ONS writes as `[x]` counts as 0. Last names: [National Records of Scotland](https://www.nrscotland.gov.uk/)'
  [Most common surnames 2025](https://nrscotland.gov.uk/publications/most-common-surnames-2025/), its
  sheet "All Surnames for 2025": the surnames with 10 or more entries in Scotland's 2025 registers of
  births, marriages and deaths, with a capital written after a leading `Mc` or `O'`
- Licence: [Open Government Licence v3.0](https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/)
- Attribution: "Source: Office for National Statistics licensed under the Open Government Licence
  v3.0" for the first names. For the last names it is "Source: National Records of Scotland, ©
  Crown copyright 2026." and then "Contains public sector information licensed under the Open
  Government Licence v3.0.", the sentence the licence asks for where NRS states no credit of its
  own. Each credit links the licence's text
- Rebuild: `data-import/names-gb.py`

## `en_GB/national-insurance-number.json`

- Source: HMRC's [National Insurance Manual, NIM39110](https://www.gov.uk/hmrc-internal-manuals/national-insurance-manual/nim39110):
  the shape of a number and the prefixes `BG`, `GB`, `KN`, `NK`, `NT` and `ZZ`, which it says are not
  to be used
- Licence: [Open Government Licence v3.0](https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/)
- Attribution: "Contains public sector information licensed under the Open Government Licence v3.0.",
  with a link to the licence's text
- Rebuild: hand-written

## `en_GB/phone-fixed-prefix.tsv`, `phone-mobile-prefix.tsv`

- Source: [Ofcom](https://www.ofcom.org.uk/)'s page [Numbers for drama](https://www.ofcom.org.uk/phones-and-broadband/phone-numbers/numbers-for-drama),
  last updated 11 May 2023: the geographic ranges of Leeds, Sheffield, Nottingham, Leicester,
  Bristol, Reading, Birmingham, Edinburgh, Glasgow, Liverpool, Manchester, London,
  Tyneside/Durham/Sunderland, Northern Ireland and Cardiff, the range `01632 960000` to `960999`
  with no area, which are the fixed table, and the mobile range `07700 900000` to `900999`, which
  is the mobile one
- Licence: none stated on the page. The ranges are facts that Ofcom offers anyone for use in drama,
  and this project reads that offer as also letting it ship them as test data; that reading is
  ours, not Ofcom's
- Attribution: none required
- Rebuild: hand-written, 17 rows

## `en_IE/first-name.tsv`, `last-name.tsv`

- Source: the [Central Statistics Office](https://www.cso.ie/en/)'s open data, through its PxStat
  tables. First names: VSA50 and VSA60, the names of the boys and of the girls in Ireland, listed in
  a year where 3 or more babies bore the name, summed per name and sex over the years 1964 to 2025.
  Last names: VSA110, the surnames of the babies in Ireland, listed in a year where 10 or more bore
  the surname, summed over 2023, 2024 and 2025
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
- Attribution: "Source: Central Statistics Office, Ireland", the licence's name with a link to its
  text, and that the counts are summed over the years
- Rebuild: `data-import/names-ie.py`

## `en_US/first-name.tsv`

- Source: [SSA](https://www.ssa.gov/oact/babynames/) baby names, births 1930 to 2020, through
  [hackerb9/ssa-baby-names](https://github.com/hackerb9/ssa-baby-names); a name stays under each sex
  if at least 50 children got it in those years
- Licence: public domain
- Attribution: none required
- Rebuild: `data-import/names-us.py`

## `en_US/ein-prefix.tsv`

- Source: the IRS's [valid EIN prefixes](https://www.irs.gov/businesses/small-businesses-self-employed/how-eins-are-assigned-and-valid-ein-prefixes),
  read 2026-11-30: each prefix any of its campus rows lists, 83 in all
- Licence: [public domain](https://www.usa.gov/government-works)
- Attribution: none required
- Rebuild: hand-written

## `en_US/last-name.tsv`

- Source: Census Bureau surnames occurring 100 or more times, 2010; the script keeps those borne by
  at least 500 people. The Census writes them in letters alone. The script tries a name with an
  apostrophe, a space, a full stop or a capital after a particle such as `O` or `Mac`. It spells it
  as `O'Brien` where [Wikidata](https://www.wikidata.org/) lists at least 5 people of United States
  citizenship with their family name spelled so, and they are more than half of the people it lists
  under any of the forms tried, as Wikidata stood on 27 November 2026
- Licence: public domain, and CC0 for the spellings
- Attribution: none required
- Rebuild: `data-import/names-us.py`

## `en_US/phone-area.tsv`

- Source: the 378 geographic area codes of the US that the North American Numbering Plan Administration
  (NANPA) lists in service in its [NPA database](https://nanpa.com/reports/npa-reports), file date
  2026-11-30: each row whose country is `US`, whose use is `G` and whose in-service flag is `Y`
- Licence: none stated, facts only; the pages that offer the database state no terms of use
- Attribution: none required
- Rebuild: `data-import/phone-us.py`

## `en_US/word.json` and 4 more

- Files: `en_US/word.json`, `word-noun.tsv`, `word-verb.tsv`, `word-adj.tsv`, `word-adv.tsv` and the
  words `en_US/sentence.json` reads
- Source: [WordNet 3.0](https://wordnet.princeton.edu/)'s index files, less the words on
  [LDNOOBW](https://github.com/LDNOOBW/List-of-Dirty-Naughty-Obscene-and-Otherwise-Bad-Words)'s
  English list (CC BY 4.0), and the words whose every sense is in WordNet's usage domains of
  disparagement, ethnic slurs or obscenity
- Licence: [WordNet License](https://wordnet.princeton.edu/license-and-commercial-use)
- Attribution: its notice and disclaimer on every copy: `en_US/WORDNET-LICENSE.txt` holds them, the
  `en_US` module embeds the file, and the release archives and packages carry it
- Rebuild: `data-import/word-us.py`

## `es_ES/first-name.tsv`, `last-name.tsv`

- Source: the [Instituto Nacional de Estadística](https://www.ine.es/) (INE),
  [nombres_por_edad_media.xlsx](https://www.ine.es/daco/daco42/nombyapel/nombres_por_edad_media.xlsx),
  the people of each sex bearing each name on 1 January 2025, and
  [apellidos_frecuencia.xls](https://www.ine.es/daco/daco42/nombyapel/apellidos_frecuencia.xls), the
  people bearing each name as their first surname on the same day, both published on 23 April 2026
  and read on 16 December 2026. The accents are those of
  [Wikidata](https://www.wikidata.org/)'s name items, counted over the people of Spanish
  citizenship, under CC0
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), as INE's [legal
  notice](https://www.ine.es/aviso_legal) states
- Attribution: "Elaboración propia con datos extraídos del sitio web del INE: www.ine.es"
- Rebuild: `data-import/names-es.py`

## `et_EE/company.json`, `company-coined.json`, `company-coined.tsv`, `company-word.json`, `company-word.tsv`

- Source: the [e-Business Register](https://avaandmed.ariregister.rik.ee/en)'s basic data
  (`ettevotja_rekvisiidid__lihtandmed.csv.zip`) of 19 November 2026, published by the Centre of
  Registers and Information Systems (RIK), the businesses whose `ettevotja_staatus` is `R`, entered
  into the register. `company.json` weighs a legal form by the businesses of its
  `ettevotja_oiguslik_vorm`: 288,168 of `Osaühing` (`OÜ`), 24,541 of `Füüsilisest isikust ettevõtja`
  (`FIE`), 3,514 of `Usaldusühing` (`UÜ`), 1,901 of `Aktsiaselts` (`AS`) and 1,028 of `Täisühing`
  (`TÜ`). The businesses of every other form aren't drawn, such as the 25,657 of `Korteriühistu` and
  the 22,772 of `Mittetulundusühing`. The shapes of a form's names, where they place the form, the
  trade words and the words of `company-coined.tsv` come from the `nimi` of those businesses. The
  tables hold single words with their counts.
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), which the register's [terms of
  service](https://avaandmed.ariregister.rik.ee/en/terms-service) link as its licence information
- Attribution: "Source: e-Business Register, Centre of Registers and Information Systems (RIK)",
  with the licence's name and link, and that the data is reduced to five legal forms and derived
  from the register's names
- Rebuild: `data-import/company-ee.py`

## `et_EE/first-name.tsv`, `last-name.tsv`

- Source: a language model's recall of names common in Estonia. Statistics Estonia's [name
  statistics](https://www.stat.ee/nimed/) are CC BY-SA 4.0, which the project took no data under when
  this table was built, so none of its counts is used yet. The commoner names of each list are ranked
  from the most to the least common, each with an estimated count of 100000 over the square root of its
  rank, then the rarer ones, sharing the count of the last rank. A
  woman's last name is the masculine one with an `a` added where a Russian name ends in `ov` or `ev`
- Licence: the project's own [LICENSE](LICENSE)
- Attribution: none required
- Rebuild: `data-import/names-ee.py`

## `et_EE/isikukood.json`

- Source: the weights of its three age bands: [Statistics Estonia](https://andmed.stat.ee/en/stat)'s
  table RV0240, "Population by sex, age and place of residence, 1 January", for 2026: 1,360,490
  people aged 0 to 99, 254,482 of them under 18, 815,319 aged 18 to 64 and 290,689 aged 65 to 99
- Licence: [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/), as Statistics Estonia's
  [principles of dissemination](https://stat.ee/en/statistics-estonia/about-us/strategy/principles-dissemination-official-statistics)
  state for its open data
- Attribution: "Source: Statistics Estonia"
- Rebuild: hand-written

## `et_EE/phone.json`

- Source: the Annex to the Estonian numbering plan, regulation no. 25 of 21 May 2018 of the
  Minister of Entrepreneurship and Information Technology (Eesti numeratsiooniplaan), in the text
  of the ministry's draft amending it in February 2024: the eight-digit mobile numbers starting
  with 5, and the seven-digit fixed numbers starting with 32, 33, 35, 38, 39, 43 to 48, 60 to 68,
  71 to 79 or 88
- Licence: none stated, facts only; a regulation is a legislative act, which section 5 of the Estonian
  Copyright Act (autoriõiguse seadus) excludes from copyright
- Attribution: none required
- Rebuild: curated

## `et_EE/word.json` and 4 more

- Files: `et_EE/word.json`, `word-noun.tsv`, `word-verb.tsv`, `word-adj.tsv`, `word-adv.tsv` and the
  words `et_EE/sentence.json` reads
- Source: [Wikidata's
  lexemes](https://dumps.wikimedia.org/wikidatawiki/entities/latest-lexemes.json.gz), those in
  Estonian, as the dump of 18 November 2026 held them: the nouns, verbs, adjectives and adverbs whose
  lemma is lower-case letters alone, each noun with its nominative plural
- Licence: CC0
- Attribution: none required
- Rebuild: `data-import/word-et.py`

## `fi_FI/company.json`, `company-coined.json`, `company-word.json`

- Source: the weights of the legal forms of `company.json`: [Statistics
  Finland](https://stat.fi/en)'s table
  [13w6](https://pxdata.stat.fi/PxWeb/pxweb/fi/StatFin/StatFin__yrti/statfin_yrti_pxt_13w6.px/),
  "Yritykset toimialoittain ja oikeudellisen muodon mukaan (oikeudellinen yksikkö)", the enterprises
  of 2024: 295,203 natural persons, 240,524 limited companies (`Oy`), 13,356 limited partnerships
  (`Ky`), 4,726 general partnerships (`Ay`) and 2,811 co-operatives (`osk`); the name shapes and the
  two other files are a language model's recall, as no open bulk file of Finnish company names was
  found, and weigh evenly
- Licence: the weights: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/); the rest: the
  project's own [LICENSE](LICENSE)
- Attribution: "Source: Statistics Finland"
- Rebuild: hand-written

## `fi_FI/first-name.tsv`, `last-name.tsv`

- Source: the Digital and Population Data Services Agency ([DVV](https://dvv.fi/en))'s [name
  statistics](https://avoindata.suomi.fi/data/en_GB/dataset/57282ad6-3ab1-48fb-983a-8aba5ff8d29a) of
  4 August 2026: the sheets `Miehet ens` and `Naiset ens` of the Etunimitilasto and `Nimet` of the
  Sukunimitilasto, the Finnish citizens bearing each first given name and last name, for each
  first name borne by at least 5 citizens and each last name the sheet lists
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
- Attribution: "Lähde: Digi- ja väestötietovirasto"
- Rebuild: `data-import/names-fi.py`

## `fi_FI/henkilotunnus.json`

- Source: the weights of its two age bands: [Statistics Finland](https://stat.fi/en)'s ["Finland in
  Figures
  2026"](https://stat.fi/en/news/Finland-in-Figures-2026-ageing-Finland-is-visible-in-numbers) of 11
  June 2026, a population of 5,652,881 at the end of 2025, 1,347,494 of them aged 65 or over
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
- Attribution: "Source: Statistics Finland"
- Rebuild: hand-written

## `fi_FI/phone-fixed-prefix.tsv`, `phone-mobile-prefix.tsv`, `phone-subscriber.json`

- Source: Annex 1 and Table 1 of the Finnish Transport and Communications Agency
  ([Traficom](https://www.traficom.fi/en))'s [Regulation 32 V/2025 M on public telephone network
  numbering](https://www.traficom.fi/sites/default/files/media/regulation/M_32_V_2025_EN_0.pdf), in
  force from 2 June 2025: the 13 area codes of the telecommunications areas, the mobile area codes
  whose row says `No` under Available ranges, and the lengths of a national number, the digits after
  the 0 counting the area code: 7 to 9 for a fixed number and 8 to 10 for a mobile one, and the
  subscriber first digit 2 to 8 of section 11
- Licence: none stated, facts only; a regulation of an authority is an official document, which
  section 9 of the Finnish Copyright Act (tekijänoikeuslaki 404/1961) excludes from copyright
- Attribution: none required
- Rebuild: curated

## `fi_FI/word.json` and 4 more

- Files: `fi_FI/word.json`, `word-noun.tsv`, `word-verb.tsv`, `word-adj.tsv`, `word-adv.tsv` and the
  words `fi_FI/sentence.json` reads
- Source: [Nykysuomen sanalista
  2024](https://kotus.fi/sanakirjat/kielitoimiston-sanakirja/nykysuomen-sana-aineistot/nykysuomen-sanalista/),
  from the Institute for the Languages of Finland ([Kotus](https://kotus.fi/en)), less the words on
  [LDNOOBW](https://github.com/LDNOOBW/List-of-Dirty-Naughty-Obscene-and-Otherwise-Bad-Words)'s
  Finnish list (CC BY 4.0)
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
- Attribution: "Kotimaisten kielten keskus: Nykysuomen sanalista 2024, CC BY 4.0"
- Rebuild: `data-import/word-fi.py`

## `fr_FR/birth-country.tsv`

- Source: INSEE's [Code officiel géographique 2025](https://www.insee.fr/fr/information/8377162),
  the file of countries and territories abroad (`v_pays_territoire_2025.csv`): each code and name
  but France's
- Licence: [Licence Ouverte / Open Licence 2.0](https://www.data.gouv.fr/pages/legal/licences/etalab-2-0),
  as INSEE's [conditions of reuse](https://www.insee.fr/fr/information/2008466) state
- Attribution: "Source : Insee, Code officiel géographique au 1er janvier 2025, 04/03/2025"
- Rebuild: `data-import/birth-country-fr.py`

## `fr_FR/company.json`, `company-coined.json`, `company-coined.tsv`, `company-word.json`, `company-word.tsv`

- Source: INSEE's [Base Sirene des entreprises et de leurs
  établissements](https://www.data.gouv.fr/datasets/base-sirene-des-entreprises-et-de-leurs-etablissements-siren-siret/),
  file `StockUniteLegale` of 1 November 2026, the legal units whose `etatAdministratifUniteLegale`
  is `A`. `company.json` weighs a legal form by the units of its `categorieJuridiqueUniteLegale`:
  7,845,810 of `1000` (`EI`), 2,226,407 of `5499` (`SARL`, which files the `EURL`), 1,839,229 of
  `5710` (`SAS`, which files the `SASU`), 99,237 of `5202` (`SNC`), and 68,436 of `5599` and `5699`
  together (`SA`). The units of every other category aren't drawn, such as the 1,908,566 SCI
  (`6540`) and the 1,252,322 associations (`9220`). The shapes of a form's names, the 120 commonest
  trade words and the roots in the two other tables come from the `denominationUniteLegale` of those
  units, which Sirene writes in capitals without accents. The tables hold single words with their
  counts, never a unit's whole name. The accents of the trade words and of the commoner roots are
  written by hand.
- Licence: [Licence Ouverte / Open Licence
  2.0](https://www.data.gouv.fr/pages/legal/licences/etalab-2-0), as the dataset's page on
  data.gouv.fr states
- Attribution: "Source : Insee, Sirene, StockUniteLegale, 1er novembre 2026", with the licence's
  name and link, and that the data is reduced to five legal forms and derived from the register's
  names
- Rebuild: `data-import/company-fr.py`

## `fo_FO/first-name.tsv`, `last-name.tsv`

- Source: [Statistics Faroe Islands](https://hagstova.fo/en) (Hagstova Føroya), the tables its
  [page of names](https://hagstova.fo/en/population/population/names) embeds, of the commonest
  given names and surnames in 2023, read on 16 December 2026; the other names are a language
  model's recall of names common in the Faroe Islands, and their counts are estimates
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
- Attribution: "Statistics Faroe Islands"
- Rebuild: `data-import/names-fo.py`

## `fo_FO/ptal.json`

- Source: the weights of its three age bands: [Statistics Faroe Islands](https://hagstova.fo/en)
  (Hagstova Føroya), the table "Population, Jan by sex, age and year" that its [page of
  population](https://hagstova.fo/en/population/population/population) embeds, on 1 January 2024:
  54,465 people aged 0 to 99, 14,766 of them aged 0 to 19, 29,699 aged 20 to 64 and 10,000 aged 65
  to 99, read on 17 December 2026
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
- Attribution: "Statistics Faroe Islands"
- Rebuild: hand-written

## `fr_FR/first-name.tsv`, `last-name.tsv`

- Source: INSEE's open files. First names: the ["Fichier des
  prénoms"](https://www.insee.fr/fr/statistiques/8205621) (`prenoms-2023-nat`), the births of 1944 to
  2023 summed per first name and sex, for each name that at least 5 children got; INSEE groups the names
  it doesn't publish under `_PRENOMS_RARES`, and the script drops that group and the rows without a
  year. Last names: the ["Fichier des noms"](https://www.insee.fr/fr/statistiques/3536630)
  (`noms2008nat`), the births of 1891 to 2000 summed over their decades, for each name borne by at
  least 200 people; INSEE writes them in capitals without accents. The script adds accents one at a
  time. It adds one where [Wikidata](https://www.wikidata.org/) lists at least 5 people of French
  citizenship with their family name spelled so, and they are more than half of the people it lists
  under any of the forms tried, as Wikidata stood on 27 November 2026.
- Licence: [Licence Ouverte / Open Licence 2.0](https://www.data.gouv.fr/pages/legal/licences/etalab-2-0),
  as INSEE's [conditions of reuse](https://www.insee.fr/fr/information/2008466) state; CC0 for the accents
- Attribution: "Source : Insee, Fichier des prénoms, 08/07/2024" and "Source : Insee, Fichier des noms
  de famille, 22/05/2018": INSEE's conditions ask for the date of the data's last update
- Rebuild: `data-import/names-fr.py`

## `fr_FR/nir.json`

- Source: the weights of its three age bands: [INSEE](https://www.insee.fr/fr/statistiques/8721185)'s
  "Bilan démographique 2025", table "Population au 1er janvier par sexe et âge détaillé", the
  population of France on 1 January 2026: 69,081,996 people, 13,852,666 of them under 18, 39,890,078
  aged 18 to 64 and 15,339,252 aged 65 or over
- Licence: [Licence Ouverte / Open Licence 2.0](https://www.data.gouv.fr/pages/legal/licences/etalab-2-0),
  as INSEE's [conditions of reuse](https://www.insee.fr/fr/information/2008466) state
- Attribution: "Source : Insee, Bilan démographique 2025"
- Rebuild: hand-written

## `fr_FR/phone-fixed-prefix.tsv`, `phone-mobile-prefix.tsv`

- Source: the Arcep's [plan national de numérotation, version of 1 January
  2026](https://www.arcep.fr/uploads/tx_gsavis/25-2215.pdf), Annex 1 to decision No. 2018-0881 as decision
  No. 2025-2215 amends it, section 2.5 "Numéros pour œuvres audiovisuelles": the six roots `01 99 00`,
  `02 61 91`, `03 53 01`, `04 65 71`, `05 36 49` and `06 39 98`, which the plan says may be used as
  telephone numbers in fiction; the first five are the fixed table and `06 39 98` the mobile one
- Licence: none stated for the decision. The six roots are facts that the plan itself offers anyone
  for use in fiction. The Arcep's [legal notice](https://www.arcep.fr/mentions-legales.html) allows
  reproducing its pages whole with the source and date, and bars using their information for
  commercial or advertising ends. The table reproduces no page, and this project reads the plan's
  permission as covering the roots; that reading is ours, not the Arcep's
- Attribution: none required
- Rebuild: hand-written, six rows

## `fr_FR/word.json` and 4 more

- Files: `fr_FR/word.json`, `word-noun.tsv`, `word-verb.tsv`, `word-adj.tsv`, `word-adv.tsv` and the
  words `fr_FR/sentence.json` reads
- Source: [kaikki.org's French
  dictionary](https://kaikki.org/dictionary/French/kaikki.org-dictionary-French.jsonl), extracted on 30
  October 2026 from the dump of 1 October 2026 of the English [Wiktionary](https://en.wiktionary.org/)
  by [wiktextract](https://github.com/tatuylonen/wiktextract): the French nouns, verbs, adjectives and
  adverbs that are headwords in lower-case letters alone, not inflected forms or variants of another
  entry, each noun with its first plural, or itself where it is invariable
- Licence: [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/); Wiktionary's text is also
  under the GFDL, and the project takes it under CC BY-SA 4.0
- Attribution: "Wiktionary contributors", the licence's name and link, a link to
  [en.wiktionary.org](https://en.wiktionary.org/), and that the data was changed: the entries are
  reduced to a word and a plural. A program showing or passing on the words shares any change to them
  under CC BY-SA 4.0
- Rebuild: `data-import/word-fr.py`

## `fr_LU/first-name.tsv`, `last-name.tsv`

- Source, first names: the national register's (Registre national des personnes physiques) list
  [Prénoms les plus donnés au Luxembourg](https://data.public.lu/fr/datasets/prenoms-les-plus-donnes-au-luxembourg/),
  the names most given in 2020, 103 entries, 49 men's and 54 women's, in one order with no count. A
  sex's names rank among that sex's. Every other first name is a language model's recall of a name
  common in Luxembourg, as the register publishes no more: the commoner ones are ranked on after the
  published ones, then the rarer ones, sharing the last rank's weight. A name of rank `r` weighs an
  estimated 100000 over the square root of `r`
- Source, last names: a language model's recall of names common in Luxembourg, as no open file of
  them was found. The commoner names are ranked and weigh as the first names do, then the rarer ones,
  sharing the last rank's weight
- Licence: CC0 1.0 for the published list; the project's own [LICENSE](LICENSE) for the recalled
  names and the estimated weights
- Attribution: none required
- Rebuild: `data-import/names-lu.py`

## `fr_LU/national-identification-number.json`

- Source: the weights of its three age bands: [Eurostat](https://ec.europa.eu/eurostat)'s table
  [demo_pjan](https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table), "Population
  on 1 January by age and sex", for Luxembourg in 2025: 681,860 people aged 0 to 99, 128,345 of them
  under 18, 449,739 aged 18 to 64 and 103,776 aged 65 to 99, read on 8 December 2026
- Licence: reuse with acknowledgement of the source, as Eurostat's [copyright
  notice](https://ec.europa.eu/eurostat/help/copyright-notice) allows for statistical data, under
  the European Commission's [reuse policy](https://eur-lex.europa.eu/eli/dec/2011/833/oj)
- Attribution: "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 8 December 2026"
- Rebuild: hand-written

## `geo/DE/region.tsv`, `municipality.tsv`, `locality.tsv`, `postal-code.tsv`

- Source: [GeoNames](https://www.geonames.org/)' [Postleitzahlen of
  Germany](https://download.geonames.org/export/zip/DE.zip), read for every row that names a Land
  and has an accuracy, which is GeoNames' measure of how exactly it knows the point: the Land in
  German as ISO 3166-2:DE names it, the place name within the Kreis, and its point as the mean of
  its rows' points; Hamburg and Berlin are one place each; GeoNames publishes no population
- Source, the Kreis names: Destatis'
  [Gemeindeverzeichnis](https://www.destatis.de/DE/Themen/Laender-Regionen/Regionales/Gemeindeverzeichnis/_inhalt.html)
  (GV100AD, 31 December 2025), read by the Kreis's code: the name it gives, without what follows a
  comma, such as `, Stadt`, and with the kind of Kreis put first, as Destatis' Textkennzeichen, its
  code for the kind, gives it, unless the name says it already
- Source, the people: the same file's Gemeinde lines, whose field "Bevölkerung, insgesamt" counts
  the people of each Gemeinde on 31 December 2025, by the 2022 census (the file's `Hinweise.txt`
  says so). A Kreis weighs the people of its Gemeinden and a Land the sum of its Kreise's. A
  locality weighs the people of the Gemeinde of its name in its Kreis, with Gemeinden of one name
  added. A Gemeinde's name is what comes before its first comma or slash; a place whose name has
  the bracket too matches a Gemeinde of that name, and any other place matches it without the
  bracket. A place without a Gemeinde of its name shares what its Kreis has left once the people of
  the places that have one are taken away, by its postal codes. Every place weighs at least one
- Licence: GeoNames: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/); Destatis:
  [Datenlizenz Deutschland – Namensnennung 2.0](https://www.govdata.de/dl-de/by-2-0)
  (`dl-de/by-2-0`)
- Attribution: "Postal codes from GeoNames, www.geonames.org"; "© Statistisches Bundesamt
  (Destatis), 2026", with the licence's name and link, and that the kind is added to a Kreis's
  name, that what follows a comma is dropped, and that a place's weight is Destatis' count of its
  Gemeinde's people or a share of what its Kreis has left
- Rebuild: `data-import/geo-de.py`

## `geo/DE/street.tsv`

- Source: [OpenStreetMap](https://www.openstreetmap.org/)'s German streets, as
  [OpenPLZ](https://www.openplzapi.org/)'s
  [`streets.updated.csv`](https://github.com/openpotato/openplzapi.data/blob/main/src/de/osm/streets.updated.csv)
  extracts them, fetched on 1 December 2026: each street's name, read with `Str.` spelled out as
  `Straße`, and its postal code, Gemeinde, borough and suburb. The Gemeinde, borough, suburb and
  postal code place a street in a locality of `geo/DE/locality.tsv`, and the street gets one row
  for each postal code it runs under there. A name with a quotation mark, a bracket, a colon or a
  mark that joins two names is left out, as is a mapper's note, a cycle route, an access road or
  a numbered section of a road, and so is a street that fits no place. A place ships a tenth of
  its street names, at least ten or all it has, the names the extract lists most often in it
  first, each with all its postal codes, and every row of a place weighs the same. A place with
  no street is left out of `locality.tsv` and `postal-code.tsv`
- Licence: [Open Database License 1.0](https://opendatacommons.org/licenses/odbl/1-0/) (ODbL),
  share-alike: a database made from the table stays under the ODbL
- Attribution: "© OpenStreetMap contributors", with the licence's name and link
- Rebuild: `data-import/geo-de.py`

## The house-number weights of `geo/DE/address.json`

- Source: hand-written; the weights of the house-number lengths are estimates
- Licence: the project's own [LICENSE](LICENSE)
- Attribution: none required
- Rebuild: hand-written

## `geo/DK/locality.tsv` and 3 more

- Files: `geo/DK/locality.tsv`, `postal-code.tsv`, `street.tsv`, and the house-number weights of
  `address.json`
- Source: [Danmarks
  Adresseregister](https://datafordeler.dk/dataoversigt/danmarks-adresseregister-dar/) (DAR), read
  through Datafordeleren on 2026-11-08 for every house number in force: each postdistrikt with its
  kommune, its postnumre and streets with their addresses, and how many house numbers have each
  length, with a letter or without; each postdistrikt's point is the mean of
  [GeoNames](https://www.geonames.org/)' points for its postnumre, and its population is its
  kommune's in [Statistics Denmark](https://www.dst.dk/en/)'s table
  [FOLK1A](https://www.statbank.dk/FOLK1A), shared out over the kommune's postdistrikter by their
  addresses
- Licence: DAR: [CC BY
  4.0](https://datafordeler.dk/vejledning/brugervilkaar/danmarks-adresseregister-dar/); GeoNames and
  Statistics Denmark: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
- Attribution: Klimadatastyrelsen credited; "Postal codes from GeoNames, www.geonames.org"; "Kilde:
  Danmarks Statistik"
- Rebuild: `data-import/geo-dk.py`

## `geo/DK/region.tsv`, `municipality.tsv`

- Source: [Statistics Denmark](https://www.dst.dk/en/)'s NUTS classification of regions and
  kommuner, and its table [FOLK1A](https://www.statbank.dk/FOLK1A), population in the latest
  quarter, 2026K3
- Licence: [CC BY 4.0](https://www.dst.dk/en/Statistik/brug-statistikken/kildeangivelse)
- Attribution: "Kilde: Danmarks Statistik"
- Rebuild: `data-import/geo-dk.py`

## `geo/EE/region.tsv` and 5 more

- Files: `geo/EE/region.tsv`, `municipality.tsv`, `locality.tsv`, `postal-code.tsv`, `street.tsv`,
  and the house-number weights of `address.json`
- Source: the Estonian Land and Spatial Development Board, [Maa- ja
  Ruumiamet](https://geoportaal.maaruum.ee/). Its [file of postal
  codes](https://geoportaal.maaruum.ee/docs/aadress/sihtnumbrid.zip) of 5 November 2026 lists every
  address of the address data system, ADS, with its sihtnumber, its near and full address and a
  point. It gives each locality's postal codes and streets, each weighted by its addresses, and the
  locality's own addresses. A locality's point is the mean of its addresses' points. The file
  also gives how often a house number has one to three digits, bare or with a letter. The board's [settlement
  units](https://geoportaal.maaruum.ee/est/ruumiandmed/haldus-ja-asustusjaotus-p119.html), the file
  `asustusyksus_shp.zip` exported 1 November 2026, give each asustusüksus, vald or linn and maakond
  its name and its EHAK code. A linnaosa is summed into its linn, and a locality with no street is
  dropped. [Statistics Estonia](https://andmed.stat.ee/en/stat)'s table RL21003, the census of 31
  December 2021, gives each settlement's people. A locality weighs its own count, and a municipality
  and a region the sum of their settlements'. A settlement is matched by its EHAK code, or else
  by its name within its maakond. A
  count the census withholds, one under three, is taken as 2. Four localities formed since the
  census weigh estimates, a language model's guesses: Keskküla 90, Kohtla-Uueküla 60, Koplimetsa
  küla 150 and Raadi alev 3,000
- Licence: the address data is [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/), as its
  [metadata
  record](https://metadata.geoportaal.ee/geonetwork/srv/api/records/b0bd266e-b4c6-45db-b7ea-f47486b6258b)
  states. The settlement units' licence was not found: their page calls the data open data and names
  no licence. The board's
  [terms of
  use](https://kataster.ee/sites/default/files/documents/2024-03/MTP_andmeteenuste_kasutustingimused.pdf)
  allow using and publishing them free of charge, commercially or not. The maintainer chose to
  ship them on those terms, as an exception to taking only sources under an open licence, and the
  project asks the board to name a licence only if a user needs one. Only the EHAK codes and the names
  come from the settlement units. The exception holds while the board names no licence and its
  terms of use allow publishing. The census table is
  [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/), as Statistics Estonia's
  [principles of dissemination](https://stat.ee/en/statistics-estonia/about-us/strategy/principles-dissemination-official-statistics)
  state for its open data, so the `population` columns of `region.tsv`, `municipality.tsv` and
  `locality.tsv` pass on under that licence
- Attribution: "Haldus- ja asustusjaotus: Maa- ja Ruumiamet 01.11.2026": the settlement units' page
  asks for a reference to the board and for the data's date. The address data asks for none. For
  the census, "Source: Statistics Estonia"
- Rebuild: `data-import/geo-ee.py`

## `geo/FI/locality.tsv` and 3 more

- Files: `geo/FI/locality.tsv`, `postal-code.tsv`, `street.tsv`, and the house-number weights of
  `address.json`
- Source: [Posti](https://www.posti.fi/)'s postcode file `PCF_20261201`, downloaded 2026-12-01, for
  each normal postinumero's postitoimipaikka, and its basic address file `BAF_20261128`, downloaded
  2026-12-01, for each street under a postinumero with its Swedish name, kunta and house number
  ranges; each postinumero is weighted by its residents in [Statistics
  Finland](https://stat.fi/en)'s Paavo table
  [12ey](https://pxdata.stat.fi/PxWeb/pxweb/fi/Postinumeroalueittainen_avoin_tieto/), on 31 December
  2024, and each postitoimipaikka's point is the mean of [GeoNames](https://www.geonames.org/)'
  points for its postinumerot
- Licence: Posti: [terms of
  use](https://www.posti.fi/mzj3zpe8qb7p/1eKbwM2WAEY5AuGi5TrSZ7/c76a865cf5feb2c527a114b8615e9580/posti-postal-code-services-service-description-and-terms-of-use-20150101.pdf),
  which let the files be disclosed to third parties if the recipient is "aware of the terms of use
  for the service as well as the download date"; Statistics Finland and GeoNames: [CC BY
  4.0](https://creativecommons.org/licenses/by/4.0/)
- Attribution: Posti's terms, quoted under Licence, and the download days, under Source; "Source:
  Statistics Finland"; "Postal codes from GeoNames, www.geonames.org"
- Rebuild: `data-import/geo-fi.py`

## `geo/FI/region.tsv`, `municipality.tsv`

- Source: [Statistics Finland](https://stat.fi/en)'s classification of kunnat into maakunnat on 1
  January 2026, and its table
  [11ra](https://pxdata.stat.fi/PxWeb/pxweb/fi/StatFin/StatFin__vaerak/statfin_vaerak_pxt_11ra.px/),
  population on 31 December 2025
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
- Attribution: "Source: Statistics Finland"
- Rebuild: `data-import/geo-fi.py`

## `geo/FR/region.tsv` and 5 more

- Files: `geo/FR/region.tsv`, `municipality.tsv`, `locality.tsv`, `postal-code.tsv`, `street.tsv`,
  and the house-number weights of `address.json`
- Source: [INSEE](https://www.insee.fr/)'s ["Fichier d'ensemble des populations en
  2023"](https://www.insee.fr/fr/statistiques/8680726), published 18 December 2025, for each région,
  département and commune within the limits of 1 January 2025, with the commune's municipal
  population; the file leaves out Mayotte and the overseas collectivities. The [Base Adresse
  Nationale](https://adresse.data.gouv.fr/)'s address file `adresses-france.csv.gz` of 1 December
  2026, for the postal codes a commune's addresses are filed under, each weighted by its addresses
  there, for the commune's point, the mean of its addresses' points, for how often a house number
  has one to four digits, bare or with `bis`, and for the street names of a commune, each weighted
  by its addresses with a house number of 1 to 9999, of which a commune keeps the most-addressed
  tenth, at least ten or all it has. The arrondissements of Paris, Lyon and Marseille are summed
  into their city, and a commune with no people, no address under a postal code or no street is
  dropped
- Licence: both [Licence Ouverte / Open Licence 2.0](https://www.data.gouv.fr/pages/legal/licences/etalab-2-0),
  as INSEE's [conditions of reuse](https://www.insee.fr/fr/information/2008466) and the Base Adresse
  Nationale's [dataset page](https://www.data.gouv.fr/datasets/base-adresse-nationale/) state
- Attribution: "Source : Insee, Fichier d'ensemble des populations en 2023, 18/12/2025": INSEE's
  conditions ask for the date of the data's last update. "Source : Base Adresse Nationale,
  01/12/2026": the licence asks for the source's name and the date of its last update, and the
  dataset page words no credit of its own
- Rebuild: `data-import/geo-fr.py`

## `geo/LT/region.tsv` and 5 more

- Files: `geo/LT/region.tsv`, `municipality.tsv`, `locality.tsv`, `postal-code.tsv`, `street.tsv`,
  and the house-number weights of `address.json`
- Source: the Lithuanian Centre of Registers, VĮ Registrų centras, whose [open data of the Address
  Register](https://www.registrucentras.lt/p/1187), fetched on 20 November 2026, lists each
  apskritis, savivaldybė, gyvenamoji vietovė and street, each address with its number and postal
  code, and each of the premises given an address. The State Data Agency's, Valstybės duomenų
  agentūra's, [table
  M3010202](https://osp-rs.stat.gov.lt/rest_json/data/S3R167_M3010202?startPeriod=2026&endPeriod=2026)
  of the indicator "Nuolatinių gyventojų skaičius metų pradžioje" gives the residents of each
  savivaldybė at the start of 2026, under the register's codes
- Changes: an address counts as one and each of the premises at it as one more, which weighs a
  postal code and a street. A municipality weighs its residents, and a region its
  municipalities'. The table counts no locality, so each locality weighs its share, by its
  addresses, of its municipality's residents. An apskritis and a savivaldybė are named with their
  kind, and a street with the short form of its kind. A korpusas is dropped from a house number,
  an address with no postal code is not counted, and a locality with no numbered address on a
  street is dropped
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), as the centre's page of the
  data states. The agency's table is under
  [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) too: Lithuania's open data portal
  publishes it in the
  dataset [Nuolatinių gyventojų skaičius metų pradžioje](https://data.gov.lt/datasets/2689/) under
  that licence. The table gives the `population` columns of `region.tsv`, `municipality.tsv` and
  `locality.tsv`
- Attribution: "VĮ Registrų centras, Adresų registras": the page asks a user to name the data's
  author, to link the licence and to say whether changes were made, and gives no wording. For the
  residents, "Valstybės duomenų agentūra", on the same terms
- Rebuild: `data-import/geo-lt.py`

## `geo/LV/region.tsv` and 5 more

- Files: `geo/LV/region.tsv`, `municipality.tsv`, `locality.tsv`, `postal-code.tsv`, `street.tsv`,
  and the house-number weights of `address.json`
- Source: the Latvian State Land Service, Valsts zemes dienests, whose [open data of the State
  Address Register](https://data.gov.lv/dati/lv/dataset/varis-atvertie-dati), fetched on 20
  November 2026, lists each novads, pilsēta, pagasts, ciems and iela in force, each building's
  address with its postal code and a point, and each apartment with its building. The Central
  Statistical Bureau's, Centrālā statistikas pārvalde's, experimental [table
  RIG010](https://data.stat.gov.lv/pxweb/lv/OSP_PUB/START__POP__IR__IRD/RIG010/) gives the people
  of each novads, state city, pilsēta, pagasts and ciems at the start of 2026
- Changes: a building counts as one address and each apartment in it as one more, which weighs
  a postal code and a street. A locality and a municipality weigh their people, and a region its
  municipalities'. The table writes a count of one to ten as 5, and counts 793 of the 819
  localities; each of the rest shares, by its addresses, the people of its pagasts that the table
  counts under no ciems, with the houses outside every ciems. A locality's point is the mean of its buildings'
  points. A korpuss and a second
  house number are dropped from a house number, and a locality with no numbered address on a
  street is dropped. So is a pagasts that then holds no locality
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), as the service's [terms of
  use](https://www.vzd.gov.lv/lv/par-datu-izmantosanas-noteikumiem) and the dataset's page state.
  The bureau's table is CC BY 4.0 too, as its [page about the
  portal](https://stat.gov.lv/en/about-osp) states
- Attribution: "Izmantoti Valsts adrešu reģistra informācijas sistēmas dati": the terms ask for a
  reference to the source, giving this one as their example, for a link to the licence, and for a
  note of the changes made to the data. For the people, "Centrālā statistikas pārvalde, Oficiālās
  statistikas portāls": the bureau asks for a reference to the source and to the portal, and for
  changes to be marked
- Rebuild: `data-import/geo-lv.py`

## `geo/NO/locality.tsv` and 3 more

- Files: `geo/NO/locality.tsv`, `postal-code.tsv`, `street.tsv`, and the house-number weights of
  `address.json`
- Source: [Kartverket](https://www.kartverket.no/)'s address register, [Matrikkelen –
  Adresse](https://kartkatalog.geonorge.no/metadata/matrikkelen-adresse/f7df7a18-b30f-4745-bd64-d0863812350c),
  its national CSV downloaded 2026-10-22, read for every street address (vegadresse): each poststed
  with its centre point and kommune, its postnumre and streets with their addresses, and how many
  house numbers have each length, with a letter or without; poststed populations shared out from
  [Statistics Norway](https://www.ssb.no/) StatBank table
  [07459](https://www.ssb.no/en/statbank/table/07459) by addresses
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
- Attribution: Kartverket named as the source, with a link to the licence; "Kilde: Statistisk
  sentralbyrå"
- Rebuild: `data-import/geo-no.py`

## `geo/NO/region.tsv`, `municipality.tsv`

- Source: [Statistics Norway](https://www.ssb.no/)'s classifications of
  [fylker](https://dataportal.ssb.no/classifications/104/codes) and
  [kommuner](https://dataportal.ssb.no/classifications/131/codes) at the import's date, and StatBank
  table [07459](https://www.ssb.no/en/statbank/table/07459), population on 1 January 2026
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
- Attribution: "Kilde: Statistisk sentralbyrå"
- Rebuild: `data-import/geo-no.py`

## `geo/SE/locality.tsv`, `postal-code.tsv`

- Source: [GeoNames](https://www.geonames.org/) postal codes for SE; populations from SCB tätorter
  and småorter 2023, or the kommun's population where the postort is named after its kommun; a
  postort none of them counts weighs 200
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/); CC0 1.0
- Attribution: "Postal codes from GeoNames, www.geonames.org"
- Rebuild: `data-import/geo-se.py`

## `geo/SE/region.tsv`, `municipality.tsv`

- Source: [SCB](https://www.scb.se/) län and kommun codes 2026 and population 2024
- Licence: [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/)
- Attribution: none required
- Rebuild: `data-import/geo-se.py`

## `geo/SE/street.tsv`

- Source: [Trafikverket NVDB](https://www.trafikverket.se/) Gatunamn, through the open API, placed
  with [SCB](https://www.scb.se/)'s tätort areas 2023
- Licence: CC0 1.0
- Attribution: none required
- Rebuild: `data-import/geo-se.py`

## `geo/US/postal-code.tsv`, `street.tsv`

- Source: Census Bureau ZCTA to place relationships 2020 and TIGER/Line 2025 address ranges and
  feature names
- Licence: public domain
- Attribution: none required
- Rebuild: `data-import/geo-us.py`

## `geo/US/region.tsv`, `municipality.tsv`, `locality.tsv`

- Source: [Census Bureau](https://www.census.gov/) Gazetteer 2026 and population estimates 2025;
  which places are state capitals from [Wikidata](https://www.wikidata.org/)
- Licence: [public domain](https://www.usa.gov/government-works); CC0 1.0
- Attribution: none required
- Rebuild: `data-import/geo-us.py`

## `hr_HR/first-name.tsv`, `last-name.tsv`

- Source: a language model's recall of names common in Croatia. The Croatian Bureau of Statistics'
  [lookup of the 2021 Census](https://web.dzs.hr/app/imena21/default_en.aspx) answers one name at a
  time, hides a count under 10 and states no licence, and the
  [2011 files](https://data.gov.hr/ckan/en/dataset/popis-stanovni-tva-2011-po-gradovima-op-inama)
  on data.gov.hr state none either, so none of those counts is used. The commoner 80 names of each
  list are ranked from the most to the least common, each with an estimated count of 100000 over the
  square root of its rank, then the rarer ones, sharing the count of the last rank. A last name is
  the same for both sexes
- Licence: the project's own [LICENSE](LICENSE)
- Attribution: none required
- Rebuild: `data-import/names-hr.py`

## `hu_HU/first-name.tsv`, `last-name.tsv`

- Source: first names: the 50 commonest boys' names and the 50 commonest girls' names of the children
  born in 2025, with their counts, from the Hungarian Central Statistical Office's infographic
  [Nevek 2015-2025](https://www.ksh.hu/infografika/2026/nevek_2015-2025.pdf), which takes them from
  the Ministry of the Interior's register; a ligature of the PDF, such as `ﬁ` in `Szoﬁa`, is written
  as its letters. Every other first name, and every last name, is a language model's recall of names
  common in Hungary: the infographic counts no name below its top 50 and no last name, and the
  register's own top-100 files state no licence, so none of their counts is used. The commoner 40 names
  of each sex, and the commoner 80 last names, are ranked from the most to the least common. A first
  name ranked on from 51 has the smallest published count times 50 over its rank, a last name 100000
  over the square root of its rank. The rarer ones come in no order and share the count of the last
  rank. A last name is the same for both sexes
- Licence: the first names the infographic counts: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/),
  as the Office's [terms of use](https://www.ksh.hu/copyright) say of its site's content, infographics
  included; every other name: the project's own [LICENSE](LICENSE)
- Attribution: the first names the infographic counts: "Source: HCSO / ksh.hu" with an active link to
  ksh.hu, and the licence's name with a link to its text; the other names: none required
- Rebuild: `data-import/names-hu.py`

## `hu_HU/personal-identification-number.json`

- Source: the weights of its three age bands: [Eurostat](https://ec.europa.eu/eurostat)'s table
  [demo_pjan](https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table), "Population
  on 1 January by age and sex", for Hungary in 2025: 9,538,405 people aged 0 to 99, 1,661,281 of them
  under 18, 5,887,221 aged 18 to 64 and 1,989,903 aged 65 to 99, read on 3 December 2026
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), as Eurostat's [copyright
  notice](https://ec.europa.eu/eurostat/help/copyright-notice) states
- Attribution: "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026"
- Rebuild: hand-written

## `is_IS/first-name.tsv`, `last-name.tsv`

- Source, first names: [Statistics Iceland](https://statice.is)'s tables
  [MAN11101](https://px.hagstofa.is/pxen/pxweb/en/Ibuar/Ibuar__Faeddirdanir__Nofn__Nofnkk/MAN11101.px)
  and [MAN11111](https://px.hagstofa.is/pxen/pxweb/en/Ibuar/Ibuar__Faeddirdanir__Nofn__Nofnkvk/MAN11111.px):
  the people living in Iceland on 1 January 2023 by each of the commonest 101 men's names and 101
  women's. A name spelt in several ways is one row there, and the import keeps its first spelling
  with the whole count. A name that a table lists twice with one count is kept once. Every other
  first name is a language model's recall of a name common in Iceland, as Statistics Iceland
  publishes no count of one below its commonest: the commoner ones are ranked on from 102, each with
  an estimated count of the smallest published count times 101 over its rank, then the rarer ones,
  sharing the count of the last rank
- Source, last names: a language model's recall of last names made of a father's first name, as no
  open file counts last names. The commoner names are ranked, each with an
  estimated count of 100000 over the square root of its rank, then the rarer ones, sharing the count
  of the last rank. A man's last name ends in `son` and a woman's in `dóttir`, and the two share one
  count
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) for the published counts, as
  [Statistics Iceland's open data page](https://statice.is/publications/open-data-access) says;
  the project's own [LICENSE](LICENSE) for the recalled names and their estimated counts
- Attribution: "Source: Statistics Iceland" for the published counts; none required for the rest
- Rebuild: `data-import/names-is.py`

## `is_IS/kennitala.json`

- Source: the weights of its three age bands: [Eurostat](https://ec.europa.eu/eurostat)'s table
  [demo_pjan](https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table), "Population
  on 1 January by age and sex", for Iceland in 2025: 389,401 people aged 0 to 99, 85,016 of them
  under 18, 242,676 aged 18 to 64 and 61,709 aged 65 to 99. The seventh and eighth digits of a
  kennitala, 14 or 15, are the ones that Registers Iceland's [synthetic
  data](https://www.skra.is/gogn/gervigogn-thjodskrar/) has, and fejkdata copies none of that data
- Licence: reuse with acknowledgement of the source, as Eurostat's [copyright
  notice](https://ec.europa.eu/eurostat/help/copyright-notice) allows for statistical data, under
  the European Commission's [reuse policy](https://eur-lex.europa.eu/eli/dec/2011/833/oj)
- Attribution: "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026"
- Rebuild: hand-written

## `it_IT/codice-fiscale.json`

- Source: the weights of its three age bands: [Eurostat](https://ec.europa.eu/eurostat)'s table
  [demo_pjan](https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table), "Population
  on 1 January by age and sex", for Italy in 2025: 58,920,812 people aged 0 to 99, 8,766,002 of them
  under 18, 35,597,595 aged 18 to 64 and 14,557,215 aged 65 to 99, read on 7 December 2026
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), as Eurostat's [copyright
  notice](https://ec.europa.eu/eurostat/help/copyright-notice) states
- Attribution: "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 7 December 2026"
- Rebuild: hand-written

## `it_IT/first-name.tsv`, `last-name.tsv`

- Source: a language model's recall of names common in Italy, written in Latin letters. The Italian
  National Institute of Statistics (ISTAT) offers a name counter. It answers for one first name at
  a time and offers no file to download, so a rebuild would have to scrape an interactive page.
  ISTAT has no counter for surnames. None of its counts is used. The commoner 80 names of each list
  are ranked from the most to the least common, each with an estimated count of 100000 over the
  square root of its rank, then the rarer ones, sharing the count of the last rank. A last name is
  the same for both sexes, and a name written in two words, such as `De Luca`, is left out
- Licence: the project's own [LICENSE](LICENSE)
- Attribution: none required
- Rebuild: `data-import/names-it.py`

## `kl_GL/first-name.tsv`, `last-name.tsv`

- Source: [Statistics Greenland](https://bank.stat.gl)'s Statbank, in 2026: table NAXT5 for the first
  names, each with its sex, and table NAXT1 for the last names. A table gives a count only where more
  than 24 people bear the name, and NAXT5 counts each sex apart. The counts are the bearers. The
  import drops each name with no count, the placeholder `Ikke-navngivet`, Danish for a person
  not yet named, and the label `Uitsatikitsek'`, which ends in an apostrophe.
- Licence: the footer of [Statistics Greenland's site](https://stat.gl/en/) says "Data and content
  may be used with attribution."
- Attribution: "Source: Statistics Greenland"
- Rebuild: `data-import/names-gl.py`

## `lt_LT/company.json`, `company-coined.json`, `company-coined.tsv`, `company-word.json`, `company-word.tsv`

- Source: the open data of the State Enterprise Centre of Registers (Registrų centras) on the
  Register of Legal Entities (Juridinių asmenų registras),
  [`JAR_IREGISTRUOTI.csv`](https://www.registrucentras.lt/aduomenys/?byla=JAR_IREGISTRUOTI.csv) of 19
  November 2026, which lists the legal entities registered. `company.json` weighs a legal form by
  the entities of its `form_kodas`: 102,461 of `310` `Uždaroji akcinė bendrovė` (`UAB`), 75,713 of
  `960` `Mažoji bendrija` (`MB`), 452 of `410` `Žemės ūkio bendrovė` (`ŽŪB`) and 226 of `320`
  `Akcinė bendrovė` (`AB`). The entities of every other form aren't drawn: the register names the
  13,045 of `810` `Individuali įmonė`, the 163 of `220` `Komanditinė ūkinė bendrija` and the 47 of
  `210` `Tikroji ūkinė bendrija` by their form alone, and the rest include branches and representative
  offices, cooperatives, law partnerships, and non-profit or public bodies, such as the 13,560 of `630`
  `Asociacija`. The shapes of a form's names, where they place the form and the quotes, the trade
  words and the words of `company-coined.tsv` come from the `ja_pavadinimas` of those entities.
  The tables hold single words with their counts.
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), which the Centre's
  [open data page](https://www.registrucentras.lt/atviri-duomenys-ir-statistika) states as its licence
- Attribution: "Valstybės įmonė Registrų centras", with the licence's name and link, and that the data
  is reduced to four legal forms and derived from the register's names
- Rebuild: `data-import/company-lt.py`

## `lt_LT/first-name.tsv`, `last-name.tsv`

- Source, first names: the State Enterprise Centre of Registers' (Registrų centras) datasets
  [Populiariausi vyrų vardai Lietuvoje nuo 1900 metų, TOP 50](https://data.gov.lt/datasets/1754/) and
  [Populiariausi moterų vardai Lietuvoje nuo 1900 metų, TOP 50](https://data.gov.lt/datasets/1753/):
  the people of the Population Register bearing each of the 50 commonest names of each sex. The
  register holds foreigners' names too, so some names are not Lithuanian. Every other first name is a
  language model's recall of a name common in Lithuania, as the Centre publishes no count of one below
  its top 50: the commoner ones are ranked on from 51, each with an estimated count of the smallest
  published count times 50 over its rank, then the rarer ones, sharing the count of the last rank
- Source, last names: a language model's recall of names common in Lithuania, as the Centre publishes
  no last names. The commoner names are ranked, each with an estimated count of 100000 over the
  square root of its rank, then the rarer ones, sharing the count of the last rank. A woman's last
  name is the masculine one with each of its two feminine endings, the unmarried and the married,
  the two sharing its count; a Russian or Polish name takes its own language's ending
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) for the published counts; the
  project's own [LICENSE](LICENSE) for the recalled names and their estimated counts
- Attribution: "Valstybės įmonė Registrų centras" for the published counts; none required for the
  rest
- Rebuild: `data-import/names-lt.py`

## `lt_LT/phone-fixed-prefix.tsv`, `phone-mobile-prefix.tsv`

- Source: the Communications Regulatory Authority's (RRT) Lithuanian numbering plan, adopted on
  1 September 2023, as the ITU [published it on 6 March
  2025](https://www.itu.int/dms_pub/itu-t/oth/02/02/T020200007C0002PDFE.pdf): its table of numbers
  of the public fixed telephone service, 3000 0000 to 5999 9999, gives each city or district an area
  code, and `phone-fixed-prefix.tsv` holds a row for each code the table doesn't mark "Reserved".
  `phone-mobile-prefix.tsv` holds the one mobile code, 6, which the plan's mobile table gives
- Licence: none stated, facts only; a numbering plan is an official document, which Article 5 of the
  Lithuanian Law on Copyright and Related Rights (No. VIII-1185) excludes from copyright, by our
  reading
- Attribution: none required
- Rebuild: `data-import/phone-lt.py` writes `phone-fixed-prefix.tsv`; `phone-mobile-prefix.tsv` is
  written by hand

## `lv_LV/company.json`, `company-coined.json`, `company-coined.tsv`, `company-word.json`, `company-word.tsv`

- Source: the [open data](https://data.gov.lv/dati/lv/dataset/uz) of the Register of Enterprises
  (Uzņēmumu reģistrs) of the Republic of Latvia, the file `register.csv` of 19 November 2026,
  the merchants of the Commercial Register (`regtype` `K`) with no `terminated` date.
  `company.json` weighs a legal form by the merchants of its `type`: 140,485 of `SIA`
  (Sabiedrība ar ierobežotu atbildību), 12,146 of `IK` (Individuālais komersants), 765 of `AS`
  (Akciju sabiedrība), 535 of `PS` (Pilnsabiedrība) and 166 of `KS` (Komandītsabiedrība). The
  merchants of every other type aren't drawn, such as the 484 of `AKF`, the branches of foreign
  merchants, and the 114 of `FIL`, the branches of merchants. The shapes of a form's names, where
  they place the form and its quotes, the trade words and the words of `company-coined.tsv` come
  from the `name` of those merchants. The tables hold single words with their counts.
- Licence: [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/), which the dataset's page
  on data.gov.lv states as its licence
- Attribution: none required
- Rebuild: `data-import/company-lv.py`

## `lv_LV/first-name.tsv`, `last-name.tsv`

- Source, first names: the Office of Citizenship and Migration Affairs (PMLP)'s [Personu
  vārdi](https://data.gov.lv/dati/dataset/personu-vardi) of 1 July 2026, the file `Vardi-dz`: the
  persons of the Natural Persons Register bearing each name or combination of names, by sex. The
  import counts each person under the first of their given names, summing the rows, and keeps the
  2,000 commonest names of each sex. The register holds foreigners' names too, so some names are
  not Latvian
- Source, last names: a language model's recall of names common in Latvia, as PMLP's open data
  holds first names only. The commoner names are ranked from the most to the least common, each
  with an estimated count of 100000 over the square root of its rank, then the rarer ones,
  sharing the count of the last rank. A woman's last name is the masculine one with its feminine ending
- Licence: [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/) for the first names; the
  project's own [LICENSE](LICENSE) for the last names
- Attribution: "Avots: Pilsonības un migrācijas lietu pārvalde" for the first names; none required
  for the last names
- Rebuild: `data-import/names-lv.py`

## `lt_LT/asmens-kodas.json`

- Source: the weights of its three age bands: [Eurostat](https://ec.europa.eu/eurostat)'s table
  [demo_pjan](https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table), "Population
  on 1 January by age and sex", for Lithuania in 2025: 2,890,284 people aged 0 to 99, 497,128 of them
  under 18, 1,790,026 aged 18 to 64 and 603,130 aged 65 to 99
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), as Eurostat's [copyright
  notice](https://ec.europa.eu/eurostat/help/copyright-notice) states
- Attribution: "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 19 November 2026"
- Rebuild: hand-written

## `lv_LV/personas-kods.json`

- Source: the weights of its three age bands: [Eurostat](https://ec.europa.eu/eurostat)'s table
  [demo_pjan](https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table), "Population
  on 1 January by age and sex", for Latvia in 2025: 1,860,337 people aged 0 to 99, 343,555 of them
  under 18, 1,110,183 aged 18 to 64 and 406,599 aged 65 to 99
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), as Eurostat's [copyright
  notice](https://ec.europa.eu/eurostat/help/copyright-notice) states
- Attribution: "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 19 November 2026"
- Rebuild: hand-written

## `lv_LV/phone.json`

- Source: Table 1 of the National Numbering Plan (Nacionālais numerācijas plāns), decision no. 1/33
  of 27 September 2022 of the Public Utilities Commission (Sabiedrisko pakalpojumu regulēšanas
  komisija), [on likumi.lv](https://likumi.lv/ta/en/en/id/335981) in the text amended to
  1 September 2025: the eight-digit mobile numbers 2XXXXXXX and the eight-digit fixed numbers
  6XXXXXXX
- Licence: none stated, facts only; section 6 of the Latvian Copyright Law (Autortiesību likums)
  excludes laws, regulations and other official documents of state institutions from copyright
- Attribution: none required
- Rebuild: curated

## `lt_LT/word.json` and 4 more

- Files: `lt_LT/word.json`, `word-noun.tsv`, `word-verb.tsv`, `word-adj.tsv`, `word-adv.tsv` and the
  words `lt_LT/sentence.json` reads
- Source: [kaikki.org's Lithuanian
  dictionary](https://kaikki.org/dictionary/Lithuanian/kaikki.org-dictionary-Lithuanian.jsonl), extracted
  on 30 October 2026 from the English [Wiktionary](https://en.wiktionary.org/)
  by [wiktextract](https://github.com/tatuylonen/wiktextract): the Lithuanian nouns, verbs,
  adjectives and adverbs that are headwords in lower-case letters alone, not forms or variants of
  another entry, each noun with its plural, spelled without stress marks
- Licence: [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/); Wiktionary's text is also
  under the GFDL, and the project takes it under CC BY-SA 4.0
- Attribution: "Wiktionary contributors", the licence's name and link, a link to
  [en.wiktionary.org](https://en.wiktionary.org/), and that the data was changed: the entries are
  reduced to a word and a plural. A program showing or passing on the words shares any change to them
  under CC BY-SA 4.0
- Rebuild: `data-import/word-lt.py`

## `lv_LV/word.json` and 4 more

- Files: `lv_LV/word.json`, `word-noun.tsv`, `word-verb.tsv`, `word-adj.tsv`, `word-adv.tsv` and the
  words `lv_LV/sentence.json` reads
- Source: [Tēzaurs.lv](https://tezaurs.lv)'s [wordforms of the Spring 2026
  edition](https://repository.clarin.lv/repository/xmlui/handle/20.500.12574/156) on CLARIN-LV, from
  the Artificial Intelligence Laboratory of the Institute of Mathematics and Computer Science,
  University of Latvia: the nouns, verbs, adjectives and adverbs that are lemmas in lower-case letters
  alone, each verb an infinitive and each noun with its nominative plural, except a word whose usage
  label is a regional word, a dialectism, an obsolete, historical or outdated word or a rarely used
  old one
- Licence: [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/)
- Attribution: "© Artificial Intelligence Laboratory, IMCS, University of Latvia, 2009–2026", the
  licence's name and link, a link to [tezaurs.lv](https://tezaurs.lv), and that the data was changed:
  the entries are reduced to a word and a plural. A program showing or passing on the words shares
  any change to them under CC BY-SA 4.0
- Rebuild: `data-import/word-lv.py`

## `misc/currency.tsv`

- Source: [datasets/currency-codes](https://github.com/datasets/currency-codes), which titles
  itself "ISO 4217 Currency Codes"; symbols from
  [Unicode CLDR](https://github.com/unicode-org/cldr) `en.xml` and `root.xml`
- Licence: PDDL 1.0; [Unicode License v3](https://www.unicode.org/license.txt)
- Attribution: CLDR: "Copyright © 1991-2025 Unicode, Inc. Unicode and the Unicode Logo are
  registered trademarks of Unicode, Inc. in the United States and other countries."
- Rebuild: `data-import/currency.py`

## `misc/edge-name-script.tsv`

- Source: [Wikidata](https://www.wikidata.org/)'s name items, the names chosen by hand and each
  one's romanized spelling its item's English label, read on 16 December 2026
- Licence: [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/)
- Attribution: none required
- Rebuild: `data-import/edge-names.py`

## `misc/edge-string.tsv`, `edge-string-control.json`, `edge-string-kind.tsv`

- Source: the [Big List of Naughty Strings](https://github.com/minimaxir/big-list-of-naughty-strings)
  at commit `db33ec7`, with strings added by hand
- Licence: [MIT](https://github.com/minimaxir/big-list-of-naughty-strings/blob/master/LICENSE)
- Attribution: "Copyright (c) 2015-2020 Max Woolf"
- Rebuild: `data-import/naughty.py`

## `misc/httpmethod.tsv`

- Source: [IANA HTTP Method Registry](https://www.iana.org/assignments/http-methods/)
- Licence: [public domain](https://www.iana.org/help/licensing-terms)
- Attribution: none required
- Rebuild: `data-import/httpmethod.py`

## `misc/httpstatus.tsv`

- Source: [IANA HTTP Status Code Registry](https://www.iana.org/assignments/http-status-codes/)
- Licence: [public domain](https://www.iana.org/help/licensing-terms)
- Attribution: none required
- Rebuild: `data-import/httpstatus.py`

## `misc/language.tsv`

- Source: [datasets/language-codes](https://github.com/datasets/language-codes), the [Library of
  Congress](https://www.loc.gov/standards/iso639-2/) ISO 639-2 register
- Licence: [PDDL 1.0](https://opendatacommons.org/licenses/pddl/1-0/)
- Attribution: none required
- Rebuild: `data-import/language.py`

## `misc/loglevel.tsv`

- Source: [RFC 5424](https://www.rfc-editor.org/rfc/rfc5424.txt) Table 2, the syslog message
  severities; keywords from the
  [POSIX](https://pubs.opengroup.org/onlinepubs/9799919799/basedefs/syslog.h.html) `<syslog.h>`
  severity macros
- Licence: facts
- Attribution: none required
- Rebuild: `data-import/loglevel.py`

## `misc/mimetype.tsv`

- Source: [mime-db](https://github.com/jshttp/mime-db), the IANA media type registry with filename
  extensions
- Licence: [MIT](https://github.com/jshttp/mime-db/blob/master/LICENSE)
- Attribution: "Copyright (c) 2014 Jonathan Ong, Copyright (c) 2015-2022 Douglas Christopher Wilson"
- Rebuild: `data-import/mimetype.py`

## `misc/port.tsv`

- Source: [IANA Service Name and Transport Protocol Port Number
  Registry](https://www.iana.org/assignments/service-names-port-numbers/)
- Licence: [public domain](https://www.iana.org/help/licensing-terms)
- Attribution: none required
- Rebuild: `data-import/port.py`

## `misc/protocol.tsv`

- Source: [IANA Protocol Numbers](https://www.iana.org/assignments/protocol-numbers/)
- Licence: [public domain](https://www.iana.org/help/licensing-terms)
- Attribution: none required
- Rebuild: `data-import/protocol.py`

## `misc/territory.tsv`

- Source: [datasets/country-codes](https://github.com/datasets/country-codes), which holds a row
  for each ISO 3166-1 entry; the names of `GB` and `US` are [Unicode
  CLDR](https://github.com/unicode-org/cldr) 48.0.0's English territory names, through
  [cldr-json](https://github.com/unicode-org/cldr-json)
- Licence: [PDDL 1.0](https://opendatacommons.org/licenses/pddl/1-0/); [Unicode License
  v3](https://www.unicode.org/license.txt)
- Attribution: "Copyright © 2015-2024 Unicode, Inc.", with the
  [Unicode License v3 notice](#unicode-license-v3)
- Rebuild: `data-import/territory.py`

## `misc/timezone.tsv`

- Source: [IANA tzdb](https://www.iana.org/time-zones) 2026d `zone.tab` and the standard offset of
  each zone; weights from [GeoNames](https://www.geonames.org/) `cities15000` populations
- Licence: [public domain](https://data.iana.org/time-zones/tzdb/LICENSE); [CC BY
  4.0](https://creativecommons.org/licenses/by/4.0/)
- Attribution: "Populations from GeoNames, www.geonames.org"
- Rebuild: `data-import/timezone.py`

## `misc/tld.tsv`

- Source: [IANA Root Zone Database](https://www.iana.org/domains/root/db), checked against the root
  zone's [TLD list](https://data.iana.org/TLD/tlds-alpha-by-domain.txt)
- Licence: [public domain](https://www.iana.org/help/licensing-terms)
- Attribution: none required
- Rebuild: `data-import/tld.py`

## `misc/useragent.tsv`

- Source: [top-user-agents](https://github.com/microlinkhq/top-user-agents) desktop and mobile lists
- Licence: [MIT](https://github.com/microlinkhq/top-user-agents/blob/master/LICENSE.md)
- Attribution: "Copyright © 2020 Kiko Beats"
- Rebuild: `data-import/useragent.py`

## `mt_MT/identity-card-number.json`

- Source: the weights of its three age bands and two islands: [Eurostat](https://ec.europa.eu/eurostat)'s
  tables [demo_pjan](https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table),
  "Population on 1 January by age and sex", for Malta in 2025: 574,176 people aged 0 to 99, 83,413 of
  them under 18, 384,928 aged 18 to 64 and 105,835 aged 65 to 99; and
  [demo_r_pjanaggr3](https://ec.europa.eu/eurostat/databrowser/view/demo_r_pjanaggr3/default/table),
  "Population on 1 January by broad age group, sex and NUTS 3 region", for 2025: 532,997 people on the
  island of Malta and 41,253 on Gozo and Comino. Both read on 16 December 2026
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), as Eurostat's [copyright
  notice](https://ec.europa.eu/eurostat/help/copyright-notice) states
- Attribution: "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table and
  https://ec.europa.eu/eurostat/databrowser/view/demo_r_pjanaggr3/default/table, 16 December 2026"
- Rebuild: hand-written

## `mt_MT/first-name.tsv`, `last-name.tsv`

- Source: a language model's recall of names common in Malta. No open table of Maltese name counts was
  found. Identità, which keeps the Public Registry, named the three commonest girls' and boys'
  names among the births of 2024 in a statement, which
  [MaltaToday](https://maltatoday.com.mt/news/national/133235/matteo_valentina_were_maltas_most_popular_baby_names_in_2024)
  reports. The statement gives no count and no last name. The commoner 80 names of each list are
  ranked from the most to the least common, each with an estimated count of 100000 over the square
  root of its rank, then the rarer ones, sharing the count of the last rank. A last name is the same
  for both sexes
- Licence: the project's own [LICENSE](LICENSE)
- Attribution: none required
- Rebuild: `data-import/names-mt.py`

## `nb_NO/birth-day.tsv`, `nb_NO/individ.tsv`

- Source: curated from
  [Skatteetaten](https://www.skatteetaten.no/person/folkeregister/fodsel-og-navnevalg/barn-fodt-i-norge/fodselsnummer/)'s
  rules for the fødselsnummer: the 365 days of a year with 80 added to the month, which marks its
  [synthetic
  series](https://skatteetaten.github.io/folkeregisteret-api-dokumentasjon/ny-versjon-av-syntetisk-folkeregister/),
  and the odd digits for a man's last individ digit and the even for a woman's
- Licence: none stated, facts only
- Attribution: none required
- Rebuild: hand-written

## `nb_NO/company-word.tsv`, `nb_NO/company-coined.json`, `nb_NO/company.json`

- Source: [Enhetsregisteret](https://data.brreg.no/enhetsregisteret/api/docs/index.html) at the
  [Brønnøysund Register Centre](https://www.brreg.no/), its bulk file of the units downloaded
  2026-10-22, read for counts: the active units of each legal form (not the bankrupt, those being
  wound up or those forcibly dissolved) with the trade words that 100 or more of their names carry,
  the shapes of their names, and the words that 60 or more of their names begin with; the endings of
  `company-coined.json`, and the poststeder a name draws, come from `geo/NO`'s place names, under
  `geo/NO`'s sections
- Licence: [NLOD 2.0](https://data.norge.no/nlod/en/2.0); `geo/NO`'s CC BY 4.0
- Attribution: "Contains data under the Norwegian licence for Open Government data (NLOD)
  distributed by Brønnøysundregistrene", with a link to the licence, and that the register is
  reduced to counts and words; for a name holding a poststed, `geo/NO`'s attribution too
- Rebuild: `data-import/company-no.py`

## `nb_NO/first-name.tsv`, `last-name.tsv`

- Source: [Statistics Norway](https://www.ssb.no/) StatBank tables
  [10501](https://www.ssb.no/en/statbank/table/10501) and
  [12891](https://www.ssb.no/en/statbank/table/12891): persons bearing each first name and last name
  at the end of 2025, for the names that 200 or more bear
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
- Attribution: "Kilde: Statistisk sentralbyrå"
- Rebuild: `data-import/names-no.py`

## `nb_NO/phone-fixed-prefix.tsv`, `phone-mobile-prefix.tsv`

- Source: [Nkom](https://www.nkom.no/)'s [Samla norsk nummerplan for telefoni mm.
  (E.164)](https://data.norge.no/en/datasets/ecbfe08c-24dc-3eb6-80b5-4a41de967e4b), downloaded
  2026-10-22: the four-digit prefixes whose ten thousand numbers are all assigned to providers as
  mobile or fixed
- Licence: [NLOD 2.0](https://data.norge.no/nlod/en/2.0)
- Attribution: "Contains data under the Norwegian licence for Open Government data (NLOD)
  distributed by Nasjonal kommunikasjonsmyndighet (Nkom)", with a link to the licence, and that the
  register is reduced to four-digit prefixes
- Rebuild: `data-import/phone-no.py`

## `nb_NO/word.json` and 4 more

- Files: `nb_NO/word.json`, `word-noun.tsv`, `word-verb.tsv`, `word-adj.tsv`, `word-adv.tsv` and the
  words `nb_NO/sentence.json` reads
- Source: [Norsk ordbank bokmål
  2005](https://www.nb.no/sprakbanken/ressurskatalog/oai-nb-no-sbr-5/), from Språkbanken at the
  National Library of Norway, less the words on
  [LDNOOBW](https://github.com/LDNOOBW/List-of-Dirty-Naughty-Obscene-and-Otherwise-Bad-Words)'s
  Norwegian list (CC BY 4.0)
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
- Attribution: "Språkbanken, Nasjonalbiblioteket: Norsk ordbank bokmål 2005, CC BY 4.0"
- Rebuild: `data-import/word-no.py`

## `nl_BE/first-name.tsv`, `last-name.tsv`

- Source: [Statbel](https://statbel.fgov.be/en)'s open data on
  [names and first names](https://statbel.fgov.be/en/themes/population/names-and-first-names).
  First names: the population by municipality on 1 January 2026, which lists a name only where
  five or more people of the municipality bear it, summed per name and sex over the municipalities
  of the Flemish Region. Last names: the table of the 10,000 commonest family names on 1 January
  2026, its Flemish Region column, for the names that 105 or more bear there
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
- Attribution: "Source: Statbel", the licence's name with a link to its text, and that the first
  names are summed per name and sex over the municipalities and the family names are cut to the
  Flemish Region's column
- Rebuild: `data-import/names-be.py`

## `nl_BE/national-register-number.json`

- Source: the weights of its three age bands: [Eurostat](https://ec.europa.eu/eurostat)'s table
  [demo_pjan](https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table), "Population
  on 1 January by age and sex", for Belgium in 2025: 11,880,328 people aged 0 to 99, 2,332,698 of them
  under 18, 7,145,025 aged 18 to 64 and 2,402,605 aged 65 to 99
- Licence: reuse with acknowledgement of the source, as Eurostat's [copyright
  notice](https://ec.europa.eu/eurostat/help/copyright-notice) allows for statistical data, under
  the European Commission's [reuse policy](https://eur-lex.europa.eu/eli/dec/2011/833/oj)
- Attribution: "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 2 December 2026"
- Rebuild: hand-written

## `nl_NL/first-name.tsv`, `last-name.tsv`

- Source: the Electoral Council's (Kiesraad) candidate lists for the municipal elections of
  [2022](https://data.overheid.nl/dataset/verkiezingsuitslagen-gemeenteraad-2022) and
  [2026](https://data.overheid.nl/dataset/verkiezingsuitslagen-gemeenteraad-2026), on
  data.overheid.nl. Rows with the same initials, last name and town count as one candidate.
  A first name is one that five or more candidates of one sex carry, and a last name one that
  five or more candidates carry
- Licence: [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/)
- Attribution: none required
- Rebuild: `data-import/names-nl.py`

## `nl_NL/bsn.tsv`

- Source: the Netherlands identity data agency (RvIG)'s
  [test data set](https://www.rvig.nl/sites/default/files/2023-05/Testdataset%20testnummers%20inclusief%20omnummertabel%20GBA-V.ods),
  sheet "Test-BSN's": the numbers that begin with 99999 and pass the check digit
- Licence: [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/), which RvIG's
  [copyright page](https://www.rvig.nl/copyright) states for its website unless a page says otherwise
- Attribution: none required
- Rebuild: `data-import/bsn-nl.py`

## `nn_NO/word.json` and 4 more

- Files: `nn_NO/word.json`, `word-noun.tsv`, `word-verb.tsv`, `word-adj.tsv`, `word-adv.tsv` and the
  words `nn_NO/sentence.json` reads
- Source: [Norsk ordbank nynorsk
  2012](https://www.nb.no/sprakbanken/ressurskatalog/oai-nb-no-sbr-41/), from Språkbanken at the
  National Library of Norway, less the words on
  [LDNOOBW](https://github.com/LDNOOBW/List-of-Dirty-Naughty-Obscene-and-Otherwise-Bad-Words)'s
  Norwegian list (CC BY 4.0)
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
- Attribution: "Språkbanken, Nasjonalbiblioteket: Norsk ordbank nynorsk 2012, CC BY 4.0"
- Rebuild: `data-import/word-no.py`

## `pt_PT/first-name.tsv`

- Source: the Instituto dos Registos e do Notariado's Registo de Nomes,
  [female](https://dados.gov.pt/datasets/nomesfeminino-2) and
  [male](https://dados.gov.pt/datasets/nomesmasculino-2): the 20 first names of each sex registered
  most in Portugal each year, with their counts. A name's count is the sum of the years from 2017 to
  2023 that list it. Every other first name is a language model's recall of a name common in
  Portugal. The commoner ones take the ranks after the published names. With P published names, the
  smallest of whose counts is c, the name of rank r has the estimated count c × P / r. The rarer
  ones have the count of the last rank
- Licence: CC BY-SA for the table, as the datasets state on dados.gov.pt. No version is named there,
  and the link they give is [opendefinition.org's](http://www.opendefinition.org/licenses/cc-by-sa)
- Attribution: "Source: Instituto dos Registos e do Notariado, Registo de Nomes", the licence's
  name, the links to the two datasets, and that the data was changed: the counts are summed over the
  years, and recalled names with estimated counts are added. A program passing on the table or a
  change to it shares it under CC BY-SA
- Rebuild: `data-import/names-pt.py`

## `pt_PT/last-name.tsv`

- Source: a language model's recall of last names common in Portugal, as no open file counts them.
  The commoner names are ranked, each with an estimated count of 100000 over the square root of its
  rank, then the rarer ones, sharing the count of the last rank
- Licence: the project's own [LICENSE](LICENSE)
- Attribution: none required
- Rebuild: `data-import/names-pt.py`

## `ro_RO/cnp.json`

- Source: the weights of its three age bands: [Eurostat](https://ec.europa.eu/eurostat)'s table
  [demo_pjan](https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table), "Population
  on 1 January by age and sex", for Romania in 2025: 19,040,358 people aged 0 to 99, 3,610,644 of them
  under 18, 11,570,353 aged 18 to 64 and 3,859,361 aged 65 to 99, read on 16 December 2026
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), as Eurostat's [copyright
  notice](https://ec.europa.eu/eurostat/help/copyright-notice) states
- Attribution: "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 16 December 2026"
- Rebuild: hand-written

## `ro_RO/first-name.tsv`, `last-name.tsv`

- Source: a language model's recall of names common in Romania. The commoner names of each list are
  ranked from the most to the least common, each with an estimated count of 100000 over the square
  root of its rank, then the rarer ones, sharing the count of the last rank. The trade register's
  list of family businesses' members on data.gov.ro is under CC BY 4.0, but the server cut every
  download of it short, so none of its counts is used
- Licence: the project's own [LICENSE](LICENSE)
- Attribution: none required
- Rebuild: `data-import/names-ro.py`

## `sk_SK/first-name.tsv`

- Source: the residents of three towns by first name and sex, as each town publishes them: Prešov's
  [Počet občanov mesta Prešov podľa krstných mien (k aktuálnemu dátumu)](https://data.gov.sk/set/757d6495-220d-480d-9fa5-7abadee2297b),
  Trenčín's [Počet občanov podľa krstných mien](https://data.gov.sk/set/accd3a38-aa91-4791-b63c-da32ee475b41)
  and Zvolen's [MU ZV - Počet občanov podľa krstných mien](https://data.gov.sk/set/0927412d1957a8c3f4b3c387726f1d40),
  read on 16 December 2026. A name's count is its sum over the three towns, and a name that fewer
  than 5 of their residents of one sex bear is left out
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). Zvolen states it for its
  authored work and its original database, and CC0 1.0 for its database right
- Attribution: "Source: Mesto Prešov, Mesto Trenčín and Mesto Zvolen", the three datasets' titles and
  links, the licence's name and link, and that the data was changed: the counts are summed over the
  towns, runs of spaces are made one, `’` is written `'`, and labels that are not names and names with
  fewer than 5 bearers are left out
- Rebuild: `data-import/names-sk.py`

## `sk_SK/last-name.tsv`

- Source: the residents of two towns by surname and sex, as each town publishes them: Prešov's
  [Počet občanov mesta Prešov podľa priezvísk (k aktuálnemu dátumu)](https://data.gov.sk/set/72f7ac3b-b6b7-4997-a519-af2d1dcc307d)
  and Trenčín's [Počet občanov podľa priezvisk](https://data.gov.sk/set/207dbb82-0a00-4aff-bcd7-0f716089b050),
  read on 16 December 2026. A name's count is its sum over the two towns, and a name that fewer than
  5 of their residents of one sex bear is left out
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
- Attribution: "Source: Mesto Prešov and Mesto Trenčín", the two datasets' titles and links, the
  licence's name and link, and that the data was changed: the counts are summed over the towns, runs
  of spaces are made one, `’` is written `'`, and labels that are not names and names with fewer than
  5 bearers are left out
- Rebuild: `data-import/names-sk.py`

## `sk_SK/rodne-cislo.json`

- Source: the weights of its three age bands: [Eurostat](https://ec.europa.eu/eurostat)'s table
  [demo_pjan](https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table), "Population
  on 1 January by age and sex", for Slovakia in 2025: 5,418,172 people aged 0 to 99, 1,025,875 of them
  under 18, 3,374,851 aged 18 to 64 and 1,017,446 aged 65 to 99, read on 16 December 2026
- Licence: Eurostat's [copyright notice](https://ec.europa.eu/eurostat/help/copyright-notice)
  authorises reuse of its data where the source is acknowledged
- Attribution: "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 16 December 2026", that the
  data was changed, the single years of age being summed into three bands, and that Eurostat is not
  responsible for the change
- Rebuild: hand-written

## `sl_SI/emso.json`

- Source: the weights of its three age bands: [Eurostat](https://ec.europa.eu/eurostat)'s table
  [demo_pjan](https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table), "Population
  on 1 January by age and sex", for Slovenia in 2025: 2,130,462 people aged 0 to 99, 376,735 of them
  under 18, 1,282,315 aged 18 to 64 and 471,412 aged 65 to 99, read on 16 December 2026
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), as Eurostat's [copyright
  notice](https://ec.europa.eu/eurostat/help/copyright-notice) states
- Attribution: "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 16 December 2026"
- Rebuild: hand-written

## `sl_SI/first-name.tsv`, `last-name.tsv`

- Source: the Statistical Office of Slovenia's (SURS) SiStat tables
  [05X1005S](https://pxweb.stat.si/SiStatData/pxweb/en/Data/-/05X1005S.px),
  [05X1010S](https://pxweb.stat.si/SiStatData/pxweb/en/Data/-/05X1010S.px) and
  [05X1015S](https://pxweb.stat.si/SiStatData/pxweb/en/Data/-/05X1015S.px) to
  [05X1018S](https://pxweb.stat.si/SiStatData/pxweb/en/Data/-/05X1018S.px), the people bearing each
  name on 1 January 2026, read on 16 December 2026
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), as the national open data
  portal lists the tables, and SURS's [terms](https://www.stat.si/StatWeb/en/StaticPages/Index/copyright)
  allow any use that names SURS as the source
- Attribution: "Source: SURS, https://pxweb.stat.si/SiStatData/pxweb/en/Data/, names on 1 January
  2026"
- Rebuild: `data-import/names-si.py`

## `sv_AX/first-name.tsv`, `last-name.tsv`

- Source: [Ålands statistik- och utredningsbyrå](https://www.asub.ax/) (ÅSUB), the statbank table
  [BE060](https://pxweb.asub.ax/PXWeb/pxweb/sv/Statistik/), the first names of the people on
  31 December 2025, and the workbook
  [BE57](https://www.asub.ax/sites/default/files/media/document/BE57%20F%C3%B6rnamn%20och%20efternamn%202025_1.xlsx),
  the 50 commonest last names and each municipality's commonest ones on the same day, both read on
  16 December 2026; the other names are a language model's recall of names common on Åland, and
  their counts are estimates
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), as ÅSUB states for its
  statistics
- Attribution: "Källa: ÅSUB"
- Rebuild: `data-import/names-ax.py`

## `sv_SE/bankaccount.tsv`

- Source: the clearing numbers and banks of [Bankinfrastruktur i Sverige
  AB](https://www.bankinfrastruktur.se/framtidens-betalningsinfrastruktur/iban-och-svenskt-nationellt-kontonummer)'s
  list
  [clearingnummertabell-for-nedladdning.csv](https://www.bankinfrastruktur.se/media/sqfjsvkp/clearingnummertabell-for-nedladdning.csv),
  downloaded 2026-11-04, and the check each bank demands, from Bankgirot's "Bankernas kontonummer"
  of 2024-02-22; the 15 clearing numbers whose check the document leaves out are not shipped
- Licence: none stated, facts only; the list disclaims its accuracy
- Attribution: none required
- Rebuild: `data-import/bankaccount-se.py`

## `sv_SE/birth-number.tsv` and 32 more

- Files: `sv_SE/birth-number.tsv`, `sv_SE/title.tsv`, `nb_NO/title.tsv`, `nn_NO/title.tsv`,
  `da_DK/title.tsv`, `fi_FI/title.tsv`, `de_AT/title.tsv`, `de_DE/title.tsv`, `et_EE/title.tsv`,
  `lt_LT/title.tsv`, `lv_LV/title.tsv`, `en_US/title.tsv`, `kl_GL/title.tsv`, `is_IS/title.tsv`,
  `nl_BE/title.tsv`, `bg_BG/title.tsv`, `hr_HR/title.tsv`, `el_CY/title.tsv`,
  `el_GR/title.tsv`, `cs_CZ/title.tsv`, `en_GB/title.tsv`, `en_IE/title.tsv`, `hu_HU/title.tsv`, `it_IT/title.tsv`,
  `mt_MT/title.tsv`, `pl_PL/title.tsv`, `ro_RO/title.tsv`, `sk_SK/title.tsv`, `sl_SI/title.tsv`,
  `es_ES/title.tsv`, `sv_AX/title.tsv`, `fo_FO/title.tsv`,
  `misc/car.tsv`
- Source: curated; Skatteverket's test birth numbers are facts, `lt_LT/title.tsv`,
  `kl_GL/title.tsv`, `is_IS/title.tsv`, `de_AT/title.tsv`, `nl_BE/title.tsv`,
  `el_CY/title.tsv`, `el_GR/title.tsv`, `en_GB/title.tsv`, `en_IE/title.tsv`, `hu_HU/title.tsv`,
  `it_IT/title.tsv`, `mt_MT/title.tsv`, `pl_PL/title.tsv`, `ro_RO/title.tsv`,
  `sl_SI/title.tsv`, `es_ES/title.tsv`, `fo_FO/title.tsv` and `sv_AX/title.tsv` have no source,
  `cs_CZ/title.tsv` holds eight of the abbreviations that §45 and §46 of Act No. 111/1998 Coll., on
  Higher Education Institutions, give for the titles, with weights of ours,
  `sk_SK/title.tsv` holds eight of the abbreviations that the Slovak Wikipedia's page
  ["Akademický titul"](https://sk.wikipedia.org/wiki/Akademický_titul) lists for the titles written
  before a name, citing Act No. 131/2002 Coll., on Higher Education Institutions, with weights of ours,
  `bg_BG/title.tsv` holds the abbreviations that the Bulgarian Wikipedia's page "Абревиатура" and the
  Institute for Bulgarian Language's "Езиковите съкращения – значение и означения" list for the academic
  titles, `hr_HR/title.tsv` holds the abbreviations `dr. sc.` and `dr. art.` that Article 5(2) of the
  [Act on Academic and Professional Titles and Academic Degrees](https://narodne-novine.nn.hr/clanci/sluzbeni/2023_10_123_1695.html)
  (NN 123/23) says are written before a doctor's name, with weights of ours, `lv_LV/title.tsv` holds the
  abbreviations `Dr.` and `prof.` that [Cabinet Regulation No. 114](https://likumi.lv/ta/id/85209)
  of 2 March 2004, on the writing and use of personal names in Latvian, lists among an academic
  degree's and title's abbreviations, and `car.tsv` waits for an international source (goal 4.1)
- Licence: —
- Attribution: —
- Rebuild: curated

## `sv_SE/bloodtype.tsv`

- Source: curated: Sweden's blood type shares as sv.wikipedia's
  [Blodgrupp](https://sv.wikipedia.org/wiki/Blodgrupp) gives them, undated; it gives `A-` as 7–8
  percent and the table takes 7, so the shares sum to 100; the spelling `0` is that of
  [1177](https://www.1177.se/liv--halsa/sa-fungerar-kroppen/blodgrupper/)
- Licence: facts
- Attribution: none required
- Rebuild: hand-written

## `sv_SE/car.tsv`

- Source: [Mobility Sweden](https://mobilitysweden.se/)'s [report of new registrations, December
  2025](https://mobilitysweden.se/statistik/Nyregistreringar_per_manad_1/nyregistreringar-2025/definitiva-nyregistreringar-under-2025),
  the sheet "PB - Fabrikat och modell": the passenger car models with 500 or more registrations in
  2025, shipped as facts
- Licence: no open licence; the source asks to be named
- Attribution: "Källa: Mobility Sweden"
- Rebuild: `data-import/car-se.py`

## `sv_SE/company-word.tsv`, `sv_SE/company.json`

- Source: [Bolagsverket](https://www.bolagsverket.se/) company register bulk file, read for counts:
  the trade words that 100 or more active companies' names carry, and the wordings and shapes of
  their names; legal-form weights from the
  [statistics](https://www.bolagsverket.se/statistik/ftgstat_oppna.csv), new registrations 2025
- Licence: register: none stated, facts only; statistics: [CC BY 2.5
  SE](https://creativecommons.org/licenses/by/2.5/se/)
- Attribution: "Källa: Bolagsverket"
- Rebuild: `data-import/company-se.py`

## `sv_SE/first-name.tsv`, `last-name.tsv`

- Source: [SCB](https://www.scb.se/) names with at least two bearers, 31 December 2022; the script keeps
  each first name borne by at least 5 people and each last name borne by at least 50
- Licence: CC0 1.0
- Attribution: "Källa: SCB"
- Rebuild: `data-import/names-se.py`

## `sv_SE/holiday.tsv`

- Source: curated: the thirteen public holidays that [lag (1989:253) om allmänna
  helgdagar](https://data.riksdagen.se/dokument/sfs-1989-253.text) 1 § names, less its entry for
  every Sunday; the codes are ours
- Licence: facts
- Attribution: none required
- Rebuild: hand-written

## `sv_SE/licenseplate-letters.tsv`

- Source: every combination of three of the 23 letters that Swedish plates use, from sv.wikipedia's
  [Registreringsskyltar i Sverige](https://sv.wikipedia.org/wiki/Registreringsskyltar_i_Sverige),
  less the 99 that
  [Transportstyrelsen](https://www.transportstyrelsen.se/sv/vagtrafik/fordon/aga-kopa-eller-salja-fordon/registreringsskyltar/byte-av-registreringsnummer/sparrade-bokstavskombinationer/)'s
  page listed as blocked when it was updated on 2026-03-31 and no longer lists since its update of
  2026-08-30
- Licence: none stated, facts only
- Attribution: none required
- Rebuild: `data-import/licenseplate-se.py`

## `sv_SE/month.tsv`, `sv_SE/weekday.tsv`, `sv_SE/territory.tsv`

- Source: [Unicode CLDR](https://github.com/unicode-org/cldr) 48.0.0, the Swedish stand-alone full
  month and weekday names and territory names, through
  [cldr-json](https://github.com/unicode-org/cldr-json); `territory.tsv` holds one row for each
  `misc/territory.tsv` alpha-2 code
- Licence: [Unicode License v3](https://www.unicode.org/license.txt)
- Attribution: "Copyright © 2015-2024 Unicode, Inc."
- Rebuild: `data-import/cldr.py`

## `sv_SE/organisationsnummer.json`

- Source: group weights from [Bolagsverket](https://www.bolagsverket.se/statistik/ftgstat_oppna.csv)
  company statistics, new registrations 2025: 5 is AB and FL, 9 is HB and KB, 7 and 8 share BRF, EK
  and I evenly, which is our choice
- Licence: [CC BY 2.5 SE](https://creativecommons.org/licenses/by/2.5/se/)
- Attribution: "Källa: Bolagsverket"
- Rebuild: hand-written

## `sv_SE/personnummer-date.json`, `personnummer-12.json`

- Source: band weights from [SCB](https://www.scb.se/) Statistikdatabasen, table
  BE0101A/BefolkningNy, at the end of 2024, computed from single-year ages; the bands are ours
- Licence: CC0 1.0
- Attribution: "Källa: SCB"
- Rebuild: hand-written

## `sv_SE/phone-area.tsv`

- Source: the 264 geographic area codes of
  [PTS](https://pts.se/globalassets/globala-block/nummertillstand/the-swedish-numbering-plan-for-telephony-according-to-itu---2024-01-08.pdf)'s
  numbering plan of 2024-01-08, each with its place and the subscriber lengths the plan allows
- Licence: none stated, facts only
- Attribution: "Källa: PTS"
- Rebuild: `data-import/phone-area-se.py`

## `sv_SE/sex.tsv` and 33 more

- Files: `sv_SE/sex.tsv`, `nb_NO/sex.tsv`, `da_DK/sex.tsv`, `fi_FI/sex.tsv`, `de_DE/sex.tsv`,
  `de_AT/sex.tsv`, `et_EE/sex.tsv`, `lt_LT/sex.tsv`, `lv_LV/sex.tsv`, `fr_FR/sex.tsv`, `en_US/sex.tsv`,
  `kl_GL/sex.tsv`, `is_IS/sex.tsv`, `nl_BE/sex.tsv`, `bg_BG/sex.tsv`, `hr_HR/sex.tsv`, `el_CY/sex.tsv`,
  `el_GR/sex.tsv`, `cs_CZ/sex.tsv`, `en_IE/sex.tsv`, `hu_HU/sex.tsv`, `it_IT/sex.tsv`,
  `fr_LU/sex.tsv`, `mt_MT/sex.tsv`, `en_GB/sex.tsv`, `nl_NL/sex.tsv`, `pl_PL/sex.tsv`, `pt_PT/sex.tsv`,
  `ro_RO/sex.tsv`,
  `sk_SK/sex.tsv`, `sl_SI/sex.tsv`, `es_ES/sex.tsv`, `sv_AX/sex.tsv`,
  `fo_FO/sex.tsv`
- Source: the people of each sex: [SCB](https://www.scb.se/) table BefolkningR1860N at the end of
  2024; [Statistics Norway](https://www.ssb.no/) StatBank table
  [07459](https://www.ssb.no/en/statbank/table/07459) on 1 January 2026; [Statistics
  Denmark](https://www.dst.dk/en/)'s table [FOLK1A](https://www.statbank.dk/FOLK1A) on 1 January
  2026; [Eurostat](https://ec.europa.eu/eurostat)'s table
  [demo_pjan](https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table) for Germany,
  Austria, Belgium, Bulgaria, Croatia, Cyprus, Czechia, Estonia, Greece, Hungary, Ireland, Italy,
  Malta, Lithuania, Luxembourg, Latvia, France, Iceland, the Netherlands, Poland, Portugal, Romania,
  Slovakia, Slovenia and Spain on 1 January 2025, a figure Eurostat marks provisional for France and
  estimated and provisional for Poland; the
  [Census Bureau](https://www.census.gov/)'s national population estimates by age and sex, vintage 2024,
  for 1 July 2024; [Statistics Finland](https://stat.fi/en)'s table
  [11rb](https://pxdata.stat.fi/PxWeb/pxweb/en/StatFin/StatFin__vaerak/statfin_vaerak_pxt_11rb.px/),
  the population of 31 December 2025; [Statistics Greenland](https://bank.stat.gl)'s table BEXSTA,
  the population on 1 January 2026; [Ålands statistik- och utredningsbyrå](https://www.asub.ax/)'s
  table BE001, the population of Åland on 31 December 2025; [Statistics Faroe Islands](https://hagstova.fo/en)'s
  population table, the population of the Faroe Islands on 1 January 2025; the
  [Office for National Statistics](https://www.ons.gov.uk/) (ONS)'s
  mid-2025 population estimates for the UK, sheet MYE1, the population of the United Kingdom on
  30 June 2025; the names are ours
- Licence: CC0 1.0; [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) for Norway, Denmark,
  Germany, Austria, Belgium, Bulgaria, Croatia, Cyprus, Czechia, Estonia, Greece, Hungary, Ireland,
  Italy, Malta, Lithuania, Luxembourg, Latvia, France, Iceland, the Netherlands, Poland, Portugal,
  Romania, Slovakia, Slovenia, Spain, Finland, Åland and the Faroe Islands;
  Statistics Greenland's "Data and content may be used with attribution."; public domain; the
  [Open Government Licence v3.0](https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/)
  for the United Kingdom
- Attribution: "Källa: SCB"; "Kilde: Statistisk sentralbyrå"; "Kilde: Danmarks Statistik"; "Source:
  Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, <date>", the
  date being 15 November 2026 for Germany, 19 November 2026 for Estonia, Lithuania, Latvia and
  France, 2 December 2026 for Austria, Belgium, Bulgaria, Croatia and Iceland, 3 December 2026 for
  Cyprus, Czechia, Greece, Hungary, Ireland, Italy, Luxembourg and Malta, and 16 December 2026 for
  the Netherlands, Poland, Portugal, Romania, Slovakia, Slovenia and Spain; "Source: Statistics Finland";
  "Source: Statistics Greenland"; "Källa: ÅSUB"; "Statistics Faroe Islands"; none required;
  "Source: Office for National Statistics licensed under the Open Government Licence v3.0", with a
  link to the licence's text
- Rebuild: `data-import/sex-population.py`

## `sv_SE/sni.tsv`

- Source: [SCB](https://www.scb.se/)'s [SNI 2025](https://www.scb.se/globalassets/sni-2025.xlsx),
  the sheet "Detaljgrupp (Femsiffer)"
- Licence: none stated on the classification pages; SCB's [open
  data](https://www.scb.se/vara-tjanster/oppna-data/) is CC0 1.0 and lists other datasets
- Attribution: "Källa: SCB", which SCB recommends
- Rebuild: `data-import/sni-se.py`

## `sv_SE/ssyk.tsv`

- Source: [SCB](https://www.scb.se/)'s [SSYK
  2012](https://www.scb.se/contentassets/0c0089cc085a45d49c1dc83923ad933a/ssyk-2012-koder.xlsx), the
  sheet "4-siffer"
- Licence: none stated on the classification pages; SCB's [open
  data](https://www.scb.se/vara-tjanster/oppna-data/) is CC0 1.0 and lists other datasets
- Attribution: "Källa: SCB", which SCB recommends
- Rebuild: `data-import/ssyk-se.py`

## `sv_SE/word.json` and 4 more

- Files: `sv_SE/word.json`, `word-noun.tsv`, `word-verb.tsv`, `word-adj.tsv`, `word-adv.tsv` and the
  words `sv_SE/sentence.json` reads
- Source: [SALDO's morphology](https://sprakbanken.se/en/resources/saldom), less the words on
  [LDNOOBW](https://github.com/LDNOOBW/List-of-Dirty-Naughty-Obscene-and-Otherwise-Bad-Words)'s
  Swedish list (CC BY 4.0)
- Licence: CC BY 4.0
- Attribution: "Språkbanken (2017). SALDO's morphology. https://doi.org/10.23695/agcm-ny22"
- Rebuild: `data-import/word-se.py`

## `pl_PL/pesel.json`

- Source: the weights of its three age bands: [Eurostat](https://ec.europa.eu/eurostat)'s table
  [demo_pjan](https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table), "Population
  on 1 January by age and sex", for Poland in 2025: 36,488,827 people aged 0 to 99, 6,584,469 of them
  under 18, 22,245,983 aged 18 to 64 and 7,658,375 aged 65 to 99, figures Eurostat marks estimated
  and provisional, read on 16 December 2026
- Licence: [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), as Eurostat's [copyright
  notice](https://ec.europa.eu/eurostat/help/copyright-notice) states
- Attribution: "Source: Eurostat,
  https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 16 December 2026"
- Rebuild: hand-written

## `pl_PL/first-name.tsv`, `last-name.tsv`

- Source: the name counts of the PESEL register on 20 January 2026, of living people, from
  dane.gov.pl's datasets [Lista imion występujących w rejestrze
  PESEL](https://dane.gov.pl/pl/dataset/1667) and [Nazwiska występujące w rejestrze
  PESEL](https://dane.gov.pl/pl/dataset/1681)
- Licence: CC0 1.0, as each dataset states
- Attribution: none required
- Rebuild: `data-import/names-pl.py`

## Unicode License v3

The notice that goes with every dataset here under Unicode License v3, as
[unicode.org](https://www.unicode.org/license.txt) publishes it.

```text
COPYRIGHT AND PERMISSION NOTICE

Copyright © 1991-2026 Unicode, Inc.

NOTICE TO USER: Carefully read the following legal agreement. BY
DOWNLOADING, INSTALLING, COPYING OR OTHERWISE USING DATA FILES, AND/OR
SOFTWARE, YOU UNEQUIVOCALLY ACCEPT, AND AGREE TO BE BOUND BY, ALL OF THE
TERMS AND CONDITIONS OF THIS AGREEMENT. IF YOU DO NOT AGREE, DO NOT
DOWNLOAD, INSTALL, COPY, DISTRIBUTE OR USE THE DATA FILES OR SOFTWARE.

Permission is hereby granted, free of charge, to any person obtaining a
copy of data files and any associated documentation (the "Data Files") or
software and any associated documentation (the "Software") to deal in the
Data Files or Software without restriction, including without limitation
the rights to use, copy, modify, merge, publish, distribute, and/or sell
copies of the Data Files or Software, and to permit persons to whom the
Data Files or Software are furnished to do so, provided that either (a)
this copyright and permission notice appear with all copies of the Data
Files or Software, or (b) this copyright and permission notice appear in
associated Documentation.

THE DATA FILES AND SOFTWARE ARE PROVIDED "AS IS", WITHOUT WARRANTY OF ANY
KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF
MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT OF
THIRD PARTY RIGHTS.

IN NO EVENT SHALL THE COPYRIGHT HOLDER OR HOLDERS INCLUDED IN THIS NOTICE
BE LIABLE FOR ANY CLAIM, OR ANY SPECIAL INDIRECT OR CONSEQUENTIAL DAMAGES,
OR ANY DAMAGES WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS,
WHETHER IN AN ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION,
ARISING OUT OF OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THE DATA
FILES OR SOFTWARE.

Except as contained in this notice, the name of a copyright holder shall
not be used in advertising or otherwise to promote the sale, use or other
dealings in these Data Files or Software without prior written
authorization of the copyright holder.
```

## `nl_BE/phone.json`, `phone-mobile.json`, `phone-fixed.json`

- Source: The Royal Decree of 27 April 2007 on the management of the national numbering space and
  the attribution and withdrawal of rights of use for numbers, as amended to 22 September 2026, and
  BIPT's [Belgian Numbering Plan - Status
  (1/12/2026)](https://www.bipt.be/users/publication/national-numbering-plan): the mobile ranges and
  geographic area codes
- Licence: none stated, facts only; article XI.172 §2 of the Code of Economic Law excludes official
  acts of the authorities from copyright
- Attribution: none required
- Rebuild: curated

## `fr_LU/phone.json`, `phone-mobile.json`, `phone-fixed.json`

- Source: The Institut Luxembourgeois de Régulation's (ILR) [E.164 Number Ranges in use in
  Luxembourg](https://www.ilr.lu/wp-content/uploads/ilr-telecom-E.164-Number-Ranges-in-use-in-Luxembourg_new.pdf),
  May 2026
- Licence: none stated, facts only; article 10, 8° of the law of 18 April 2001 on copyright excludes
  official acts
- Attribution: none required
- Rebuild: curated

## `de_AT/phone.json`, `phone-mobile.json`, `phone-fixed.json`

- Source: Sections 50 and 61 of the [Kommunikationsparameter-, Entgelt- und
  Mehrwertdiensteverordnung
  2009](https://www.ris.bka.gv.at/GeltendeFassung.wxe?Abfrage=Bundesnormen&Gesetzesnummer=20006383)
  (KEM-V 2009), BGBl. II Nr. 212/2009 as amended, by RTR
- Licence: none stated, facts only; section 7(1) of the Copyright Act (Urheberrechtsgesetz) gives no
  copyright in laws and ordinances
- Attribution: none required
- Rebuild: curated

## `bg_BG/phone.json`, `phone-mobile.json`, `phone-fixed.json`

- Source: The National Numbering Plan of the Communications Regulation Commission (CRC), [decision
  91 of 29 January 2009](https://lex.bg/bg/laws/ldoc/2135619546), as amended
- Licence: none stated, facts only; article 4, point 1 of the Copyright and Neighbouring Rights Act
  excludes acts of state bodies from copyright
- Attribution: none required
- Rebuild: curated

## `hr_HR/phone.json`, `phone-mobile.json`, `phone-fixed.json`

- Source: HAKOM's numbering plan (Plan numeriranja), [Narodne novine
  45/2023](https://narodne-novine.nn.hr/clanci/sluzbeni/2023_04_45_783.html), no. 783
- Licence: none stated, facts only; article 18(3) of the Copyright and Related Rights Act excludes
  official texts
- Attribution: none required
- Rebuild: curated

## `el_CY/phone.json`, `phone-mobile.json`, `phone-fixed.json`

- Source: The Commissioner of Electronic Communications and Postal Regulation's (OCECPR) [numbering
  decision K.D.P.
  419/2023](https://ocecpr.ee.cy/images/files_uploads/agora/nomothesia/ilektronikes-epikoinonies/apofaseis/EC_RegulatoryDecision_Numbering_GR_KDP-419-2023_29-12-2023_PH.pdf)
  and the [allocations it told the ITU
  of](https://www.itu.int/dms_pub/itu-t/oth/02/02/T02020000340002PDFE.pdf) on 7 June 2021
- Licence: none stated, facts only
- Attribution: none required
- Rebuild: curated

## `cs_CZ/phone.json`, `phone-mobile.json`, `phone-fixed.json`

- Source: Decree 117/2007 Sb. on numbering plans, [in the version of 1 January
  2024](https://www.zakonyprolidi.cz/cs/2007-117)
- Licence: none stated, facts only; section 3(a) of Act 121/2000 Sb., the Copyright Act, excludes
  official works such as legal regulations
- Attribution: none required
- Rebuild: curated

## `el_GR/phone.json`, `phone-mobile.json`, `phone-fixed.json`

- Source: The National Numbering Plan, [decision
  26634/924/2007](https://www.eett.gr/wp-content/uploads/2021/10/FEK_768_B_2007_ESA.pdf) (FEK B
  768), and the Hellenic Telecommunications and Post Commission's (EETT) [notice to the
  ITU](https://www.itu.int/dms_pub/itu-t/oth/02/02/T02020000550002PDFE.pdf) of 2021
- Licence: none stated, facts only; article 2(5) of Law 2121/1993 excludes official texts from
  copyright
- Attribution: none required
- Rebuild: curated

## `hu_HU/phone.json`, `phone-mobile.json`, `phone-fixed.json`

- Source: Annex 1 of [decree 14/2020 (XII. 15.)](https://njt.jog.gov.hu/jogszabaly/2020-14-20-3H) of
  the National Media and Infocommunications Authority (NMHH)
- Licence: none stated, facts only; section 1(4) of Act LXXVI of 1999 on copyright excludes
  legislation
- Attribution: none required
- Rebuild: curated

## `en_IE/phone.json`, `phone-mobile.json`, `phone-fixed.json`

- Source: Appendix 10 of ComReg's [Numbering Conditions of Use and Application
  Process](https://www.comreg.ie/media/2024/04/ComReg-15136R4.pdf), ComReg 15/136R4 of 3 April 2024:
  the ranges reserved for drama
- Licence: none stated, facts only
- Attribution: none required
- Rebuild: curated

## `it_IT/phone.json`, `phone-mobile.json`, `phone-fixed.json`

- Source: AGCOM's numbering plan (Piano di numerazione), [annex A to delibera
  8/15/CIR](https://www.agcom.it/sites/default/files/migration/attachment/Allegato%2020-2-2015.pdf)
  as amended, and the area codes of AGCOM's [notification to the
  ITU](https://www.itu.int/dms_pub/itu-t/oth/02/02/T020200006B0001PDFE.pdf) of 2012
- Licence: none stated, facts only; article 5 of Law 633/1941 gives no copyright in official acts of
  the State
- Attribution: none required
- Rebuild: curated

## `is_IS/phone.json`, `phone-mobile.json`, `phone-fixed.json`

- Source: Fjarskiptastofa's [rules
  960/2023](https://island.is/stjornartidindi/nr/2131800b-0311-448c-9888-3ab507b838be) on numbers,
  article 7, and its [list of allocated
  numbers](https://island.is/s/fjarskiptastofa/numer-og-vistfong)
- Licence: none stated, facts only; article 9 of the Copyright Act 73/1972 (Höfundalög) excludes
  laws, regulations and other official documents
- Attribution: none required
- Rebuild: curated

## `kl_GL/phone.json`, `phone-mobile.json`, `phone-fixed.json`

- Source: "Greenland (country code +299), Communication of 7.VII.2017", Tele-Post's numbering plan
  as the [ITU published it](https://www.itu.int/dms_pub/itu-t/oth/02/02/T02020000560002PDFE.pdf) on
  29 August 2017
- Licence: none stated, facts only
- Attribution: none required
- Rebuild: curated
