# todo

## Scoring

`Score = 100 * V / (2**S + 8)`

`Bar = 0`

`Next ID = 847`

## Renamed

- 0.8.1 renamed to 0.9.0

## Items

| ID | Release | Blocked by | Exempt | Item | L | E | I | R | S | Moves | Score |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 825 | 0.10.0 |  |  | **Let a child read its parent's `hidden` fields through `/run.<parent>`, though the parent writes no column for them.** | 3 | 2 | 2 | 5 | 4 | 1 by 3, 4 by 2 | 1.4 |
| 819 | 0.10.0 |  |  | **Keep in a run's memory only the parent columns some child reads, so a million posts with long bodies don't hold gigabytes.** | 2 | 2 | 2 | 4 | 3 | 12 by 4 | 1.3 |
| 839 | 0.10.0 |  | decision | **Declare a record by its `"columns": {…}`, in place of `"format": ""` and its fields beside the options, so a record reads as one, and refuse the old form at load with the template rewritten.** | 4 | 2 | 3 | 7 | 7 | 4 by 5 | 0.2 |
| 841 | 0.10.0 | 839 | decision | **Let a template declare its formatter with `output`, as `"csv"` or `{ "sql": { "table": "app.users" } }`, and add Go's `Generator.Write`, which writes a template's rows as its `output` says.** | 3 | 2 | 2 | 5 | 5 | 4 by 3, 1 by 2 | 0.8 |
| 817 | 0.10.0 |  |  | **Let a run give each parent row a set number of children, or weigh how often children pick each parent row, so every account gets 5 inboxes and a few posts draw most comments.** | 3 | 2 | 2 | 5 | 6 | 1 by 5, 2 by 3 | 0.8 |
| 821 | 0.10.0 |  |  | **Let one template set draw each row's locale, so a contact and its children follow one country without a copy of every template per locale.** | 3 | 2 | 2 | 5 | 6 | 1 by 4, 4 by 3 | 0.7 |
| 469 | 0.10.0 |  | decision | **Render `--repeat` rows on every CPU, each row drawn from a seed derived from the run's seed and its row number, so the bytes don't depend on the number of CPUs.** | 4 | 2 | 3 | 7 | 8 | 12.3 by 8 | 0.1 |
| 827 | 0.10.0 | 469 |  | **Render `--emit` rows and `{seq()}` on every CPU, `{seq()}` counted from the row number, so a linked run of ten million rows takes minutes, not twenty.** | 4 | 2 | 3 | 7 | 6 | 12 by 5 | 0.4 |
| 846 | 0.10.0 | 817, 819, 821, 825, 827, 841 | decision | **Let a template declare the records one run writes together as a `dataset`, each with its own `repeat`, a later one reading an earlier one's rows at `/dataset.<name>` in place of `/run.<name>`, and build `--emit` and `FakeRun` on it.** | 4 | 2 | 3 | 7 | 7 | 4 by 4, 1 by 2 | 0.3 |
| 845 | 0.10.0 | 846 | decision | **Render `columns`, `output` and `dataset` templates from the npm and Python packages, with npm `records()` over a `dataset` template returning each record's rows by name.** | 2 | 2 | 2 | 4 | 3 | 1.2 by 3, 1.3 by 3 | 2.6 |
| 840 | 0.10.0 | 839 | decision | **Let a record's `repeat` be its row count, streamed without the nested-repeat cap, and `-n` set it, so a template declares how many rows it writes.** | 3 | 2 | 2 | 5 | 4 | 4 by 4, 12.3 by 1 | 1.2 |
| 842 | 0.10.0 | 840, 841 | decision | **Make every output flag set one key of the template the CLI runs, a flag replacing what the file wrote there, and add `--print-template`, which prints that template without drawing.** | 3 | 2 | 3 | 6 | 5 | 4 by 3, 11 by 3 | 0.8 |
| 844 | 0.10.0 | 842, 846 | decision | **Rewrite the README around "everything is a template": an Output heading under Data format, the CLI's flag table as the template key each flag sets, and Linked templates as one file with `dataset`.** | 2 | 1 | 1 | 2 | 3 | 11 by 4, 4 by 2 | 2.1 |
| 834 | 0.10.0 |  | decision | **Let a record column carry `"unique": true`, so no two rows of a run print the same value: a pool small enough to list is dealt in a seeded shuffle, a larger one redrawn on a collision, and a run asking for more values than the pool holds is refused at load, naming `{seq()}` as the fix.** | 4 | 2 | 2 | 6 | 8 | 1 by 5, 12.3 by 1 | 0.2 |
| 837 | 0.10.0 | 834 | decision | **Widen every locale's `email` until its pool counts at least 2 million values, with more name forms, separators, number suffixes and domains, so a million-row run can mark an email column `unique`.** | 2 | 1 | 1 | 2 | 4 | 1 by 3, 2.1 by 2 | 1.5 |
| 838 | 0.10.0 | 834 | decision | **Widen every locale's `username` until its pool counts at least 2 million values, with more word lists, separators and number suffixes, so a million-row run can mark a username column `unique`.** | 2 | 1 | 1 | 2 | 4 | 1 by 3, 2.1 by 2 | 1.5 |
| 836 | 0.10.0 | 834 | decision | **Remove `email.unique` and `username.unique` from every locale, since a column's `"unique": true` keeps any category's values apart.** | 2 | 1 | 1 | 2 | 3 | 4 by 2, 11 by 2 | 1.4 |
| 843 | 0.10.0 | 834, 840 | decision | **Refuse at load, in the library and the packages too, a `unique` column whose template declares more rows than its pool allows.** | 2 | 1 | 2 | 3 | 2 | 4 by 1, 1 by 1 | 1.1 |
| 835 | 0.10.0 |  | decision | **Rename a token's `distinct N` to `unique N`, so one word means "never the same value twice", and let a minor release before 1.0.0 change what exists, as semver allows.** | 3 | 1 | 2 | 4 | 5 | 4 by 5, 11 by 2 | 1.0 |
| 832 | 0.11.0 |  | question | **Give every locale's `phone` an `e164` and a `national-number`, as `phone-mobile` and `phone-fixed` hold.** | 2 | 2 | 1 | 3 | 3 | 1 by 1, 2.1 by 2 | 1.3 |
| 572 | 0.11.0 |  |  | **Ship the Big List of Naughty Strings by kind, with Unicode edge cases, complex emoji and text that looks like another type.** | 2 | 1 | 1 | 2 | 4 | 1 by 4, 3.2 by 1 | 1.5 |
| 589 | 0.11.0 | 572 |  | **Load every odd value into PostgreSQL and MySQL from each format that can carry it in the merge gate, and compare what comes back.** | 2 | 1 | 1 | 2 | 4 | 3 by 2, code health by 2 | 3.1 |
| 569 | 0.11.0 |  |  | **Ship odd names in Han, Arabic, Cyrillic, Greek, Hebrew, Devanagari and Thai, without waiting for their locales.** | 1 | 2 | 1 | 2 | 3 | 1 by 4, 2.1 by 3 | 3.1 |
| 826 | 0.11.0 |  |  | **Print `United States` and `United Kingdom` for `misc.territory[US].name` and `misc.territory[GB].name`, today `US` and `UK`, as every other row prints a full name.** | 2 | 2 | 2 | 4 | 2 | 3.2 by 3, 1 by 2 | 2.8 |
| 244 | 0.11.0 |  |  | **Draw `en_US.company`'s suffixes and name patterns from SEC company names, and add `en_US.naics`, a table of NAICS 2022 codes.** | 2 | 2 | 2 | 4 | 4 | 1 by 2, 2.1 by 4, 3.2 by 3 | 2.5 |
| 326 | 0.11.0 |  |  | **Add `is_IS.phone`, drawn from Iceland's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 618 | 0.11.0 |  |  | **Add `de_AT.phone`, drawn from Austria's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 624 | 0.11.0 |  |  | **Add `nl_BE.phone`, drawn from Belgium's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 630 | 0.11.0 |  |  | **Add `bg_BG.phone`, drawn from Bulgaria's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 636 | 0.11.0 |  |  | **Add `hr_HR.phone`, drawn from Croatia's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 642 | 0.11.0 |  |  | **Add `el_CY.phone`, drawn from Cyprus's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 648 | 0.11.0 |  |  | **Add `cs_CZ.phone`, drawn from Czechia's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 654 | 0.11.0 |  |  | **Add `el_GR.phone`, drawn from Greece's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 660 | 0.11.0 |  |  | **Add `hu_HU.phone`, drawn from Hungary's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 666 | 0.11.0 |  |  | **Add `en_IE.phone`, drawn from Ireland's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 672 | 0.11.0 |  |  | **Add `it_IT.phone`, drawn from Italy's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 678 | 0.11.0 |  |  | **Add `fr_LU.phone`, drawn from Luxembourg's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 790 | 0.11.0 |  |  | **Add `kl_GL.phone`, drawn from Greenland's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 328 | 0.11.0 |  |  | **Add `is_IS.company`, `is_IS.email` and `is_IS.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 619 | 0.11.0 |  |  | **Add `de_AT.company`, `de_AT.email` and `de_AT.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 625 | 0.11.0 |  |  | **Add `nl_BE.company`, `nl_BE.email` and `nl_BE.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 631 | 0.11.0 |  |  | **Add `bg_BG.company`, `bg_BG.email` and `bg_BG.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 637 | 0.11.0 |  |  | **Add `hr_HR.company`, `hr_HR.email` and `hr_HR.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 643 | 0.11.0 |  |  | **Add `el_CY.company`, `el_CY.email` and `el_CY.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 649 | 0.11.0 |  |  | **Add `cs_CZ.company`, `cs_CZ.email` and `cs_CZ.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 655 | 0.11.0 |  |  | **Add `el_GR.company`, `el_GR.email` and `el_GR.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 661 | 0.11.0 |  |  | **Add `hu_HU.company`, `hu_HU.email` and `hu_HU.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 667 | 0.11.0 |  |  | **Add `en_IE.company`, `en_IE.email` and `en_IE.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 673 | 0.11.0 |  |  | **Add `it_IT.company`, `it_IT.email` and `it_IT.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 679 | 0.11.0 |  |  | **Add `fr_LU.company`, `fr_LU.email` and `fr_LU.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 791 | 0.11.0 |  |  | **Add `kl_GL.company`, `kl_GL.email` and `kl_GL.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 813 | 0.11.0 |  |  | **Add `en_GB.company`, `en_GB.email` and `en_GB.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 522 | 0.11.0 |  |  | **Rebuild `et_EE`'s first and last names from Statistics Estonia's CC BY-SA 4.0 counts by sex, replacing the language model's recall.** | 2 | 2 | 2 | 4 | 4 | 3.2 by 6 | 1.5 |
| 830 | 0.11.0 |  |  | **Let a template draw an invalid IBAN of one country and an invalid card of one brand.** | 2 | 1 | 2 | 3 | 4 | 1 by 3, 3 by 2 | 1.5 |
| 324 | 0.11.0 |  |  | **Add `geo/IS` with Iceland's places and postal codes, and `is_IS.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 620 | 0.11.0 |  |  | **Add `geo/AT` with Austria's places and postal codes, and `de_AT.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 626 | 0.11.0 |  |  | **Add `geo/BE` with Belgium's places and postal codes, and `nl_BE.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 632 | 0.11.0 |  |  | **Add `geo/BG` with Bulgaria's places and postal codes, and `bg_BG.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 638 | 0.11.0 |  |  | **Add `geo/HR` with Croatia's places and postal codes, and `hr_HR.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 644 | 0.11.0 |  |  | **Add `geo/CY` with Cyprus's places and postal codes, and `el_CY.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 650 | 0.11.0 |  |  | **Add `geo/CZ` with Czechia's places and postal codes, and `cs_CZ.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 656 | 0.11.0 |  |  | **Add `geo/GR` with Greece's places and postal codes, and `el_GR.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 662 | 0.11.0 |  |  | **Add `geo/HU` with Hungary's places and postal codes, and `hu_HU.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 668 | 0.11.0 |  |  | **Add `geo/IE` with Ireland's places and postal codes, and `en_IE.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 674 | 0.11.0 |  |  | **Add `geo/IT` with Italy's places and postal codes, and `it_IT.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 680 | 0.11.0 |  |  | **Add `geo/LU` with Luxembourg's places and postal codes, and `fr_LU.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 792 | 0.11.0 |  |  | **Add `geo/GL` with Greenland's places and postal codes, and `kl_GL.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 814 | 0.11.0 |  |  | **Add `geo/GB` with the United Kingdom's places and postcodes, and `en_GB.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 325 | 0.11.0 | 324 |  | **Give `geo/IS`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 621 | 0.11.0 | 620 |  | **Give `geo/AT`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 627 | 0.11.0 | 626 |  | **Give `geo/BE`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 633 | 0.11.0 | 632 |  | **Give `geo/BG`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 639 | 0.11.0 | 638 |  | **Give `geo/HR`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 645 | 0.11.0 | 644 |  | **Give `geo/CY`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 651 | 0.11.0 | 650 |  | **Give `geo/CZ`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 657 | 0.11.0 | 656 |  | **Give `geo/GR`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 663 | 0.11.0 | 662 |  | **Give `geo/HU`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 669 | 0.11.0 | 668 |  | **Give `geo/IE`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 675 | 0.11.0 | 674 |  | **Give `geo/IT`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 681 | 0.11.0 | 680 |  | **Give `geo/LU`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 793 | 0.11.0 | 792 |  | **Give `geo/GL`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 815 | 0.11.0 | 814 |  | **Give `geo/GB`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 828 | 0.11.0 | 674 |  | **Draw the codice fiscale's comune code from the comuni that `geo/IT` lists, so each code names a comune that exists.** | 3 | 2 | 2 | 5 | 4 | 3 by 4 | 1.0 |
| 497 | 0.11.0 |  | owner | **Draw every word of each locale's `word` tables from its dictionary, rude words included.** | 3 | 2 | 2 | 5 | 6 | 3.2 by 2, code health by 2 | 1.0 |
| 831 | 0.11.0 |  |  | **Link every Licence Ouverte entry in DATA-LICENSES.md to the licence's own text.** | 1 | 2 | 1 | 2 | 1 | 1 by 1 | 0.8 |
| 806 | 0.12.0 |  |  | **Measure how many Swedish addresses in OpenStreetMap carry both a street and a postnummer, and file the item that pairs `geo.SE` from them where they cover the country.** | 2 | 2 | 2 | 4 | 5 | 3.1 by 4, 1 by 2 | 5.4 |
| 683 | 0.12.0 |  |  | **Add `mt_MT`'s national personal id, the identity card number.** | 2 | 1 | 2 | 3 | 3 | 1 by 2, 2.1 by 3, 3 by 3 | 3.3 |
| 688 | 0.12.0 |  |  | **Add `nl_NL` with its given names by sex, last names and titles, and `nl_NL.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 689 | 0.12.0 | 688 |  | **Add `nl_NL`'s national personal id, the BSN, with its check digits.** | 2 | 1 | 2 | 3 | 3 | 1 by 2, 2.1 by 3, 3 by 3 | 3.3 |
| 694 | 0.12.0 |  |  | **Add `pl_PL` with its given names by sex, last names and titles, and `pl_PL.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 695 | 0.12.0 | 694 |  | **Add `pl_PL`'s national personal id, the PESEL, with its check digits.** | 2 | 1 | 2 | 3 | 3 | 1 by 2, 2.1 by 3, 3 by 3 | 3.3 |
| 700 | 0.12.0 |  |  | **Add `pt_PT` with its given names by sex, last names and titles, and `pt_PT.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 701 | 0.12.0 | 700 |  | **Add `pt_PT.nif`, Portugal's tax number, with its check digit.** | 2 | 1 | 2 | 3 | 3 | 1 by 2, 2.1 by 3, 3 by 3 | 3.3 |
| 706 | 0.12.0 |  |  | **Add `ro_RO` with its given names by sex, last names and titles, and `ro_RO.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 707 | 0.12.0 | 706 |  | **Add `ro_RO`'s national personal id, the CNP, with its check digits.** | 2 | 1 | 2 | 3 | 3 | 1 by 2, 2.1 by 3, 3 by 3 | 3.3 |
| 712 | 0.12.0 |  |  | **Add `sk_SK` with its given names by sex, last names and titles, and `sk_SK.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 713 | 0.12.0 | 712 |  | **Add `sk_SK`'s national personal id, the rodné číslo, with its check digits.** | 2 | 1 | 2 | 3 | 3 | 1 by 2, 2.1 by 3, 3 by 3 | 3.3 |
| 718 | 0.12.0 |  |  | **Add `sl_SI` with its given names by sex, last names and titles, and `sl_SI.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 719 | 0.12.0 | 718 |  | **Add `sl_SI`'s national personal id, the EMŠO, with its check digits.** | 2 | 1 | 2 | 3 | 3 | 1 by 2, 2.1 by 3, 3 by 3 | 3.3 |
| 724 | 0.12.0 |  |  | **Add `es_ES` with its given names by sex, last names and titles, and `es_ES.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 725 | 0.12.0 | 724 |  | **Add `es_ES`'s national personal id, the DNI, with its check digits.** | 2 | 1 | 2 | 3 | 3 | 1 by 2, 2.1 by 3, 3 by 3 | 3.3 |
| 782 | 0.12.0 |  |  | **Add `fo_FO` with its given names by sex, last names and titles, and `fo_FO.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 783 | 0.12.0 | 782 |  | **Add `fo_FO.ptal`, the Faroese P-tal of nine digits, its birth date first.** | 2 | 1 | 2 | 3 | 3 | 1 by 2, 2.1 by 3, 3 by 3 | 3.3 |
| 778 | 0.12.0 |  |  | **Add `sv_AX` with Åland's given names by sex, last names and titles, and `sv_AX.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 780 | 0.12.0 | 778 |  | **Add `sv_AX.phone` and `sv_AX.henkilotunnus`, drawn as Finland's under Åland's area code 18.** | 1 | 2 | 2 | 3 | 2 | 1 by 1, 2.1 by 3, 3 by 2 | 3.3 |
| 252 | 0.12.0 |  |  | **Publish `fejkdata-bin` to the AUR from the Packages workflow, so Arch installs with `yay -S fejkdata-bin`.** | 1 | 3 | 1 | 3 | 1 | 1.1 by 4 | 2.9 |
| 568 | 0.12.0 |  |  | **Ship odd Latin-script names: one name, one letter, over 100 characters, particles, apostrophes, two surnames, display orders, and words such as `Null`.** | 1 | 2 | 1 | 2 | 3 | 1 by 4, 2.1 by 2 | 2.7 |
| 220 | 0.12.0 |  |  | **Suggest the nearest name where a path segment names nothing: `no entry "adress"; did you mean "address"?`.** | 1 | 1 | 1 | 1 | 3 | 1 by 2, 5 by 5 | 2.7 |
| 30 | 0.12.0 |  |  | **Draw `email.local` from `username`, so the two share one handle list.** | 1 | 1 | 1 | 1 | 2 | code health by 1 | 2.6 |
| 534 | 0.12.0 |  | owner | **Reach the comprehension floor: lift Locality so the rule that a name keeps one pick has one home that render and the name fence both call, and render reaches each child only through the edges the fences walk.** | 4 | 2 | 2 | 6 | 6 | code health by 6 | 2.6 |
| 730 | 0.12.0 |  |  | **Add `fr_BE` with its given names by sex, last names and titles, and `fr_BE.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 733 | 0.12.0 |  |  | **Add `de_BE` with its given names by sex, last names and titles, and `de_BE.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 736 | 0.12.0 |  |  | **Add `lb_LU` with its given names by sex, last names and titles, and `lb_LU.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 739 | 0.12.0 |  |  | **Add `de_LU` with its given names by sex, last names and titles, and `de_LU.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 742 | 0.12.0 |  |  | **Add `sv_FI` with its given names by sex, last names and titles, and `sv_FI.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 745 | 0.12.0 |  |  | **Add `ga_IE` with its given names by sex, last names and titles, and `ga_IE.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 748 | 0.12.0 |  |  | **Add `en_MT` with its given names by sex, last names and titles, and `en_MT.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 751 | 0.12.0 |  |  | **Add `tr_CY` with its given names by sex, last names and titles, and `tr_CY.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 754 | 0.12.0 |  |  | **Add `ca_ES` with its given names by sex, last names and titles, and `ca_ES.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 757 | 0.12.0 |  |  | **Add `eu_ES` with its given names by sex, last names and titles, and `eu_ES.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 760 | 0.12.0 |  |  | **Add `gl_ES` with its given names by sex, last names and titles, and `gl_ES.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 763 | 0.12.0 |  |  | **Add `fy_NL` with its given names by sex, last names and titles, and `fy_NL.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 766 | 0.12.0 |  |  | **Add `de_IT` with its given names by sex, last names and titles, and `de_IT.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 769 | 0.12.0 |  |  | **Add `se_NO` with its given names by sex, last names and titles, and `se_NO.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 772 | 0.12.0 |  |  | **Add `se_SE` with its given names by sex, last names and titles, and `se_SE.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 775 | 0.12.0 |  |  | **Add `se_FI` with its given names by sex, last names and titles, and `se_FI.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 255 | 0.12.0 |  |  | **Give `misc.creditcard` a row per network, with its IIN, length, CVV and expiry, and its Luhn check digit.** | 2 | 1 | 2 | 3 | 3 | 1 by 1, 3 by 3, 2 by 2 | 2.5 |
| 117 | 0.12.0 |  |  | **List the fields of what a path has reached when its next segment names one that is not there: `{/word as a}{a.zz}` reports `no field "zz"; word has w`.** | 1 | 1 | 1 | 1 | 2 | 1 by 1, 5 by 4 | 2.5 |
| 596 | 0.12.0 |  | owner | **Publish an article on why Nordic test data needs national ids and addresses that match, and post fejkdata where Go and testing developers ask for tools.** | 1 | 2 | 1 | 2 | 2 | 1.1 by 4 | 2.4 |
| 168 | 0.12.0 |  | principle | **Test in the merge gate the shared steps of `data-import/`, starting with `geo.fence`, the småort steps of `geo-se.py`, and the name-shape rules of `company-no.py` and `company_names.py`.** | 3 | 1 | 1 | 3 | 5 | code health by 3 | 2.3 |
| 457 | 0.12.0 |  |  | **Rename each script under `data-import/` to a name `import` can spell, so a test imports it like any module and the mutation tests can run on the folder.** | 3 | 1 | 1 | 3 | 5 | code health by 3 | 2.3 |
| 257 | 0.12.0 |  |  | **Add `misc.ean`, `upc`, `gtin`, `isbn`, `issn`, `imei`, `asin` and `sku`, with their check digits, under GS1's demo prefix 952 where one applies.** | 2 | 1 | 2 | 3 | 4 | 1 by 2, 2 by 3, 3 by 3 | 2.2 |
| 684 | 0.12.0 |  |  | **Add `mt_MT.phone`, drawn from Malta's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 690 | 0.12.0 | 688 |  | **Add `nl_NL.phone`, drawn from the Netherlands's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 696 | 0.12.0 | 694 |  | **Add `pl_PL.phone`, drawn from Poland's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 702 | 0.12.0 | 700 |  | **Add `pt_PT.phone`, drawn from Portugal's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 708 | 0.12.0 | 706 |  | **Add `ro_RO.phone`, drawn from Romania's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 714 | 0.12.0 | 712 |  | **Add `sk_SK.phone`, drawn from Slovakia's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 720 | 0.12.0 | 718 |  | **Add `sl_SI.phone`, drawn from Slovenia's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 726 | 0.12.0 | 724 |  | **Add `es_ES.phone`, drawn from Spain's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 784 | 0.12.0 | 782 |  | **Add `fo_FO.phone`, drawn from the Faroe Islands's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 389 | 0.12.0 |  |  | **Add `misc.rrule`, recurrence rules a test checks against RFC 5545's grammar.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2 by 1, 3 by 2 | 2.2 |
| 530 | 0.12.0 |  |  | **Draw `en_US.ssn` from the series the SSA never issues, area `000`, `666` or `900` to `999`, and say in the README which checker refuses it.** | 2 | 2 | 2 | 4 | 3 | 3.3 by 6 | 2.2 |
| 406 | 0.12.0 |  |  | **Add a transform that writes a value escaped for a JSON string, so a text template spelling JSON stays valid whatever a drawn value holds.** | 2 | 1 | 1 | 2 | 2 | 1 by 2, 4 by 2 | 2.2 |
| 570 | 0.12.0 |  |  | **Ship odd valid emails, and invalid ones under an `invalid` path.** | 1 | 1 | 1 | 1 | 3 | 1 by 3, 3 by 2 | 2.2 |
| 260 | 0.12.0 |  |  | **Add `misc.element`, `misc.unit` and `misc.planet`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2 by 2, 3.2 by 2 | 2.1 |
| 261 | 0.12.0 |  |  | **Add `misc.animal` by class, and `misc.plant`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2 by 2, 3.2 by 2 | 2.1 |
| 164 | 0.12.0 |  |  | **Let a table's format or a cell bind a name, which lives in that format or cell and keeps one pick through the draw.** | 2 | 1 | 2 | 3 | 2 | 1 by 1, 4 by 3 | 2.1 |
| 262 | 0.12.0 |  |  | **Add `misc.bloodtype`, weighted by its global distribution.** | 1 | 2 | 1 | 2 | 1 | 1 by 1, 2 by 1, 3.2 by 1 | 2.0 |
| 50 | 0.12.0 |  |  | **Reword `prove`'s refusal of a typed column reading a row, `{/region}`.** | 1 | 1 | 1 | 1 | 2 | 1 by 1, 5 by 3 | 2.0 |
| 52 | 0.12.0 |  |  | **Name the file a link error comes from beside its category path, `sub.x (/d/a/sub/x.json): …`.** | 1 | 1 | 1 | 1 | 2 | 1 by 1, 5 by 3 | 2.0 |
| 92 | 0.12.0 |  |  | **Name the hyphenated field in a `calc`'s refusal, and say to rename it: today `{calc(postal-code * 2)}` reports `no field "postal"`.** | 1 | 1 | 1 | 1 | 2 | 1 by 1, 5 by 3 | 2.0 |
| 219 | 0.12.0 |  |  | **Name the path and the Go type where a struct field's type cannot hold what its tag renders: `sv_SE.person renders text, which int cannot hold`.** | 1 | 1 | 1 | 1 | 2 | 1 by 1, 5 by 3 | 2.0 |
| 221 | 0.12.0 |  |  | **Refuse two references under a record `--format` by saying a run renders one record: today `{/users}{/orders}` reports that an inline record has no fields.** | 1 | 1 | 1 | 1 | 2 | 1 by 1, 5 by 3 | 2.0 |
| 224 | 0.12.0 |  |  | **Name the module in every error about its manifest or its files: today an `fs.FS` module's errors name only the file inside it.** | 1 | 1 | 1 | 1 | 2 | 1 by 1, 5 by 3 | 2.0 |
| 228 | 0.12.0 |  |  | **Offer `{/path as p}` where a token starts with a name nothing binds and no loaded path starts with, in a record's format too: today `{p.first}` with `p` unbound suggests `{/p.first}`.** | 2 | 1 | 1 | 2 | 2 | 1 by 1, 5 by 3 | 2.0 |
| 229 | 0.12.0 |  |  | **Name the line and column where JSON parsing stopped, when a template that opens like a JSON object then fails as a format string.** | 1 | 1 | 1 | 1 | 2 | 1 by 1, 5 by 3 | 2.0 |
| 602 | 0.12.0 |  |  | **Render a second template from the npm package in under 10 ms, today about 100 ms, by keeping the loaded data between renders.** | 2 | 1 | 2 | 3 | 3 | 1.2 by 3, 12 by 2 | 2.0 |
| 38 | 0.12.0 |  | defect | **Compare `calcParser.binary`'s operator as a rune.** | 1 | 1 | 2 | 2 | 1 | 1 by 1, 5 by 2 | 1.9 |
| 44 | 0.12.0 |  |  | **Have `misc.tld[se]` select the row keyed `.se`, or have its miss name `[.se]`.** | 1 | 1 | 1 | 1 | 1 | 1 by 1, 5 by 2 | 1.9 |
| 45 | 0.12.0 |  |  | **Name the node a selector follows in `childNamed`'s refusal.** | 1 | 1 | 1 | 1 | 1 | 1 by 1, 5 by 2 | 1.9 |
| 49 | 0.12.0 |  |  | **Report a CRLF rows file holding only its header as having no rows.** | 1 | 1 | 1 | 1 | 1 | 1 by 1, 5 by 2 | 1.9 |
| 110 | 0.12.0 |  |  | **Refuse an empty segment in a path `Fake` and `FakeRecord` take, as a reference does: `sv_SE.person.` reports `path has an empty segment`.** | 1 | 1 | 1 | 1 | 1 | 1 by 1, 5 by 2 | 1.9 |
| 225 | 0.12.0 |  |  | **Drop "a field cannot be named weight" from the refusal of a `weight` that is no number, and name the column a table's `weight` reads.** | 1 | 1 | 1 | 1 | 1 | 1 by 1, 5 by 2 | 1.9 |
| 355 | 0.12.0 |  |  | **Run `docker build .` and the Packages dry run on a release commit.** | 2 | 2 | 2 | 4 | 2 | 1.1 by 3 | 1.8 |
| 181 | 0.12.0 |  | decision | **Fail a load where two sources define one category, unless the library's option or the CLI's flag says the later replaces the earlier, and then make every read reach the replacement.** | 4 | 1 | 3 | 6 | 4 | 1 by 2, 5 by 5 | 1.8 |
| 81 | 0.12.0 |  | decision | **Refuse at load every `calc` operand not proven numeric and every divisor not proven nonzero, in a string column too.** | 3 | 1 | 3 | 5 | 4 | 1 by 1, 5 by 4, 3 by 2 | 1.8 |
| 35 | 0.12.0 |  |  | **Add `{base64url(n)}` for JWT shapes.** | 1 | 1 | 1 | 1 | 2 | 1 by 1, 2 by 2 | 1.7 |
| 265 | 0.12.0 |  |  | **Add `misc.commit` messages, branch names and `sha`s.** | 1 | 1 | 1 | 1 | 2 | 1 by 1, 2 by 2 | 1.7 |
| 258 | 0.12.0 |  |  | **Add `misc.product` names, adjectives, materials and departments, and `misc.garmentsize`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2 by 3 | 1.7 |
| 266 | 0.12.0 |  |  | **Add `misc.password`, `hash`, `jwt`, `slug`, `hostname`, `avatar` and `placeholderimage`.** | 1 | 1 | 1 | 1 | 3 | 1 by 1, 2 by 3 | 1.7 |
| 605 | 0.12.0 |  |  | **Run linked templates from the Python and npm packages, with a function that takes each template and its count.** | 2 | 2 | 3 | 5 | 3 | 1.3 by 4 | 1.7 |
| 196 | 0.12.0 |  | decision | **Name, in the error for a reference nothing loaded provides, the module the reader's manifest reads by default that would provide it, or say none does.** | 3 | 1 | 2 | 4 | 4 | 1 by 1, 5 by 6 | 1.7 |
| 263 | 0.12.0 |  |  | **Add `misc.color` names with their hex, rgb, hsl and cmyk forms.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2 by 2, 3.2 by 1 | 1.7 |
| 685 | 0.12.0 |  |  | **Add `mt_MT.company`, `mt_MT.email` and `mt_MT.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 691 | 0.12.0 | 688 |  | **Add `nl_NL.company`, `nl_NL.email` and `nl_NL.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 697 | 0.12.0 | 694 |  | **Add `pl_PL.company`, `pl_PL.email` and `pl_PL.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 703 | 0.12.0 | 700 |  | **Add `pt_PT.company`, `pt_PT.email` and `pt_PT.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 709 | 0.12.0 | 706 |  | **Add `ro_RO.company`, `ro_RO.email` and `ro_RO.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 715 | 0.12.0 | 712 |  | **Add `sk_SK.company`, `sk_SK.email` and `sk_SK.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 721 | 0.12.0 | 718 |  | **Add `sl_SI.company`, `sl_SI.email` and `sl_SI.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 727 | 0.12.0 | 724 |  | **Add `es_ES.company`, `es_ES.email` and `es_ES.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 731 | 0.12.0 | 730 |  | **Add `fr_BE.company`, `fr_BE.email` and `fr_BE.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 732 | 0.12.0 | 626, 730 |  | **Add `fr_BE.address`, printing `geo/BE`'s places and streets by their French names where the source gives one.** | 2 | 2 | 1 | 3 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 734 | 0.12.0 | 733 |  | **Add `de_BE.company`, `de_BE.email` and `de_BE.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 735 | 0.12.0 | 626, 733 |  | **Add `de_BE.address`, printing `geo/BE`'s places and streets by their German names where the source gives one.** | 2 | 2 | 1 | 3 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 737 | 0.12.0 | 736 |  | **Add `lb_LU.company`, `lb_LU.email` and `lb_LU.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 738 | 0.12.0 | 680, 736 |  | **Add `lb_LU.address`, printing `geo/LU`'s places and streets by their Luxembourgish names where the source gives one.** | 2 | 2 | 1 | 3 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 740 | 0.12.0 | 739 |  | **Add `de_LU.company`, `de_LU.email` and `de_LU.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 741 | 0.12.0 | 680, 739 |  | **Add `de_LU.address`, printing `geo/LU`'s places and streets by their German names where the source gives one.** | 2 | 2 | 1 | 3 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 743 | 0.12.0 | 742 |  | **Add `sv_FI.company`, `sv_FI.email` and `sv_FI.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 744 | 0.12.0 | 742 |  | **Add `sv_FI.address`, printing `geo.FI`'s places and streets by their Swedish names where the source gives one.** | 2 | 2 | 1 | 3 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 746 | 0.12.0 | 745 |  | **Add `ga_IE.company`, `ga_IE.email` and `ga_IE.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 747 | 0.12.0 | 668, 745 |  | **Add `ga_IE.address`, printing `geo/IE`'s places and streets by their Irish names where the source gives one.** | 2 | 2 | 1 | 3 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 749 | 0.12.0 | 748 |  | **Add `en_MT.company`, `en_MT.email` and `en_MT.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 686 | 0.12.0 |  |  | **Add `geo/MT` with Malta's places and postal codes, and `mt_MT.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 750 | 0.12.0 | 686, 748 |  | **Add `en_MT.address`, printing `geo/MT`'s places and streets by their English names where the source gives one.** | 2 | 2 | 1 | 3 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 752 | 0.12.0 | 751 |  | **Add `tr_CY.company`, `tr_CY.email` and `tr_CY.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 753 | 0.12.0 | 644, 751 |  | **Add `tr_CY.address`, printing `geo/CY`'s places and streets by their Turkish names where the source gives one.** | 2 | 2 | 1 | 3 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 755 | 0.12.0 | 754 |  | **Add `ca_ES.company`, `ca_ES.email` and `ca_ES.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 728 | 0.12.0 | 724 |  | **Add `geo/ES` with Spain's places and postal codes, and `es_ES.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 756 | 0.12.0 | 728, 754 |  | **Add `ca_ES.address`, printing `geo/ES`'s places and streets by their Catalan names where the source gives one.** | 2 | 2 | 1 | 3 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 758 | 0.12.0 | 757 |  | **Add `eu_ES.company`, `eu_ES.email` and `eu_ES.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 759 | 0.12.0 | 728, 757 |  | **Add `eu_ES.address`, printing `geo/ES`'s places and streets by their Basque names where the source gives one.** | 2 | 2 | 1 | 3 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 761 | 0.12.0 | 760 |  | **Add `gl_ES.company`, `gl_ES.email` and `gl_ES.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 762 | 0.12.0 | 728, 760 |  | **Add `gl_ES.address`, printing `geo/ES`'s places and streets by their Galician names where the source gives one.** | 2 | 2 | 1 | 3 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 764 | 0.12.0 | 763 |  | **Add `fy_NL.company`, `fy_NL.email` and `fy_NL.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 692 | 0.12.0 | 688 |  | **Add `geo/NL` with the Netherlands's places and postal codes, and `nl_NL.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 765 | 0.12.0 | 692, 763 |  | **Add `fy_NL.address`, printing `geo/NL`'s places and streets by their West Frisian names where the source gives one.** | 2 | 2 | 1 | 3 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 767 | 0.12.0 | 766 |  | **Add `de_IT.company`, `de_IT.email` and `de_IT.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 768 | 0.12.0 | 674, 766 |  | **Add `de_IT.address`, printing `geo/IT`'s places and streets by their German names where the source gives one.** | 2 | 2 | 1 | 3 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 770 | 0.12.0 | 769 |  | **Add `se_NO.company`, `se_NO.email` and `se_NO.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 771 | 0.12.0 | 769 |  | **Add `se_NO.address`, printing `geo.NO`'s places and streets by their Northern Sami names where the source gives one.** | 2 | 2 | 1 | 3 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 773 | 0.12.0 | 772 |  | **Add `se_SE.company`, `se_SE.email` and `se_SE.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 774 | 0.12.0 | 772 |  | **Add `se_SE.address`, printing `geo.SE`'s places and streets by their Northern Sami names where the source gives one.** | 2 | 2 | 1 | 3 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 776 | 0.12.0 | 775 |  | **Add `se_FI.company`, `se_FI.email` and `se_FI.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 777 | 0.12.0 | 775 |  | **Add `se_FI.address`, printing `geo.FI`'s places and streets by their Northern Sami names where the source gives one.** | 2 | 2 | 1 | 3 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 779 | 0.12.0 | 778 |  | **Add `sv_AX.company`, `sv_AX.email` and `sv_AX.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 785 | 0.12.0 | 782 |  | **Add `fo_FO.company`, `fo_FO.email` and `fo_FO.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 405 | 0.12.0 |  |  | **Let `repeat` take a range, such as 5 to 15, drawing the count on each render.** | 2 | 1 | 1 | 2 | 3 | 1 by 2, 4 by 2 | 1.7 |
| 13 | 0.12.0 |  | defect | **Place xlsx cells by their `r` reference in `data-import/xlsx.py`.** | 1 | 2 | 2 | 3 | 2 | 1 by 1, 3.2 by 2 | 1.6 |
| 165 | 0.12.0 |  |  | **Let a table carry `name` with neither `key` nor `parent`, and list the rows a name matches by their line where it matches several.** | 1 | 1 | 1 | 1 | 2 | 1 by 1, 4 by 2 | 1.6 |
| 166 | 0.12.0 |  |  | **Let a key or name cell hold a bracket, a brace, a double quote or a pipe, so the table loads, its row draws at random, and only a selector cannot reach it.** | 1 | 1 | 1 | 1 | 2 | 1 by 1, 4 by 2 | 1.6 |
| 39 | 0.12.0 |  |  | **Stop the `fence.FieldKinds` suggestion naming a field's own kind or a narrower one.** | 1 | 1 | 1 | 1 | 2 | 1 by 1, 5 by 2 | 1.6 |
| 42 | 0.12.0 |  |  | **Refuse a struct tag's `datatype` other than its Go type's before proving its values, as the README's Library section promises.** | 1 | 1 | 1 | 1 | 2 | 1 by 1, 5 by 2 | 1.6 |
| 46 | 0.12.0 |  |  | **Report the same error every load for a table with two bad options.** | 1 | 1 | 1 | 1 | 2 | 1 by 1, 5 by 2 | 1.6 |
| 51 | 0.12.0 |  |  | **Spell a table one way across the errors that name it.** | 1 | 1 | 1 | 1 | 2 | 1 by 1, 5 by 2 | 1.6 |
| 115 | 0.12.0 |  |  | **Spell a rows file's line one way in every error, naming the file.** | 1 | 1 | 1 | 1 | 2 | 1 by 1, 5 by 2 | 1.6 |
| 259 | 0.12.0 |  |  | **Add `misc.airport` with its IATA and ICAO codes, territory and municipality, `misc.airline`, `misc.aircraft`, and `misc.flight`, `seat` and `pnr`.** | 2 | 2 | 1 | 3 | 5 | 1 by 2, 2 by 4, 3.2 by 3 | 1.5 |
| 610 | 0.12.0 |  | owner | **Set `@larvit/fejkdata`'s publishing access to "Require two-factor authentication and disallow tokens", and check its live page, once 0.9.0 is published.** | 1 | 1 | 2 | 2 | 1 | 1.1 by 2 | 1.5 |
| 571 | 0.12.0 |  |  | **Ship odd dates, prices and numbers at their boundaries.** | 1 | 1 | 1 | 1 | 3 | 1 by 3 | 1.4 |
| 267 | 0.12.0 |  |  | **Add `misc.book` titles and authors, `misc.genre`, `misc.instrument`, and `misc.dish` and `misc.ingredient`.** | 1 | 2 | 1 | 2 | 4 | 1 by 1, 2 by 2, 3.2 by 2 | 1.4 |
| 32 | 0.12.0 |  |  | **Add `misc.browser` as the parent of `misc.useragent`, so `misc.browser[Chrome].useragent` resolves.** | 2 | 1 | 1 | 2 | 3 | 1 by 1, 2 by 2 | 1.3 |
| 264 | 0.12.0 |  |  | **Add `misc.programminglanguage`, `misc.os`, `misc.database`'s columns, types and engines, and `misc.fileext`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2 by 2 | 1.3 |
| 268 | 0.12.0 |  |  | **Add `misc.lorem`, `hacker`, `hipster`, `catchphrase`, `buzzword` and `quote`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2 by 2 | 1.3 |
| 387 | 0.12.0 |  |  | **Let a template draw a number from a bounded normal distribution, so durations and start times cluster without weighted ranges.** | 2 | 1 | 2 | 3 | 3 | 1 by 2, 4 by 1 | 1.3 |
| 109 | 0.12.0 |  | principle | **Indent every script under `data-import/` with hard tabs, as `AGENTS.md` requires and `release-tooling/` does.** | 1 | 2 | 1 | 2 | 4 | code health by 1 | 1.3 |
| 91 | 0.12.0 |  |  | **Accept a path through a name as a `calc` operand, so `{/misc.coordinate as c}{c}: {calc(c.lat * 60)}` computes from the coordinate `{c}` prints.** | 3 | 1 | 2 | 4 | 4 | 1 by 1, 4 by 4 | 1.3 |
| 23 | 0.12.0 |  |  | **Give every other shipped category that could reach something real a path that never does.** | 2 | 2 | 2 | 4 | 5 | 1 by 2, 3.3 by 6 | 1.3 |
| 158 | 0.12.0 |  |  | **Drop a UTF-8 byte order mark that starts stdin, and say in the README how to stop PowerShell 5.1 sending `Göteborg` as `G?teborg`.** | 1 | 1 | 1 | 1 | 2 | 1 by 2 | 1.3 |
| 194 | 0.12.0 |  | decision | **Let a data author write and check their own `.fejkdata.json` index with the library or the CLI, and fail a load whose index leaves out a category file.** | 2 | 1 | 2 | 3 | 4 | 1 by 1, 5 by 4 | 1.2 |
| 573 | 0.12.0 | 568, 569, 570, 571, 572 |  | **Map each falsehood about names, addresses, emails, dates and text to the path that tests it in `docs/edge-cases.md`, and show in the README how to mix odd values in.** | 1 | 2 | 1 | 2 | 2 | 1.1 by 2 | 1.2 |
| 698 | 0.12.0 | 694 |  | **Add `geo/PL` with Poland's places and postal codes, and `pl_PL.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 704 | 0.12.0 | 700 |  | **Add `geo/PT` with Portugal's places and postal codes, and `pt_PT.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 710 | 0.12.0 | 706 |  | **Add `geo/RO` with Romania's places and postal codes, and `ro_RO.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 716 | 0.12.0 | 712 |  | **Add `geo/SK` with Slovakia's places and postal codes, and `sk_SK.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 722 | 0.12.0 | 718 |  | **Add `geo/SI` with Slovenia's places and postal codes, and `sl_SI.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 781 | 0.12.0 | 778 |  | **Add `geo/AX` with Åland's places, postal codes and streets, and `sv_AX.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 786 | 0.12.0 | 782 |  | **Add `geo/FO` with the Faroe Islands's places and postal codes, and `fo_FO.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 269 | 0.12.0 |  |  | **Add `misc.direction`, `misc.continent` and `misc.ulid`.** | 1 | 1 | 1 | 1 | 2 | 1 by 1, 2 by 1 | 1.2 |
| 361 | 0.12.0 |  |  | **Test `@larvit/fejkdata` in the gate on Node, Bun, Deno and a headless browser, and pin that its seeded renders match the Go library's byte for byte.** | 3 | 1 | 2 | 4 | 4 | 1.2 by 4 | 1.2 |
| 687 | 0.12.0 | 686 |  | **Give `geo/MT`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 693 | 0.12.0 | 692 |  | **Give `geo/NL`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 699 | 0.12.0 | 698 |  | **Give `geo/PL`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 705 | 0.12.0 | 704 |  | **Give `geo/PT`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 711 | 0.12.0 | 710 |  | **Give `geo/RO`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 717 | 0.12.0 | 716 |  | **Give `geo/SK`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 723 | 0.12.0 | 722 |  | **Give `geo/SI`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 729 | 0.12.0 | 728 |  | **Give `geo/ES`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 787 | 0.12.0 | 786 |  | **Give `geo/FO`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 161 | 0.12.0 |  |  | **Let a field whose name starts or ends with whitespace be bound to a name, or refuse such an identifier, so `{ x as p}` means one thing.** | 1 | 1 | 1 | 1 | 2 | 1 by 1, 4 by 1 | 1.1 |
| 29 | 0.12.0 |  |  | **Let a path go from a selected row into the template beside its family: `geo.US.locality[1714000].address`.** | 3 | 1 | 2 | 4 | 4 | 1 by 1, 4 by 3 | 1.0 |
| 604 | 0.12.0 |  | decision | **Carry a parent's null, tab and line break whole to the children of a run, and accept a one-column parent that draws an empty or null value.** | 3 | 2 | 3 | 6 | 5 | 1 by 3, 5 by 3 | 1.0 |
| 544 | 0.12.0 |  |  | **Find out whether a very high repeat limit, nested repeats included, can render in bounded memory, and write down what it takes.** | 3 | 3 | 2 | 6 | 3 | 12 by 3 | 1.0 |
| 36 | 0.12.0 |  |  | **Report every mistake a load finds in one error, as the decision "A load reports every mistake at once" states.** | 3 | 1 | 2 | 4 | 6 | 1 by 3, 5 by 7 | 0.9 |
| 56 | 0.12.0 |  | defect | **Build on a manual run of `test.yml` on `main`.** | 1 | 2 | 1 | 2 | 1 | 1.1 by 1 | 0.7 |
| 833 | 0.12.0 |  |  | **Prove a child's typed column, `calc` and id call over a `/run` parent's column the same under every seed, also where the parent is a table or the reader is an id call.** | 3 | 2 | 2 | 5 | 4 | 5 by 3 | 0.7 |
| 53 | 0.12.0 |  |  | **Let a table column carry a `datatype`, so `--format json` writes `"safe": true` and `--format sql` a boolean.** | 3 | 1 | 2 | 4 | 5 | 1 by 2, 4 by 2 | 0.7 |
| 404 | 0.12.0 |  |  | **Let a template in a `repeat` or a choice item bind a name to a path through an enclosing name, `{l.street as s}`, so each render draws a fresh row inside the enclosing pick.** | 3 | 2 | 2 | 5 | 6 | 1 by 3, 4 by 4 | 0.6 |
| 55 | 0.12.0 |  |  | **Document `ErrNoColumns` and `MaxRepeat` in the README's Library section.** | 1 | 2 | 1 | 2 | 2 | 1 by 1 | 0.6 |
| 75 | 0.12.0 |  |  | **Run every README `sh` and `text` example as a test, and compare each "Renders" line to a seeded render.** | 2 | 1 | 1 | 2 | 5 | 1 by 1, 4 by 3 | 0.6 |
| 17 | 0.12.0 |  |  | **Give every shipped category a column for each part its format composes, and one record shape across the national ids; re-pin the shape.** | 3 | 1 | 3 | 5 | 6 | 1 by 1, 4 by 3, 2 by 2 | 0.5 |
| 816 | 0.12.0 |  |  | **Give each shipped country a company registration number and a VAT id, with their check digits, as `sv_SE.organisationsnummer` and its `vat` do.** | 3 | 2 | 2 | 5 | 7 | 1 by 3, 2.1 by 4, 3 by 3 | 0.5 |
| 14 | 0.12.0 |  |  | **Spell `misc.creditcard`'s digit runs `{digits(n)}`.** | 1 | 1 | 1 | 1 | 2 | 4 by 1 | 0.5 |
| 33 | 0.12.0 |  |  | **Group `data/misc` into folders where a group name makes a path easier to guess.** | 3 | 1 | 3 | 5 | 5 | 1 by 1, 4 by 2 | 0.5 |
| 802 | 0.12.0 |  |  | **Word every Eurostat licence line as the copyright notice does: reuse with the source acknowledged, not CC BY 4.0.** | 2 | 2 | 1 | 3 | 3 | 1 by 1 | 0.5 |
| 193 | 0.12.0 |  | decision | **Move the largest shipped packages into nested Go modules that keep their import paths, once `TestShippedDataStaysUnder100MiB` fails.** | 4 | 2 | 3 | 7 | 6 | 1 by 1, 2 by 3 | 0.4 |
| 407 | 0.12.0 |  |  | **Let a choice deal its items in exact counts across a run's renders, so 200 issues hold exactly 4 in progress, where weights only approach it.** | 3 | 2 | 2 | 5 | 6 | 1 by 3 | 0.3 |
| 129 | 0.12.0 |  | decision | **Take a template wherever the library renders, so `fake:"{/sv_SE.person.first}"` and `Fake("{/sv_SE.person}")` render, and text with no `{…}` prints as written, as the CLI already does.** | 4 | 1 | 3 | 6 | 8 | 1 by 3, 4 by 7 | 0.2 |
| 41 | 0.12.0 |  | decision | **Key every table by one key column, as the decision "A table selects by one key column, a code, never a free-form name" states.** | 4 | 1 | 3 | 6 | 7 | 1 by 1, 4 by 4 | 0.2 |
| 186 | 0.12.0 |  | decision | **Load a module carrying functions through an option of its own, its functions reaching the generator's randomness and date through an interface the root declares.** | 4 | 1 | 3 | 6 | 7 | 1 by 3 | 0.2 |
| 64 | 0.13.0 |  |  | **Give every entry in `docs/decisions.md` the goal it serves, its date, who made it and the premise it rests on.** | 1 | 2 | 1 | 2 | 4 | code health by 2 | 2.6 |
| 578 | 0.13.0 |  |  | **Draw number ranges, fractions, `bis`, `ter` and `quater`, and house names as odd house numbers.** | 2 | 1 | 2 | 3 | 3 | 2.1 by 2, 1 by 3 | 2.2 |
| 576 | 0.13.0 |  |  | **Offer a gender value that can be nonbinary, undisclosed or unknown, beside the two-valued `sex` that names and ids read.** | 2 | 1 | 2 | 3 | 3 | 1 by 3, 2.1 by 1 | 1.8 |
| 577 | 0.13.0 |  |  | **Draw apartments, floors, staircases, c/o and company lines, PO boxes and poste restante as optional address parts in each country.** | 3 | 2 | 2 | 5 | 6 | 2.1 by 5, 1 by 4 | 0.9 |
| 580 | 0.13.0 | 577 |  | **Offer addresses of one, three, four and five lines, with and without a country line.** | 2 | 1 | 2 | 3 | 3 | 2.1 by 2, 1 by 2 | 1.8 |
| 583 | 0.13.0 |  |  | **Draw `en_US.phone.international`, and ship odd phone numbers: extensions, vanity letters, `00` prefixes, odd spacing, non-ASCII digits, and invalid ones.** | 2 | 2 | 2 | 4 | 4 | 2.1 by 2, 1 by 3 | 1.5 |
| 581 | 0.13.0 |  |  | **Ship odd addresses from countries outside the shipped ones.** | 1 | 2 | 1 | 2 | 3 | 1 by 3 | 1.4 |
| 584 | 0.13.0 |  |  | **Draw a datetime in any zone with its true offset that day, and the local times that a clock change skips or repeats.** | 3 | 1 | 2 | 4 | 5 | 1 by 5, 3 by 3 | 1.4 |
| 62 | 0.13.0 |  |  | **Add `{btc()}` and `{eth()}`.** | 2 | 1 | 2 | 3 | 4 | 1 by 1, 2 by 2, 3 by 2 | 1.4 |
| 582 | 0.13.0 |  |  | **Draw the longest, the shortest and the non-ASCII places, and the postal codes that many places share, by path.** | 2 | 1 | 1 | 2 | 3 | 1 by 2, 3 by 1 | 1.3 |
| 574 | 0.13.0 |  |  | **Draw a middle name, an initial, a suffix and a title after the name in each locale's `person` where people there use them.** | 3 | 1 | 2 | 4 | 5 | 2.1 by 4, 1 by 3 | 1.2 |
| 575 | 0.13.0 |  |  | **Offer a person's previous, preferred and legal name as values that agree with the person.** | 2 | 1 | 2 | 3 | 4 | 2.1 by 2, 1 by 2 | 1.2 |
| 579 | 0.13.0 |  |  | **Ship localities with no street, with an address that names the locality and a number.** | 3 | 2 | 2 | 5 | 5 | 2.1 by 3, 3.2 by 2 | 0.8 |
| 59 | 0.13.0 |  |  | **Promise in `Generator`'s godoc that its renders run one at a time.** | 1 | 2 | 1 | 2 | 1 | 1 by 1 | 0.8 |
| 65 | 0.13.0 |  |  | **Hold every change `AGENTS.md` says owes a `CHANGELOG.md` entry to one in CI.** | 2 | 2 | 1 | 3 | 3 | 1 by 1 | 0.5 |
| 587 | 0.14.0 |  | question | **Decide whether an `--edge 5%` flag mixes odd values into any template, once the odd-value tables have been in use.** | 1 | 2 | 1 | 2 | 1 | 1 by 3 | 2.3 |
| 585 | 0.14.0 |  |  | **Add `nfc` and `nfd` transforms.** | 2 | 1 | 2 | 3 | 3 | 1 by 2, 4 by 1 | 1.3 |
| 591 | 0.14.0 |  |  | **Ship skipped days and ambiguous date spellings.** | 1 | 1 | 1 | 1 | 2 | 1 by 2 | 1.3 |
| 592 | 0.14.0 |  |  | **Ship odd company names, such as `! LTD`, script-like names, emoji, digits only and very long ones.** | 1 | 1 | 1 | 1 | 2 | 1 by 2 | 1.3 |
| 590 | 0.14.0 |  |  | **Ship odd URLs, file names, version numbers and IP spellings.** | 1 | 1 | 1 | 1 | 3 | 1 by 2 | 0.9 |
| 595 | 0.14.0 |  |  | **Let a CLI flag make CSV cells that start a spreadsheet formula harmless.** | 2 | 1 | 2 | 3 | 3 | 1 by 2 | 0.9 |
| 588 | 0.14.0 |  |  | **Draw each row of a table exactly once, so a test run covers every odd value rather than some by chance.** | 3 | 1 | 2 | 4 | 5 | 1 by 4, 4 by 1 | 0.9 |
| 594 | 0.14.0 |  |  | **Give `misc.territory` every currency and calling code a territory uses, and add Kosovo and Antarctica.** | 3 | 2 | 2 | 5 | 5 | 3.2 by 3, 1 by 2 | 0.8 |
| 586 | 0.14.0 |  |  | **Add transforms that make a value messy: stray spaces, doubled spaces, a case flip, a typo and broken encoding.** | 2 | 1 | 2 | 3 | 5 | 1 by 4 | 0.8 |
| 472 | 0.15.0 |  | question | **Decide how the shipped data is split into files and modules before it reaches the first size wall.** | 1 | 2 | 1 | 2 | 1 | 2 by 3 | 2.0 |
| 471 | 0.15.0 |  | decision | **Prove each shipped module in its own test package, so the test cache skips the data that didn't change.** | 2 | 2 | 1 | 3 | 4 | code health by 2, 1 by 1 | 2.9 |
| 473 | 0.15.0 | 469 | decision | **Publish a bulk-throughput benchmark beside gofakeit, faker-js, Mimesis and Faker, with the command that reproduces each row.** | 3 | 2 | 1 | 4 | 4 | 1 by 3, 12.3 by 3 | 1.6 |
| 468 | 0.15.0 |  | decision | **Set the CLI's GC target to 400 unless `GOGC` is set.** | 1 | 2 | 2 | 3 | 1 | 12.3 by 3 | 1.5 |
| 465 | 0.15.0 |  | decision | **Load a table's rows under one parent on that parent's first reach, from an index `go generate` writes beside the manifest, for every large table.** | 4 | 2 | 3 | 7 | 8 | 12.2 by 8 | 0.2 |
| 470 | 0.15.0 | 465 | decision | **Hold a parsed block of a table as its text and its row offsets, not one string per cell.** | 3 | 1 | 3 | 5 | 6 | 1 by 2 | 0.2 |
| 206 | 0.16.0 |  |  | **Add `zh_CN` with its given names by sex, last names and titles, and `zh_CN.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 277 | 0.16.0 | 206 |  | **Add `zh_CN`'s national personal id, the 18-digit resident identity card number, with its check digits.** | 2 | 1 | 2 | 3 | 3 | 1 by 2, 2.1 by 3, 3 by 3 | 3.3 |
| 208 | 0.16.0 |  |  | **Add `es_MX` with its given names by sex, last names and titles, and `es_MX.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 282 | 0.16.0 | 208 |  | **Add `es_MX`'s national personal id, the CURP, with its check digits.** | 2 | 1 | 2 | 3 | 3 | 1 by 2, 2.1 by 3, 3 by 3 | 3.3 |
| 212 | 0.16.0 |  |  | **Add `pt_BR` with its given names by sex, last names and titles, and `pt_BR.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 287 | 0.16.0 | 212 |  | **Add `pt_BR`'s national personal id, the CPF, with its check digits.** | 2 | 1 | 2 | 3 | 3 | 1 by 2, 2.1 by 3, 3 by 3 | 3.3 |
| 207 | 0.16.0 |  |  | **Add `hi_IN` with its given names by sex, last names and titles, and `hi_IN.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 306 | 0.16.0 | 207 |  | **Add `hi_IN`'s national personal id, the Aadhaar number, with its check digits.** | 2 | 1 | 2 | 3 | 3 | 1 by 2, 2.1 by 3, 3 by 3 | 3.3 |
| 209 | 0.16.0 |  | decision | **Add `ar_EG` with its given names by sex, last names and titles, and `ar_EG.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 310 | 0.16.0 | 209 |  | **Add `ar_EG`'s national personal id, the national ID number, with its check digits.** | 2 | 1 | 2 | 3 | 3 | 1 by 2, 2.1 by 3, 3 by 3 | 3.3 |
| 211 | 0.16.0 |  |  | **Add `bn_BD` with its given names by sex, last names and titles, and `bn_BD.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 314 | 0.16.0 | 211 |  | **Add `bn_BD`'s national personal id, the NID number, with its check digits.** | 2 | 1 | 2 | 3 | 3 | 1 by 2, 2.1 by 3, 3 by 3 | 3.3 |
| 213 | 0.16.0 |  |  | **Add `id_ID` with its given names by sex, last names and titles, and `id_ID.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 318 | 0.16.0 | 213 |  | **Add `id_ID`'s national personal id, the NIK, with its check digits.** | 2 | 1 | 2 | 3 | 3 | 1 by 2, 2.1 by 3, 3 by 3 | 3.3 |
| 214 | 0.16.0 |  | decision | **Add `ur_PK` with its given names by sex, last names and titles, and `ur_PK.person`.** | 2 | 2 | 1 | 3 | 3 | 1 by 2, 2.1 by 4 | 2.6 |
| 322 | 0.16.0 | 214 |  | **Add `ur_PK`'s national personal id, the CNIC number, with its check digits.** | 2 | 1 | 2 | 3 | 3 | 1 by 2, 2.1 by 3, 3 by 3 | 3.3 |
| 348 | 1.0.0 |  | question | **Decide how a Go minor that drops a system the binaries run on, such as an older macOS, ships from 1.0.0 on, where dropping a system is a major, and record it in the decision "CI releases each update to what a release carries at once, as a fejkdata patch cut from the last release's tag".** | 1 | 2 | 1 | 2 | 1 | 1.1 by 3 | 2.2 |
| 69 | 1.0.0 |  |  | **Announce v1.0.0 where a developer choosing a fake-data tool already reads, with a README first screen for someone deciding in a minute.** | 1 | 2 | 1 | 2 | 3 | 1 by 8 | 3.8 |
| 396 | 1.1.0 |  | question | **Decide whether `fejkdata` writes Go struct types, and TypeScript types for the npm package, from a record's columns.** | 1 | 1 | 1 | 1 | 1 | 1 by 2 | 1.5 |
| 190 | 1.1.0 |  | question | **Decide whether fejkdata pseudonymises real datasets, and if so add the goal, the audience persona and the items below to the README and the plan.** | 4 | 2 | 3 | 7 | 9 | 1 by 4, 3 by 3 | 0.1 |
| 250 | 1.3.0 |  |  | **Add `en_US.holiday`, the federal holidays.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 4, 3.2 by 2 | 2.9 |
| 198 | 1.3.0 |  |  | **Fetch the TIGER files of every county a drawn US place spans, so a place's streets and postal codes cover all of it.** | 2 | 2 | 2 | 4 | 3 | 1 by 1, 2.1 by 2, 3.3 by 3 | 2.4 |
| 276 | 1.3.0 | 206 |  | **Add `zh_CN.phone`, drawn from China's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 281 | 1.3.0 | 208 |  | **Add `es_MX.phone`, drawn from Mexico's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 286 | 1.3.0 | 212 |  | **Add `pt_BR.phone`, drawn from Brazil's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 305 | 1.3.0 | 207 |  | **Add `hi_IN.phone`, drawn from India's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 309 | 1.3.0 | 209 |  | **Add `ar_EG.phone`, drawn from Egypt's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 313 | 1.3.0 | 211 |  | **Add `bn_BD.phone`, drawn from Bangladesh's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 317 | 1.3.0 | 213 |  | **Add `id_ID.phone`, drawn from Indonesia's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 321 | 1.3.0 | 214 |  | **Add `ur_PK.phone`, drawn from Pakistan's numbering plan.** | 1 | 2 | 1 | 2 | 2 | 1 by 1, 2.1 by 3 | 2.2 |
| 248 | 1.3.0 |  |  | **Add `en_US.car`, a make and model from NHTSA vPIC.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 2, 3.2 by 2 | 2.0 |
| 246 | 1.3.0 |  |  | **Add `en_US.bankaccount`, an account number of at most 17 characters, the width of a Nacha ACH entry's account field.** | 1 | 2 | 2 | 3 | 2 | 1 by 1, 2.1 by 2 | 1.7 |
| 278 | 1.3.0 | 206 |  | **Add `zh_CN.company`, `zh_CN.email` and `zh_CN.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 283 | 1.3.0 | 208 |  | **Add `es_MX.company`, `es_MX.email` and `es_MX.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 288 | 1.3.0 | 212 |  | **Add `pt_BR.company`, `pt_BR.email` and `pt_BR.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 307 | 1.3.0 | 207 |  | **Add `hi_IN.company`, `hi_IN.email` and `hi_IN.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 311 | 1.3.0 | 209 |  | **Add `ar_EG.company`, `ar_EG.email` and `ar_EG.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 315 | 1.3.0 | 211 |  | **Add `bn_BD.company`, `bn_BD.email` and `bn_BD.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 319 | 1.3.0 | 213 |  | **Add `id_ID.company`, `id_ID.email` and `id_ID.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 323 | 1.3.0 | 214 |  | **Add `ur_PK.company`, `ur_PK.email` and `ur_PK.date`.** | 1 | 2 | 1 | 2 | 3 | 1 by 1, 2.1 by 3 | 1.7 |
| 247 | 1.3.0 |  |  | **Add `en_US.licenseplate`, drawn per state from that state's pattern.** | 2 | 2 | 2 | 4 | 4 | 1 by 1, 2.1 by 3, 3 by 2 | 1.6 |
| 275 | 1.3.0 | 206 |  | **Add `geo/CN` with China's places and postal codes, and `zh_CN.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 279 | 1.3.0 | 208 |  | **Add `geo/MX` with Mexico's places and postal codes, and `es_MX.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 284 | 1.3.0 | 212 |  | **Add `geo/BR` with Brazil's places and postal codes, and `pt_BR.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 304 | 1.3.0 | 207 |  | **Add `geo/IN` with India's places and postal codes, and `hi_IN.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 308 | 1.3.0 | 209 |  | **Add `geo/EG` with Egypt's places and postal codes, and `ar_EG.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 312 | 1.3.0 | 211 |  | **Add `geo/BD` with Bangladesh's places and postal codes, and `bn_BD.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 316 | 1.3.0 | 213 |  | **Add `geo/ID` with Indonesia's places and postal codes, and `id_ID.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 320 | 1.3.0 | 214 |  | **Add `geo/PK` with Pakistan's places and postal codes, and `ur_PK.address` printing them.** | 3 | 2 | 2 | 5 | 5 | 1 by 2, 2.1 by 5 | 1.2 |
| 280 | 1.3.0 | 279 |  | **Give `geo/MX`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 285 | 1.3.0 | 284 |  | **Give `geo/BR`'s places their streets.** | 2 | 2 | 2 | 4 | 5 | 1 by 1, 2.1 by 4, 3.3 by 2 | 1.1 |
| 432 | 2.0.0 |  | question | **Reword goals 2.2, 7, 8.1, 8.5, 8.6, 9.2 and 10, and the README's Versioning table, for a Rust core that a native Go library and the npm package both serve.** | 1 | 2 | 1 | 2 | 2 | 1 by 1 | 0.6 |
| 433 | 2.0.0 |  |  | **Measure a seeded render of the README's person.json, one row and 100,000 rows, from Rust compiled to WebAssembly under wazero against the native Go library, and record whether wazero comes within a few percent.** | 2 | 1 | 1 | 2 | 2 | 1 by 1 | 0.6 |
| 434 | 2.0.0 | 432, 433 |  | **Add a Cargo workspace with a compose service, and a gate leg running rustfmt, clippy at the Go gate's complexity limit, the tests, and cargo-mutants for the stability pass.** | 3 | 1 | 1 | 3 | 4 | 1 by 1 | 0.3 |
| 435 | 2.0.0 | 434 |  | **Port internal/drawstate to Rust so a seed draws the same numbers as Go, and fail the gate where the Go and Rust CLIs print different bytes for a corpus of templates at a fixed seed and date.** | 3 | 1 | 2 | 4 | 4 | 9 by 5 | 10.4 |
| 436 | 2.0.0 | 434 |  | **Port internal/datafiles, internal/rows and internal/jsonvalue to Rust, loading on first reach a source with an index, and embed the shipped data per locale behind a Cargo feature.** | 3 | 1 | 2 | 4 | 6 | 1 by 2 | 0.2 |
| 437 | 2.0.0 | 434 |  | **Port internal/grammar to Rust: templates, paths, selectors and where clauses.** | 3 | 1 | 2 | 4 | 6 | 1 by 2 | 0.2 |
| 438 | 2.0.0 | 436, 437 |  | **Port internal/engine/tree and internal/engine/load to Rust: compile, bind, link and resolve.** | 4 | 2 | 3 | 7 | 9 | 1 by 3 | 0.0 |
| 440 | 2.0.0 | 435, 438 |  | **Port internal/engine/render and internal/avoid to Rust: drawing, named picks and distinct draws.** | 4 | 1 | 3 | 6 | 8 | 1 by 3 | 0.1 |
| 444 | 2.0.0 | 440 |  | **Fail the Rust gate where a render allocates more than its pinned count, as the Go performance gate asserts allocations.** | 2 | 1 | 1 | 2 | 3 | 12.1 by 5 | 15.6 |
| 441 | 2.0.0 | 435, 437 |  | **Port internal/builtinfunc to Rust: every builtin, Go's reference-time date layouts such as '060102', the checksums, calc with its Inf, and reword.** | 3 | 1 | 3 | 5 | 8 | 1 by 3 | 0.1 |
| 442 | 2.0.0 | 440, 441 |  | **Port records and their serializers to Rust: JSON, NDJSON, CSV and SQL, typed columns, linked templates through --emit, streamed.** | 3 | 1 | 2 | 4 | 6 | 1 by 2 | 0.2 |
| 443 | 2.0.0 | 442 |  | **Port the CLI to Rust, with its getopt_long flags, exit codes, --list and --data-path.** | 3 | 1 | 3 | 5 | 6 | 1 by 3 | 0.3 |
| 446 | 2.0.0 | 433, 442 |  | **Serve the Go library from the Rust core through cgo, under the module path github.com/larvit/fejkdata/v2, keeping New, its options, Fake, the templates, records and FakeStruct.** | 4 | 3 | 3 | 8 | 8 | 1 by 3 | 0.1 |
| 445 | 2.0.0 | 443 |  | **Build and publish the Rust CLI on every channel the Go one reaches: the binaries for six targets, deb, rpm and apk, Homebrew, Scoop and the image, with cargo-audit in place of govulncheck.** | 4 | 3 | 3 | 8 | 8 | 1.1 by 3 | 0.1 |
| 447 | 2.0.0 | 443, 445, 446 |  | **Delete the Go engine, keep the Go tests that check the Go library's API, and revise each decision in docs/decisions.md that names Go.** | 3 | 2 | 3 | 6 | 6 | code health by 3 | 1.3 |
| 448 | 2.0.0 | 442 |  | **Build @larvit/fejkdata's WebAssembly from the Rust core with wasm-bindgen, in place of the Go build item 359 makes.** | 3 | 2 | 2 | 5 | 5 | 1.2 by 6 | 1.1 |
| 450 | 2.0.0 | 447 |  | **Write MIGRATION.md, listing each change 2.0.0 makes to what a user relies on and what to do about it.** | 1 | 2 | 1 | 2 | 3 | 1 by 2 | 0.9 |
| 449 | 2.0.0 | 447, 448 |  | **Rewrite the README's Install, Library, Layout and Development sections, and AGENTS.md's rules, for a Rust core with a Go library.** | 2 | 2 | 1 | 3 | 4 | 11 by 2 | 0.4 |
| 439 | 2.0.0 | 438 |  | **Port internal/engine/fence to Rust: every proof and fence a load runs, with errors that name the same path, spelling and fix as Go's.** | 4 | 2 | 3 | 7 | 7 | 1 by 3 | 0.2 |

