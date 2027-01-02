# `el_CY`

`el_CY`, Greek as written in Cyprus, carries `first-name`, `identity-card-number`, `last-name`, `person`, `phone`, `phone-fixed`, `phone-mobile`, `sex` and `title`. `el_CY.sex` is `γυναίκα` and `άνδρας`, and `el_CY.title` is `Δρ.`. `{/el_CY.person}` renders e.g. `Ειρήνη Χρυσοστόμου`.

## Cypriot Greek names

No open table of Cypriot name counts was found. So both name tables are a language model's recall of names common among Greek Cypriots, in Greek letters and not checked against a register: `first-name` holds 225 female and 208 male first names, and `last-name` 171 family names. The commoner 80 names of each list are ranked, each weighing 100000 over the square root of its rank, and the rarer ones share the weight of the 80th. These weights are estimates.

A last name has a feminine form where Greek writes one, and `last-name` holds both under the matching sex. A name that ends in `-όπουλος` ends in `-οπούλου` for a woman, one that ends in `-ιδης` or `-αδης`, with or without an accent, ends in `-ιδου` or `-αδου`, and one that ends in `-άκης` drops its `ς`. A name in the genitive, such as `Γεωργίου`, is the same for both sexes. `person` draws the last name of the first name's sex, so `Ελένη Χριστοδουλίδου` and `Ανδρέας Χριστοδουλίδης` can be drawn, and `Ελένη Χριστοδουλίδης` never is.

`el_CY.sex` carries Cyprus's population on 1 January 2025 from Eurostat's table `demo_pjan`. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`title` holds `Δρ.`, which `person` writes before a name about once in twenty draws. It is the abbreviation of a doctor's title in Greek. Cyprus's rule on how a title is written couldn't be read, so the word and its weight are ours.

## Cypriot identity card number

`el_CY.identity-card-number` is a Cypriot identity card number: 10 digits, such as `0619166955`. The format is the one Microsoft Purview, a data protection product, states for the number: "10 digits without spaces and delimiters", with the checksum "Not applicable". The Ministry of Interior, which issues the card, and the EU's PRADO register state no format for the number on the pages we could read, so the length rests on Purview alone. A drawn number holds no date, sex or check digit.

A number drawn here may be a living person's. No issuer was found to publish a series for tests or one it never issues, so `el_CY.identity-card-number` draws any ten digits. A checker with a stricter rule than Purview's can refuse one. Ten digits allow about ten billion numbers, so a fixture of 100,000 rows has about a 40% chance of repeating one, and a `UNIQUE` column needs a category of your own.

## Cypriot phone numbers

`el_CY.phone` is a mobile number ten times as often as a fixed one, in the national form, such as `99 123456` for a mobile and `22 693000` for a fixed number. Its `national` field is that form, and its `international` field writes it with the country code, such as `+357 99 123456`.

Cyprus has no area codes to dial apart, so every number has eight digits. A mobile number starts 94, 95, 96, 97 or 99, and a fixed number 22 to 26. These are ranges of the Commissioner of Electronic Communications and Postal Regulation's [numbering decision K.D.P. 419/2023](https://ocecpr.ee.cy/images/files_uploads/agora/nomothesia/ilektronikes-epikoinonies/apofaseis/EC_RegulatoryDecision_Numbering_GR_KDP-419-2023_29-12-2023_PH.pdf) and of the [allocations it told the ITU of](https://www.itu.int/dms_pub/itu-t/oth/02/02/T02020000340002PDFE.pdf) on 7 June 2021.

A number is valid, not real: it lies in a range of the plan, and a real subscriber may hold it. So don't call or text a drawn number.

`el_CY.phone-mobile` draws a mobile number and `el_CY.phone-fixed` a fixed one, each in the national form. A bound number reads `national` and `international`. A bound `phone-mobile` or `phone-fixed` also reads `e164`, such as `+35799123456`, and `national-number`, such as `99123456`, as the [README](../../README.md#every-shipped-path) defines them.
