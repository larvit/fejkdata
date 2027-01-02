# `fo_FO`

`fo_FO`, Faroese, carries `first-name`, `last-name`, `person`, `ptal`, `sex`, `sex-digit` and `title`. `fo_FO.sex` is `kvinna` and `maður`, and `fo_FO.title` is `dr.` and `prof.`, with weights of ours. `{/fo_FO.person}` renders e.g. `Rógvi Samuelsen`.

## Faroese names

The counts are those of Statistics Faroe Islands (Hagstova Føroya) for 2023. `first-name` holds 269 female and 261 male first names, and `last-name` 224 last names. Statistics Faroe Islands publishes the 70 commonest women's and 72 commonest men's given names, first or second, and the 55 commonest surnames. Every other name is a language model's recall of names common in the Faroe Islands, and its count is an estimate, never above the smallest published count of its list. A surname that opens with a word of one letter, such as `á Neystabø`, is left out.

A program showing these names credits "Statistics Faroe Islands" under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) and states that the recalled names and their counts are estimates.

`fo_FO.sex` carries the population of the Faroe Islands on 1 January 2025, with the same credit.

## P-tal

`fo_FO.ptal` is a Faroese P-tal, the personal number the National Register (Landsfólkayvirlitið) gives each person: the date of birth as `DDMMYY`, a hyphen, two digits of serial and a check digit, such as `200421-779`. Serials start at `00` for a birth in the 1900s and at `50` for one in the 1800s or 2000s. The check digit is odd for a man and even for a woman, and makes the nine digits, weighted 3, 2, 7, 6, 5, 4, 3, 2 and 1, add up to a multiple of 11.

The register's [FAQ as archived in 2011](https://web.archive.org/web/20110924171819/http://www.us.fo/Default.aspx?ID=11885) gives the serials, the parity and the weights. Its own example, `160595-519`, fails those weights. The Ministry's [draft order of 29 February 2024](https://www.foroyalandsstyri.fo/fo/kunning/uppskot-til-ummaelis/lmr/kunngerd-um-p-toel) says the check is modulus 11, and [the Act on the National Register](https://logir.fo/logtingslog/41-fra-08-05-2007-um-folkayvirlit) says a P-tal ends in a check digit. We found no adopted order that states how it is computed, and no checker: `python-stdnum` has none for the P-tal.

A drawn P-tal may be a living person's, since we found no series kept for tests and no unassigned range. It is for someone born over the last hundred years, weighted by three age bands of the Faroese population. A program showing the birth years credits "Statistics Faroe Islands" under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). Each birth date has only 22 to 24 numbers of each sex, so a long run repeats some.

`{ptal(x,d)}` prints a P-tal from the sex digit `x`, `1` for a man or `2` for a woman, and the day of birth `d`, written `YYYYMMDD`. [Date operands](../../README.md#date-operands) says what `d` may read and when the call prints no number. A `fo_FO.sex` row holds its sex digit in `sex-digit.digit`, so a template can pair a P-tal with a name of its sex: `{/fo_FO.sex as s}{s.first-name.name} {/fo_FO.ptal.birth as b}{ptal(s.sex-digit.digit,b)}`.