## Details

### 825. Let a child read its parent's `hidden` fields through `/run.<parent>`, though the parent writes no column for them.

Chatwoot's study had to pass an inbox id from a contact to its contact_inboxes, but `contacts` has no `inbox_id` column, and a hidden field isn't in `/run.contacts`. So each child recomputed link values from the parent's written columns, with id arithmetic that tied every template to one layout. A hidden field is drawn anyway. It would also carry the weight item 817 may read from a parent. Item 604 carries a parent's nulls and tabs whole, a different gap. Revise the decision "A `hidden` field writes no column and is left out of the listing" where this changes what it says.

Touches:

- `run.go`: `FakeRun` (small), `keepInto`
- `run_test.go`
- `record.go`: `Record`, `renderRecord`
- `internal/engine/record.go`: `Record`, `Record.Draw`
- `internal/engine/render/record.go`: `Record`
- `internal/engine/load/record.go`: `SettleRecords` (small), `recordColumns`
- `internal/engine/tree/node.go`: `Template` (small)
- `internal/runplan/runplan.go`: `Plan.Files` (small)
- `cli/emit_test.go`
- `README.md`: `### Hidden` (small), `### Linked templates` (small)

### 819. Keep in a run's memory only the parent columns some child reads, so a million posts with long bodies don't hold gigabytes.

