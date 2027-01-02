# `it_IT`

`it_IT`, Italian, carries `codice-fiscale`, `first-name`, `last-name`, `person`, `sex`, `sex-digit` and `title`. `it_IT.sex` is `donna` and `uomo`, and `it_IT.title` is `Dott.`, `Dott.ssa`, `Prof.`, `Prof.ssa`, `Avv.`, `Arch.` and `Ing.`. `{/it_IT.person}` renders e.g. `Emilio Zito`.

## Italian names

No open table of Italian name counts was found. The Italian National Institute of Statistics (ISTAT) offers a name counter. The counter answers for one first name at a time and offers no file to download, so a rebuild would have to scrape an interactive page. ISTAT has no counter for surnames. So both name tables are a language model's recall of names common in Italy, in Latin letters: `first-name` holds 208 female and 202 male first names, and `last-name` 229 family names. The commoner 80 names of each list are ranked, each weighing 100000 over the square root of its rank, and the rarer ones share the weight of the 80th. These weights are estimates.

An Italian family name is the same for a woman and a man, so `last-name` has no sex and `person` draws it whatever the first name's sex. A family name written in two words, such as `De Luca`, is not in the table, since the import reads one word to a name. A name with an apostrophe, such as `D'Angelo`, is.

`it_IT.sex` carries Italy's population on 1 January 2025 from Eurostat's table `demo_pjan`. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 3 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`title` is a table under `sex`, so `person` writes `Dott.ssa` and `Prof.ssa` before a woman's name and `Dott.` and `Prof.` before a man's. `Avv.`, `Arch.` and `Ing.` go before either. The words and their weights are ours. `person` draws a title for about one person in 21.

## Italian codice fiscale

`it_IT.codice-fiscale` is an Italian codice fiscale, the tax code the Agenzia delle Entrate gives each person: 16 characters, such as `RCCMNL83S18D969H`. Three letters stand for the surname and three for the name. Then come the year of birth as two digits and a letter for the month: `A`, `B`, `C`, `D`, `E`, `H`, `L`, `M`, `P`, `R`, `S` and `T` stand for January to December. Next is the day, plus 40 for a woman. For someone born in Italy, a letter and three digits name the comune of birth. A last letter checks the first 15 characters. The rules are those of python-stdnum's [`it.codicefiscale`](https://github.com/arthurdejong/python-stdnum/blob/master/stdnum/it/codicefiscale.py).

A code drawn here may be a living person's. No issuer was found to publish a series for tests or one it never issues, so `it_IT.codice-fiscale` draws valid codes for people born in the last hundred years, weighted by age band. The weights are Eurostat's counts of people under 18, 18 to 64 and 65 to 99 in Italy on 1 January 2025 (table `demo_pjan`). The six letters for the names are consonants drawn at random, so they don't spell the name that `it_IT.person` draws. The comune's code is drawn evenly from the 10,428 codes from `A001` to `M438` under the letters `A` to `I`, `L` and `M`. ISTAT's list of comuni on 7 December 2026 holds 7,896 of them, so about one drawn code in four names no current comune. A checker that reads that list refuses such a code. `it_IT.codice-fiscale` prints no code where `--today` puts a drawn birth day outside 1800 to 2099. A program showing the birth years credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 7 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`{codicefiscale(x,d)}` prints a code for the sex digit `x` reads, `1` for a man or `2` for a woman, and the day `d` reads, written `YYYYMMDD`. [Date operands](../../README.md#date-operands) says what `d` may read and when the call prints no code. The code holds only the two digits of the year, and python-stdnum reads them as a year from 1920 to 2019. So it reads a code for someone born in 2020 or later as a birth a hundred years earlier. `it_IT.sex-digit` holds the digit of each sex. The template below binds the sex as `s` and the `birth` field of `it_IT.codice-fiscale`, a day written `YYYYMMDD`, as `b`, so the name and the code agree on one sex:

```json
{ "format": "{first} {last}, {code}",
  "first": "{/it_IT.sex as s}{s.first-name}",
  "last": "{/it_IT.last-name}",
  "code": "{/it_IT.codice-fiscale.birth as b}{codicefiscale(s.sex-digit.digit,b)}" }
```

Renders e.g. `Katia Battaglia, XVHPVH82M48I705N`.
