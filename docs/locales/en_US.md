# `en_US`

`en_US`'s categories are listed under the README's [Locale categories](../../README.md#locale-categories).

## English words

`en_US.word` draws evenly from about 70,000 words of WordNet 3.0, Princeton's English dictionary: the nouns,
verbs, adjectives and adverbs it spells in lower-case letters alone, so no proper noun or acronym. WordNet counts
the senses of only a quarter of its words in a text sample, so it gives no frequency to draw by, and a word may
be rare. `en_US.word.noun`, `.verb`, `.adj` and `.adv` each draw one part of speech. `en_US.word.verb.present`
draws a verb and prints its third person, such as `carries`. To read a verb and its third person from one pick,
bind it: `{/en_US.word.verb as v}{v} {v.present}` prints `carry carries`. The import drops a word whose every sense is in
WordNet's usage domain of disparagement, ethnic slurs or obscenity, and the words on LDNOOBW's English list of rude
words. A word with a harmless sense, such as `boy`, stays, and other rude words remain, so read the output before showing it to anyone. `en_US.sentence` fills a fixed
pattern with these words and doesn't make them agree, so its sentences aren't grammatical. `en_US.paragraph` joins
three to six sentences. WordNet's licence asks for its notice and disclaimer on every copy of its database:
`data/en_US/WORDNET-LICENSE.txt` holds them, the `en_US` module embeds the file, and the release archives and
packages carry it.

## Social Security numbers, ITINs and EINs

`en_US.ssn`, a Social Security number, and `en_US.itin`, an Individual Taxpayer Identification
Number, print `area-group-serial`, and each has those three columns. Both are valid, not
synthetic: a drawn number passes the issuing agency's published rules and nothing marks it
unissued, so it may be a living person's. A serial is `0001` to `9999`. Within the ranges below,
every number is equally likely.

- `en_US.ssn` draws the area from `001` to `665` and `667` to `899`, and the group from `01` to
  `99`. The Social Security Administration (SSA) assigns [no area 000, 666 or 900 to
  999](https://www.ssa.gov/employer/randomization.html), [no group 00 and no serial
  0000](https://www.ssa.gov/employer/randomizationfaqs.html). About 890 million numbers are
  possible, so a fixture of some tens of thousands of rows starts to repeat one.
- `en_US.itin` draws the area from `900` to `999` and the group from `50` to `65`, `70` to `88`,
  `90` to `92` or `94` to `99`, the groups the Internal Revenue Service (IRS) [lists for an
  ITIN](https://www.irs.gov/irm/part3/irm_03-021-263r). About 44 million numbers are possible,
  so a fixture of a few thousand rows starts to repeat one.

`en_US.ein`, an employer identification number, prints `NN-NNNNNNN` and has one column, `prefix`. It is valid, not
synthetic: the prefix is one of the 83 the IRS [lists as valid EIN
prefixes](https://www.irs.gov/businesses/small-businesses-self-employed/how-eins-are-assigned-and-valid-ein-prefixes),
each equally likely, and seven digits follow, as an EIN has no check digit. Nothing marks a drawn number unissued, so
it may be a business's. 830 million numbers are possible, so a fixture of some tens of thousands of rows starts to
repeat one.

A `UNIQUE` column needs a category of your own whose id ends in `.{seq()}`, as
[Records](../../README.md#records) shows.

A checker older than the SSA's 2011 randomization, which refused areas the SSA had not yet
assigned, or one accepting fewer ITIN groups than the IRS lists, refuses some of these numbers, and one that looks an EIN up
with the IRS refuses most of them: pin a number for such a checker.

## ABA routing numbers

`en_US.routing` prints a nine-digit routing number of the American Bankers Association (ABA), such as
`021916694`, and has one column, `prefix`. It is valid, not real: the number passes the check digit,
but nothing marks it unissued, so it may be a bank's.

The first two digits are one of 36 prefixes the [ABA routing number
system](https://en.wikipedia.org/wiki/ABA_routing_transit_number) allows, each equally likely:

- `01` to `12`, one for each Federal Reserve district.
- `21` to `32`, the district's prefix plus 20. Thrifts were assigned these only through 1985, and some still use them.
- `61` to `72`, the district's prefix plus 60, for non-bank payment processors and clearinghouses.

The other two allowed prefixes, `00` for the US government and `80` for traveler's checks, are never drawn.
Six random digits follow. `{aba()}` then writes the ninth, so that the digits, weighted 3, 7, 1, 3, 7, 1, 3,
7, 1, add up to a multiple of ten. About 36 million numbers are possible, so a fixture of some thousands of
rows starts to repeat one. A `UNIQUE` column needs a category of your own, as [Records](../../README.md#records)
shows.

A checker that looks each number up in a directory of routing numbers refuses most of these: pin a number
from the directory for such a checker.

## US last names

`en_US.last-name` holds each surname that at least 500 people bore in the Census Bureau's 2010 count, weighted by that count.
The Census writes surnames in capitals and letters alone, such as `OBRIEN`, and its count holds every form of a name with
the same letters. The import tries a name with an apostrophe, a space, a full stop or a capital after a particle such as
`O`, `Mac`, `De`, `Van` or `St`. It takes a form where Wikidata lists at least 5 people of United States citizenship with
their family name spelled so, and they are more than half of the people it lists under any of the forms tried. 193 names
take such a form, such as `O'Brien`, `MacDonald`, `Van Dyke` and `St. John`, as Wikidata stood on 27 November 2026. Any
other name stays in letters alone. `Delacruz` stays, since its people split between `Delacruz`, `De La Cruz` and
`de la Cruz`. Four names open with a lower-case particle, `de Jesus`, `de Silva`, `de la Rosa` and `de la Vega`, since that is how
most of their people spell them.

## US phone numbers

`en_US.phone` draws its area code from `en_US.phone-area`, and its exchange from `en_US.phone-exchange`.

`en_US.phone-area` holds the 378 geographic area codes of the US that the North American Numbering Plan
Administration (NANPA) lists as in service in its area code database of 30 November 2026, and draws each as
often as another. Puerto Rico, Guam and the other US territories are in it, since NANPA gives their country as
the US. Left out are non-geographic codes such as `800` and `500`, and every code outside the US, such as Canada's `416`, Jamaica's `876` and Bermuda's `441`.

`en_US.phone-exchange` draws evenly from the codes NANPA may assign: `200` to `999`, except `211`, `311` … `911`, `555`,
`950`, `958`, `959` and `976`.

`en_US.phone-mobile` and `en_US.phone-fixed` draw the same numbers, since a US number doesn't show its kind:
mobile and fixed numbers share area codes and exchanges, so `en_US.phone-fixed` reads `en_US.phone-mobile`.
Both print a number such as `(305) 973-5616`, which `national` prints too. `international` prints
`+1 305 973 5616`, `e164` prints `+13059735616` and `national-number` prints `3059735616`, as the
[README](../../README.md#every-shipped-path) defines them. The area codes are `en_US.phone-area`'s and the exchanges `en_US.phone-exchange`'s.