Lemmy's study peaked at 2.5 GB resident: the run held every column of every parent, one million post bodies included, though children read only `id`, `community_id`, `published_at` and `path`. Twenty's study saw the same. Every `/run` read is a path, so the load knows which columns a child reads. The README's estimate, 50 MB for a million two-column orders, says the memory is per row; say it is per column a child reads, once this ships.

Touches:

- `run.go`: `FakeRun` (small), `runOf.dryLoad` (small), `keepInto`
- `run_test.go`
- `internal/runplan/runplan.go`: `Category`, `Plan`, `Plan.readNeeds`, `Plan.readRows`, `Plan.Files`
- `internal/runplan/runplan_test.go`
- `internal/engine/references.go`: `CategoryReads`, `References`, `spelledReads`
- `README.md`: `### Linked templates` (small)

### 839. Declare a record by its `"columns": {…}`, in place of `"format": ""` and its fields beside the options, so a record reads as one, and refuse the old form at load with the template rewritten.

The maintainer chose on 2026-12-08, with "everything is a template" as the founding principle: a template declares everything an output is, and CLI flags only generate parts of it. `"format": ""` says "record" by a convention a reader must know, and mixes a record's columns with its options (`repeat`, `datatype`, `unique`, `output`) in one object. `{ "columns": { "id": "{seq()}", "name": "{/sv_SE.person.first}" }, "repeat": 1000 }` says it.

- A template object holds either `format` (text) or `columns` (a record), never both. A column keeps today's spellings: a string, or an object with `format`, `datatype`, `unique` and the rest.
- The old form, `"format": ""` with fields beside it, fails to load, and the error prints the template rewritten with `columns` (goal 5). Breaking: allowed before 1.0.0 by the decision this item carries.
- `hidden` fields stay beside `columns`, as fields a column may read that write no column.
- Every shipped record is converted, and the README's examples, the Go struct path and the npm and Python packages follow (goal 9.2).

Touches:

- `internal/engine/load/node.go`: `compileFrom`, `CompileCategory`, `readOptions`, `compileFields`, `compileFieldsInto`, `isOption` (small)
- `internal/engine/load/node_test.go`
- `internal/engine/tree/node.go`: `Template` (small)
- `struct.go`
- `record_test.go`
- `loading_test.go`
- `data/da_DK/email.json`
- `data/da_DK/url.json`
- `data/da_DK/username.json`
- `data/de_DE/email.json`
- `data/de_DE/url.json`
- `data/de_DE/username.json`
- `data/en_US/email.json`
- `data/en_US/url.json`
- `data/en_US/username.json`
- `data/et_EE/email.json`
- `data/et_EE/url.json`
- `data/et_EE/username.json`
- `data/fi_FI/email.json`
- `data/fi_FI/url.json`
- `data/fi_FI/username.json`
- `data/fr_FR/email.json`
- `data/fr_FR/url.json`
- `data/fr_FR/username.json`
- `data/lt_LT/email.json`
- `data/lt_LT/url.json`
- `data/lt_LT/username.json`
- `data/lv_LV/email.json`
- `data/lv_LV/url.json`
- `data/lv_LV/username.json`
- `data/misc/bic.json`
- `data/nb_NO/email.json`
- `data/nb_NO/url.json`
- `data/nb_NO/username.json`
- `data/nn_NO/url.json`
- `data/nn_NO/username.json`
- `data/sv_SE/email.json`
- `data/sv_SE/url.json`
- `data/sv_SE/username.json`
- `README.md`: `### Records`, `### Datatype`, `### Linked templates`
- `python-package/README.md`
- `npm-package/README.md`
- `CHANGELOG.md`

### 841. Let a template declare its formatter with `output`, as `"csv"` or `{ "sql": { "table": "app.users" } }`, and add Go's `Generator.Write`, which writes a template's rows as its `output` says.

csv, tsv, sql, pgcopy, json, ndjson and text are formatters: they frame and escape columns. `format` already holds a template's text, so the key is `output`, chosen by the maintainer on 2026-12-08.

- `output` is a formatter's name, or a one-key object holding its settings: `{ "sql": { "table": "app.users" } }`, `{ "csv": { "null-text": "NULL" } }`. A setting of another formatter can't be written. The default is `"text"`.
- `output` counts only at the top of the template being run, or on a `dataset` entry (item 846); on a category read by reference it does nothing.
- `(*Generator).Write(w io.Writer, template string) error` honours `repeat` and `output`. `NewRecordWriter` and the format values stay.
- `output` becomes a reserved field name. Breaking for a user's field so named; the changelog says so.

Touches:

- `internal/engine/load/node.go`: `readOptions`, `isOption` (small)
- `internal/engine/load/output.go`
- `internal/engine/load/output_test.go`
- `recordwriter.go`: `RecordWriter`
- `write.go`
- `write_test.go`
- `README.md`: `### Records`, `### Load into a database`

### 817. Let a run give each parent row a set number of children, or weigh how often children pick each parent row, so every account gets 5 inboxes and a few posts draw most comments.

Found by three real-world studies (Supabase, Chatwoot, Lemmy). `{/run.<parent> as p}` picks a parent row evenly, so:

- Chatwoot needed exactly 5 inboxes per account and got them only by id arithmetic, `{calc(s / 5 + 0.4, 0)}`. With 12,000 contact_inboxes over 10,000 contacts, 3,004 contacts got none.
- Lemmy's speed test needs skew: a real instance has many silent posts and a few with thousands of comments. Even picks gave every post about the same count. The workaround was copies of the post template per tier, with id ranges that every other template must match.
- Supabase needed exactly one `auth.identities` row per user. It used `INSERT … SELECT` after the load, which suits a row derived whole from its parent.

Keep it out of the template language, as the maintainer decided for sums and counts across rows (2026-12-03). The studies suggested two forms, both outside the grammar: a count per parent on `--emit`, such as `--emit inboxes=5/accounts`, and a parent column named as the weight its children pick by, as a table's `weight` option does, such as `"run-weight": "activity"`. A bench of users picks the spelling. Seeded output must stay the same for a given seed (goal 9). The README's "Linked templates" says how children spread today, and shows `INSERT … SELECT` for a row per parent.

What the item touches is not predictable until the bench picks the spelling: the list covers both forms the studies suggested, a count per parent on `--emit` and a parent column as the weight, and names `cli/emit.go` and `internal/runplan/runplan.go` whole.

Touches:

- `cli/emit.go`
- `cli/cli.go`: `usage` (small)
- `cli/emit_test.go`
- `run.go`: `Emit`, `FakeRun`, `runOf.generator` (small), `keepInto`
- `run_test.go`
- `internal/runplan/runplan.go`
- `internal/runplan/runplan_test.go`
- `README.md`: `## CLI` (small), `### Linked templates`, `### Linked templates in Go` (small)

### 821. Let one template set draw each row's locale, so a contact and its children follow one country without a copy of every template per locale.

Chatwoot's contacts come from many countries, and Twenty's people follow their company's country. Both studies wrote one template per locale: 16 locale templates instead of 4 for Chatwoot, and 21 `--emit` flags and a `sed` script for Twenty. `{seq()}` counts per template, so each copy took its own id offset, and each copy multiplies the load cost item 818 removes.

Two forms the studies tried fail:

- A name bound to a choice of references, `{w as L}` with `"w": ["{/who.de}", "{/who.us}"]`, then `{L.country}`: `no variant of this 2-way choice carries "country"`. That error is wrong, since both categories carry `country`: reword it whatever this item decides.
- Choice items that bind the person themselves are refused, with a good error that names the fix.

The studies proposed, without new grammar: let such a name read each referenced category's fields as one pick (Chatwoot), or let `/run` take a path relative to the reader's folder, so one child file serves every locale folder (Twenty). The decision against `if` stands, and the template language stays small (maintainer, 2026-12-03). Item 404 is near: it binds through an enclosing name in a choice item. A bench of users picks the spelling.

What the item touches is not predictable until the bench picks the spelling: beyond the reworded error in `unreachableInChoice`, the list covers both forms the studies proposed, a name that reads through a choice of references and a `/run` path relative to the reader's folder, and names `internal/engine/load/path.go` whole.

Touches:

- `internal/engine/load/path.go`
- `internal/engine/load/reference.go`: `RefSegments`
- `internal/runplan/runplan.go`: `Plan.referenced`, `Plan.readRows`, `Plan.Files`
- `internal/runplan/runplan_test.go`
- `run.go`: `FakeRun` (small)
- `run_test.go`
- `name_test.go`
- `reference_test.go`
- `cli/emit_test.go`
- `README.md`: `### Names` (small), `### Linked templates`

### 469. Render `--repeat` rows on every CPU, each row drawn from a seed derived from the run's seed and its row number, so the bytes don't depend on the number of CPUs.

- A spike on 16 CPUs with the README's record ran at 68 to 82 thousand rows a second on 1 worker, 137 thousand on 2, 296 to 303 thousand on 4, 572 to 648 thousand on 8 and 677 to 853 thousand on 16. With items 466 to 468 that may reach about 0.9 million rows a second on 8 workers, an estimate never measured with all of them together.
- It changes seeded output once, which the README's Versioning section allows in any release, a patch too. `{seq()}` and `--emit` keep one serial path, which seeds each row from the run's seed and its row number as the parallel path does, so adding `{seq()}` changes no other column's values.
- It needs a public bulk API in the library, lazy loading that is safe across goroutines, and a test that the bytes are equal at 1, 2 and 8 workers.
- It ships alone: its R is above 5.

Two parts are not predictable. The bulk API's place in the library is open, so the list names `record.go` and `internal/engine/lazy.go` whole. Which pinned outputs a new seed per row changes is open too, so it names whole the three READMEs and the tests that pin seeded rows.

Touches:

- `fejkdata.go`: `Generator`
- `record.go`
- `inline.go`: `Template`, `Template.Fake`
- `recordwriter.go`: `RecordWriter`
- `run.go`: `runOf.generator`, `keepInto`
- `run_test.go`
- `cli/cli.go`: `invocation.write`
- `cli/records.go`: `recordSource`, `invocation.recordStream`, `invocation.writeRecords`, `writeRecords`
- `cli/cli_test.go`
- `cli/records_test.go`
- `cli/emit_test.go`
- `internal/drawstate/drawstate.go`: `State`, `New`
- `internal/drawstate/drawstate_test.go`
- `internal/engine/lazy.go`
- `internal/engine/entry.go`: `loadOn` (small), `loadCallerPath` (small)
- `internal/rows/rows.go`: `Table` (small), `Table.builtLookup`
- `format_stability_test.go`
- `record_test.go`
- `readme_go_test.go`: `readmeGoBlocks` (small)
- `README.md`
- `python-package/README.md`
- `npm-package/README.md`

### 827. Render `--emit` rows and `{seq()}` on every CPU, `{seq()}` counted from the row number, so a linked run of ten million rows takes minutes, not twenty.

Lemmy's study ran 2 min 13 s at 97% CPU on a 16-CPU machine, 40,000 rows a second; `--repeat` and `--emit` ran alike. Supabase's saw one CPU of sixteen busy. Item 469 makes `--repeat` parallel but keeps `{seq()}` and `--emit` serial, and every table with an id takes it from `{seq()}`, so 469 alone speeds none of them. Since 469 seeds each row from its row number, `{seq()}` is the row number plus one, known before the row renders. Templates that read nothing from each other may render side by side, each into its own file. The bytes must not depend on the number of CPUs (goal 9).

Touches:

- `run.go`: `FakeRun`, `runOf.fake`, `runOf.dryLoad`, `runOf.generator`, `keepInto`
- `run_test.go`
- `cli/emit.go`: `invocation.emit`, `invocation.writeTemplate`
- `cli/emit_test.go`
- `cli/records.go`: `writeRecords`
- `internal/drawstate/drawstate.go`: `State`, `New` (small), `State.Seq`
- `internal/drawstate/drawstate_test.go`
- `internal/builtinfunc/builtins.go`: `seq` (small)
- `builtins_test.go`
- `README.md`: `### Linked templates` (small), `### Linked templates in Go`, `### Functions` (small)

### 846. Let a template declare the records one run writes together as a `dataset`, each with its own `repeat`, a later one reading an earlier one's rows at `/dataset.<name>` in place of `/run.<name>`, and build `--emit` and `FakeRun` on it.

The maintainer chose the word on 2026-12-08, after a board of four readers seated as the audience voted 3 to 1 for it over `related`, `records`, `linked`, `entities` and `collections`: `related` read as ORM relation settings ("related to what?"), and `emit` and `run` say nothing of what the run does. `/dataset.customers` reads as "a customer already in this dataset", the same for every formatter. Its one risk: "data" already means the category files a template reads (`--data-path`), so the README and the error for a `/dataset.<name>` that no entry declares say that it reads rows this run wrote, not a category. Example:

    { "output": "sql",
      "dataset": {
        "customers": { "repeat": 100, "columns": { "id": "{seq()}", "name": "{/sv_SE.person.first}" } },
        "orders":    { "repeat": 500, "columns": { "customer_id": "{/dataset.customers as c}{c.id}" } } } }

- An entry's key is its `/dataset.<name>` read, its default table and its `--out-dir` file name. An entry is inline or a reference: `"customers": { "format": "{/customers}", "repeat": 100 }`. Its `output` may set only the run's formatter's settings.
- `/run.<name>` no longer loads; its error names `/dataset.<name>`. The root name `dataset` is reserved in data, as `run` is today. Breaking, by the decision this item carries.
- `--emit E=N` sets `dataset.E.repeat`, creating `dataset.E` as `{ "format": "{/E}" }` where absent. `--table E=T` sets that entry's table. Order, per-entry seeds and refusals stay as today. An inline entry ends the rule that a directory holding a `/run` read serves nothing but runs.
- Go: `(*Generator).WriteEach(template string, open func(name string) (io.Writer, error)) error`; `FakeRun` and `Emit` are rebuilt on it and stay until item 129 ships.
- Blocked by the 0.10.0 items that change `/run` reads, so they land first and this renames once.

Touches:

- `internal/runplan/runplan.go`: `runCategories`, `Plan.referenced`, `Plan.readRows`, `Plan.spell`
- `internal/runplan/runplan_test.go`
- `internal/engine/load/reference.go`
- `internal/engine/load/dataset.go`
- `run.go`
- `run_test.go`
- `write.go`
- `cli/emit.go`
- `cli/emit_test.go`
- `README.md`: `### Linked templates`, `### Linked templates in Go`

### 845. Render `columns`, `output` and `dataset` templates from the npm and Python packages, with npm `records()` over a `dataset` template returning each record's rows by name.

Goals 1.2 and 1.3: a library feature that reaches JavaScript or Python a release after Go is the counter-signal, so these ship in 0.10.0 beside items 839 to 842 and 846. `render(template, { seed, today })` reads `repeat` and `output` from the template; the `repeat` and `format` options stay as the same overrides the CLI's flags are. npm `records()` over a `dataset` template returns `{ customers: […], orders: […] }`.

Touches:

- `npm-package/wasm/records.go`: `drawRecords`, `drawRows`, `bridge.records`
- `npm-package/index.d.ts`
- `npm-package/README.md`
- `python-package/fejkdata/__init__.py`
- `python-package/README.md`
- `python-package/render_test.py`

### 840. Let a record's `repeat` be its row count, streamed without the nested-repeat cap, and `-n` set it, so a template declares how many rows it writes.

Today `repeat` on a record is refused, and only `--repeat` counts rows. Under "everything is a template", `{ "columns": {…}, "repeat": 1000 }` writes 1000 rows, and `-n 10` sets `repeat` to 10 over it, replacing the file's value (one rule, stated once).

- A `format` that is one lone reference, as `{ "format": "{/users}", "repeat": 1000 }`, is the record it names, as stdin already reads `{/users}`.
- The outermost `repeat` of the template being run streams uncapped, as `-n 2000000` does; `MaxRepeat` stays for nested repeats. A category read by reference that carries a record `repeat` stays refused: only the template being run declares the run.
- Breaking: `-n` over a stdin text template with its own top-level `repeat` replaces it instead of nesting. The changelog names it.

Touches:

- `internal/engine/load/node.go`: `repeatOf`
- `internal/engine/load/graph.go`: `MaxRepeat` (small)
- `internal/engine/fence/repeat.go`
- `record.go`: `RecordTemplate`, `Generator.NewRecordTemplate`
- `cli/records.go`: `invocation.recordStream`, `writeRecords`
- `cli/flags.go`: `ParseRepeat` (small), `invocation.checkFlags`
- `cli/cli_test.go`
- `record_test.go`
- `README.md`: `### Repeat`, `### Records`

### 842. Make every output flag set one key of the template the CLI runs, a flag replacing what the file wrote there, and add `--print-template`, which prints that template without drawing.

Under "everything is a template", the CLI builds a template from stdin and the flags, then renders it with `Generator.Write`. `-n` sets `repeat`, `--separator` the top-level `separator`, `--format` `output`, `--null-text` `output.csv.null-text`, `--table` the sql or pgcopy `table`, `--emit E=N` `dataset.E.repeat` (item 846). `--seed`, `--today`, `-d`, `--out-dir` and `--list` set nothing: the caller supplies seed, date and data (goal 9.1), and the destination stays outside the template, as the maintainer chose on 2026-12-08.

- Stdin that is not a JSON object is `{ "format": <it> }`, so `echo '{/sv_SE.email}' | fejkdata` is unchanged (goals 6, 6.2).
- A flag replaces the key it sets, silently (goal 6.1). A flag that would change the template's shape is refused, naming both sides: `-n` beside `dataset`, `--emit` beside `columns`.
- `--print-template` prints the template stdin and the flags make, then exits. A test renders each README example both ways, from its command and from its printed template, with one seed and day, and compares the bytes.

Touches:

- `cli/cli.go`: `invocation.write`, `invocation.render`, `help`
- `cli/flags.go`: `setFlag`, `invocation.checkFlags`
- `cli/build.go`
- `cli/input.go`
- `cli/template.go`
- `cli/cli_test.go`
- `readme_test.go`
- `README.md`: `## CLI`

### 844. Rewrite the README around "everything is a template": an Output heading under Data format, the CLI's flag table as the template key each flag sets, and Linked templates as one file with `dataset`.

Items 839 to 842 and 846 each document their own key. This item reorders the README so it states the principle once at the top of Data format: a template declares the output, and flags only generate parts of it. Each formatter's settings are documented once (goal 11.3), and the CLI's flag table becomes the mapping from flag to key, which `--print-template` shows. Goal 4's counter-signal, the Data format section growing faster than what ships, is checked: the flag table and the linked-templates section should shrink.

Touches:

- `README.md`: `## CLI`, `### Records`, `### Linked templates`, `### Load into a database`, `### Repeat`

### 834. Let a record column carry `"unique": true`, so no two rows of a run print the same value: a pool small enough to list is dealt in a seeded shuffle, a larger one redrawn on a collision, and a run asking for more values than the pool holds is refused at load, naming `{seq()}` as the fix.

The maintainer asked for it on 2026-12-08: a pool of 1000 names drawn with `--repeat 1000` and `unique` must print exactly those 1000, each once, in seeded random order, and a unique email column must fill a database's unique index without a counter in every address. Today `distinct N` keeps one render's members different, and nothing keeps rows apart; `email.unique` and `username.unique` do it only for two categories, by a counter. Item 836 removes them once this ships, and item 835 renames `distinct` to `unique`, so one word means "never the same value twice", scoped by where it is written: in a token, within one value; on a column, across the run's rows.

- **Counting the pool at load.** A choice adds its members, leaving out weight 0; a format multiplies its tokens; a reference counts what it reaches, and a `where` what passes. A token whose values can't be counted, such as `float()`, a date, `calc` or a read of a parent row, makes the pool unknown, and `unique` on it is refused at load (goal 5.4). A `{seq()}` makes it unbounded. The count is of draw paths, an upper bound on distinct texts, since two paths may print one text (an empty separator, a word in two lists). sv_SE's `email` counts about 1.0 million paths.
- **A pool small enough to list** (a limit the chunk measures, such as 65 536 paths) is listed once, deduplicated by text, and dealt in a shuffle seeded from the run's seed and the column, by weight without replacement. `--repeat` equal to the pool's size prints every value once.
- **A larger pool** is drawn as today, and a value already printed is redrawn, the attempt seeded from the run's seed, the row number and the attempt, so the bytes don't depend on the number of CPUs (goal 9, items 469 and 827): rows render in parallel, and one pass in row order redraws the rows that collide. A row that fails a bounded number of redraws stops the run with an error naming the row and `{seq()}`.
- **Refused at load** where the run's row count is known and exceeds half the counted pool, or the listed pool for a small one. The error names the column, the pool's count and the row count, and the fix: add a `{seq()}` to the column, as in `{/sv_SE.email.local}.{seq(email)}@{/sv_SE.email.domain}`.
- **Memory.** The run keeps a 64-bit hash of each printed value, about 8 bytes a row; a hash collision costs a needless redraw, deterministic still. The README states the bound.
- **Scope.** Across one template's rows in a run: `--repeat`, `--emit` (each template on its own), `FakeRecord` through one `RecordTemplate`, and the npm and Python `repeat`. Not across separate runs; the README says to add an offset with `calc` for that. It doesn't replace item 407: a dealt choice in exact counts is a different promise. Item 588, each row of a table drawn once, becomes `unique` on a column reading the table; say so in its detail or drop it.
- A template option reserves a field name, so `unique` is one, as `datatype` is.

Touches:

- `internal/engine/load/node.go`: `readOptions`, `isOption` (small), `optionPhrase` (small)
- `internal/engine/load/unique.go`
- `internal/engine/load/unique_test.go`
- `internal/engine/tree/node.go`: `Template` (small)
- `internal/engine/fence/unique.go`
- `internal/engine/fence/unique_test.go`
- `internal/engine/render/record.go`: `Record`
- `internal/engine/render/unique.go`
- `internal/drawstate/drawstate.go`: `State`, `New` (small)
- `record.go`: `RecordTemplate`, `RecordTemplate.Fake`, `Generator.NewRecordTemplate` (small)
- `record_test.go`
- `run.go`: `runOf.records`, `FakeRun` (small)
- `run_test.go`
- `cli/records.go`: `invocation.recordStream`, `writeRecords`
- `cli/records_test.go`
- `npm-package/wasm/records.go`: `drawRecords`, `drawRows`
- `README.md`: `### Records`, `### Load into a database`

### 837. Widen every locale's `email` until its pool counts at least 2 million values, with more name forms, separators, number suffixes and domains, so a million-row run can mark an email column `unique`.

The maintainer asked for it on 2026-12-08: item 834 refuses a `unique` column whose run asks for more than half the pool it counts, and the README's first example is a million rows, so a few more values in each list multiply into many more combinations. sv_SE's `email` counts about 1.0 million draw paths today: 76 936 local parts times 13 domains, 70 560 of them `first.last`. Its `n` suffix list holds 6 values; 12 doubles the first form's share.

- Add values that look as real as the ones there (goal 3.3): common name forms and separators of the locale, plausible number suffixes such as birth years, and for `email` more of the reserved and `example` domains, never a domain that reaches a real mailbox.
- Adding a value to a list is a minor change, and changing what a seed draws is allowed in any release; the CHANGELOG says seeded output changes.
- A test asserts each locale's count with item 834's pool count, so a later edit that shrinks a pool fails the gate.

Touches:

- `data/da_DK/email.json`
- `data/de_DE/email.json`
- `data/en_US/email.json`
- `data/et_EE/email.json`
- `data/fi_FI/email.json`
- `data/fr_FR/email.json`
- `data/lt_LT/email.json`
- `data/lv_LV/email.json`
- `data/nb_NO/email.json`
- `data/nn_NO/email.json`
- `data/sv_SE/email.json`
- `data/locale_email_pool_test.go`
- `CHANGELOG.md`: `## Unreleased` (small)

### 838. Widen every locale's `username` until its pool counts at least 2 million values, with more word lists, separators and number suffixes, so a million-row run can mark a username column `unique`.

The maintainer asked for it on 2026-12-08: item 834 refuses a `unique` column whose run asks for more than half the pool it counts, and the README's first example is a million rows, so a few more values in each list multiply into many more combinations. A username's pool is smaller than an email's, which multiplies by the domains, so it takes the larger change.

- Add values that look as real as the ones there (goal 3.3): common name forms and separators of the locale, plausible number suffixes such as birth years, and for `email` more of the reserved and `example` domains, never a domain that reaches a real mailbox.
- Adding a value to a list is a minor change, and changing what a seed draws is allowed in any release; the CHANGELOG says seeded output changes.
- A test asserts each locale's count with item 834's pool count, so a later edit that shrinks a pool fails the gate.

Touches:

- `data/da_DK/username.json`
- `data/de_DE/username.json`
- `data/en_US/username.json`
- `data/et_EE/username.json`
- `data/fi_FI/username.json`
- `data/fr_FR/username.json`
- `data/lt_LT/username.json`
- `data/lv_LV/username.json`
- `data/nb_NO/username.json`
- `data/nn_NO/username.json`
- `data/sv_SE/username.json`
- `data/locale_username_pool_test.go`
- `CHANGELOG.md`: `## Unreleased` (small)

### 836. Remove `email.unique` and `username.unique` from every locale, since a column's `"unique": true` keeps any category's values apart.

The maintainer chose on 2026-12-08: once item 834 ships, a column marked `unique` does what these two paths did, for every category, so they go. They came after v0.9.0 and never shipped in a release, so removing them breaks nobody; the CHANGELOG's `## Unreleased` entry that adds them goes, rather than a Breaking line.

- The README's paragraph on them and its `ids.json` example show `"unique": true` on an `email` and a `username` column instead, and the example for a second run into a loaded table keeps its `calc` offset over a `{seq()}`, which `unique` doesn't cover.
- `data/locale_unique_test.go` tests item 834's column on each locale's `email` and `username` at a row count its pool allows, or goes where 834's tests cover that.
- `docs/shipped-paths.md` loses the two paths' rows.

Touches:

- `data/da_DK/email.json`: `unique` (small)
- `data/da_DK/username.json`: `unique` (small)
- `data/de_DE/email.json`: `unique` (small)
- `data/de_DE/username.json`: `unique` (small)
- `data/en_US/email.json`: `unique` (small)
- `data/en_US/username.json`: `unique` (small)
- `data/et_EE/email.json`: `unique` (small)
- `data/et_EE/username.json`: `unique` (small)
- `data/fi_FI/email.json`: `unique` (small)
- `data/fi_FI/username.json`: `unique` (small)
- `data/fr_FR/email.json`: `unique` (small)
- `data/fr_FR/username.json`: `unique` (small)
- `data/lt_LT/email.json`: `unique` (small)
- `data/lt_LT/username.json`: `unique` (small)
- `data/lv_LV/email.json`: `unique` (small)
- `data/lv_LV/username.json`: `unique` (small)
- `data/nb_NO/email.json`: `unique` (small)
- `data/nb_NO/username.json`: `unique` (small)
- `data/nn_NO/email.json`: `unique` (small)
- `data/nn_NO/username.json`: `unique` (small)
- `data/sv_SE/email.json`: `unique` (small)
- `data/sv_SE/username.json`: `unique` (small)
- `data/locale_unique_test.go`
- `README.md`: `### Records`, `### Load into a database`
- `docs/shipped-paths.md`
- `CHANGELOG.md`: `## Unreleased` (small)

### 843. Refuse at load, in the library and the packages too, a `unique` column whose template declares more rows than its pool allows.

Item 834 refuses an over-large unique run where the run's length is known at load, which is only where the CLI's `--repeat` tells it. Once item 840 puts the row count in the template, the count is known wherever the template loads, so `NewRecordTemplate`, `Generator.Write` and the npm and Python `render` refuse it at load too (goal 5.4), naming `{seq()}` as the fix. A `RecordTemplate` drawn past its declared count without one keeps 834's runtime error.

Touches:

- `internal/engine/fence/unique.go`
- `internal/engine/fence/unique_test.go`
- `record.go`: `Generator.NewRecordTemplate` (small)

### 835. Rename a token's `distinct N` to `unique N`, so one word means "never the same value twice", and let a minor release before 1.0.0 change what exists, as semver allows.

The maintainer chose on 2026-12-08: having both `distinct` and `unique` is confusing, so one word stays, scoped by where it is written. In a token, `{day unique 2 joined ','}` draws different members of one value, as `distinct` does today; on a record column, item 834's `"unique": true` keeps the run's rows apart. Goal 4.8 asks that a clearer name replace the old one.

`distinct` shipped in v0.9.0, and the README's Versioning table makes a spelling a load rejects that it accepted a major change. The maintainer chose to rename it in 0.10.0 instead, and to change the Versioning section: before 1.0.0, a minor may change what exists, and its changelog section lists each such change under Breaking, as semver's rule for 0.y.z allows. A patch still changes nothing in the table but what a seed draws. From 1.0.0 the table holds as it stands.

- `distinct` no longer loads. Its error names the replacement, as `{day unique 2 joined ','}` (goal 5): a template written for 0.9.0 gets the fix, not a bare refusal.
- ` unique ` is reserved in names in place of ` distinct `, as `checkClauseWords` reserves the words that open a clause.
- The code's names follow: `grammar.Distinct` becomes `grammar.Unique`, and so on, so the code says what the docs say.
- The decision "A distinct draw is `distinct N` after any `where` and before `as`" is revised to the new word, citing this item.
- The CHANGELOG's Breaking names the rename and the Versioning change.

Touches:

- `internal/grammar/where.go`: `distinctWord`, `Distinct`, `distinctClause`, `parseDistinct`, `distinctCount`, `parseJoined` (small)
- `internal/grammar/format.go`: `Token` (small), `bodyToken` (small)
- `internal/grammar/identifier.go`: `checkClauseWords`
- `internal/grammar/where_test.go`
- `internal/engine/tree/name.go`: `NameBinding`, `NameBinding.Distinct`
- `internal/engine/load/read.go`: `drawOf` (small), `memberRead`, `readsAllMembers`
- `internal/engine/load/where.go`: `newValueDraw` (small)
- `internal/engine/render/pick.go`: `namedPick` (small)
- `distinct_test.go`
- `where_test.go`
- `README.md`: `### Distinct draws`, `## Versioning`, `### Filters` (small)
- `CHANGELOG.md`

### 832. Give every locale's `phone` an `e164` and a `national-number`, as `phone-mobile` and `phone-fixed` hold.

Today `{/sv_SE.phone as p}{p.e164}` fails to load, while the same template with `phone-mobile` or `phone-fixed` prints the number. A user who asks for any number, not a mobile or a fixed one, expects the same four forms. Item 820's product-owner review raised it. Most locales' `phone` is a weighted choice of `phone-mobile` and `phone-fixed` that forwards `national` and `international`; forwarding `e164` and `national-number` the same way covers those.

This revises the decision "A locale's full numbers are `phone-mobile` and `phone-fixed`, and its prefix tables `phone-mobile-prefix` and `phone-fixed-prefix`", whose entry says each locale's `phone` keeps its columns and gains no column for the new paths. Changing that decision is the human's call, so the item waits for their answer.

### 572. Ship the Big List of Naughty Strings by kind, with Unicode edge cases, complex emoji and text that looks like another type.

Check the list's licence and add it to `DATA-LICENSES.md`. Unicode: decomposed accents, zero-width, right-to-left, astral, `İ` and `ı`, `ß`, lookalikes, odd spaces. Emoji: skin tones, flags, joined families, keycaps. Lookalikes: `null`, `true`, `=1+1`, `1/2`, `MARCH1`. A tab, line break or NUL needs an escape in a TSV cell, or a JSON category. Rows with brackets or quotes need item 166 where the cell is a key. A test renders every row through each format that can carry it and reads it back, and checks the refusal or the folding in the others.

Touches:

- `data-import/naughty.py`
- `data/misc/edge-string.json`
- `data/misc/edge-string.tsv`
- `data/misc/.fejkdata.json`
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `format_test.go`
- `docs/locales/misc.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 589. Load every odd value into PostgreSQL and MySQL from each format that can carry it in the merge gate, and compare what comes back.

The round trip today is through Python's CSV and JSON readers, run once by hand: 516 strings, no mismatch. Pin both images to a full patch version.

Compare the value only where the format can carry it. Test the rest on their own: `sql` and `pgcopy` refuse a NUL, or follow whatever item 566 ships, and `tsv` turns tabs and line breaks into spaces.

Touches:

- `compose.yaml`
- `.github/workflows/test.yml`
- `cli/dbload_test.go`
- `README.md`: `## Development`

### 569. Ship odd names in Han, Arabic, Cyrillic, Greek, Hebrew, Devanagari and Thai, without waiting for their locales.

A handful of common real names per script, from an open source such as Wikidata, each with its script as a column. Each row carries a romanized column, as the `slugify` decision says, so an email can be built from it.

Touches:

- `data-import/edge-names.py`
- `data/misc/edge-name-script.json`
- `data/misc/edge-name-script.tsv`
- `data/misc/.fejkdata.json`
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `docs/locales/misc.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 826. Print `United States` and `United Kingdom` for `misc.territory[US].name` and `misc.territory[GB].name`, today `US` and `UK`, as every other row prints a full name.

Twenty's study: a country column reads `name`, and the two commonest countries come out as codes: `{/misc.territory[US].name}|{/misc.territory[SE].name}` prints `US|Sweden`. Take CLDR's English display names, which the sourcing rule needs cited, and check which source `territory.tsv`'s names follow today. A selector matches a row by key or name, so `[UK]` may stop selecting the row: keep the short form in a column of its own if a test or a shipped template reads it. It changes shipped data, so it goes in the changelog. Item 594 covers currencies and calling codes, not names.

Touches:

- `data/misc/territory.tsv`: lines 75-75, lines 226-226
- `data-import/territory.py`: `rows` (small)
- `data-import/territory_test.py`
- `data_test.go`: `new test at the end` (small)
- `DATA-LICENSES.md`: `` ## `misc/territory.tsv` `` (small)
- `docs/locales/misc.md`: `## Territories` (small)

### 244. Draw `en_US.company`'s suffixes and name patterns from SEC company names, and add `en_US.naics`, a table of NAICS 2022 codes.

NAICS 2022 is public domain; SEC's `company_tickers.json` is free to reuse. [Source research](docs/research/research-sources-world.md).

Which files hold the suffixes and name patterns is not predictable before the SEC names are read: the list names `data/en_US/company.json` whole, and a new table of words beside it.

Touches:

- `data/en_US/.fejkdata.json`: `index` (small)
- `data/en_US/company.json`
- `data/en_US/company-word.json`
- `data/en_US/company-word.tsv`
- `data/en_US/naics.json`
- `data/en_US/naics.tsv`
- `data-import/company-us.py`
- `data-import/company_us_test.py`
- `data-import/naics-us.py`
- `data/english_test.go`
- `docs/locales/en_US.md`
- `DATA-LICENSES.md`: `new sections` (small)
- `data-listing/kinds-and-sources.tsv`: lines 168-168, `new rows` (small)
- `README.md`: `### Locale categories` (small), `### Locale pages` (small), `## Development` (small)

### 326. Add `is_IS.phone`, drawn from Iceland's numbering plan.

Find the numbering plan and its licence first.

Touches:

- `data/is_IS/.fejkdata.json`
- `data/is_IS/phone.json`
- `data/is_IS/phone-mobile.json`
- `data/is_IS/phone-fixed.json`
- `docs/locales/is_IS.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 618. Add `de_AT.phone`, drawn from Austria's numbering plan.

Touches:

- `data/de_AT/.fejkdata.json`
- `data/de_AT/phone.json`
- `data/de_AT/phone-mobile.json`
- `data/de_AT/phone-fixed.json`
- `docs/locales/de_AT.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 624. Add `nl_BE.phone`, drawn from Belgium's numbering plan.

Touches:

- `data/nl_BE/.fejkdata.json`
- `data/nl_BE/phone.json`
- `data/nl_BE/phone-mobile.json`
- `data/nl_BE/phone-fixed.json`
- `docs/locales/nl_BE.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 630. Add `bg_BG.phone`, drawn from Bulgaria's numbering plan.

Touches:

- `data/bg_BG/.fejkdata.json`
- `data/bg_BG/phone.json`
- `data/bg_BG/phone-mobile.json`
- `data/bg_BG/phone-fixed.json`
- `docs/locales/bg_BG.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 636. Add `hr_HR.phone`, drawn from Croatia's numbering plan.

Touches:

- `data/hr_HR/.fejkdata.json`
- `data/hr_HR/phone.json`
- `data/hr_HR/phone-mobile.json`
- `data/hr_HR/phone-fixed.json`
- `docs/locales/hr_HR.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 642. Add `el_CY.phone`, drawn from Cyprus's numbering plan.

Touches:

- `data/el_CY/.fejkdata.json`
- `data/el_CY/phone.json`
- `data/el_CY/phone-mobile.json`
- `data/el_CY/phone-fixed.json`
- `docs/locales/el_CY.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 648. Add `cs_CZ.phone`, drawn from Czechia's numbering plan.

Touches:

- `data/cs_CZ/.fejkdata.json`
- `data/cs_CZ/phone.json`
- `data/cs_CZ/phone-mobile.json`
- `data/cs_CZ/phone-fixed.json`
- `docs/locales/cs_CZ.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 654. Add `el_GR.phone`, drawn from Greece's numbering plan.

Touches:

- `data/el_GR/.fejkdata.json`
- `data/el_GR/phone.json`
- `data/el_GR/phone-mobile.json`
- `data/el_GR/phone-fixed.json`
- `docs/locales/el_GR.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 660. Add `hu_HU.phone`, drawn from Hungary's numbering plan.

Touches:

- `data/hu_HU/.fejkdata.json`
- `data/hu_HU/phone.json`
- `data/hu_HU/phone-mobile.json`
- `data/hu_HU/phone-fixed.json`
- `docs/locales/hu_HU.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 666. Add `en_IE.phone`, drawn from Ireland's numbering plan.

Touches:

- `data/en_IE/.fejkdata.json`
- `data/en_IE/phone.json`
- `data/en_IE/phone-mobile.json`
- `data/en_IE/phone-fixed.json`
- `docs/locales/en_IE.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 672. Add `it_IT.phone`, drawn from Italy's numbering plan.

Touches:

- `data/it_IT/.fejkdata.json`
- `data/it_IT/phone.json`
- `data/it_IT/phone-mobile.json`
- `data/it_IT/phone-fixed.json`
- `docs/locales/it_IT.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 678. Add `fr_LU.phone`, drawn from Luxembourg's numbering plan.

Touches:

- `data/fr_LU/.fejkdata.json`
- `data/fr_LU/phone.json`
- `data/fr_LU/phone-mobile.json`
- `data/fr_LU/phone-fixed.json`
- `docs/locales/fr_LU.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 790. Add `kl_GL.phone`, drawn from Greenland's numbering plan.

Touches:

- `data/kl_GL/.fejkdata.json`
- `data/kl_GL/phone.json`
- `data/kl_GL/phone-mobile.json`
- `data/kl_GL/phone-fixed.json`
- `docs/locales/kl_GL.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 328. Add `is_IS.company`, `is_IS.email` and `is_IS.date`.

Touches:

- `data/is_IS/.fejkdata.json`
- `data/is_IS/company.json`
- `data/is_IS/company-word.json`
- `data/is_IS/date.json`
- `data/is_IS/email.json`
- `data-import/company-is.py`
- `docs/locales/is_IS.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 619. Add `de_AT.company`, `de_AT.email` and `de_AT.date`.

Touches:

- `data/de_AT/.fejkdata.json`
- `data/de_AT/company.json`
- `data/de_AT/company-word.json`
- `data/de_AT/date.json`
- `data/de_AT/email.json`
- `data-import/company-at.py`
- `docs/locales/de_AT.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 625. Add `nl_BE.company`, `nl_BE.email` and `nl_BE.date`.

Touches:

- `data/nl_BE/.fejkdata.json`
- `data/nl_BE/company.json`
- `data/nl_BE/company-word.json`
- `data/nl_BE/date.json`
- `data/nl_BE/email.json`
- `data-import/company-be.py`
- `docs/locales/nl_BE.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 631. Add `bg_BG.company`, `bg_BG.email` and `bg_BG.date`.

Touches:

- `data/bg_BG/.fejkdata.json`
- `data/bg_BG/company.json`
- `data/bg_BG/company-word.json`
- `data/bg_BG/date.json`
- `data/bg_BG/email.json`
- `data-import/company-bg.py`
- `docs/locales/bg_BG.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 637. Add `hr_HR.company`, `hr_HR.email` and `hr_HR.date`.

Touches:

- `data/hr_HR/.fejkdata.json`
- `data/hr_HR/company.json`
- `data/hr_HR/company-word.json`
- `data/hr_HR/date.json`
- `data/hr_HR/email.json`
- `data-import/company-hr.py`
- `docs/locales/hr_HR.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 643. Add `el_CY.company`, `el_CY.email` and `el_CY.date`.

Touches:

- `data/el_CY/.fejkdata.json`
- `data/el_CY/company.json`
- `data/el_CY/company-word.json`
- `data/el_CY/date.json`
- `data/el_CY/email.json`
- `data-import/company-cy.py`
- `docs/locales/el_CY.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 649. Add `cs_CZ.company`, `cs_CZ.email` and `cs_CZ.date`.

Touches:

- `data/cs_CZ/.fejkdata.json`
- `data/cs_CZ/company.json`
- `data/cs_CZ/company-word.json`
- `data/cs_CZ/date.json`
- `data/cs_CZ/email.json`
- `data-import/company-cz.py`
- `docs/locales/cs_CZ.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 655. Add `el_GR.company`, `el_GR.email` and `el_GR.date`.

Touches:

- `data/el_GR/.fejkdata.json`
- `data/el_GR/company.json`
- `data/el_GR/company-word.json`
- `data/el_GR/date.json`
- `data/el_GR/email.json`
- `data-import/company-gr.py`
- `docs/locales/el_GR.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 661. Add `hu_HU.company`, `hu_HU.email` and `hu_HU.date`.

Touches:

- `data/hu_HU/.fejkdata.json`
- `data/hu_HU/company.json`
- `data/hu_HU/company-word.json`
- `data/hu_HU/date.json`
- `data/hu_HU/email.json`
- `data-import/company-hu.py`
- `docs/locales/hu_HU.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 667. Add `en_IE.company`, `en_IE.email` and `en_IE.date`.

Touches:

- `data/en_IE/.fejkdata.json`
- `data/en_IE/company.json`
- `data/en_IE/company-word.json`
- `data/en_IE/date.json`
- `data/en_IE/email.json`
- `data-import/company-ie.py`
- `docs/locales/en_IE.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 673. Add `it_IT.company`, `it_IT.email` and `it_IT.date`.

Touches:

- `data/it_IT/.fejkdata.json`
- `data/it_IT/company.json`
- `data/it_IT/company-word.json`
- `data/it_IT/date.json`
- `data/it_IT/email.json`
- `data-import/company-it.py`
- `docs/locales/it_IT.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 679. Add `fr_LU.company`, `fr_LU.email` and `fr_LU.date`.

Touches:

- `data/fr_LU/.fejkdata.json`
- `data/fr_LU/company.json`
- `data/fr_LU/company-word.json`
- `data/fr_LU/date.json`
- `data/fr_LU/email.json`
- `data-import/company-lu.py`
- `docs/locales/fr_LU.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 791. Add `kl_GL.company`, `kl_GL.email` and `kl_GL.date`.

Touches:

- `data/kl_GL/.fejkdata.json`
- `data/kl_GL/company.json`
- `data/kl_GL/company-word.json`
- `data/kl_GL/date.json`
- `data/kl_GL/email.json`
- `data-import/company-gl.py`
- `docs/locales/kl_GL.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 813. Add `en_GB.company`, `en_GB.email` and `en_GB.date`.

Companies House publishes its register of live companies as a free bulk file under the Open Government Licence; read its legal forms and name words from it.

Touches:

- `data/en_GB/.fejkdata.json`
- `data/en_GB/company.json`
- `data/en_GB/company-word.json`
- `data/en_GB/date.json`
- `data/en_GB/email.json`
- `data-import/company-gb.py`
- `docs/locales/en_GB.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 522. Rebuild `et_EE`'s first and last names from Statistics Estonia's CC BY-SA 4.0 counts by sex, replacing the language model's recall.

Ends the recall of `et_EE`'s names, which the docstring of `data-import/names-ee.py` says stands until this item ships.

Change `data-import/names-ee.py` to read the office's published counts by sex and year, as `names-de.py` reads Munich's, and keep the feminine form of a Russian surname under `f`. Name the licence, its share-alike terms and the attribution in `DATA-LICENSES.md`, and say in the README's License section what share-alike data asks of a user: the table needs its attribution, and a changed copy stays CC BY-SA 4.0.

Touches:

- `data-import/names-ee.py`: `feminine`, `lasts`, `main`
- `data/et_EE/first-name.tsv`
- `data/et_EE/last-name.tsv`
- `data/estonian_test.go`: `TestEstonianNamesWeighByRankAndTheRarerOnesShareTheLast`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `README.md`: `## License`
- `docs/locales/et_EE.md`
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)

### 830. Let a template draw an invalid IBAN of one country and an invalid card of one brand.

A product-owner finding from item 593's review, raised by every reviewer seat. Today `misc.iban-invalid` and `misc.creditcard-invalid` (`data/misc/iban-invalid.{json,tsv}`, `data/misc/creditcard-invalid.{json,tsv}`) are keyless tables with the columns `country` or `brand`, then the value and `breaks`. A draw comes from the whole table, so a validator's test for German IBANs also gets Belgian or Swedish ones, and a Visa test gets Amex numbers. The valid counterparts, `misc.iban-test` and `misc.creditcard-test`, key on `country` and `brand`, one row per key, and select a row as `misc.iban-test[DE]`.

The design is open. Each invalid table holds two rows per country or brand, a bad check and a wrong length, so a plain key on `country` or `brand` would not select one row. Options include a key that draws among the rows sharing it, a where clause over the column, or a path per country or brand. The decision "A table selects by one key column, a code, never a free-form name" in `docs/decisions.md` bears on it: `country` and `brand` are codes, but the decision assumes a key selects one row. A change to what a key means, or a new where clause, is a choice made in more than one place and goes in `docs/decisions.md`; a new spelling a template writes goes to a reader panel first.

`docs/locales/misc.md`'s "## Invalid IBANs and cards" says today that "you can't pick a country or a brand", and the page's opening lists both tables among those that "carry no key or name": change both to what ships. The package doc in `data/misc/fs.go` states the tables' rules and changes with them. A change to the shape pin or the listing adds a `CHANGELOG.md` entry under `Unreleased`.

Touches:

- `data/misc/iban-invalid.json`
- `data/misc/creditcard-invalid.json`
- `data/misc/iban-invalid.tsv`
- `data/misc/creditcard-invalid.tsv`
- `data/misc/fs.go`: lines 28-34 (small)
- `invalid_test.go`: `TestMiscIBANInvalidBreaksTheCheckOrTheLengthOfEachTestIBAN`, `TestMiscCreditcardInvalidBreaksTheLuhnCheckOrTheLengthOfEachTestCard`
- `docs/locales/misc.md`: `` # `misc` `` (small), `## Invalid IBANs and cards`
- `testdata/shipped_shape.txt`: lines 2131-2131 (small), lines 2161-2161 (small)
- `CHANGELOG.md`: `### Added` (small)

The TSV files are listed whole, since whether they change depends on the design. Where the design adds a selector to the engine rather than data, the change also reaches `internal/engine/` and the README's Data format section, which is not predictable before the design is chosen.

### 324. Add `geo/IS` with Iceland's places and postal codes, and `is_IS.address` printing them.

Read them from the register the streets item names, Staðfangaskrá, where it holds them; else find an open source first.

Touches:

- `data/geo/IS/.fejkdata.json`
- `data/geo/IS/fs.go`
- `data/geo/IS/address.json`
- `data/geo/IS/locality.json`
- `data/geo/IS/municipality.json`
- `data/geo/IS/postal-code.json`
- `data/geo/IS/region.json`
- `data/is_IS/address.json`
- `data/is_IS/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-is.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/is_IS.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 620. Add `geo/AT` with Austria's places and postal codes, and `de_AT.address` printing them.

Read them from the register the streets item uses, where it holds them; else find an open source first.

Touches:

- `data/geo/AT/.fejkdata.json`
- `data/geo/AT/fs.go`
- `data/geo/AT/address.json`
- `data/geo/AT/locality.json`
- `data/geo/AT/municipality.json`
- `data/geo/AT/postal-code.json`
- `data/geo/AT/region.json`
- `data/de_AT/address.json`
- `data/de_AT/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-at.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/de_AT.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 626. Add `geo/BE` with Belgium's places and postal codes, and `nl_BE.address` printing them.

Read them from the register the streets item uses, where it holds them; else find an open source first.

Touches:

- `data/geo/BE/.fejkdata.json`
- `data/geo/BE/fs.go`
- `data/geo/BE/address.json`
- `data/geo/BE/locality.json`
- `data/geo/BE/municipality.json`
- `data/geo/BE/postal-code.json`
- `data/geo/BE/region.json`
- `data/nl_BE/address.json`
- `data/nl_BE/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-be.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/nl_BE.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 632. Add `geo/BG` with Bulgaria's places and postal codes, and `bg_BG.address` printing them.

Read them from the register the streets item uses, where it holds them; else find an open source first.

Touches:

- `data/geo/BG/.fejkdata.json`
- `data/geo/BG/fs.go`
- `data/geo/BG/address.json`
- `data/geo/BG/locality.json`
- `data/geo/BG/municipality.json`
- `data/geo/BG/postal-code.json`
- `data/geo/BG/region.json`
- `data/bg_BG/address.json`
- `data/bg_BG/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-bg.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/bg_BG.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 638. Add `geo/HR` with Croatia's places and postal codes, and `hr_HR.address` printing them.

Read them from the register the streets item uses, where it holds them; else find an open source first.

Touches:

- `data/geo/HR/.fejkdata.json`
- `data/geo/HR/fs.go`
- `data/geo/HR/address.json`
- `data/geo/HR/locality.json`
- `data/geo/HR/municipality.json`
- `data/geo/HR/postal-code.json`
- `data/geo/HR/region.json`
- `data/hr_HR/address.json`
- `data/hr_HR/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-hr.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/hr_HR.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 644. Add `geo/CY` with Cyprus's places and postal codes, and `el_CY.address` printing them.

Read them from the register the streets item uses, where it holds them; else find an open source first.

Touches:

- `data/geo/CY/.fejkdata.json`
- `data/geo/CY/fs.go`
- `data/geo/CY/address.json`
- `data/geo/CY/locality.json`
- `data/geo/CY/municipality.json`
- `data/geo/CY/postal-code.json`
- `data/geo/CY/region.json`
- `data/el_CY/address.json`
- `data/el_CY/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-cy.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/el_CY.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 650. Add `geo/CZ` with Czechia's places and postal codes, and `cs_CZ.address` printing them.

Read them from the register the streets item uses, where it holds them; else find an open source first.

Touches:

- `data/geo/CZ/.fejkdata.json`
- `data/geo/CZ/fs.go`
- `data/geo/CZ/address.json`
- `data/geo/CZ/locality.json`
- `data/geo/CZ/municipality.json`
- `data/geo/CZ/postal-code.json`
- `data/geo/CZ/region.json`
- `data/cs_CZ/address.json`
- `data/cs_CZ/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-cz.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/cs_CZ.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 656. Add `geo/GR` with Greece's places and postal codes, and `el_GR.address` printing them.

Read them from the register the streets item uses, where it holds them; else find an open source first.

Touches:

- `data/geo/GR/.fejkdata.json`
- `data/geo/GR/fs.go`
- `data/geo/GR/address.json`
- `data/geo/GR/locality.json`
- `data/geo/GR/municipality.json`
- `data/geo/GR/postal-code.json`
- `data/geo/GR/region.json`
- `data/el_GR/address.json`
- `data/el_GR/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-gr.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/el_GR.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 662. Add `geo/HU` with Hungary's places and postal codes, and `hu_HU.address` printing them.

Read them from the register the streets item uses, where it holds them; else find an open source first.

Touches:

- `data/geo/HU/.fejkdata.json`
- `data/geo/HU/fs.go`
- `data/geo/HU/address.json`
- `data/geo/HU/locality.json`
- `data/geo/HU/municipality.json`
- `data/geo/HU/postal-code.json`
- `data/geo/HU/region.json`
- `data/hu_HU/address.json`
- `data/hu_HU/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-hu.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/hu_HU.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 668. Add `geo/IE` with Ireland's places and postal codes, and `en_IE.address` printing them.

Read them from the register the streets item uses, where it holds them; else find an open source first.

Touches:

- `data/geo/IE/.fejkdata.json`
- `data/geo/IE/fs.go`
- `data/geo/IE/address.json`
- `data/geo/IE/locality.json`
- `data/geo/IE/municipality.json`
- `data/geo/IE/postal-code.json`
- `data/geo/IE/region.json`
- `data/en_IE/address.json`
- `data/en_IE/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-ie.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/en_IE.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 674. Add `geo/IT` with Italy's places and postal codes, and `it_IT.address` printing them.

Read them from the register the streets item uses, where it holds them; else find an open source first.

Touches:

- `data/geo/IT/.fejkdata.json`
- `data/geo/IT/fs.go`
- `data/geo/IT/address.json`
- `data/geo/IT/locality.json`
- `data/geo/IT/municipality.json`
- `data/geo/IT/postal-code.json`
- `data/geo/IT/region.json`
- `data/it_IT/address.json`
- `data/it_IT/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-it.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/it_IT.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 680. Add `geo/LU` with Luxembourg's places and postal codes, and `fr_LU.address` printing them.

Read them from the register the streets item uses, where it holds them; else find an open source first.

Touches:

- `data/geo/LU/.fejkdata.json`
- `data/geo/LU/fs.go`
- `data/geo/LU/address.json`
- `data/geo/LU/locality.json`
- `data/geo/LU/municipality.json`
- `data/geo/LU/postal-code.json`
- `data/geo/LU/region.json`
- `data/fr_LU/address.json`
- `data/fr_LU/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-lu.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/fr_LU.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 792. Add `geo/GL` with Greenland's places and postal codes, and `kl_GL.address` printing them.

Read them from the register the streets item uses, where it holds them; else find an open source first.

Touches:

- `data/geo/GL/.fejkdata.json`
- `data/geo/GL/fs.go`
- `data/geo/GL/address.json`
- `data/geo/GL/locality.json`
- `data/geo/GL/municipality.json`
- `data/geo/GL/postal-code.json`
- `data/geo/GL/region.json`
- `data/kl_GL/address.json`
- `data/kl_GL/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-gl.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/kl_GL.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 814. Add `geo/GB` with the United Kingdom's places and postcodes, and `en_GB.address` printing them.

The ONS Postcode Directory and OS Code-Point Open are under the Open Government Licence; check which holds the place a postcode belongs to.

Touches:

- `data/geo/GB/.fejkdata.json`
- `data/geo/GB/fs.go`
- `data/geo/GB/address.json`
- `data/geo/GB/locality.json`
- `data/geo/GB/municipality.json`
- `data/geo/GB/postal-code.json`
- `data/geo/GB/region.json`
- `data/en_GB/address.json`
- `data/en_GB/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-gb.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/en_GB.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 325. Give `geo/IS`'s places their streets.

Staðfangaskrá, Iceland's address register, holds every street with its póstnúmer.

Touches:

- `data/geo/IS/street.json`
- `data/geo/IS/.fejkdata.json`
- `data-import/geo-is.py`
- `docs/locales/geo.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 621. Give `geo/AT`'s places their streets.

Find an open address register, or OpenStreetMap under ODbL, that holds every street with its postal code.

Touches:

- `data/geo/AT/street.json`
- `data/geo/AT/.fejkdata.json`
- `data-import/geo-at.py`
- `docs/locales/geo.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 627. Give `geo/BE`'s places their streets.

Find an open address register, or OpenStreetMap under ODbL, that holds every street with its postal code.

Touches:

- `data/geo/BE/street.json`
- `data/geo/BE/.fejkdata.json`
- `data-import/geo-be.py`
- `docs/locales/geo.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 633. Give `geo/BG`'s places their streets.

Find an open address register, or OpenStreetMap under ODbL, that holds every street with its postal code.

Touches:

- `data/geo/BG/street.json`
- `data/geo/BG/.fejkdata.json`
- `data-import/geo-bg.py`
- `docs/locales/geo.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 639. Give `geo/HR`'s places their streets.

Find an open address register, or OpenStreetMap under ODbL, that holds every street with its postal code.

Touches:

- `data/geo/HR/street.json`
- `data/geo/HR/.fejkdata.json`
- `data-import/geo-hr.py`
- `docs/locales/geo.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 645. Give `geo/CY`'s places their streets.

Find an open address register, or OpenStreetMap under ODbL, that holds every street with its postal code.

Touches:

- `data/geo/CY/street.json`
- `data/geo/CY/.fejkdata.json`
- `data-import/geo-cy.py`
- `docs/locales/geo.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 651. Give `geo/CZ`'s places their streets.

Find an open address register, or OpenStreetMap under ODbL, that holds every street with its postal code.

Touches:

- `data/geo/CZ/street.json`
- `data/geo/CZ/.fejkdata.json`
- `data-import/geo-cz.py`
- `docs/locales/geo.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 657. Give `geo/GR`'s places their streets.

Find an open address register, or OpenStreetMap under ODbL, that holds every street with its postal code.

Touches:

- `data/geo/GR/street.json`
- `data/geo/GR/.fejkdata.json`
- `data-import/geo-gr.py`
- `docs/locales/geo.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 663. Give `geo/HU`'s places their streets.

Find an open address register, or OpenStreetMap under ODbL, that holds every street with its postal code.

Touches:

- `data/geo/HU/street.json`
- `data/geo/HU/.fejkdata.json`
- `data-import/geo-hu.py`
- `docs/locales/geo.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 669. Give `geo/IE`'s places their streets.

Find an open address register, or OpenStreetMap under ODbL, that holds every street with its postal code.

Touches:

- `data/geo/IE/street.json`
- `data/geo/IE/.fejkdata.json`
- `data-import/geo-ie.py`
- `docs/locales/geo.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 675. Give `geo/IT`'s places their streets.

Find an open address register, or OpenStreetMap under ODbL, that holds every street with its postal code.

Touches:

- `data/geo/IT/street.json`
- `data/geo/IT/.fejkdata.json`
- `data-import/geo-it.py`
- `docs/locales/geo.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 681. Give `geo/LU`'s places their streets.

Find an open address register, or OpenStreetMap under ODbL, that holds every street with its postal code.

Touches:

- `data/geo/LU/street.json`
- `data/geo/LU/.fejkdata.json`
- `data-import/geo-lu.py`
- `docs/locales/geo.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 793. Give `geo/GL`'s places their streets.

Find an open address register, or OpenStreetMap under ODbL, that holds every street with its postal code.

Touches:

- `data/geo/GL/street.json`
- `data/geo/GL/.fejkdata.json`
- `data-import/geo-gl.py`
- `docs/locales/geo.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 815. Give `geo/GB`'s places their streets.

OS Open Names and OS Open USRN are under the Open Government Licence; check which gives a street its postcode.

Touches:

- `data/geo/GB/street.json`
- `data/geo/GB/.fejkdata.json`
- `data-import/geo-gb.py`
- `docs/locales/geo.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 828. Draw the codice fiscale's comune code from the comuni that `geo/IT` lists, so each code names a comune that exists.

Today `{codicefiscale(x,d)}` draws the place code evenly from `A001` to `I999`, `L001` to `L999` and `M001` to `M438`: 10,428 codes in all. ISTAT's list of comuni, read on 7 December 2026, holds 7,896 comuni, so about one drawn code in four names no current comune. A checker that reads the list of comuni refuses such a code. That is goal 3's counter-signal, "a value the docs call real or valid fails its real check": the listing calls `it_IT.codice-fiscale` `valid`. Found by the product-owner pass on item 671, whose chunk kept the even draw, as `fr_FR.nir` draws commune codes that don't exist, and recorded the choice and its "valid while" in the doc comment in `internal/builtinfunc/codicefiscale.go`. Rewrite that comment, and the passage of `docs/locales/it_IT.md` that says one code in four belongs to no comune, when this ships.

Blocked by item 674 (`geo/IT`), whose comune table should carry each comune's code, the codice catastale or Belfiore code, as ISTAT publishes it. Make 674 keep that column.

A builtin can't read a module's data (goal 8.4), so the likely shape is a third operand: `{codicefiscale(x,d,c)}`, where `c` reads a comune's code, and `it_IT.codice-fiscale` reads it from `geo/IT`'s comune table. The load then proves that `c` always prints a letter and three digits, as a new `Need` beside `NeedsSex` and `NeedsDate`. The builtin is new in 0.10.0, so changing its arity breaks no release while 0.10.0 is uncut; once 0.10.0 is cut, this is a change to a builtin, and its changelog entry says so.

A fuller fix also draws only a comune that existed on the birth day. ISTAT publishes the suppressed comuni with their dates. Leave that out unless the import gets it for free.

Test first: every code `it_IT.codice-fiscale` draws names a comune in `geo/IT`'s table, over the draws `data/italian_codice_fiscale_test.go` already makes.

Touches:

- `internal/builtinfunc/codicefiscale.go`: lines 17-58
- `internal/builtinfunc/builtins.go`: lines 48-48 (small)
- `internal/builtinfunc/idoperand.go`: lines 14-18 (small)
- `internal/engine/fence/idoperand.go`
- `codicefiscale_test.go`: lines 29-85
- `data/italian_codice_fiscale_test.go`
- `data/it_IT/codice-fiscale.json`
- `data/it_IT/.fejkdata.json`
- `docs/locales/it_IT.md`: `## Italian codice fiscale`
- `README.md`: `### Functions` (small)
- `CHANGELOG.md`: `### Added` (small)
- `testdata/shipped_shape.txt`: lines 1758-1759 (small)

Where the load proves the new operand is not predictable: `internal/engine/fence/idoperand.go` is listed whole for that reason.

### 497. Draw every word of each locale's `word` tables from its dictionary, rude words included.

The human chose this when asked whether a locale's `word` should be a project principle: "Why without rude words? Skip that rule, just random instead and then make it a principle."

Today six import scripts, `word-se.py`, `word-us.py`, `word-no.py` (for both nb_NO and nn_NO), `word-dk.py`, `word-fi.py` and `word-de.py`, leave out each word on LDNOOBW's rude-word list for their language, through `wordtables.rude`. `word-us.py` also leaves out WordNet's usage domains of disparagement, ethnic slurs and obscenity. Remove these filters, `wordtables.rude` and each script's `--rude` flag, rerun the six scripts, and re-pin what moves. Delete `TestLocaleWordTablesDropTheRudeWordsListed` from `data/locale_word_test.go`. Replace the README's "drops the words on LDNOOBW's … list" sentences with one saying the tables hold rude words, so read the output before showing it to anyone. Drop LDNOOBW from `DATA-LICENSES.md`. Remove the sentences that name this item from the docstrings of `data-import/wordtables.py` and `data-import/word-us.py`, and the principle's last sentence in `AGENTS.md`. Add the CHANGELOG entry.

Touches:

- `data-import/wordtables.py`: `rude`, `rows`, `main`
- `data-import/wordtables_test.py`
- `data-import/word-us.py`: `rude_domains`, `candidates`
- `data-import/word-se.py`
- `data-import/word-no.py`
- `data-import/word-dk.py`
- `data-import/word-fi.py`
- `data-import/word-de.py`
- `data/sv_SE/word-noun.tsv`
- `data/en_US/word-noun.tsv`
- `data/en_US/word-adj.tsv`
- `data/nb_NO/word-noun.tsv`
- `data/nn_NO/word-noun.tsv`
- `data/da_DK/word-noun.tsv`
- `data/fi_FI/word-noun.tsv`
- `data/de_DE/word-noun.tsv`
- `data/locale_word_test.go`: `TestLocaleWordTablesDropTheRudeWordsListed`
- `data/english_test.go`: `TestEnglishWordTablesDropProperNounsAndSlurs`
- `README.md`: `### Locale categories`
- `docs/locales/sv_SE.md`: `## Swedish words` (small)
- `docs/locales/en_US.md`: `## English words` (small)
- `docs/locales/nb_NO.md`: `## Norwegian words` (small)
- `docs/locales/nn_NO.md`: `## Nynorsk words` (small)
- `docs/locales/da_DK.md`: `## Danish words` (small)
- `docs/locales/fi_FI.md`: `## Finnish words` (small)
- `docs/locales/de_DE.md`: `## German words` (small)
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `AGENTS.md`: `## Project principles` (small)

### 831. Link every Licence Ouverte entry in DATA-LICENSES.md to the licence's own text.

A prose finding. Today each Licence Ouverte / Open Licence 2.0 link points at `https://www.etalab.gouv.fr/licence-ouverte-open-licence/`, which redirects to data.gouv.fr's home page, so a reader doesn't reach the licence. On 2026-12-08, `https://www.data.gouv.fr/pages/legal/licences/etalab-2-0` answered 200 with no redirect, titled "Licence Ouverte 2.0"; recheck it with curl before shipping.

The link appears in five entries of `DATA-LICENSES.md` (`grep -n etalab DATA-LICENSES.md`), and once more in `docs/locales/fr_FR.md`'s "## French companies", which the item fixes too.

Touches:

- `DATA-LICENSES.md`: `` ## `fr_FR/birth-country.tsv` `` (small), `` ## `fr_FR/company.json`, `company-coined.json`, `company-coined.tsv`, `company-word.json`, `company-word.tsv` `` (small), `` ## `fr_FR/first-name.tsv`, `last-name.tsv` `` (small), `` ## `fr_FR/nir.json` `` (small), `` ## `geo/FR/region.tsv` and 5 more `` (small)
- `docs/locales/fr_FR.md`: `## French companies` (small)

### 806. Measure how many Swedish addresses in OpenStreetMap carry both a street and a postnummer, and file the item that pairs `geo.SE` from them where they cover the country.

`geo.SE.address` draws a street and a postal code each on its own inside one postort, so it can print a code its street never runs under. The maintainer ruled out Lantmäteriet's address data on 2026-12-03. The project takes ODbL, and OpenStreetMap tags an address with `addr:street` and `addr:postcode`.

Count, per postort, the Swedish objects that carry both tags, against the streets `data/geo/SE/street.tsv` ships. Record the coverage in `docs/research/research-geo-se.md`. Where the tags cover the country well enough to pair every shipped street, file the item that pairs `geo.SE` as item 63 paired Norway. Otherwise say so in the package doc of `data/geo/SE/fs.go`, which says why `geo.SE` stays unpaired, and name the coverage found.

Touches:

- `docs/research/research-geo-se.md`
- `data/geo/SE/fs.go`: `package doc` (small)

### 683. Add `mt_MT`'s national personal id, the identity card number.

Format: 7 digits and a letter for island and century, with no check (https://en.wikipedia.org/wiki/Maltese_identity_card). No issuer was found to publish a test series, so it draws valid ids for people born over the last hundred years, as the project principle for such ids says, and the locale's page says such an id may be a living person's.

Touches:

- `data/mt_MT/.fejkdata.json`
- `data/mt_MT/identity-card-number.json`
- `internal/builtinfunc/builtins.go`
- `internal/builtinfunc/identitycardnumber.go`
- `docs/locales/mt_MT.md`
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 688. Add `nl_NL` with its given names by sex, last names and titles, and `nl_NL.person`.

Touches:

- `data/nl_NL/.fejkdata.json`
- `data/nl_NL/fs.go`
- `data/nl_NL/first-name.json`
- `data/nl_NL/last-name.json`
- `data/nl_NL/person.json`
- `data/nl_NL/sex.json`
- `data/nl_NL/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-nl.py`
- `docs/locales/nl_NL.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 689. Add `nl_NL`'s national personal id, the BSN, with its check digits.

Format: 9 digits passing the elfproef; Logius hands out test BSNs only on request (https://en.wikipedia.org/wiki/National_identification_number). No issuer was found to publish a test series, so it draws valid ids for people born over the last hundred years, as the project principle for such ids says, and the locale's page says such an id may be a living person's.

Touches:

- `data/nl_NL/.fejkdata.json`
- `data/nl_NL/bsn.json`
- `internal/builtinfunc/builtins.go`
- `internal/builtinfunc/bsn.go`
- `docs/locales/nl_NL.md`
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 694. Add `pl_PL` with its given names by sex, last names and titles, and `pl_PL.person`.

Touches:

- `data/pl_PL/.fejkdata.json`
- `data/pl_PL/fs.go`
- `data/pl_PL/first-name.json`
- `data/pl_PL/last-name.json`
- `data/pl_PL/person.json`
- `data/pl_PL/sex.json`
- `data/pl_PL/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-pl.py`
- `docs/locales/pl_PL.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 695. Add `pl_PL`'s national personal id, the PESEL, with its check digits.

Format: YYMMDDZZZXQ, X the sex and Q the check digit (https://en.wikipedia.org/wiki/National_identification_number). No issuer was found to publish a test series, so it draws valid ids for people born over the last hundred years, as the project principle for such ids says, and the locale's page says such an id may be a living person's.

Touches:

- `data/pl_PL/.fejkdata.json`
- `data/pl_PL/pesel.json`
- `internal/builtinfunc/builtins.go`
- `internal/builtinfunc/pesel.go`
- `docs/locales/pl_PL.md`
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 700. Add `pt_PT` with its given names by sex, last names and titles, and `pt_PT.person`.

Touches:

- `data/pt_PT/.fejkdata.json`
- `data/pt_PT/fs.go`
- `data/pt_PT/first-name.json`
- `data/pt_PT/last-name.json`
- `data/pt_PT/person.json`
- `data/pt_PT/sex.json`
- `data/pt_PT/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-pt.py`
- `docs/locales/pt_PT.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 701. Add `pt_PT.nif`, Portugal's tax number, with its check digit.

Portugal has no single national number: its constitution forbids one, so the NIF is the personal number most forms ask for (https://en.wikipedia.org/wiki/National_identification_number). The last of its nine digits is a check digit, weights 9 to 2 mod 11, as python-stdnum's `pt.nif` computes it.

Touches:

- `data/pt_PT/.fejkdata.json`
- `data/pt_PT/nif.json`
- `internal/builtinfunc/builtins.go`
- `internal/builtinfunc/nif.go`
- `docs/locales/pt_PT.md`
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 706. Add `ro_RO` with its given names by sex, last names and titles, and `ro_RO.person`.

Touches:

- `data/ro_RO/.fejkdata.json`
- `data/ro_RO/fs.go`
- `data/ro_RO/first-name.json`
- `data/ro_RO/last-name.json`
- `data/ro_RO/person.json`
- `data/ro_RO/sex.json`
- `data/ro_RO/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-ro.py`
- `docs/locales/ro_RO.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 707. Add `ro_RO`'s national personal id, the CNP, with its check digits.

Format: 13 digits, mod 11 with weights 279146358279, a remainder of 10 giving 1 (https://en.wikipedia.org/wiki/National_identification_number). No issuer was found to publish a test series, so it draws valid ids for people born over the last hundred years, as the project principle for such ids says, and the locale's page says such an id may be a living person's.

Touches:

- `data/ro_RO/.fejkdata.json`
- `data/ro_RO/cnp.json`
- `internal/builtinfunc/builtins.go`
- `internal/builtinfunc/cnp.go`
- `docs/locales/ro_RO.md`
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 712. Add `sk_SK` with its given names by sex, last names and titles, and `sk_SK.person`.

Touches:

- `data/sk_SK/.fejkdata.json`
- `data/sk_SK/fs.go`
- `data/sk_SK/first-name.json`
- `data/sk_SK/last-name.json`
- `data/sk_SK/person.json`
- `data/sk_SK/sex.json`
- `data/sk_SK/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-sk.py`
- `docs/locales/sk_SK.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 713. Add `sk_SK`'s national personal id, the rodné číslo, with its check digits.

Format: as Czechia's rodné číslo (https://en.wikipedia.org/wiki/National_identification_number). No issuer was found to publish a test series, so it draws valid ids for people born over the last hundred years, as the project principle for such ids says, and the locale's page says such an id may be a living person's.

Touches:

- `data/sk_SK/.fejkdata.json`
- `data/sk_SK/rodne-cislo.json`
- `internal/builtinfunc/builtins.go`
- `internal/builtinfunc/rodnecislo.go`
- `docs/locales/sk_SK.md`
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 718. Add `sl_SI` with its given names by sex, last names and titles, and `sl_SI.person`.

Touches:

- `data/sl_SI/.fejkdata.json`
- `data/sl_SI/fs.go`
- `data/sl_SI/first-name.json`
- `data/sl_SI/last-name.json`
- `data/sl_SI/person.json`
- `data/sl_SI/sex.json`
- `data/sl_SI/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-si.py`
- `docs/locales/sl_SI.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 719. Add `sl_SI`'s national personal id, the EMŠO, with its check digits.

Format: 13 digits, DDMMYYYRRSSSX, RR 50 for Slovenia and X the check digit (https://en.wikipedia.org/wiki/National_identification_number). No issuer was found to publish a test series, so it draws valid ids for people born over the last hundred years, as the project principle for such ids says, and the locale's page says such an id may be a living person's.

Touches:

- `data/sl_SI/.fejkdata.json`
- `data/sl_SI/emso.json`
- `internal/builtinfunc/builtins.go`
- `internal/builtinfunc/emso.go`
- `docs/locales/sl_SI.md`
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 724. Add `es_ES` with its given names by sex, last names and titles, and `es_ES.person`.

Touches:

- `data/es_ES/.fejkdata.json`
- `data/es_ES/fs.go`
- `data/es_ES/first-name.json`
- `data/es_ES/last-name.json`
- `data/es_ES/person.json`
- `data/es_ES/sex.json`
- `data/es_ES/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-es.py`
- `docs/locales/es_ES.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 725. Add `es_ES`'s national personal id, the DNI, with its check digits.

Format: 8 digits and a check letter (https://en.wikipedia.org/wiki/National_identification_number). No issuer was found to publish a test series, so it draws valid ids for people born over the last hundred years, as the project principle for such ids says, and the locale's page says such an id may be a living person's.

Touches:

- `data/es_ES/.fejkdata.json`
- `data/es_ES/dni.json`
- `internal/builtinfunc/builtins.go`
- `internal/builtinfunc/dni.go`
- `docs/locales/es_ES.md`
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 782. Add `fo_FO` with its given names by sex, last names and titles, and `fo_FO.person`.

Touches:

- `data/fo_FO/.fejkdata.json`
- `data/fo_FO/fs.go`
- `data/fo_FO/first-name.json`
- `data/fo_FO/last-name.json`
- `data/fo_FO/person.json`
- `data/fo_FO/sex.json`
- `data/fo_FO/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-fo.py`
- `docs/locales/fo_FO.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 783. Add `fo_FO.ptal`, the Faroese P-tal of nine digits, its birth date first.

The P-tal is nine digits: DDMMYY, then three digits (https://www.taks.fo/en/individuals/tax/p-tal). It is not Denmark's ten-digit CPR. No source read says whether it carries a check digit; ask TAKS or Landsfólkayvirlitið before drawing one.

Touches:

- `data/fo_FO/.fejkdata.json`
- `data/fo_FO/ptal.json`
- `internal/builtinfunc/builtins.go`
- `internal/builtinfunc/ptal.go`
- `docs/locales/fo_FO.md`
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 778. Add `sv_AX` with Åland's given names by sex, last names and titles, and `sv_AX.person`.

Touches:

- `data/sv_AX/.fejkdata.json`
- `data/sv_AX/fs.go`
- `data/sv_AX/first-name.json`
- `data/sv_AX/last-name.json`
- `data/sv_AX/person.json`
- `data/sv_AX/sex.json`
- `data/sv_AX/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-ax.py`
- `docs/locales/sv_AX.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 780. Add `sv_AX.phone` and `sv_AX.henkilotunnus`, drawn as Finland's under Åland's area code 18.

Touches:

- `data/sv_AX/.fejkdata.json`
- `data/sv_AX/phone.json`
- `data/sv_AX/phone-mobile.json`
- `data/sv_AX/phone-fixed.json`
- `docs/locales/sv_AX.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)
- `data/sv_AX/henkilotunnus.json`

### 252. Publish `fejkdata-bin` to the AUR from the Packages workflow, so Arch installs with `yay -S fejkdata-bin`.

The AUR closed new account registration on 2026-10-14, so 0.1.0's packaging shipped without it. Once an account exists, restore what commit `717f9f2a` dropped, as `git show 717f9f2a` lists it: the `aurs` block in `release-tooling/goreleaser.yaml` (`git show 717f9f2a^:release-tooling/goreleaser.yaml`), `aur` in both `--skip` lists, the `AUR_KEY` secret in `packages.yml` and `test.yml`, and the README's Install line and secret bullet. The two `--skip` lists are the one `packages.yml` sets for a tag older than the latest release, and the snapshot build's in `release-tooling/package-repos.Dockerfile`; neither applies to the latest release, so it still publishes to the AUR.

### 568. Ship odd Latin-script names: one name, one letter, over 100 characters, particles, apostrophes, two surnames, display orders, and words such as `Null`.

Cover: a single name, one letter, `O'Brien` with both apostrophes, `St. John`, `de la Cruz`, hyphenated and spaced double surnames, Spanish two-part surnames, `Null`, `True`, `Test`, digits, inner capitals, equal first and last names, a suffix, ALL CAPS, lower case, `Last, First`, and family name first. Draw from W3C's "Personal names around the world" and the names gist, and cite them.

### 534. Reach the comprehension floor: lift Locality so the rule that a name keeps one pick has one home that render and the name fence both call, and render reaches each child only through the edges the fences walk.

The scoring runs at b0ebfb80 (PR #474), at 1909b699 (PR #489), at 347eee72 (PR #550) at 722762ad (PR #554) and at 70dc8bbb (PR #557) left Locality at 5.63, 6.38, 6.00, 6.25, 5.63, 5.88, 6.50, 6.13 and 6.00, Shape 6.63, 6.88, 6.88, 6.88, 6.25, 6.63, 6.88, 6.75 and 6.63, Self-sufficiency 6.13, 6.63, 6.63, 6.63, 6.50, 6.50, 7.13, 6.63 and 6.75 and Overall 6.25, 6.88, 6.63, 6.75, 6.25, 6.50, 7.00, 6.63 and 6.50, under the floor of 7.0. Item 462 gave a pick its own frames, and the seats moved on to how the one-pick rule is split between `tree/pick.go`, `render/pick.go` and `fence/names`, joined only by prose:

- Locality: `internal/engine/tree/pick.go:86` `PlacedRead`: dotted string keys and `first[:atLen]` shaped to keep the render env off the heap, not by meaning
- Locality: `internal/engine/tree/pick.go:123` `LandsInPick`: one rule, a name keeps one pick, enforced across render, tree and fence/names that must agree
- Locality: `internal/engine/render/pick.go:157` `readPath`: frame swaps, framesFrom's memo and steppedDown pins; unclear that sibling fields reach one memo entry
- Locality: `internal/engine/render/render.go:32` `render`: the type switch must stay in step with tree.RenderEdges by convention only
- Locality: `internal/engine/tree/renderedge.go:34` `RenderEdges`: a render path added without its Rendered method leaves a hole in three fences
- Shape: `internal/engine/load/read.go:121` `compileNamedRead`: `Read.tail` is relative to the name while levels and steps span the path, and no type says which
- Self-sufficiency: `internal/engine/fence/names/pickreads.go:73` `keyOf`: agrees with grammar's JoinSegments only for the inputs it sees, which nothing states
- Self-sufficiency: `internal/engine/fence/names/refusedrawnapart.go:39` `sharedDraw`: early return justified by an invariant whose source wasn't found
- Self-sufficiency: `internal/engine/fence/names/refusefreshdraw.go:19` `refuseFreshDraw`: rendersField adds a fourth, negative condition the doc doesn't list
- Shape: `internal/engine/tree/loadfinds.go:12` `LoadFinds`: tree holds cross-phase working state, not only node types
- Shape: `internal/engine/fence/names/refusetwicedrawn.go:32` `readTwiceApart`: nearly the same boolean over route ends as readsFieldApart, and nothing says why they stay separate
- Self-sufficiency: `internal/engine/tree/read.go:11` `Read`: says levels run from the head, wrong for named reads whose levels start at ""
- Locality: `internal/engine/render/path.go:64` `drawAcrossTables`: a nil keptDraws means fresh, invisible at the call sites
- Shape: `internal/engine/render/pick.go:38` `namedPick`: render/pick.go would read truer as namedpick.go, with keptDraws beside it
- Locality: `internal/engine/fence/names/refusefreshdraw.go:104` `rendersField`: a negative exception that holds only if you know how render draws a fresh read beneath a pick
- Locality: `internal/engine/load/table.go:227` `routeThrough`: fromRow, drawsRow, past and stepUpRoute interact when a selector is followed by `..`
- Locality: `internal/engine/entry.go:29` `loadOn`: builds a fresh LoadFinds per lazy load without saying why that is safe
- Locality: `internal/engine/load/path.go:132` `walkEvery`: a full-slice expression keeps each variant's append from overwriting
- Shape: `internal/grammar/where.go:59` `cutWord`: a hand-written clause scanner with a special case for `{x as where}`
- Shape: `internal/engine/tree/name.go:136` `NameScope.Kind`: the same rule as `opensScope` at `internal/engine/load/name.go:54`, in another package with no comment linking them, and its check order is load-bearing
- Shape: `internal/engine/fence/names/route.go:87` `drawsDownTo`: indexes the levels, though `route`'s doc says no rule does
- Self-sufficiency: `internal/engine/render/render.go:150` `readSibling`: clearing the pick is what makes every `{…}` draw afresh, and nothing nearby says so
- Locality: `internal/engine/tree/renderedge.go:9` file header: rendering a child outside the `Rendered*` methods skips the cycle check, the repeat cap and the name fence, and `render/render.go:32` doesn't repeat it (PR #550's run)
- Shape: `internal/engine/tree/table.go:29` `RowsTable`: the pin set and the table each have two names, `rows.Pins` and `tree.PinSet` (PR #550's second run)

- Shape: `internal/engine/load/node.go:65` `place`: the name means where a value sits here and where a node stands in a pick in `fence/names/routewalk.go:7` (PR #554's second run)
- Self-sufficiency: `internal/engine/fence/names/refusekeptandfreshfield.go:72` `readsFieldApart`: a reader can't tell why it is a rule apart from `refuseFreshDraw` (PR #554's second run)

- Locality: `internal/engine/render/env.go:27` `renderEnv`: value semantics tied to the allocation gate in `perf_test.go`, so a harmless field fails a test elsewhere (PR #557's second run)
- Locality: `internal/rows/pins.go:55` `Pins.pin`: checks nothing, so every caller must ask `clash` first or draw inside the pinned row (PR #557's runs)
- Locality: `internal/engine/fence/names/rules.go:54` `nameRules`: re-simulates render's walk through `route.go`, so two walks must agree and share only `LandsInPick` (PR #557's second run)
- Locality: `internal/engine/lazy.go:76` `loadReached`: a queued batch load grows the shared tree under the generator's lock, from a read path (PR #557's runs)

Give the pick-key model one home that holds its own invariants: the keys, where a read lands and which levels a binding addresses, in one place render and the name fence both call, with a key built by one function, so `keyOf` and `JoinSegments` can't disagree. Make render reach a node's children only through what `tree.RenderEdges` lists, or check the two agree in a test that fails when a new node type skips one, so the comment at `renderedge.go:9` is enforced. Let a type say whether a read's segments count from the name or from the path's head. Have each name rule's doc state every condition its code checks, and state the invariant `sharedDraw`'s early return rests on where it is established. Say why `readTwiceApart` and `readsFieldApart` differ, or merge them, and correct `Read.levels`'s doc. Give `NameScope.Kind` and `opensScope` one rule, say why a lazy load may use its own LoadFinds, and comment `readSibling`'s clearing of the pick. No render output or seed changes, and no allocation count rises; the performance gate holds.

The release review of 0.9.0 added three places no item covered, each with the fix its architecture pass named. `load.CompileTemplates` at `internal/engine/load/resolve.go:77` runs five stages whose order only runtime panics enforce: give each stage's result its own type that the next stage takes, so the compiler holds the order. `position` at `internal/engine/load/node.go:57` never states in one place where a datatype or a null is allowed: write one table of what each `place` allows, which `position`'s methods read. `proven.Facts` at `internal/proven/proven.go:19` claims the most in its zero value, so a forgotten field proves too much: invert its fields so the zero value claims nothing. The same pass named fixes for three places listed above: one function over a table of cases that says when a path draws a row, in place of the five helpers around `routeThrough`; `cutWord`'s token rules stated as a small grammar in its doc comment, with a test for each; and one of `tree.Table` and `rows.Table` renamed, so the alias at `tree/table.go:31` goes.

Touches:

- `internal/engine/tree/pick.go`
- `internal/engine/tree/renderedge.go`: `RenderEdges`, `templateEdges`, `choiceEdges`, `cellEdges`
- `internal/engine/tree/read.go`
- `internal/engine/fence/names/refusetwicedrawn.go`: `readTwiceApart`
- `internal/engine/load/read.go`: `compileNamedRead`
- `internal/engine/load/resolve.go`: `setAddressed` (small)
- `internal/engine/render/render.go`: `render`
- `internal/engine/render/pick.go`: `readUnder`, `namedPick.readPath`, `namedPick.framesFrom`
- `internal/engine/render/path.go`: `drawFresh` (small)
- `internal/engine/fence/names/pickreads.go`: `keyOf`, `pickReads.keyAt`, `pickReads.addresses`
- `internal/engine/fence/names/route.go`: `route.placedAt`
- `internal/engine/fence/names/routewalk.go`: `routesUnder` (small), `walkRoutes` (small)
- `internal/engine/fence/names/refusefreshdraw.go`: `refuseFreshDraw`, `rendersField`
- `internal/engine/fence/names/refusedrawnapart.go`: `sharedDraw`
- `internal/engine/fence/names/refusekeptandfreshfield.go`: `drawnAfresh` (small), `freshFieldReads` (small), `readsFieldApart` (small)
- `internal/engine/tree/name.go`: `NameScope.Kind`
- `internal/engine/load/name.go`: `opensScope`
- `internal/engine/entry.go`: `loadOn` (small)
- `internal/engine/doc.go`: `lines 10-26` (small)

### 730. Add `fr_BE` with its given names by sex, last names and titles, and `fr_BE.person`.

Touches:

- `data/fr_BE/.fejkdata.json`
- `data/fr_BE/fs.go`
- `data/fr_BE/first-name.json`
- `data/fr_BE/last-name.json`
- `data/fr_BE/person.json`
- `data/fr_BE/sex.json`
- `data/fr_BE/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-be.py`
- `docs/locales/fr_BE.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 733. Add `de_BE` with its given names by sex, last names and titles, and `de_BE.person`.

Touches:

- `data/de_BE/.fejkdata.json`
- `data/de_BE/fs.go`
- `data/de_BE/first-name.json`
- `data/de_BE/last-name.json`
- `data/de_BE/person.json`
- `data/de_BE/sex.json`
- `data/de_BE/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-be.py`
- `docs/locales/de_BE.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 736. Add `lb_LU` with its given names by sex, last names and titles, and `lb_LU.person`.

Touches:

- `data/lb_LU/.fejkdata.json`
- `data/lb_LU/fs.go`
- `data/lb_LU/first-name.json`
- `data/lb_LU/last-name.json`
- `data/lb_LU/person.json`
- `data/lb_LU/sex.json`
- `data/lb_LU/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-lu.py`
- `docs/locales/lb_LU.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 739. Add `de_LU` with its given names by sex, last names and titles, and `de_LU.person`.

Touches:

- `data/de_LU/.fejkdata.json`
- `data/de_LU/fs.go`
- `data/de_LU/first-name.json`
- `data/de_LU/last-name.json`
- `data/de_LU/person.json`
- `data/de_LU/sex.json`
- `data/de_LU/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-lu.py`
- `docs/locales/de_LU.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 742. Add `sv_FI` with its given names by sex, last names and titles, and `sv_FI.person`.

Touches:

- `data/sv_FI/.fejkdata.json`
- `data/sv_FI/fs.go`
- `data/sv_FI/first-name.json`
- `data/sv_FI/last-name.json`
- `data/sv_FI/person.json`
- `data/sv_FI/sex.json`
- `data/sv_FI/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-fi.py`
- `docs/locales/sv_FI.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 745. Add `ga_IE` with its given names by sex, last names and titles, and `ga_IE.person`.

Touches:

- `data/ga_IE/.fejkdata.json`
- `data/ga_IE/fs.go`
- `data/ga_IE/first-name.json`
- `data/ga_IE/last-name.json`
- `data/ga_IE/person.json`
- `data/ga_IE/sex.json`
- `data/ga_IE/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-ie.py`
- `docs/locales/ga_IE.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 748. Add `en_MT` with its given names by sex, last names and titles, and `en_MT.person`.

Touches:

- `data/en_MT/.fejkdata.json`
- `data/en_MT/fs.go`
- `data/en_MT/first-name.json`
- `data/en_MT/last-name.json`
- `data/en_MT/person.json`
- `data/en_MT/sex.json`
- `data/en_MT/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-mt.py`
- `docs/locales/en_MT.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 751. Add `tr_CY` with its given names by sex, last names and titles, and `tr_CY.person`.

Touches:

- `data/tr_CY/.fejkdata.json`
- `data/tr_CY/fs.go`
- `data/tr_CY/first-name.json`
- `data/tr_CY/last-name.json`
- `data/tr_CY/person.json`
- `data/tr_CY/sex.json`
- `data/tr_CY/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-cy.py`
- `docs/locales/tr_CY.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 754. Add `ca_ES` with its given names by sex, last names and titles, and `ca_ES.person`.

Touches:

- `data/ca_ES/.fejkdata.json`
- `data/ca_ES/fs.go`
- `data/ca_ES/first-name.json`
- `data/ca_ES/last-name.json`
- `data/ca_ES/person.json`
- `data/ca_ES/sex.json`
- `data/ca_ES/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-es.py`
- `docs/locales/ca_ES.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 757. Add `eu_ES` with its given names by sex, last names and titles, and `eu_ES.person`.

Touches:

- `data/eu_ES/.fejkdata.json`
- `data/eu_ES/fs.go`
- `data/eu_ES/first-name.json`
- `data/eu_ES/last-name.json`
- `data/eu_ES/person.json`
- `data/eu_ES/sex.json`
- `data/eu_ES/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-es.py`
- `docs/locales/eu_ES.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 760. Add `gl_ES` with its given names by sex, last names and titles, and `gl_ES.person`.

Touches:

- `data/gl_ES/.fejkdata.json`
- `data/gl_ES/fs.go`
- `data/gl_ES/first-name.json`
- `data/gl_ES/last-name.json`
- `data/gl_ES/person.json`
- `data/gl_ES/sex.json`
- `data/gl_ES/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-es.py`
- `docs/locales/gl_ES.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 763. Add `fy_NL` with its given names by sex, last names and titles, and `fy_NL.person`.

Touches:

- `data/fy_NL/.fejkdata.json`
- `data/fy_NL/fs.go`
- `data/fy_NL/first-name.json`
- `data/fy_NL/last-name.json`
- `data/fy_NL/person.json`
- `data/fy_NL/sex.json`
- `data/fy_NL/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-nl.py`
- `docs/locales/fy_NL.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 766. Add `de_IT` with its given names by sex, last names and titles, and `de_IT.person`.

Touches:

- `data/de_IT/.fejkdata.json`
- `data/de_IT/fs.go`
- `data/de_IT/first-name.json`
- `data/de_IT/last-name.json`
- `data/de_IT/person.json`
- `data/de_IT/sex.json`
- `data/de_IT/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-it.py`
- `docs/locales/de_IT.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 769. Add `se_NO` with its given names by sex, last names and titles, and `se_NO.person`.

Touches:

- `data/se_NO/.fejkdata.json`
- `data/se_NO/fs.go`
- `data/se_NO/first-name.json`
- `data/se_NO/last-name.json`
- `data/se_NO/person.json`
- `data/se_NO/sex.json`
- `data/se_NO/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-no.py`
- `docs/locales/se_NO.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 772. Add `se_SE` with its given names by sex, last names and titles, and `se_SE.person`.

Touches:

- `data/se_SE/.fejkdata.json`
- `data/se_SE/fs.go`
- `data/se_SE/first-name.json`
- `data/se_SE/last-name.json`
- `data/se_SE/person.json`
- `data/se_SE/sex.json`
- `data/se_SE/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-se.py`
- `docs/locales/se_SE.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 775. Add `se_FI` with its given names by sex, last names and titles, and `se_FI.person`.

Touches:

- `data/se_FI/.fejkdata.json`
- `data/se_FI/fs.go`
- `data/se_FI/first-name.json`
- `data/se_FI/last-name.json`
- `data/se_FI/person.json`
- `data/se_FI/sex.json`
- `data/se_FI/title.json`
- `data/modules.go`: `shipped` (small)
- `data-import/names-fi.py`
- `docs/locales/se_FI.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 255. Give `misc.creditcard` a row per network, with its IIN, length, CVV and expiry, and its Luhn check digit.

A table and its template, from each network's rules, which are facts.

### 117. List the fields of what a path has reached when its next segment names one that is not there: `{/word as a}{a.zz}` reports `no field "zz"; word has w`.

Today the refusal names only the missing field, so a data author fixing a typo opens the category to find the spelling. Item 92 covers the hyphenated `calc` operand only.

### 596. Publish an article on why Nordic test data needs national ids and addresses that match, and post fejkdata where Go and testing developers ask for tools.

The maintainer does this item, not a chunk: each step speaks for the project in public. The loop skips it.

- The article: the checks behind the Swedish personnummer, the Norwegian fødselsnummer and the Finnish henkilötunnus, the test series their issuers keep, and why a postal code must match its town.
- Posts: Go and testing communities and newsletters, and lists of database-seeding and fake-data tools.

Awesome Go is done from our side: the pull request there is approved and waits to be merged. Item 548's monthly table shows whether each step moved what LLMs answer.

### 168. Test in the merge gate the shared steps of `data-import/`, starting with `geo.fence`, the småort steps of `geo-se.py`, and the name-shape rules of `company-no.py` and `company_names.py`.

Against "Most, if not all, code should have automated tests" in `technical-principles.md`: no Python under `data-import/` has a test, and the gate, `docker build .`, runs Go alone. Today `geo.fence` is checked only by regenerating both countries' TSVs from the full downloads and diffing them. Each locale's places item adds a geo script for its country, each calling `fence`.

The tests also cover the rules of `company-no.py`: `shape_of` reads an unlisted word in an ENK name as the owner's last name, `roots` takes a word carried in at least two forms, and `register`, `without_wording`, `kind`, `count_shapes` and `endings` hold the rest. They cover `word_usage` and `trade_words` in `company_names.py`, which `company-se.py` and `company-no.py` share; its `Vocabulary.acronym_max` makes a word in capitals an acronym only up to that many letters or where it has no vowel.

They cover `scb_smaorter`, `inside` and `population_of` in `geo-se.py` too, where no gate test kills a mutant today, such as a swapped latitude and longitude or a dropped kommun filter.

### 457. Rename each script under `data-import/` to a name `import` can spell, so a test imports it like any module and the mutation tests can run on the folder.

A script under `data-import/` is named with a hyphen, as `geo-se.py`, and a module with an underscore, as `company_names.py`. A test reaches a script only through `geo_test.script`, which loads it by file path. `mutate-changes` (mutmut 3) cannot map such a file to its mutants: on the chunk that shipped mypy it stopped with "tests recorded trampoline hits but none match any mutant key", so it tested no mutant in any Python folder. The comprehension panel names the same split as a place: "hyphen against underscore tells script from module, stated nowhere", which `geo.py`'s docstring now states. Rename the scripts, update each command the README lists and the Dockerfile's stages, drop `geo_test.script`, and check that `mutate-changes` then runs over `data-import/` and `release-tooling/`. While renaming, move the six shared modules, `cldr.py`, `company_names.py`, `geo.py`, `source.py`, `tsv.py` and `xlsx.py`, with their tests, into one folder under `data-import/` named for what it holds, and leave the scripts at the top: the 0.6.0 release review found that a reader must open each of the 44 files to tell a module from a script. Related: item 168 adds the tests the mutants need.

### 257. Add `misc.ean`, `upc`, `gtin`, `isbn`, `issn`, `imei`, `asin` and `sku`, with their check digits, under GS1's demo prefix 952 where one applies.

Templates; the check-digit rules are facts.

### 684. Add `mt_MT.phone`, drawn from Malta's numbering plan.

Touches:

- `data/mt_MT/.fejkdata.json`
- `data/mt_MT/phone.json`
- `data/mt_MT/phone-mobile.json`
- `data/mt_MT/phone-fixed.json`
- `docs/locales/mt_MT.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 690. Add `nl_NL.phone`, drawn from the Netherlands's numbering plan.

Touches:

- `data/nl_NL/.fejkdata.json`
- `data/nl_NL/phone.json`
- `data/nl_NL/phone-mobile.json`
- `data/nl_NL/phone-fixed.json`
- `docs/locales/nl_NL.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 696. Add `pl_PL.phone`, drawn from Poland's numbering plan.

Touches:

- `data/pl_PL/.fejkdata.json`
- `data/pl_PL/phone.json`
- `data/pl_PL/phone-mobile.json`
- `data/pl_PL/phone-fixed.json`
- `docs/locales/pl_PL.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 702. Add `pt_PT.phone`, drawn from Portugal's numbering plan.

Touches:

- `data/pt_PT/.fejkdata.json`
- `data/pt_PT/phone.json`
- `data/pt_PT/phone-mobile.json`
- `data/pt_PT/phone-fixed.json`
- `docs/locales/pt_PT.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 708. Add `ro_RO.phone`, drawn from Romania's numbering plan.

Touches:

- `data/ro_RO/.fejkdata.json`
- `data/ro_RO/phone.json`
- `data/ro_RO/phone-mobile.json`
- `data/ro_RO/phone-fixed.json`
- `docs/locales/ro_RO.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 714. Add `sk_SK.phone`, drawn from Slovakia's numbering plan.

Touches:

- `data/sk_SK/.fejkdata.json`
- `data/sk_SK/phone.json`
- `data/sk_SK/phone-mobile.json`
- `data/sk_SK/phone-fixed.json`
- `docs/locales/sk_SK.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 720. Add `sl_SI.phone`, drawn from Slovenia's numbering plan.

Touches:

- `data/sl_SI/.fejkdata.json`
- `data/sl_SI/phone.json`
- `data/sl_SI/phone-mobile.json`
- `data/sl_SI/phone-fixed.json`
- `docs/locales/sl_SI.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 726. Add `es_ES.phone`, drawn from Spain's numbering plan.

Touches:

- `data/es_ES/.fejkdata.json`
- `data/es_ES/phone.json`
- `data/es_ES/phone-mobile.json`
- `data/es_ES/phone-fixed.json`
- `docs/locales/es_ES.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 784. Add `fo_FO.phone`, drawn from the Faroe Islands's numbering plan.

Touches:

- `data/fo_FO/.fejkdata.json`
- `data/fo_FO/phone.json`
- `data/fo_FO/phone-mobile.json`
- `data/fo_FO/phone-fixed.json`
- `docs/locales/fo_FO.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 389. Add `misc.rrule`, recurrence rules a test checks against RFC 5545's grammar.

From a real-world use case, a scheduler's fixtures, whose author called it niche, and it would have replaced most of one fixture's template. No register publishes how often each rule is used, so it draws evenly, as the decision "A table whose register publishes no frequency draws evenly" states, rather than the weighted mix the author asked for.

### 530. Draw `en_US.ssn` from the series the SSA never issues, area `000`, `666` or `900` to `999`, and say in the README which checker refuses it.

Found while shipping the project principle for ids with no test series (PR #469): `data/en_US/ssn.json` draws areas 001 to 665 and 667 to 899, so every number it prints may be a living person's. `docs/locales/en_US.md` says so, but it is the one national id left under neither national-id principle in `AGENTS.md`.

The SSA publishes that it assigns no area 000, 666 or 900 to 999, no group 00 and no serial 0000 (the randomization pages that page links). That is a series the issuer never issues, which the principle "A national id draws a series its issuer keeps for tests or never issues, where one is published" asks for, under goal 3.3. Many validators refuse such numbers, so the README says which one does; the draw may then fail a real check, a trade goal 3 weighs, so the first step is to check each of the SSA's published rules against the common checkers.

Recommendation: ship the never-issued series as the default path, and keep today's issued draw as a second path (as `fi_FI.henkilotunnus-issued` does for the Finnish id), so a user chooses. Area 900 to 999 overlaps `en_US.itin`, whose groups differ, so the two stay apart by group. Record the choice in the package doc of `data/en_US/fs.go`. Its draw changes what exists, so it follows the README's Versioning table.

### 406. Add a transform that writes a value escaped for a JSON string, so a text template spelling JSON stays valid whatever a drawn value holds.

A record's columns are flat, so a parent with an array of children renders as a text template whose format spells JSON, such as `{{"summary":"{s}"}}`. A drawn value holding `"`, `\` or a newline breaks that JSON, as a company name or a sentence may. The transform writes the value with JSON's string escapes, beside `lowercase`, `uppercase`, `ascii` and `slugify`. A writer panel picks its name.

### 570. Ship odd valid emails, and invalid ones under an `invalid` path.

Valid by RFC 5321 and RFC 6531: `+tag`, capitals, apostrophe, quoted local part, 64-character local part, 254 characters in all, an internationalised domain, an IP literal. Invalid: two `@`, a trailing dot, two dots in a row, a 65-character local part. Every domain is a reserved one, and an IP literal is from a documentation range.

### 260. Add `misc.element`, `misc.unit` and `misc.planet`.

Tables, from PubChem, BIPM and NASA, under public domain and CC BY 4.0 terms.

### 261. Add `misc.animal` by class, and `misc.plant`.

Tables, from Wikidata (CC0).

### 164. Let a table's format or a cell bind a name, which lives in that format or cell and keeps one pick through the draw.

The maintainer ruled so on 2026-10-09: a name is a lexical closure, as the decision "A name lives in the category binding it, or in the repeat or choice item binding it, and is drawn on its first read" now states. Today `table.go` refuses `{/sv_SE.person as p}{p.first} {p.last}` in a cell with `a table binds no name`. A cell reads no name its table's format binds. Revise that decision's title and the README's Names list with it.

### 262. Add `misc.bloodtype`, weighted by its global distribution.

A choice, from AABB's figures, which are facts. Item 242 adds a Swedish one.

### 50. Reword `prove`'s refusal of a typed column reading a row, `{/region}`.

Say the format is the table's own (`region's format "{name}"`), name the read to write, `{/region.<column>}` with its columns, and stop calling a one-column format, `{code}`, composed text.

### 52. Name the file a link error comes from beside its category path, `sub.x (/d/a/sub/x.json): …`.

With several `--data-path` layers the author has to work out which directory won, while a parse error on the same file names it.

### 92. Name the hyphenated field in a `calc`'s refusal, and say to rename it: today `{calc(postal-code * 2)}` reports `no field "postal"`.

A hyphen is always subtraction in a calc, and the shipped data has hyphenated fields (`postal-code` and `street-number` in `geo.SE.address`). The refusal names the first fragment, not the field the author meant.

### 228. Offer `{/path as p}` where a token starts with a name nothing binds and no loaded path starts with, in a record's format too: today `{p.first}` with `p` unbound suggests `{/p.first}`.

From the 2026-10-11 audience bench, a Go test author tagging `{p.first}` before binding `p`. The hint is built in `checkFieldRead` before the root is known, and only where the template has no fields; offering the binding there also told `{sv_SE.person.last}` to bind a name `sv_SE`. Decide between the reference and the binding once the root is loaded.

### 602. Render a second template from the npm package in under 10 ms, today about 100 ms, by keeping the loaded data between renders.

The npm package's `render` runs the CLI once per call, so each call builds a generator anew: `fejkdata.New` over every shipped module. Item 549 measured about 0.1 seconds a call in Node 26, Bun and Deno, whatever the template. A test suite that renders a few values in each of several hundred tests pays that each time. The Python package pays a process start per call in the same way.

Keep what a load builds between calls, and give each call its own seed and day, so a render still keeps no state a caller can see: the same seed and day must print the same bytes whatever was rendered before. `npm-package/render.test.js` holds that test, and its comparison with the Go binary must still pass.

Touches:

- `npm-package/wasm/main.go`
- `cli/cli.go`: `Execute` (small)
- `npm-package/render.test.js`
- `npm-package/README.md`: `## Size and speed` (small)

### 38. Compare `calcParser.binary`'s operator as a rune.

`byte(p.rs[p.pos])` reads U+012B `ī` as `+`, so `{calc(a ī b)}` compiles as `a + b`.

### 44. Have `misc.tld[se]` select the row keyed `.se`, or have its miss name `[.se]`.

`misc.tld` keys carry the leading dot, as the docstring of `data-import/tld.py` says, which leaves `misc.tld[se]` missing today.

### 45. Name the node a selector follows in `childNamed`'s refusal.

`sv_SE.person[1].first` answers `1 is not a table`.

### 49. Report a CRLF rows file holding only its header as having no rows.

`parseRows` answers "line 2 is empty".

### 110. Refuse an empty segment in a path `Fake` and `FakeRecord` take, as a reference does: `sv_SE.person.` reports `path has an empty segment`.

Today `Fake("sv_SE.person.")` reports `no field ""`, while `{/sv_SE.person.}` reports `path has an empty segment`. `grammar.CheckSegments` is the check a reference, a sibling path and a step up `..` run.

### 355. Run `docker build .` and the Packages dry run on a release commit.

The 0.2.0 commit changed only `CHANGELOG.md`, so the `changes` job skipped the `docker build` jobs and the dry run, and the release job tagged a commit neither had built.

Make the `changes` job count a change to `CHANGELOG.md`'s top heading from `Unreleased` to a version as a code and packaging change, so the release commit builds through `docker build .` and runs the dry run before it is tagged. Adding `CHANGELOG.md` to the `code` and `packaging` lists would do the same, but it would also run the full build on every changelog fix-up and the dry run on every data pull request, which slows every such pull request.

### 181. Fail a load where two sources define one category, unless the library's option or the CLI's flag says the later replaces the earlier, and then make every read reach the replacement.

Carries out the decision "The shipped data is Go packages a library imports by choice, and the CLI carries every one, from 0.1.0". Proposed spellings: `WithReplace()` and a boolean `--replace` covering every `-d`, so it goes anywhere on the line. Bench the option, the flag and the clash error with the data and hand fixture authors before merging; the error names the option or the flag. A clash is found from the categories each source's index names and the files each source without a manifest holds, without parsing them. Revises the decision "A `--data-path` override rebinds every reference to the category it replaces", ending its conflict with goal 8.3. The changelog names the flag, the option and the new refusal. The same `embed.FS` passed twice, as `svse.Modules()` beside `data.Modules()` passes `geose.FS`, loads once and is no clash. Until then, a `-d` file replacing `sv_SE/first-name.json` breaks `{/sv_SE.person}` with `token {n.name}: no variant of this 2-way choice carries "name"`, naming no replacement; the clash error ends that.

### 81. Refuse at load every `calc` operand not proven numeric and every divisor not proven nonzero, in a string column too.

The decision "A constant zero divisor is a load error; in a string column a divisor that is not constant prints `Inf`" lets `{calc(a/(b*c))}` with `b` fixed at `"0"` write `Inf` into every row. An operand that is sometimes not a number prints `NaN`. Both work against goals 5.1 and 3. `valueproof.go` already proves a typed column's divisor nonzero. Item 414 made calc read text as a number one way, through `proven.Literal`, which refuses `NaN` and `Inf`.

### 265. Add `misc.commit` messages, branch names and `sha`s.

Templates, from lists an LLM writes and `{hex(40)}`.

### 258. Add `misc.product` names, adjectives, materials and departments, and `misc.garmentsize`.

Tables or choices, from lists an LLM writes.

### 266. Add `misc.password`, `hash`, `jwt`, `slug`, `hostname`, `avatar` and `placeholderimage`.

Templates, by each one's shape. A JWT's parts take `{base64url(n)}`, which item 35 adds.

### 605. Run linked templates from the Python and npm packages, with a function that takes each template and its count.

Filed from item 393's product-owner review. The Python package's `render` always passes `--repeat` and a template on stdin, both of which `--emit` refuses, so a Python caller can't write linked templates; the npm package's `render` is shaped the same way. Add a function per package, such as `render_run({"customers": 100, "orders": 500}, format="sql", seed=1, today=...)`, that passes `--emit` and returns each template's output. Bench its spelling with the audience before it ships.

### 196. Name, in the error for a reference nothing loaded provides, the module the reader's manifest reads by default that would provide it, or say none does.

Carries out the decision "The shipped data is Go packages a library imports by choice, and the CLI carries every one, from 0.1.0", and ends the locale-address decision's conflict with goal 5.2. Carved out of item 182 on 2026-10-11, after six rounds of the comprehension panel ruled each attempt worse. Tried and ruled worse: a module list carried per category from each source's manifest (two routes, `walked` and `indexed`); the union of every manifest's list on the `Generator`, noted at four entry points; and the same noted inside `loadReached`, its list threaded through `loadInline` and `structCompile`. Each named every module read, even loaded ones, until the list held namespaces and the note named only those nothing in the tree provides, which the product-owner and goals reviewers accepted. A shipped locale's `Modules()` already carries its places, so this serves a bare `FS` beside a stand-in, a `--data-path` folder and anyone else's module; the error names the module and points to `Modules()`, as the 2026-10-11 bench asked. Bench the manifest key and the note's wording with the data author, since entries changed from import paths to namespaces after the 2026-10-11 bench.

### 263. Add `misc.color` names with their hex, rgb, hsl and cmyk forms.

A table and its templates, from CSS Color 4 (W3C) and the XKCD colour survey (CC0).

### 685. Add `mt_MT.company`, `mt_MT.email` and `mt_MT.date`.

Touches:

- `data/mt_MT/.fejkdata.json`
- `data/mt_MT/company.json`
- `data/mt_MT/company-word.json`
- `data/mt_MT/date.json`
- `data/mt_MT/email.json`
- `data-import/company-mt.py`
- `docs/locales/mt_MT.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 691. Add `nl_NL.company`, `nl_NL.email` and `nl_NL.date`.

Touches:

- `data/nl_NL/.fejkdata.json`
- `data/nl_NL/company.json`
- `data/nl_NL/company-word.json`
- `data/nl_NL/date.json`
- `data/nl_NL/email.json`
- `data-import/company-nl.py`
- `docs/locales/nl_NL.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 697. Add `pl_PL.company`, `pl_PL.email` and `pl_PL.date`.

Touches:

- `data/pl_PL/.fejkdata.json`
- `data/pl_PL/company.json`
- `data/pl_PL/company-word.json`
- `data/pl_PL/date.json`
- `data/pl_PL/email.json`
- `data-import/company-pl.py`
- `docs/locales/pl_PL.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 703. Add `pt_PT.company`, `pt_PT.email` and `pt_PT.date`.

Touches:

- `data/pt_PT/.fejkdata.json`
- `data/pt_PT/company.json`
- `data/pt_PT/company-word.json`
- `data/pt_PT/date.json`
- `data/pt_PT/email.json`
- `data-import/company-pt.py`
- `docs/locales/pt_PT.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 709. Add `ro_RO.company`, `ro_RO.email` and `ro_RO.date`.

Touches:

- `data/ro_RO/.fejkdata.json`
- `data/ro_RO/company.json`
- `data/ro_RO/company-word.json`
- `data/ro_RO/date.json`
- `data/ro_RO/email.json`
- `data-import/company-ro.py`
- `docs/locales/ro_RO.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 715. Add `sk_SK.company`, `sk_SK.email` and `sk_SK.date`.

Touches:

- `data/sk_SK/.fejkdata.json`
- `data/sk_SK/company.json`
- `data/sk_SK/company-word.json`
- `data/sk_SK/date.json`
- `data/sk_SK/email.json`
- `data-import/company-sk.py`
- `docs/locales/sk_SK.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 721. Add `sl_SI.company`, `sl_SI.email` and `sl_SI.date`.

Touches:

- `data/sl_SI/.fejkdata.json`
- `data/sl_SI/company.json`
- `data/sl_SI/company-word.json`
- `data/sl_SI/date.json`
- `data/sl_SI/email.json`
- `data-import/company-si.py`
- `docs/locales/sl_SI.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 727. Add `es_ES.company`, `es_ES.email` and `es_ES.date`.

Touches:

- `data/es_ES/.fejkdata.json`
- `data/es_ES/company.json`
- `data/es_ES/company-word.json`
- `data/es_ES/date.json`
- `data/es_ES/email.json`
- `data-import/company-es.py`
- `docs/locales/es_ES.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 731. Add `fr_BE.company`, `fr_BE.email` and `fr_BE.date`.

Touches:

- `data/fr_BE/.fejkdata.json`
- `data/fr_BE/company.json`
- `data/fr_BE/company-word.json`
- `data/fr_BE/date.json`
- `data/fr_BE/email.json`
- `data-import/company-be.py`
- `docs/locales/fr_BE.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 732. Add `fr_BE.address`, printing `geo/BE`'s places and streets by their French names where the source gives one.

Touches:

- `data/fr_BE/address.json`
- `data/fr_BE/.fejkdata.json`
- `data-import/geo-be.py`
- `docs/locales/fr_BE.md`

### 734. Add `de_BE.company`, `de_BE.email` and `de_BE.date`.

Touches:

- `data/de_BE/.fejkdata.json`
- `data/de_BE/company.json`
- `data/de_BE/company-word.json`
- `data/de_BE/date.json`
- `data/de_BE/email.json`
- `data-import/company-be.py`
- `docs/locales/de_BE.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 735. Add `de_BE.address`, printing `geo/BE`'s places and streets by their German names where the source gives one.

Touches:

- `data/de_BE/address.json`
- `data/de_BE/.fejkdata.json`
- `data-import/geo-be.py`
- `docs/locales/de_BE.md`

### 737. Add `lb_LU.company`, `lb_LU.email` and `lb_LU.date`.

Touches:

- `data/lb_LU/.fejkdata.json`
- `data/lb_LU/company.json`
- `data/lb_LU/company-word.json`
- `data/lb_LU/date.json`
- `data/lb_LU/email.json`
- `data-import/company-lu.py`
- `docs/locales/lb_LU.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 738. Add `lb_LU.address`, printing `geo/LU`'s places and streets by their Luxembourgish names where the source gives one.

Touches:

- `data/lb_LU/address.json`
- `data/lb_LU/.fejkdata.json`
- `data-import/geo-lu.py`
- `docs/locales/lb_LU.md`

### 740. Add `de_LU.company`, `de_LU.email` and `de_LU.date`.

Touches:

- `data/de_LU/.fejkdata.json`
- `data/de_LU/company.json`
- `data/de_LU/company-word.json`
- `data/de_LU/date.json`
- `data/de_LU/email.json`
- `data-import/company-lu.py`
- `docs/locales/de_LU.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 741. Add `de_LU.address`, printing `geo/LU`'s places and streets by their German names where the source gives one.

Touches:

- `data/de_LU/address.json`
- `data/de_LU/.fejkdata.json`
- `data-import/geo-lu.py`
- `docs/locales/de_LU.md`

### 743. Add `sv_FI.company`, `sv_FI.email` and `sv_FI.date`.

Touches:

- `data/sv_FI/.fejkdata.json`
- `data/sv_FI/company.json`
- `data/sv_FI/company-word.json`
- `data/sv_FI/date.json`
- `data/sv_FI/email.json`
- `data-import/company-fi.py`
- `docs/locales/sv_FI.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 744. Add `sv_FI.address`, printing `geo.FI`'s places and streets by their Swedish names where the source gives one.

Touches:

- `data/sv_FI/address.json`
- `data/sv_FI/.fejkdata.json`
- `data-import/geo-fi.py`
- `docs/locales/sv_FI.md`

### 746. Add `ga_IE.company`, `ga_IE.email` and `ga_IE.date`.

Touches:

- `data/ga_IE/.fejkdata.json`
- `data/ga_IE/company.json`
- `data/ga_IE/company-word.json`
- `data/ga_IE/date.json`
- `data/ga_IE/email.json`
- `data-import/company-ie.py`
- `docs/locales/ga_IE.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 747. Add `ga_IE.address`, printing `geo/IE`'s places and streets by their Irish names where the source gives one.

Touches:

- `data/ga_IE/address.json`
- `data/ga_IE/.fejkdata.json`
- `data-import/geo-ie.py`
- `docs/locales/ga_IE.md`

### 749. Add `en_MT.company`, `en_MT.email` and `en_MT.date`.

Touches:

- `data/en_MT/.fejkdata.json`
- `data/en_MT/company.json`
- `data/en_MT/company-word.json`
- `data/en_MT/date.json`
- `data/en_MT/email.json`
- `data-import/company-mt.py`
- `docs/locales/en_MT.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 686. Add `geo/MT` with Malta's places and postal codes, and `mt_MT.address` printing them.

Read them from the register the streets item uses, where it holds them; else find an open source first.

Touches:

- `data/geo/MT/.fejkdata.json`
- `data/geo/MT/fs.go`
- `data/geo/MT/address.json`
- `data/geo/MT/locality.json`
- `data/geo/MT/municipality.json`
- `data/geo/MT/postal-code.json`
- `data/geo/MT/region.json`
- `data/mt_MT/address.json`
- `data/mt_MT/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-mt.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/mt_MT.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 750. Add `en_MT.address`, printing `geo/MT`'s places and streets by their English names where the source gives one.

Touches:

- `data/en_MT/address.json`
- `data/en_MT/.fejkdata.json`
- `data-import/geo-mt.py`
- `docs/locales/en_MT.md`

### 752. Add `tr_CY.company`, `tr_CY.email` and `tr_CY.date`.

Touches:

- `data/tr_CY/.fejkdata.json`
- `data/tr_CY/company.json`
- `data/tr_CY/company-word.json`
- `data/tr_CY/date.json`
- `data/tr_CY/email.json`
- `data-import/company-cy.py`
- `docs/locales/tr_CY.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 753. Add `tr_CY.address`, printing `geo/CY`'s places and streets by their Turkish names where the source gives one.

Touches:

- `data/tr_CY/address.json`
- `data/tr_CY/.fejkdata.json`
- `data-import/geo-cy.py`
- `docs/locales/tr_CY.md`

### 755. Add `ca_ES.company`, `ca_ES.email` and `ca_ES.date`.

Touches:

- `data/ca_ES/.fejkdata.json`
- `data/ca_ES/company.json`
- `data/ca_ES/company-word.json`
- `data/ca_ES/date.json`
- `data/ca_ES/email.json`
- `data-import/company-es.py`
- `docs/locales/ca_ES.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 728. Add `geo/ES` with Spain's places and postal codes, and `es_ES.address` printing them.

Read them from the register the streets item uses, where it holds them; else find an open source first.

Touches:

- `data/geo/ES/.fejkdata.json`
- `data/geo/ES/fs.go`
- `data/geo/ES/address.json`
- `data/geo/ES/locality.json`
- `data/geo/ES/municipality.json`
- `data/geo/ES/postal-code.json`
- `data/geo/ES/region.json`
- `data/es_ES/address.json`
- `data/es_ES/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-es.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/es_ES.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 756. Add `ca_ES.address`, printing `geo/ES`'s places and streets by their Catalan names where the source gives one.

Touches:

- `data/ca_ES/address.json`
- `data/ca_ES/.fejkdata.json`
- `data-import/geo-es.py`
- `docs/locales/ca_ES.md`

### 758. Add `eu_ES.company`, `eu_ES.email` and `eu_ES.date`.

Touches:

- `data/eu_ES/.fejkdata.json`
- `data/eu_ES/company.json`
- `data/eu_ES/company-word.json`
- `data/eu_ES/date.json`
- `data/eu_ES/email.json`
- `data-import/company-es.py`
- `docs/locales/eu_ES.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 759. Add `eu_ES.address`, printing `geo/ES`'s places and streets by their Basque names where the source gives one.

Touches:

- `data/eu_ES/address.json`
- `data/eu_ES/.fejkdata.json`
- `data-import/geo-es.py`
- `docs/locales/eu_ES.md`

### 761. Add `gl_ES.company`, `gl_ES.email` and `gl_ES.date`.

Touches:

- `data/gl_ES/.fejkdata.json`
- `data/gl_ES/company.json`
- `data/gl_ES/company-word.json`
- `data/gl_ES/date.json`
- `data/gl_ES/email.json`
- `data-import/company-es.py`
- `docs/locales/gl_ES.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 762. Add `gl_ES.address`, printing `geo/ES`'s places and streets by their Galician names where the source gives one.

Touches:

- `data/gl_ES/address.json`
- `data/gl_ES/.fejkdata.json`
- `data-import/geo-es.py`
- `docs/locales/gl_ES.md`

### 764. Add `fy_NL.company`, `fy_NL.email` and `fy_NL.date`.

Touches:

- `data/fy_NL/.fejkdata.json`
- `data/fy_NL/company.json`
- `data/fy_NL/company-word.json`
- `data/fy_NL/date.json`
- `data/fy_NL/email.json`
- `data-import/company-nl.py`
- `docs/locales/fy_NL.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 692. Add `geo/NL` with the Netherlands's places and postal codes, and `nl_NL.address` printing them.

Read them from the register the streets item uses, where it holds them; else find an open source first.

Touches:

- `data/geo/NL/.fejkdata.json`
- `data/geo/NL/fs.go`
- `data/geo/NL/address.json`
- `data/geo/NL/locality.json`
- `data/geo/NL/municipality.json`
- `data/geo/NL/postal-code.json`
- `data/geo/NL/region.json`
- `data/nl_NL/address.json`
- `data/nl_NL/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-nl.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/nl_NL.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 765. Add `fy_NL.address`, printing `geo/NL`'s places and streets by their West Frisian names where the source gives one.

Touches:

- `data/fy_NL/address.json`
- `data/fy_NL/.fejkdata.json`
- `data-import/geo-nl.py`
- `docs/locales/fy_NL.md`

### 767. Add `de_IT.company`, `de_IT.email` and `de_IT.date`.

Touches:

- `data/de_IT/.fejkdata.json`
- `data/de_IT/company.json`
- `data/de_IT/company-word.json`
- `data/de_IT/date.json`
- `data/de_IT/email.json`
- `data-import/company-it.py`
- `docs/locales/de_IT.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 768. Add `de_IT.address`, printing `geo/IT`'s places and streets by their German names where the source gives one.

Touches:

- `data/de_IT/address.json`
- `data/de_IT/.fejkdata.json`
- `data-import/geo-it.py`
- `docs/locales/de_IT.md`

### 770. Add `se_NO.company`, `se_NO.email` and `se_NO.date`.

Touches:

- `data/se_NO/.fejkdata.json`
- `data/se_NO/company.json`
- `data/se_NO/company-word.json`
- `data/se_NO/date.json`
- `data/se_NO/email.json`
- `data-import/company-no.py`
- `docs/locales/se_NO.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 771. Add `se_NO.address`, printing `geo.NO`'s places and streets by their Northern Sami names where the source gives one.

Touches:

- `data/se_NO/address.json`
- `data/se_NO/.fejkdata.json`
- `data-import/geo-no.py`
- `docs/locales/se_NO.md`

### 773. Add `se_SE.company`, `se_SE.email` and `se_SE.date`.

Touches:

- `data/se_SE/.fejkdata.json`
- `data/se_SE/company.json`
- `data/se_SE/company-word.json`
- `data/se_SE/date.json`
- `data/se_SE/email.json`
- `data-import/company-se.py`
- `docs/locales/se_SE.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 774. Add `se_SE.address`, printing `geo.SE`'s places and streets by their Northern Sami names where the source gives one.

Touches:

- `data/se_SE/address.json`
- `data/se_SE/.fejkdata.json`
- `data-import/geo-se.py`
- `docs/locales/se_SE.md`

### 776. Add `se_FI.company`, `se_FI.email` and `se_FI.date`.

Touches:

- `data/se_FI/.fejkdata.json`
- `data/se_FI/company.json`
- `data/se_FI/company-word.json`
- `data/se_FI/date.json`
- `data/se_FI/email.json`
- `data-import/company-fi.py`
- `docs/locales/se_FI.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 777. Add `se_FI.address`, printing `geo.FI`'s places and streets by their Northern Sami names where the source gives one.

Touches:

- `data/se_FI/address.json`
- `data/se_FI/.fejkdata.json`
- `data-import/geo-fi.py`
- `docs/locales/se_FI.md`

### 779. Add `sv_AX.company`, `sv_AX.email` and `sv_AX.date`.

Touches:

- `data/sv_AX/.fejkdata.json`
- `data/sv_AX/company.json`
- `data/sv_AX/company-word.json`
- `data/sv_AX/date.json`
- `data/sv_AX/email.json`
- `data-import/company-ax.py`
- `docs/locales/sv_AX.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 785. Add `fo_FO.company`, `fo_FO.email` and `fo_FO.date`.

Touches:

- `data/fo_FO/.fejkdata.json`
- `data/fo_FO/company.json`
- `data/fo_FO/company-word.json`
- `data/fo_FO/date.json`
- `data/fo_FO/email.json`
- `data-import/company-fo.py`
- `docs/locales/fo_FO.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 405. Let `repeat` take a range, such as 5 to 15, drawing the count on each render.

An epic holds 5 to 15 stories, an order 1 to 8 lines. Today `repeat` is one integer, so a varied count takes a weighted choice of templates that differ only in their `repeat`. The repeat cap counts a range's upper bound. A writer panel picks the spelling, such as `"repeat": [5, 15]`; the README's Repeat section and the decision "The repeat cap bounds renders, not bytes" name it. Pairs with item 404, for a parent with a varying number of children.

### 13. Place xlsx cells by their `r` reference in `data-import/xlsx.py`.

A sheet omitting an empty cell shifts every later column left.

### 165. Let a table carry `name` with neither `key` nor `parent`, and list the rows a name matches by their line where it matches several.

The maintainer ruled so on 2026-10-09. Today `bindOptions` in `internal/rows` refuses such a table, since `ambiguous`, which reports a name matching several rows, lists those rows by key. Afterwards `ambiguous` lists them by line, the header being line 1, and ends with "make the names unique, or add a key column".

### 166. Let a key or name cell hold a bracket, a brace, a double quote or a pipe, so the table loads, its row draws at random, and only a selector cannot reach it.

The maintainer ruled so on 2026-10-09. Today `checkSelectorCells` in `internal/rows` refuses the whole table. Afterwards a path naming such a key fails with an error naming the character a selector cannot spell, and the README says a row whose name holds such a character is still selected by its key.

### 39. Stop the `fence.FieldKinds` suggestion naming a field's own kind or a narrower one.

An `int64` or `float64` field unproven in range is told to become itself, and a `uint64` one to become `int64`.

### 42. Refuse a struct tag's `datatype` other than its Go type's before proving its values, as the README's Library section promises.

`datatype: boolean` over `{int(1,2)}` on an `int` field answers `prints an integer, not a boolean`.

### 46. Report the same error every load for a table with two bad options.

`readTableOptions` in `table.go` returns on the first in Go's map order.

### 51. Spell a table one way across the errors that name it.

In `internal/rows`, `Pins.PinRow` names `t.path` and `Pins.MustRow` panics with `t.segment`, so one table is `territory` and `misc.territory`, and the short spelling names no file where two folders hold that name.

### 115. Spell a rows file's line one way in every error, naming the file.

Today a cell reads `g.t.b, line 3` (`containedNode.labelIn`), a cell check `t.tsv: line 3, b` (`compileCells`) and a link `t.tsv line 3` (`rows.Table.Link`). A reference cycle found from a table's format through a cell names no line at all: `reference cycle: g.t -> format -> b -> b -> /h -> …`, where the column-to-cell step in `renderEdges` repeats the column name.

### 259. Add `misc.airport` with its IATA and ICAO codes, territory and municipality, `misc.airline`, `misc.aircraft`, and `misc.flight`, `seat` and `pnr`.

Tables and templates, from OurAirports (public domain) and Wikidata (CC0).

### 610. Set `@larvit/fejkdata`'s publishing access to "Require two-factor authentication and disallow tokens", and check its live page, once 0.9.0 is published.

Only an owner of the npm organization `larvit` can set the access. Do it after the `npm` job has published 0.9.0, since npmjs.com takes the setting on a package that exists and the job publishes through the trusted publisher, not a token. Then open the package's page and check the README, the provenance badge and the files.

The trusted publisher (repository `larvit/fejkdata`, workflow `test.yml`, environment `npm`, `npm publish` allowed) lapses unless it publishes within two days of being set, and it was set on 2026-11-27. If it has lapsed when 0.9.0 is ready, set it again at most two days before the cut. npm 11.15.0 or later sets it with `npm trust github @larvit/fejkdata --file test.yml --repo larvit/fejkdata --env npm --allow-publish`. The agent that finds the release ready reminds the maintainer.

### 571. Ship odd dates, prices and numbers at their boundaries.

Dates: leap day, years 1 and 9999, ISO week 53, epoch 0 and -1, 2038, a leap second as text. Prices: 0, negative, huge, 3 and 4 decimals, accounting `(12.00)`, `1'234`, and `1 234` with a no-break space. Numbers: int32 and int64 limits, 2^53+1, `-0`, `1e400`, `NaN` as text, `007`, `1E5`.

### 267. Add `misc.book` titles and authors, `misc.genre`, `misc.instrument`, and `misc.dish` and `misc.ingredient`.

Tables, from Project Gutenberg's catalog, MusicBrainz and USDA, each CC0.

### 264. Add `misc.programminglanguage`, `misc.os`, `misc.database`'s columns, types and engines, and `misc.fileext`.

Tables or choices, from GitHub Linguist (MIT) and curated lists. Item 32 adds `misc.browser`.

### 268. Add `misc.lorem`, `hacker`, `hipster`, `catchphrase`, `buzzword` and `quote`.

Tables or choices, from lorem ipsum and lists an LLM writes.

### 387. Let a template draw a number from a bounded normal distribution, so durations and start times cluster without weighted ranges.

From a real-world use case, a scheduler's fixtures: durations cluster around 2 hours and starts around 08:00. A weighted choice of `{int()}` ranges fills a typed column today, coarsely. Bounds are required, so a typed column's proof and `calc`'s still hold. A writer panel picks the spelling, between a third argument to `{int()}` and a function of its own, and what a draw outside the bounds does.

### 109. Indent every script under `data-import/` with hard tabs, as `AGENTS.md` requires and `release-tooling/` does.

Technical principle: indent with hard tabs. All 19 scripts indent with four spaces, so an edit there either keeps the wrong style or rewrites the whole file.

### 91. Accept a path through a name as a `calc` operand, so `{/misc.coordinate as c}{c}: {calc(c.lat * 60)}` computes from the coordinate `{c}` prints.

A calc operand parses as a bare identifier, so `{calc(c.lat * 60)}` fails with `unexpected ".lat * 60"`, and a second binding of `/misc.coordinate.lat` would draw another coordinate. Resolve the path through `compileRead`'s leaves, as `operandNodes` does for a bare name. A data author who bound a row, `{.product as p}`, then bound its column, `{p.price as pr}`, got `no field "p"; a binding names a field, or a reference…` though `p` is a bound name.

### 23. Give every other shipped category that could reach something real a path that never does.

`phone` draws live PTS, NANP and Nkom ranges — PTS's five fiction series are the Swedish inert set, sourced in [research-sources-se.md](docs/research/research-sources-se.md), and the NANP and Norwegian ones still want a source — and `bankgiro`, `plusgiro` and `routing` draw live prefixes.

### 158. Drop a UTF-8 byte order mark that starts stdin, and say in the README how to stop PowerShell 5.1 sending `Göteborg` as `G?teborg`.

A file a Windows editor saves with a BOM prints an invisible U+FEFF first, and a JSON template with one is read as a format string. PowerShell 5.1 encodes what it pipes to a program by `$OutputEncoding`, ASCII by default. Measured on a GitHub `windows-latest` runner (PowerShell 5.1.26100) while writing the README's PowerShell section: `$OutputEncoding` read US-ASCII, yet a pipe to a program still began with the bytes `EF BB BF`, so a JSON template exited 2 (`'{' inside a token in "\ufeff{…`) and a lone reference under `--format` exited 2 (`an inline record has no fields`). PowerShell 7.6.7 sent no BOM.

### 194. Let a data author write and check their own `.fejkdata.json` index with the library or the CLI, and fail a load whose index leaves out a category file.

Goal 5.3 has an author prove their module, and goal 8.1 has fejkdata's data load as anyone's; today only fejkdata's own test, `TestShippedManifestsAreCurrent` over `indexEntry`, writes and checks an index. A category file the index leaves out never loads, silently.

### 573. Map each falsehood about names, addresses, emails, dates and text to the path that tests it in `docs/edge-cases.md`, and show in the README how to mix odd values in.

The recipe works today: `"last": ["{/sv_SE.last-name}", {"format": "O'Brien", "weight": 0.05}]`. The page is the one agents and searchers land on, so it names each assumption in words. Each later item that ships an odd value adds its row.

### 698. Add `geo/PL` with Poland's places and postal codes, and `pl_PL.address` printing them.

Read them from the register the streets item uses, where it holds them; else find an open source first.

Touches:

- `data/geo/PL/.fejkdata.json`
- `data/geo/PL/fs.go`
- `data/geo/PL/address.json`
- `data/geo/PL/locality.json`
- `data/geo/PL/municipality.json`
- `data/geo/PL/postal-code.json`
- `data/geo/PL/region.json`
- `data/pl_PL/address.json`
- `data/pl_PL/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-pl.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/pl_PL.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 704. Add `geo/PT` with Portugal's places and postal codes, and `pt_PT.address` printing them.

Read them from the register the streets item uses, where it holds them; else find an open source first.

Touches:

- `data/geo/PT/.fejkdata.json`
- `data/geo/PT/fs.go`
- `data/geo/PT/address.json`
- `data/geo/PT/locality.json`
- `data/geo/PT/municipality.json`
- `data/geo/PT/postal-code.json`
- `data/geo/PT/region.json`
- `data/pt_PT/address.json`
- `data/pt_PT/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-pt.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/pt_PT.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 710. Add `geo/RO` with Romania's places and postal codes, and `ro_RO.address` printing them.

Read them from the register the streets item uses, where it holds them; else find an open source first.

Touches:

- `data/geo/RO/.fejkdata.json`
- `data/geo/RO/fs.go`
- `data/geo/RO/address.json`
- `data/geo/RO/locality.json`
- `data/geo/RO/municipality.json`
- `data/geo/RO/postal-code.json`
- `data/geo/RO/region.json`
- `data/ro_RO/address.json`
- `data/ro_RO/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-ro.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/ro_RO.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 716. Add `geo/SK` with Slovakia's places and postal codes, and `sk_SK.address` printing them.

Read them from the register the streets item uses, where it holds them; else find an open source first.

Touches:

- `data/geo/SK/.fejkdata.json`
- `data/geo/SK/fs.go`
- `data/geo/SK/address.json`
- `data/geo/SK/locality.json`
- `data/geo/SK/municipality.json`
- `data/geo/SK/postal-code.json`
- `data/geo/SK/region.json`
- `data/sk_SK/address.json`
- `data/sk_SK/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-sk.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/sk_SK.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 722. Add `geo/SI` with Slovenia's places and postal codes, and `sl_SI.address` printing them.

Read them from the register the streets item uses, where it holds them; else find an open source first.

Touches:

- `data/geo/SI/.fejkdata.json`
- `data/geo/SI/fs.go`
- `data/geo/SI/address.json`
- `data/geo/SI/locality.json`
- `data/geo/SI/municipality.json`
- `data/geo/SI/postal-code.json`
- `data/geo/SI/region.json`
- `data/sl_SI/address.json`
- `data/sl_SI/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-si.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/sl_SI.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 781. Add `geo/AX` with Åland's places, postal codes and streets, and `sv_AX.address` printing them.

Posti's basic address file, which geo.FI reads, holds no street on Åland; find an open source that does.

Touches:

- `data/geo/AX/.fejkdata.json`
- `data/geo/AX/fs.go`
- `data/geo/AX/address.json`
- `data/geo/AX/locality.json`
- `data/geo/AX/municipality.json`
- `data/geo/AX/postal-code.json`
- `data/geo/AX/region.json`
- `data/sv_AX/address.json`
- `data/sv_AX/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-ax.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/sv_AX.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 786. Add `geo/FO` with the Faroe Islands's places and postal codes, and `fo_FO.address` printing them.

Read them from the register the streets item uses, where it holds them; else find an open source first.

Touches:

- `data/geo/FO/.fejkdata.json`
- `data/geo/FO/fs.go`
- `data/geo/FO/address.json`
- `data/geo/FO/locality.json`
- `data/geo/FO/municipality.json`
- `data/geo/FO/postal-code.json`
- `data/geo/FO/region.json`
- `data/fo_FO/address.json`
- `data/fo_FO/.fejkdata.json`
- `data/modules.go`: `shipped` (small)
- `data-import/geo-fo.py`
- `data-import/geo.py`
- `docs/locales/geo.md`
- `docs/locales/fo_FO.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)
- `data-listing/kinds-and-sources.tsv`: `new rows` (small)
- `README.md`: `counts and lists` (small)

### 269. Add `misc.direction`, `misc.continent` and `misc.ulid`.

Choices and a template.

### 361. Test `@larvit/fejkdata` in the gate on Node, Bun, Deno and a headless browser, and pin that its seeded renders match the Go library's byte for byte.

Goal 9.2 holds only while a test checks it: render a fixed set of seeded templates, records included, in Go and through the package on each runtime, and fail on any byte that differs. Each runtime runs in a container pinned to its full patch version, as a target of `docker build .` or a compose service the README's Development section lists.

Item 549 already does this on Node 26.13.1, Node 22.3.0, Bun and Deno, byte for byte against the Go build. What remains:

- A headless browser. The test loads the package as a page would, without a bundler.
- A bundler. A test builds a small app that imports the package with Vite or webpack, and checks that the WASM file is found and renders.
- Jest and Vitest. The package is an ES module only, so a test loads it from a Jest test and from a Vitest test, as a user's test suite would.

Item 549's review left the last two open.

### 687. Give `geo/MT`'s places their streets.

Find an open address register, or OpenStreetMap under ODbL, that holds every street with its postal code.

Touches:

- `data/geo/MT/street.json`
- `data/geo/MT/.fejkdata.json`
- `data-import/geo-mt.py`
- `docs/locales/geo.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 693. Give `geo/NL`'s places their streets.

Find an open address register, or OpenStreetMap under ODbL, that holds every street with its postal code.

Touches:

- `data/geo/NL/street.json`
- `data/geo/NL/.fejkdata.json`
- `data-import/geo-nl.py`
- `docs/locales/geo.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 699. Give `geo/PL`'s places their streets.

Find an open address register, or OpenStreetMap under ODbL, that holds every street with its postal code.

Touches:

- `data/geo/PL/street.json`
- `data/geo/PL/.fejkdata.json`
- `data-import/geo-pl.py`
- `docs/locales/geo.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 705. Give `geo/PT`'s places their streets.

Find an open address register, or OpenStreetMap under ODbL, that holds every street with its postal code.

Touches:

- `data/geo/PT/street.json`
- `data/geo/PT/.fejkdata.json`
- `data-import/geo-pt.py`
- `docs/locales/geo.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 711. Give `geo/RO`'s places their streets.

Find an open address register, or OpenStreetMap under ODbL, that holds every street with its postal code.

Touches:

- `data/geo/RO/street.json`
- `data/geo/RO/.fejkdata.json`
- `data-import/geo-ro.py`
- `docs/locales/geo.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 717. Give `geo/SK`'s places their streets.

Find an open address register, or OpenStreetMap under ODbL, that holds every street with its postal code.

Touches:

- `data/geo/SK/street.json`
- `data/geo/SK/.fejkdata.json`
- `data-import/geo-sk.py`
- `docs/locales/geo.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 723. Give `geo/SI`'s places their streets.

Find an open address register, or OpenStreetMap under ODbL, that holds every street with its postal code.

Touches:

- `data/geo/SI/street.json`
- `data/geo/SI/.fejkdata.json`
- `data-import/geo-si.py`
- `docs/locales/geo.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 729. Give `geo/ES`'s places their streets.

Find an open address register, or OpenStreetMap under ODbL, that holds every street with its postal code.

Touches:

- `data/geo/ES/street.json`
- `data/geo/ES/.fejkdata.json`
- `data-import/geo-es.py`
- `docs/locales/geo.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 787. Give `geo/FO`'s places their streets.

Find an open address register, or OpenStreetMap under ODbL, that holds every street with its postal code.

Touches:

- `data/geo/FO/street.json`
- `data/geo/FO/.fejkdata.json`
- `data-import/geo-fo.py`
- `docs/locales/geo.md`
- `DATA-LICENSES.md`: `new sections at the end` (small)

### 161. Let a field whose name starts or ends with whitespace be bound to a name, or refuse such an identifier, so `{ x as p}` means one thing.

`grammar/identifier.go` allows a field named ` x`, and `{ x}` reads it, but `checkBind` in `format.go` refuses every padded binding, so no spelling binds that field to a name (goal 3.1), and the refusal names one meaning only (goal 4.6). The goals audit of the narrowed goal 4.7 found it.

### 29. Let a path go from a selected row into the template beside its family: `geo.US.locality[1714000].address`.

Require the path step to reach a sibling category.

### 604. Carry a parent's null, tab and line break whole to the children of a run, and accept a one-column parent that draws an empty or null value.

Filed from item 393's stability review. Today a run hands a parent's rows to its children as a TSV. So a child reads a null as an empty text, and a tab or line break as a space. A typed copy of a nullable parent column, such as an integer `{c.manager_id}`, fails at load where the parent drew a null. A child's copy of a multi-line value such as `sv_SE.address` differs from the parent's. A parent with one column that draws an empty or null value has no row a TSV can hold, so the run refuses it and asks for a second column. This item lifts each of these limits.

Chosen: carry the values whole, so a null stays a null and text keeps its tabs and line breaks. A nullable foreign key is common in the schemas bulk fixture authors load. Rejected: refusing, before the first row, a parent column that may draw a null where a child reads it. That would take linked templates away from those schemas.

Carrying the values whole means a run hands its rows over without a TSV. The chunk that ships this picks how: a table that holds a null, or a second kind of row source beside the table. Either way it revises the decision "A table is a record of string columns", to say what a run's rows are. It also drops the limits this item lifts from the decision on linked templates and from the README's Values bullet.

The release review of 0.9.0 found that the run planner works by inventing data files, and asked that this item move it. Today `run.go` in the public package plans a run: `planRun` and `readNeeds` find which templates read which, `runPlan.generator` writes each parent's rows as a made-up TSV and JSON file and stubs the categories, and each template loads the data twice. The chunk that ships this item moves the planner to a package of its own, `internal/engine/run`, where what a template needs is a value with two named fields, the templates it reads and the references it leaves unnamed, in place of one map with two kinds of key. It mounts a parent's rows as a source at `/run.<template>`, so no file is invented and the data loads once per run. It keeps the reseeding of each template, the seed XOR the FNV-64a hash of the template's name, as one named function whose comment says seeded output depends on it. `FakeRun` is then a short forwarder. This clears the comprehension seats' places `run.go:54`, `:83`, `:149` and `:325`.

### 544. Find out whether a very high repeat limit, nested repeats included, can render in bounded memory, and write down what it takes.

The maintainer, 2026-11-21: the CLI streams a top-level `--repeat`, yet it stops at 1,048,576, and a repeat inside a template builds its whole result in memory. Find out whether streaming can reach deep, nested structures, so the limit can be very high without memory trouble.

Item 163 has since lifted the `--repeat` and `--emit` count caps, so what remains is a repeat inside a template, nested ones, and the parent rows an `--emit` run holds.

Questions to answer with a measurement, not a guess:

- Does a 100-million-row `--repeat` stream in flat memory on today's CLI, and does seeded output stay the same?
- Can a repeat inside a template, and nested ones, write to the output as they go, so the library and the CLI need no whole result string?
- What would the load check in `internal/engine/fence/graph.go` bound instead of a count, given goal 5.4's rule that errors surface at load?
- Once item 393 builds `--emit`: how does `{/run.<template>}` hold a parent's rows while its children render, and what bounds that? The other questions don't wait for it.

The answer is a decision in `docs/decisions.md`, replacing "The repeat cap bounds renders, not bytes" where it changes, and a plan item for the change. Goal 12 may need new wording, which is the maintainer's.

If `MaxRepeat` changes, change the public texts that state it in the same chunk.

### 36. Report every mistake a load finds in one error, as the decision "A load reports every mistake at once" states.

`New` and `NewTemplate` stop at the first, so data holding two mistakes takes two runs to fix. Split it into items before starting, one of them the shape a Go caller iterates and the CLI prints, and the order of an inline template's mistakes, which name no path; reword the README's "`New` refuses a mistake in the data" to every mistake.

### 56. Build on a manual run of `test.yml` on `main`.

A manual run diffs against `origin/main`, so on `main` itself it compares `HEAD` with itself and skips `docker build`.

### 833. Prove a child's typed column, `calc` and id call over a `/run` parent's column the same under every seed, also where the parent is a table or the reader is an id call.

Since item 809, a run's table keeps the field of the parent's template that wrote each column, and `adddays`, a typed column and a typed column's `calc` prove the column by that field. Two reads are still proven by the rows the run happened to write, so one run loads under one seed and fails under another:

- A parent that is a table, not a template with fields: `engine.WrittenBy` in `internal/engine/sources.go` doesn't record anything for it. Item 809's stability review reproduced a typed `calc` that fails under seed 1 and loads under seeds 2 to 8.
- An id call over a parent's column, such as `personaskods`, and the digits a template writes before `fnr`: `dateProof.read` and `digitProof.read` in `internal/engine/fence` don't follow `TableColumn.WrittenBy`.

Prove both from what wrote the column: the parent table's own column, and the field behind a `/run` column in the date and digit proofs. Then drop the condition "whose parent is a template with fields" from the decision "One run writes several linked templates…".

### 53. Let a table column carry a `datatype`, so `--format json` writes `"safe": true` and `--format sql` a boolean.

Today only a JSON field takes one, so `misc.httpmethod`'s booleans are typed in Go and text everywhere else. Typing a shipped column changes what `json` and `sql` write, so the capability is a minor and applying it to `misc.httpmethod` is a major.

### 404. Let a template in a `repeat` or a choice item bind a name to a path through an enclosing name, `{l.street as s}`, so each render draws a fresh row inside the enclosing pick.

A parent with its children, a locality and its streets or an epic and its stories, binds the parent once and wants each child to name a different row under it. With `{/geo.DK.locality as l}` in the format and `{l.street.name}` in a field repeating 3 times, the CLI prints `Vissenbjerg: Søndergade, Søndergade, Søndergade`, since a name keeps every level its reads pass; `{l.street.name as s}` in the field is refused with `no field "l"; … a binding names a field, or a reference`. Today the only way round is one run per parent. Revise the decision "Every `{…}` draws afresh, and only a name keeps a pick", whose list of bindings leaves out a path through a name, and state how the new pick sits beside the enclosing name's. A writer panel picks the spelling. `readName` is a place the comprehension seats found hard; leave it easier to read.

### 75. Run every README `sh` and `text` example as a test, and compare each "Renders" line to a seeded render.

`readme_test.go` loads and renders each `json` block, and `readme_go_test.go` builds each `go` block. No test runs an `sh` example (CLI, Records, Table, Linked tables) or a `text` block of error text, and none compares a "Renders e.g." output, so goal 11.2 is not met.

### 17. Give every shipped category a column for each part its format composes, and one record shape across the national ids; re-pin the shape.

`misc.uuid` gains `variant`, for one.

### 816. Give each shipped country a company registration number and a VAT id, with their check digits, as `sv_SE.organisationsnummer` and its `vat` do.

Only Sweden has them today. Shops, invoicing and ERP apps need them for every country they sell to: of the 39 projects checked on 2026-12-03, Odoo, Dolibarr, Invoice Ninja, Akaunting, ERPNext, pretix, Bagisto and Saleor store a VAT id or a company number. Their seeds use a fixed one (Odoo's demo XML), Faker's Italian VAT for every country (Bagisto), or random digits (Akaunting, Invoice Ninja).

Examples of what to ship: Denmark's CVR, Finland's Y-tunnus, France's SIREN and SIRET (Luhn) with the TVA key, Norway's organisasjonsnummer with `MVA`, Germany's USt-IdNr, Austria's UID, Belgium's enterprise number (mod 97), Estonia's registrikood, Croatia's OIB with `HR`, Czechia's IČO, and the US EIN. Where a register publishes numbers kept for tests, draw those. Else a drawn number may be a real company's, which is a public record, and the locale's page says so. Each VAT id must pass the check that the EU's VIES applies to its country's format.

This is a milestone: split it into one item per country, beside each locale's company item, before starting it.

### 14. Spell `misc.creditcard`'s digit runs `{digits(n)}`.

A `"repeat": 14` over `{digits(1)}` draws every 14-digit run with the odds `{digits(14)}` does. Both load; make the shipped data write the shorter one. Re-pin seeded output in its own commit.

### 802. Word every Eurostat licence line as the copyright notice does: reuse with the source acknowledged, not CC BY 4.0.

Eurostat's [copyright notice](https://ec.europa.eu/eurostat/help/copyright-notice) puts CC BY 4.0 on the website's editorial content only. For statistical data it says: "Reuse of statistical data, metadata, publications, and other dissemination tools published on this website for commercial or non-commercial purposes is authorised provided the source is acknowledged. The reuse policy of the European Commission is implemented by the Decision of 12 December 2011." Yet several texts still give CC BY 4.0 as the licence of the counts from Eurostat's table `demo_pjan`.

Done when every entry in `DATA-LICENSES.md` for Eurostat's counts, and every credit for them on a locale page, words the licence as the `de_AT`, `is_IS` and `nl_BE` entries of `DATA-LICENSES.md` already do: "reuse with acknowledgement of the source, as Eurostat's copyright notice allows for statistical data, under the European Commission's [reuse policy](https://eur-lex.europa.eu/eli/dec/2011/833/oj)". No credit for Eurostat's counts links CC BY 4.0. Grep for `CC BY 4.0` beside `Eurostat` before finishing, since a new locale may have copied the old wording.

Today the wrong wording sits in:

- `DATA-LICENSES.md`: the Licence line of the entries for `bg_BG/egn.json`, `cs_CZ/rodne-cislo.json`, `el_GR/amka.json`, `hu_HU/personal-identification-number.json`, `it_IT/codice-fiscale.json`, `lt_LT/asmens-kodas.json` and `lv_LV/personas-kods.json`; and the entry for `sv_SE/sex.tsv` and 23 more, whose Licence line lists the countries read from Eurostat under CC BY 4.0, beside Norway, Denmark and Finland, whose offices do publish under it.
- `data-import/sex-population.py`: its docstring gives each Eurostat country's licence as CC BY 4.0.
- The locale pages whose credit "links the licence CC BY 4.0" after "Source: Eurostat, …": `bg_BG`, `cs_CZ`, `el_CY`, `el_GR`, `fr_LU`, `hr_HR`, `hu_HU`, `it_IT` and `mt_MT`. Pages with no licence in their Eurostat credit, such as `lt_LT`'s, stay as they are.

Settle in the same change whether summing `demo_pjan`'s single-year counts counts as a modification. The notice also says: "When reuse involves translations of publications or modifications to the data or text, this must be stated clearly to the end user of the information. A disclaimer regarding the non-responsibility of Eurostat shall be included." The id entries sum the counts into three age bands, and the `sex` entry sums them into one total per sex. If summing is a modification, each such credit in `DATA-LICENSES.md` and on the locale pages says the data was changed and how, such as "summed into age bands" or "summed over ages", and carries the disclaimer, in every Eurostat entry and credit, including the entries for `de_AT/social-insurance-number.json`, `is_IS/kennitala.json` and `nl_BE/national-register-number.json` and the pages of `de_AT`, `de_DE`, `en_IE`, `et_EE`, `fr_FR`, `is_IS`, `lt_LT`, `lv_LV` and `nl_BE`, whose licence wording is already right. Where summing is not a modification, the touches below past the licence lines fall away. Record the answer, with the notice's words it rests on, in `DATA-LICENSES.md`'s text before the entries, since it governs every Eurostat entry.

The rows and weights don't change, so no re-pin and no changelog entry. Found by CodeRabbit in PR #587, which reworded `is_IS/kennitala.json`'s entry.

Touches:

- `DATA-LICENSES.md`: `# Data licenses` (small), `` ## `de_AT/social-insurance-number.json` ``, `` ## `is_IS/kennitala.json` ``, `` ## `nl_BE/national-register-number.json` ``, `` ## `bg_BG/egn.json` ``, `` ## `cs_CZ/rodne-cislo.json` ``, `` ## `el_GR/amka.json` ``, `` ## `hu_HU/personal-identification-number.json` ``, `` ## `it_IT/codice-fiscale.json` ``, `` ## `lt_LT/asmens-kodas.json` ``, `` ## `lv_LV/personas-kods.json` ``, `` ## `sv_SE/sex.tsv` and 23 more ``
- `data-import/sex-population.py`: `(module)`
- `docs/locales/bg_BG.md`: `## Bulgarian names` (small), `## Bulgarian EGN` (small)
- `docs/locales/cs_CZ.md`: `## Czech names` (small), `## Czech rodné číslo` (small)
- `docs/locales/el_CY.md`: `## Cypriot Greek names` (small)
- `docs/locales/el_GR.md`: `## Greek names` (small), `## Greek AMKA` (small)
- `docs/locales/fr_LU.md`: `## Luxembourg names` (small)
- `docs/locales/hr_HR.md`: `## Croatian names` (small)
- `docs/locales/hu_HU.md`: `## Hungarian names` (small), `## Hungarian personal identification number` (small)
- `docs/locales/it_IT.md`: `## Italian names` (small), `## Italian codice fiscale` (small)
- `docs/locales/mt_MT.md`: `## Maltese names` (small)
- `docs/locales/de_AT.md`: `## Austrian names` (small), `## Austrian social insurance numbers` (small)
- `docs/locales/de_DE.md`: `` # `de_DE` `` (small)
- `docs/locales/en_IE.md`: `## Irish names` (small)
- `docs/locales/et_EE.md`: `` # `et_EE` `` (small)
- `docs/locales/fr_FR.md`: `` # `fr_FR` `` (small)
- `docs/locales/is_IS.md`: `` # `is_IS` `` (small), `## Icelandic kennitölur` (small)
- `docs/locales/lt_LT.md`: `` # `lt_LT` `` (small)
- `docs/locales/lv_LV.md`: `` # `lv_LV` `` (small)
- `docs/locales/nl_BE.md`: `## Belgian national register numbers` (small), `## Flemish names` (small)

### 193. Move the largest shipped packages into nested Go modules that keep their import paths, once `TestShippedDataStaysUnder100MiB` fails.

Carries out the decision "The shipped data is Go packages a library imports by choice, and the CLI carries every one, from 0.1.0". Each nested module requires the core release that drops its package, so no build sees the package twice. It brings per-module tags and a workspace, so it moves into the release of the chunk whose data trips the gate.

### 407. Let a choice deal its items in exact counts across a run's renders, so 200 issues hold exactly 4 in progress, where weights only approach it.

A fixture often needs a fixed mix: of 200 issues, 4 in progress, 30 done and the rest to do. A weighted choice gives about 4, and the count shifts with the seed, so a test asserting on it needs a loader to fix the counts. A dealt choice is a deck, drawn without replacement. Decide what a render past the last card does: refuse at `New` where the repeat is known to exceed the deck, start a fresh deck, or fall back to the weights; and which renders share one deck: the run, as `{seq()}` shares one counter, or each `repeat`. The deck is per-generator state beside `seq()`'s counters, so the same seed and date still give the same output (goal 9). A writer panel picks the spelling.

### 129. Take a template wherever the library renders, so `fake:"{/sv_SE.person.first}"` and `Fake("{/sv_SE.person}")` render, and text with no `{…}` prints as written, as the CLI already does.

Goal 4.9. Today a path is a second spelling of the template that reads it; afterwards only the template remains.

- A lone reference, a template of one reference token and nothing else, is what it references, as a record column reading one reference already is: `FakeRecord("{/users}")` returns the columns of `users`. The CLI's `loneReference` and the exported `IsLonePath` it calls then go, and so does the exported `cli.RecordDrawer`, whose callers then call `NewRecordTemplate`. `--format sql` then takes its default `--table` from the library's parse of the reference.
- `Fake` and `FakeRecord` take a template. `FakeTemplate` folds into `Fake`, `FakeRecordTemplate` into `FakeRecord`, and `IsTemplate` goes, with `grammar.IsTemplate`. The npm package follows in the same release: its `fake` takes a template, its exported `isTemplate` and that function's types go, with `testdata/is_template.json` and the section of `npm-package/README.md` that tells a path from a template.
- `Fake` of a lone reference costs what `Fake` of its path costs today, and the allocation gate holds a case for it.
- `List` and `--list` give each entry as the template that renders it, `{/sv_SE.person}`.
- Text that is not a JSON value and holds no `{…}` prints as written (goal 4.1), in a string field's struct tag and `Fake` alike, as stdin's text does in the CLI: `Fake("sv_SE.person")` returns `sv_SE.person`. `CHANGELOG.md` says that a path with no `{…}` prints as its text. A struct tag's `-` still skips its field.
- Where text with no `{…}` is refused, as a record or in a typed struct field, and it spells a path the data offers, the error names `{/that.path}`.
- A lone reference to nothing exits 2 under `--format`, where it exits 1 today.
- A lone reference written as an object holding only a format, `{"format":"{/users}"}`, or as a one-item choice, `["{/users}"]`, names the record as `{/users}` does.
- A struct tag of a bare JSON number or boolean, `fake:"42"`, renders its text, as stdin and `NewTemplate` already do.
- `grammar.CallerPath`, which strips a path's leading `/`, goes with the path spelling, and so does the README's Library line allowing it.
- Decide whether a lone reference under `--format` draws as its path draws today or as a template draws: under one seed, drawing `users` as a path and as the template `{/users}` picks different rows.
- This revises the decisions "A struct tag is a template by its shape", "`FakeTemplate` and `NewTemplate` both stay", "`--list` stays a plain list of paths", "The CLI renders exactly the template on its stdin, and adds nothing", and the exit-1 rule for a lone reference to nothing in "A template that does not compile is misuse (exit 2), including a reference that resolves to nothing, save a lone reference under the CLI's `--format` until item 129". The README's examples and exit codes, the godoc examples in `doc.go` and `CHANGELOG.md`'s entries move to the template spelling. Delete items 40 and 110, which this closes.

Split it into items for the CLI, struct tags and the library before starting.

### 41. Key every table by one key column, as the decision "A table selects by one key column, a code, never a free-form name" states.

`geo.SE.municipality[Lund]` and `misc.territory[Sweden]` select a row today. Steps:
- Have a selector that misses name the key of every row whose cell spells it, matched without case, else say the table selects by its key: `misc.territory[Sweden]` and `misc.territory[se]` name `[SE]`, `misc.protocol[tcp]` its key, and `misc.loglevel[Error]` `[err]`.
- Delete the `name` option and the load checks it carries, and have `New` refuse a table still carrying `name`, naming `key`.
- Key `misc.loglevel` on `keyword`, `geo.SE.locality` on the integer `data-import/geo-se.py` assigns as the decision states, and `geo.NO.locality` likewise from `data-import/geo-no.py`, linking each one's `street` and `postal-code` by it.
- Drop `key` from each locale's `last-name`, from `sv_SE.title` and from `nb_NO.title`, and re-pin `testdata/shipped_shape.txt`.
- Leave no selection by name in README.md, CHANGELOG.md, docs/ or `--help`.

### 186. Load a module carrying functions through an option of its own, its functions reaching the generator's randomness and date through an interface the root declares.

Carries out the decision "The shipped data is Go packages a library imports by choice, and the CLI carries every one, from 0.1.0". Its functions get the date `WithToday` gives. `cli.Main`'s signature grows here, which a minor before 1.0 allows.

### 64. Give every entry in `docs/decisions.md` the goal it serves, its date, who made it and the premise it rests on.

Propose a goal for an entry that serves none.

### 578. Draw number ranges, fractions, `bis`, `ter` and `quater`, and house names as odd house numbers.

`4-6`, `12 1/2`, `0`, and a house name in place of a number. Letters and French `bis` ship. Put the shares that a register supports into the default draw, and the rest in the odd-value tables.

### 576. Offer a gender value that can be nonbinary, undisclosed or unknown, beside the two-valued `sex` that names and ids read.

`sex` stays two-valued, since the national ids need it. Find a published share of each answer where a statistics office gives one; otherwise call the weights estimates. Today only the `en_US` title `Mx` leaves the two.

### 577. Draw apartments, floors, staircases, c/o and company lines, PO boxes and poste restante as optional address parts in each country.

Every address today is two lines with a street and a number. Cover `lgh 1102`, `2. th`, `Apt 4B`, `bt. 12`, `as 5` and each country's own form, after the postal operator's published addressing rules. Choose shares from a register where one counts dwellings per building. A PO box has its own postal code in several countries. Split the item per country when it starts.

### 580. Offer addresses of one, three, four and five lines, with and without a country line.

The lines come from the same draw as the two-line form.

### 583. Draw `en_US.phone.international`, and ship odd phone numbers: extensions, vanity letters, `00` prefixes, odd spacing, non-ASCII digits, and invalid ones.

Follow libphonenumber's falsehoods list and E.123. Emergency and short codes appear only as text to reject, and no number reaches a subscriber. Item 23 gives the ranges that reach nobody.

### 581. Ship odd addresses from countries outside the shipped ones.

No postcode, Irish Eircode, Japanese blocks, `BFPO`, `APO AP`, Queens `37-12`, Mannheim `Q7, 24`. Source each form from its postal operator or the UPU. The numbers are invented.

### 584. Draw a datetime in any zone with its true offset that day, and the local times that a clock change skips or repeats.

`misc.timezone.offset` is standard time only, and `misc.datetime` is always UTC. Compute from the IANA database embedded in the binary. `time/tzdata` adds about 450 kB, so weigh it against goal 2.2. Seeded output must not depend on the host's zone files.

### 62. Add `{btc()}` and `{eth()}`.

They need sha256 and keccak for Base58Check and EIP-55.

### 582. Draw the longest, the shortest and the non-ASCII places, and the postal codes that many places share, by path.

The data is there: `Ii`, a 45-character French commune, FR 51300 over 46 localities. `where` clauses may already say some of it, so start from what a template can spell today.

### 574. Draw a middle name, an initial, a suffix and a title after the name in each locale's `person` where people there use them.

Suffixes such as `Jr` and `III` in `en_US`, and degrees after the name where the locale writes them. Weigh each share by a published figure where one exists, or call it an estimate. A new column in a record that exists is breaking, so list it or keep it out of the columns by default.

### 575. Offer a person's previous, preferred and legal name as values that agree with the person.

Nothing changes for someone who doesn't ask for them. The previous last name is drawn from the same locale's last names.

### 579. Ship localities with no street, with an address that names the locality and a number.

The project principle "A geo module that takes its localities from an address register leaves out a locality with no street" drops them in `geo.EE`, `geo.LT` and `geo.LV`. Revise it in `AGENTS.md`, and change the address shape so a place without a street is valid.

### 59. Promise in `Generator`'s godoc that its renders run one at a time.

A caller wanting parallel throughput then makes one generator per goroutine.

### 65. Hold every change `AGENTS.md` says owes a `CHANGELOG.md` entry to one in CI.

The check covers `data` and `testdata/shipped_shape.txt` alone, where `AGENTS.md` adds a flag, an exit code, an exported name, a fence, a builtin and the lowest Go. Write the wider check in `release-tooling/`'s tested Python, and move the workflows' other branching bash there with it: which paths count as a code change and the gate's condition in `test.yml`, the latest-tag test and the version checks in `packages.yml`. The 0.6.0 release review found that no test runs any of it, and a wrong pathspec skips the test job without a failure.

### 587. Decide whether an `--edge 5%` flag mixes odd values into any template, once the odd-value tables have been in use.

It has the widest reach for the least effort, but every shipped category would need a type that says which odd table fits it. The other way is a README recipe per category, which already works.

### 585. Add `nfc` and `nfd` transforms.

`José` decomposed is the classic failed lookup. A dependency such as `golang.org/x/text` needs the owner's view on adding a module.

### 591. Ship skipped days and ambiguous date spellings.

Samoa's 2011-12-30, the 1582 Gregorian gap, `03/04/05`, two-digit years, 12 AM.

### 592. Ship odd company names, such as `! LTD`, script-like names, emoji, digits only and very long ones.

Take the forms from a register that really holds them, such as Companies House, and change the name where it would point at a living company.

### 590. Ship odd URLs, file names, version numbers and IP spellings.

URLs: IDN, punycode, port, IPv6 host, long query, double encoding, on reserved domains. File names: `CON`, trailing dot, 255 bytes, leading dash, two extensions. Versions: four parts, date-based, `1.10` against `1.9`. IPs: compressed IPv6, octal and integer IPv4.

### 595. Let a CLI flag make CSV cells that start a spreadsheet formula harmless.

Off by default, since it changes the value. Follow OWASP's CSV injection advice. A bench picks the flag's name.

### 588. Draw each row of a table exactly once, so a test run covers every odd value rather than some by chance.

A distinct draw of N covers part of a table. A bench picks the spelling. The same seed may give the same order.

### 594. Give `misc.territory` every currency and calling code a territory uses, and add Kosovo and Antarctica.

One currency and one calling code ship per row, so PA has only PAB. The 242 rows ask for a capital, a currency and a TLD, which Antarctica lacks in part. Kosovo has no ISO code but the user-assigned `XK`. Check the table before adding a row. A changed column is breaking.

### 586. Add transforms that make a value messy: stray spaces, doubled spaces, a case flip, a typo and broken encoding.

A bench of the audience picks the names. Every random choice comes from the seed, so output stays reproducible. Broken encoding is UTF-8 read as Windows-1252, such as `Ã¶`.

### 472. Decide how the shipped data is split into files and modules before it reaches the first size wall.

The walls, with today's distance to each:

- Module zip: Go limits it to 500 MiB (`golang.org/x/mod/zip`). Today's tracked files take 36.9 MB, about 13 times below.
- One file: GitHub blocks a file over 100 MiB and warns at 50 MiB (GitHub's docs). `geo/US/street.tsv` is 10.8 MB, about 9 times below.
- Pages: a GitHub Pages site is limited to 1 GB (GitHub's docs), and it holds the apt, dnf and apk repositories; about 10 times below, an estimate.
- CLI binary: 40.1 MB, 85% of it data, so about 380 MB at 10 times the data, an estimate.
- Build: a full rebuild takes 4.7 s, so the build is not a wall.

The options, for the maintainer to choose:

1. Split a table's file by its parent, and a flat table into fixed-size files. The study recommends this one.
2. Move the data into modules per region.
3. Build a CLI per region.
4. Deflate a block per parent. A spike shrank `geo/US/street.tsv` from 10.8 to 3.05 MB, but a parent's first reach took 40 to 65 µs against 13 to 24 µs, and a draw across every parent 250 to 320 ms per million against 146 to 156 ms. It needs a second loader, and the repository and the module zip carry the data twice. A binary form `go generate` derives from the TSV keeps goal 7.

### 471. Prove each shipped module in its own test package, so the test cache skips the data that didn't change.

- `go test ./data/...` takes 57 to 61 s and 1.0 GB without `-race` today, and would take about 10 minutes at 10 times the data, an estimate.
- Item 465's index moves the whole-table proofs to generate and test time (goal 5.3), so each module's own package must run them as a test.

### 473. Publish a bulk-throughput benchmark beside gofakeit, faker-js, Mimesis and Faker, with the command that reproduces each row.

- Measured on 16 CPUs with Go 1.27.4, for a comparable ten-column US CSV row: gofakeit v7.18.4 ran at 426 to 465 thousand rows a second (6 allocations a row), fejkdata at 79 to 85 thousand, faker-js 10.6.0 at 75 to 81 thousand, Mimesis 22.2.0 at 72 to 75 thousand and Faker 40.54.0 at 3.1 thousand. gofakeit's own `BENCHMARKS.md` gives 1,084 ns for an address and 3,466 ns for a person, on an Apple M1 Max.
- gofakeit's values don't hold together (a Texas city under the state WY, the street "South Avenuehaven"); fejkdata's do. Say so beside the numbers.
- Run it after items 466 to 469, and state what it measures then. Pin every tool to one CPU and show fejkdata's all-CPU row beside it, labelled, so the table never sets one tool's CPUs against another's.
- Prose in the README or `docs/` follows the project's prose rules.

### 468. Set the CLI's GC target to 400 unless `GOGC` is set.

- On the README's record, a million rows took 10.6 to 11.2 s where 12.6 to 13.5 s was, and `sv_SE.person` 7.7 to 9.3 s where 9.9 to 11.1 s was. Peak memory rose from 64 MB to 134 to 149 MB. Output bytes don't change.
- `GOGC=off` took 5.3 GB, and `GOMEMLIMIT` alone gained nothing.
- The library sets no GC target: that is its caller's.
- Where the README's CLI part states the memory the CLI uses, state the new figure.

### 465. Load a table's rows under one parent on that parent's first reach, from an index `go generate` writes beside the manifest, for every large table.

- Scope: every table larger than one block. A block is one parent's rows in a table with a parent column, one index line per parent; a flat table, with none, gets fixed-size blocks. This item sets the block size and the table size above which an index is written.
- Index: a spike's index for `geo.US`'s streets holds one line per parent — key, first byte, last byte, row count and total weight — 1,716 lines and 55 KB. Reading it took 0.3 ms and parsing one locality's streets 19 µs, against 24 to 33 ms to parse all 475,271 rows.
- Growth: a later spike took the first reach of one locality to 13 to 30 µs at 1, 5 and 10 times today's US street table, with the index at 67 KB at 1 times and 669 KB at 10 times. Today's loader takes 645 to 688 ms and 276 MB at 5 times, and 1.32 to 1.50 s and 552 MB at 10 times.
- Proof: the index states what the whole file's proofs prove (every parent key is a key of the parent table, every parent weighs above 0). `go generate` proves them and a test keeps the index current, as `TestShippedManifestsAreCurrent` does for the manifests. A stale index fails at load: it holds the table's byte length, checked when the table loads, and each block's parse checks its row count and parent key against it, so a hand-edited TSV beside an old index is a load error naming the table, never another parent's rows. Any module may carry an index, so a shipped module still loads as anyone else's does (goal 8.1); a table without one loads whole.
- Risk: `Len`, `Cell(row, col)` and `Draw` in `internal/rows` assume the whole table. A draw over the whole street table with no locality (`{/geo.US.street}` alone) would draw a parent by its total weight, then a row under it. Storing each parent's starting cumulative weight in the index, and summing a block's weights in file order, may keep seeded output; that is a design claim no spike checked. Check the seeded pins, and re-pin a changed one as its own commit.
- Readability: the comprehension seats found the worklist in `loadReached` (`internal/engine/lazy.go`) hard to read, and it grows through `batch.load`; where this changes either, make it easier to read.
- Success: the CLI's first `en_US.address` under 20 ms and its peak under 40 MB, from 110 ms, as re-measured after the one-pass parent read, and 80 MB, and no first reach whose cost grows with the shipped data.
- It ships alone: its R is above 5.

### 470. Hold a parsed block of a table as its text and its row offsets, not one string per cell.

- Today a street row keeps about 110 bytes: a `[]string` of 16-byte cells, plus lookups. Text and row offsets would keep about 27 bytes, an estimate no spike measured.
- After item 465, a run that reaches every parent still keeps 40 MB at today's US streets, and 275 to 407 MB at 10 times them.

### 206. Add `zh_CN` with its given names by sex, last names and titles, and `zh_CN.person`.

Written in simplified characters.

### 277. Add `zh_CN`'s national personal id, the 18-digit resident identity card number, with its check digits.

Find the issuer's rules, and a test series if it publishes one, first.

### 208. Add `es_MX` with its given names by sex, last names and titles, and `es_MX.person`.

Mexico holds the most Spanish speakers.

### 282. Add `es_MX`'s national personal id, the CURP, with its check digits.

Find the issuer's rules, and a test series if it publishes one, first.

### 212. Add `pt_BR` with its given names by sex, last names and titles, and `pt_BR.person`.

Brazil holds the most Portuguese speakers.

### 287. Add `pt_BR`'s national personal id, the CPF, with its check digits.

Find the issuer's rules, and a test series if it publishes one, first.

### 207. Add `hi_IN` with its given names by sex, last names and titles, and `hi_IN.person`.

Hindi is written in Devanagari.

### 306. Add `hi_IN`'s national personal id, the Aadhaar number, with its check digits.

Find the issuer's rules, and a test series if it publishes one, first.

### 209. Add `ar_EG` with its given names by sex, last names and titles, and `ar_EG.person`.

Standard Arabic has no native speakers. Confirm from Ethnologue's country pages that Egypt holds the most second-language speakers, and record the answer in the decision.

### 310. Add `ar_EG`'s national personal id, the national ID number, with its check digits.

Find the issuer's rules, and a test series if it publishes one, first.

### 211. Add `bn_BD` with its given names by sex, last names and titles, and `bn_BD.person`.

Bangladesh holds the most Bengali speakers.

### 314. Add `bn_BD`'s national personal id, the NID number, with its check digits.

Find the issuer's rules, and a test series if it publishes one, first.

### 213. Add `id_ID` with its given names by sex, last names and titles, and `id_ID.person`.

Indonesian is spoken almost only in Indonesia.

### 318. Add `id_ID`'s national personal id, the NIK, with its check digits.

Find the issuer's rules, and a test series if it publishes one, first.

### 214. Add `ur_PK` with its given names by sex, last names and titles, and `ur_PK.person`.

Urdu is Pakistan's national language, yet India has more native speakers: 50.8M by its 2011 census against Pakistan's 22.3M by its 2023 one. Confirm from Ethnologue's country pages that Pakistan holds the most speakers in all, else the locale is ur_IN, and record the answer in the decision.

### 322. Add `ur_PK`'s national personal id, the CNIC number, with its check digits.

Find the issuer's rules, and a test series if it publishes one, first.

### 348. Decide how a Go minor that drops a system the binaries run on, such as an older macOS, ships from 1.0.0 on, where dropping a system is a major, and record it in the decision "CI releases each update to what a release carries at once, as a fejkdata patch cut from the last release's tag".

The maintainer, 2026-10-26: until 1.0.0, a CI patch built with a new Go minor may drop a system the binaries ran on, and its changelog section names each one. The README's Versioning table makes dropping a system a major from 1.0.0. Roughly every second Go minor of 1.21 to 1.27 raised a macOS, Windows or Linux floor. Two choices: hold such a minor for a major, or let fejkdata's supported systems follow Go after 1.0.0 too, recorded as a lasting departure from the technical principles' semver.

### 69. Announce v1.0.0 where a developer choosing a fake-data tool already reads, with a README first screen for someone deciding in a minute.

The human cuts v1.0.0 once the shipped data is in its record shape and one full minor has shipped with no breaking change, per the README's Versioning table.

### 396. Decide whether `fejkdata` writes Go struct types, and TypeScript types for the npm package, from a record's columns.

From the same review, which asked for `fejkdata generate`. The decision "A record is a template seen as columns; a Go struct is the one second schema" runs the other way: `FakeStruct` takes columns from a struct a caller already wrote, so a generator would make a template a second source of that struct. Item 360 already types the npm package's API. Ask the maintainer whether a Go test author or a TypeScript author has asked for per-template types; if none has, drop the idea. If yes, add the goal or sub-goal, an audience line, and the items.

### 190. Decide whether fejkdata pseudonymises real datasets, and if so add the goal, the audience persona and the items below to the README and the plan.

Pseudonymising a copy of production is work a hosted model cannot do well: sending the data out is the leak, a model cannot keep one person's fake identical across tables and runs, and millions of rows cost real money. A model can still name which columns hold personal data and of what kind; fejkdata then replaces them offline. Greenmask, PostgreSQL Anonymizer and Presidio cover parts of this; none draws Swedish values a real validator accepts.

Proposed goal, its place among the others for the maintainer to choose:

> **It pseudonymises a real dataset on your own machine: each personal value becomes a valid fake one.**
> 1. Columns you do not name pass through byte for byte.
> 2. The same value under the same key becomes the same fake, in every table and every run; without the key, nobody can tell which real value a fake came from.
> 3. Values that belong to one person come from one pick, so a row's name, email and personnummer still agree.
> 4. Two values never become one fake in a column that must stay unique.

Proposed audience persona: a **pseudonymising author**, who replaces the personal data in a copy of production before it reaches a test or staging environment, and relies on one real value giving one fake across tables and runs.

Items to file once the goal is in:

1. Read CSV and NDJSON records on stdin, replace the columns a mapping names with a template's render, and stream every other column through unchanged. The flag or file spelling goes to a bench with the persona first.
2. Seed each replaced value's draw from HMAC-SHA256 under a key read from a file or the environment, never a flag. An unkeyed hash fails sub-goal 2: every personnummer can be hashed and the mapping reversed.
3. Key a whole row's pick by one identity column, such as a customer id, so goal 3.1's named pick holds for a person across rows and tables.
4. Redraw on a collision in a column marked unique, deterministically from the key, within a memory bound the README states.
5. Keep, on request, a personnummer's birth date or sex and a postal code's region, the docs naming what each kept field gives away.
6. Read a PostgreSQL `COPY` or MySQL `INSERT` dump.
7. Name the output pseudonymised in the README, never anonymised: under GDPR, data is personal while the key exists, and a rare mix of kept fields can still identify someone.

### 250. Add `en_US.holiday`, the federal holidays.

[Source research](docs/research/research-sources-world.md). The federal holidays are listed in 5 U.S.C. 6103, which no research file covers yet.

### 198. Fetch the TIGER files of every county a drawn US place spans, so a place's streets and postal codes cover all of it.

`streets()` in `geo-us.py` fetches only each drawn place's main county, the one holding most of its people. A ZCTA in a place's other counties then has no address range and is dropped: New York, under Kings County, ships Brooklyn's codes, one Manhattan code and none on Staten Island, and its streets are mostly Brooklyn's. Whether a neighbouring county is fetched depends on which other places the draw picks. The fix reads every county in `localities`' `county_part`.

### 276. Add `zh_CN.phone`, drawn from China's numbering plan.

Find the numbering plan and its licence first.

### 281. Add `es_MX.phone`, drawn from Mexico's numbering plan.

Find the numbering plan and its licence first.

### 286. Add `pt_BR.phone`, drawn from Brazil's numbering plan.

Find the numbering plan and its licence first.

### 305. Add `hi_IN.phone`, drawn from India's numbering plan.

Find the numbering plan and its licence first.

### 309. Add `ar_EG.phone`, drawn from Egypt's numbering plan.

Find the numbering plan and its licence first.

### 313. Add `bn_BD.phone`, drawn from Bangladesh's numbering plan.

Find the numbering plan and its licence first.

### 317. Add `id_ID.phone`, drawn from Indonesia's numbering plan.

Find the numbering plan and its licence first.

### 321. Add `ur_PK.phone`, drawn from Pakistan's numbering plan.

Find the numbering plan and its licence first.

### 248. Add `en_US.car`, a make and model from NHTSA vPIC.

NHTSA vPIC is public domain. The package doc of `data/misc/fs.go` puts a national register's cars in its locale. [Source research](docs/research/part2-internet-vehicle-airline.md).

### 246. Add `en_US.bankaccount`, an account number of at most 17 characters, the width of a Nacha ACH entry's account field.

No national register defines the account number, and no research file covers Nacha yet. Item 154 adds the routing number beside it.

### 247. Add `en_US.licenseplate`, drawn per state from that state's pattern.

No open list of state patterns exists: write each state's pattern by hand and check it against that state's DMV. Wikipedia's list (CC BY-SA) and openalpr's (AGPL) may be read, never copied. [Source research](docs/research/research-sources-world.md).

### 275. Add `geo/CN` with China's places and postal codes, and `zh_CN.address` printing them.

`rows.Pins` holds eight pins inline, enough for a five-deep geo tree. If CN's tree runs deeper, raise that number to keep a render off the heap. Find an open source of its places and postal codes, and that source's licence, first. Its streets come from OpenStreetMap under ODbL (decision: a country with no open address register covering it whole takes OpenStreetMap's streets).

### 279. Add `geo/MX` with Mexico's places and postal codes, and `es_MX.address` printing them.

SEPOMEX publishes every código postal with its asentamiento.

### 284. Add `geo/BR` with Brazil's places and postal codes, and `pt_BR.address` printing them.

IBGE's CNEFE lists every address with its CEP.

### 304. Add `geo/IN` with India's places and postal codes, and `hi_IN.address` printing them.

India's PIN code directory is open data on data.gov.in. Its streets come from OpenStreetMap under ODbL (decision: a country with no open address register covering it whole takes OpenStreetMap's streets).

### 308. Add `geo/EG` with Egypt's places and postal codes, and `ar_EG.address` printing them.

Find an open source of its places and postal codes, and that source's licence, first. Its streets come from OpenStreetMap under ODbL (decision: a country with no open address register covering it whole takes OpenStreetMap's streets).

### 312. Add `geo/BD` with Bangladesh's places and postal codes, and `bn_BD.address` printing them.

Find an open source of its places and postal codes, and that source's licence, first. Its streets come from OpenStreetMap under ODbL (decision: a country with no open address register covering it whole takes OpenStreetMap's streets).

### 316. Add `geo/ID` with Indonesia's places and postal codes, and `id_ID.address` printing them.

Find an open source of its places and postal codes, and that source's licence, first. Its streets come from OpenStreetMap under ODbL (decision: a country with no open address register covering it whole takes OpenStreetMap's streets).

### 320. Add `geo/PK` with Pakistan's places and postal codes, and `ur_PK.address` printing them.

Find an open source of its places and postal codes, and that source's licence, first. Its streets come from OpenStreetMap under ODbL (decision: a country with no open address register covering it whole takes OpenStreetMap's streets).

### 280. Give `geo/MX`'s places their streets.

INEGI's Marco Geoestadístico names the streets.

### 285. Give `geo/BR`'s places their streets.

IBGE's CNEFE lists every address with its CEP.

### 432. Reword goals 2.2, 7, 8.1, 8.5, 8.6, 9.2 and 10, and the README's Versioning table, for a Rust core that a native Go library and the npm package both serve.

The owner decided on 2026-11-11 that fejkdata moves to Rust as a whole and keeps Go as a native library. Today those goals name Go as the one language: Go packages as modules, a CLI of your own in a few lines of Go, functions in Go, the JavaScript package matching the Go library, and the lowest supported Go in the Versioning table. The wording is the owner's; every other item of 2.0.0 waits for it.

While rewording, weigh two points the architecture pass of 0.5.0's release review raised. Item 446 serves the Go library through cgo, so `go install` fails without a C toolchain, which works against goals 8.6 and 10 as they read today. Item 359, the Go library built to WebAssembly, would serve goal 1.2 with one engine, without the Rust core.

### 433. Measure a seeded render of the README's person.json, one row and 100,000 rows, from Rust compiled to WebAssembly under wazero against the native Go library, and record whether wazero comes within a few percent.

The owner accepts a Go library that runs the Rust core as WebAssembly only where it costs no more than a few percent against native Go. Expect 1.5 to 3 times slower before the cost of copying strings across the boundary. Where it does come within a few percent, item 446 binds through wazero instead of cgo, and Go users keep `CGO_ENABLED=0`.

### 434. Add a Cargo workspace with a compose service, and a gate leg running rustfmt, clippy at the Go gate's complexity limit, the tests, and cargo-mutants for the stability pass.

Rust runs through `docker compose run --rm`, as Go does. Clippy's cognitive-complexity lint stands in for the Go gate's cyclomatic limit. cargo-mutants on the changed lines will be slower than Go's mutation run, since Rust compiles more slowly; measure one run and say so in the Development section.

### 435. Port internal/drawstate to Rust so a seed draws the same numbers as Go, and fail the gate where the Go and Rust CLIs print different bytes for a corpus of templates at a fixed seed and date.

Go's `math/rand/v2` PCG is a 128-bit LCG step with a DXSM output. `IntN` is Lemire's multiply method, and `Float64` takes 53 bits of one draw. That comes to about 60 lines of Rust over `u128`. Every draw goes through `drawstate`'s `IntN`, `Float64` and `Weighted`. Seeds then stay as they are across 2.0.0, and the Go build serves as the port's test oracle, provided the Rust engine draws in the same order. The corpus takes the README's examples, `testdata/`, and the templates the Go tests render. A difference in `calc`'s float formatting may be accepted as a break and listed in item 450.

### 436. Port internal/datafiles, internal/rows and internal/jsonvalue to Rust, loading on first reach a source with an index, and embed the shipped data per locale behind a Cargo feature.

The data under `data/` stays as it is, JSON and TSV. A program that enables one locale's feature carries only that locale's data and its country's geo data, as goal 2.2 asks of Go today.

### 438. Port internal/engine/tree and internal/engine/load to Rust: compile, bind, link and resolve.

This is a milestone. Split it into two or three items before starting. It waited for items 421 and 423, now shipped, because the places the comprehension seats find hardest sit in the code this item and items 439 and 440 port: `namefence.go`, `pick.go:87` `landsInPick`, `path.go` and `table.go:250` `route`. Lifting Locality, the lowest dimension at about 5.5, in Go first, where the Go tests check the change, let this item translate the cleaner design rather than redesign and translate at once.

### 444. Fail the Rust gate where a render allocates more than its pinned count, as the Go performance gate asserts allocations.

A counting global allocator in the test binary stands in for Go's `testing.AllocsPerRun`.

### 441. Port internal/builtinfunc to Rust: every builtin, Go's reference-time date layouts such as '060102', the checksums, calc with its Inf, and reword.

The date layouts are template syntax users write, so they keep Go's spelling.

### 446. Serve the Go library from the Rust core through cgo, under the module path github.com/larvit/fejkdata/v2, keeping New, its options, Fake, the templates, records and FakeStruct.

The owner wants Go to stay a native library. cgo's per-call cost, tens of nanoseconds, disappears inside a render. The module ships a prebuilt static library for each of the six targets. Go users then need `CGO_ENABLED=1` and a C linker, a break item 450 lists. `FakeStruct` stays Go reflection that builds a record template. A data package passes its embedded files into the core, so goal 2.2 holds. A function of one's own runs through a callback from Rust into Go, and its signature may change. Where item 433 finds wazero within a few percent, bind through wazero instead.

### 445. Build and publish the Rust CLI on every channel the Go one reaches: the binaries for six targets, deb, rpm and apk, Homebrew, Scoop and the image, with cargo-audit in place of govulncheck.

GoReleaser gives way to cargo builds for the six targets. `patch_release.py` cuts a patch on a new Rust toolchain or crate where it does on a new Go or module today. The decision on known vulnerabilities blocking a release carries over to RustSec advisories.

### 448. Build @larvit/fejkdata's WebAssembly from the Rust core with wasm-bindgen, in place of the Go build item 359 makes.

The owner's reasons for the move include the WebAssembly's speed, memory and size. The Go build item 359 measured runs about 4.5 times slower than native under Node's WASI. Items 360 to 363 carry over to the Rust build unchanged.

### 450. Write MIGRATION.md, listing each change 2.0.0 makes to what a user relies on and what to do about it.

The known breaks so far: the Go library needs cgo (`CGO_ENABLED=1` and a C linker) on the six targets only; the module path takes `/v2`; `go install …/cmd/fejkdata` stops installing the CLI; a Go function of one's own may change signature; error wording may change; and possibly `calc`'s float formatting. Each item of 2.0.0 that breaks something adds it here.

### 439. Port internal/engine/fence to Rust: every proof and fence a load runs, with errors that name the same path, spelling and fix as Go's.

An error is a contract by what it names, not its bytes, so the wording may change in 2.0.0.
