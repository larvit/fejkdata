# `misc`

`misc` carries `bic` (ISO 9362), `car`, `coordinate`, `creditcard`
(Luhn-valid), `creditcard-invalid`, `creditcard-test`, `currency` (ISO 4217), `cusip` (ANSI X9.6), `datetime` (RFC 3339), `edge-name`, `edge-name-invalid` and `edge-name-script` (odd names), `edge-string`, `edge-string-control` and `edge-string-kind` (odd strings), `emoji`, `httpmethod`,
`httpstatus`, `iban-invalid`, `iban-test`, `ip` (IPv4, or IPv6 one time in nine), `ipv6` (in `2001:db8::/32`), `isin` (ISO 6166), `language` (ISO 639-1, with its 639-2/T code), `loglevel` (syslog
severity), `mac`, `mimetype`, `objectid`, `port`, `protocol`, `territory` (ISO
3166-1), `timezone` (IANA), `tld` (IANA root zone), `useragent`, `uuid` (v4) and `version` (such as `1.24.3` or `v2.0.1-rc.1`). Many
carry sub-fields — `misc.currency.symbol`, `misc.territory.alpha2`,
`misc.httpstatus.code` — which `--list` shows. `car`, `creditcard-invalid`, `creditcard-test`, `currency`, `edge-name`, `edge-name-invalid`, `edge-name-script`, `edge-string`, `edge-string-kind`, `httpmethod`,
`httpstatus`, `iban-invalid`, `iban-test`, `language`, `loglevel`, `mimetype`, `port`, `protocol`, `territory`,
`timezone`, `tld` and `useragent` are [tables](../../README.md#table), so
`misc.territory[SE].capital` and `misc.currency[Euro].symbol` select a row; `car`, `creditcard-invalid`, `edge-name`, `edge-name-invalid`, `edge-name-script`, `edge-string`, `iban-invalid` and
`useragent` carry no key or name, so they are drawn from rather than selected in.
`misc.useragent` carries `browser`, `device` and `os` beside the string, and `misc.car` a `make` and a `model`, until an international source replaces them.

## Reserved addresses

Five paths draw addresses set aside for documentation, private networks and local use. No vendor
holds one, and the public internet doesn't route one, though a private address can reach a host on
your own network:

- `misc.ip.documentation`: inside RFC 5737's `192.0.2.0/24`, `198.51.100.0/24` or `203.0.113.0/24`.
- `misc.ip.private`: inside RFC 1918's `10.0.0.0/8`, `172.16.0.0/12` or `192.168.0.0/16`.
- `misc.ip.cidr`: a block inside one of those six ranges, such as `192.168.7.0/24`.
- `misc.ipv6`: inside RFC 3849's `2001:db8::/32`, written as eight groups of one to four digits.
- `misc.mac.local`: a locally administered unicast address, whose first octet's second hex digit is `2`, `6`, `a` or `e`. A device may pick such an address for itself, so it can match a real one.

`documentation` and `private` never end in `.0` or `.255`. `misc.ip` and `misc.mac` draw addresses a real host may
hold; `misc.ip` takes them from `misc.ip.wide4`, an IPv4 address, or `misc.ip.wide6`, an IPv6 address.

## Credit cards, IBANs and BICs

A drawn `misc.creditcard` number or `{iban(CC)}` is valid, not real: it passes the Luhn check or
the IBAN's mod-97 check, and a real card or account may hold it. `{iban(CC)}` also carries the
check digits of the account number in BE, ES, FI and NO, and in SE the IBAN ID of a bank in
Bankinfrastruktur i Sverige's clearing number table. Every other digit is random, so a
checker that looks up a bank code, or the account digits behind an SE IBAN ID, or that checks
a DE or DK account, can still refuse a draw. `misc.creditcard-test` and
`misc.iban-test` draw only numbers published for testing: Stripe's test card for each brand
(`visa`, `mastercard`, `amex`, `discover`, `diners`, `jcb`, `unionpay`) and Stripe's test IBAN for
each of BE, DE, ES, FI, NO and SE, with Danske Bank's fictive example for DK. Each key holds one
number, so there are seven cards and seven IBANs, and `{/misc.creditcard-test[visa]}` always prints
`4242424242424242` and `{/misc.iban-test[SE]}` `SE3550000000054910000003`.

`misc.bic` is a bank identifier code, the code SWIFT assigns a bank. It is valid, not real: it has
the structure ISO 9362 sets, and a real bank may hold the code. A BIC is eight or eleven characters:

- four capital letters of the institution;
- the country code, taken from `misc.territory`;
- two capital letters or digits of location, whose second character is never `0`, `1` or `2`,
  since those mark a test, a passive or a reverse billing BIC;
- a branch of three capital letters or digits, or `XXX` for the primary office, or none.

A checker that looks the code up in SWIFT's register can refuse a draw.

## Invalid IBANs and cards

Two tables hold values a validator should refuse. Their kind is `invalid`, and each row's `breaks`
column says the one rule the value breaks:

- `misc.creditcard-invalid`: each test card of `misc.creditcard-test` twice, once with a wrong Luhn
  check digit and once 20 digits long. Its `brand` column holds the brand.
- `misc.iban-invalid`: each test IBAN of `misc.iban-test` twice, once with wrong check digits and once
  one character short. Its `country` column holds the country code.

A row with the wrong length still has valid check digits, so it fails on the length alone. A row is
drawn from the whole table, so a draw can't be held to one country or brand. To test one country, list its
two values in a field of your own, which draws one of them:
`{ "format": "{iban}", "iban": ["SE3650000000054910000003", "SE685000000005491000000"] }`. `as r` keeps the drawn row:

```sh
echo '{/misc.iban-invalid as r}{r} ({r.country}): {r.breaks}' | fejkdata
```

A national id's invalid values sit beside the id, in its locale: `fi_FI.henkilotunnus-invalid`,
`fr_FR.nir-invalid`, `nb_NO.fodselsnummer-invalid` and `sv_SE.personnummer-invalid`.

## Securities identifiers

`misc.isin` and `misc.cusip` are valid, not real: each passes the check its standard sets, and a
real security may hold the identifier. `misc.isin` is ISO 6166's twelve characters: an ISO 3166-1
alpha-2 code from `misc.territory`, nine random digits or capital letters, and the check digit
`{isin()}` computes. `misc.cusip` is ANSI X9.6's nine characters: eight random digits or capital
letters and the check digit `{cusip()}` computes. A register that looks the identifier up, a
checker that requires a CUSIP's issuer to be registered, or one that reads the national number
inside an ISIN, such as the CUSIP of a US or CA one, can still refuse a draw.

## Registry tables

`misc.httpmethod`, `misc.protocol` and `misc.port` are IANA's registries.
`misc.httpmethod` is the eight methods RFC 9110 defines and PATCH; the register's
other entries, WebDAV and DeltaV among them, do not ship. Its `safe` and
`idempotent` are `true` or `false`, so a Go `bool` reads them, though `--format json`
and `sql` write them as text, a table column carrying no datatype. `misc.protocol`
carries a `number` and a `name`, the keyword itself where the register spells none out,
and selects by either spelling.
`misc.port` is the TCP assignments, rendering the number a port field holds with the
IANA `service` beside it, and selecting by number alone. A draw spans the whole
register, so pin `misc.port[443]` where a fixture needs a port a reader recognises;
it stops at 49150, since IANA doesn't assign anything above it, so an ephemeral source port is
`{int(49152,65535)}`.
`misc.tld` is the root zone's delegated TLDs, keyed with the leading dot
`misc.territory.tld` already carries, `.se`. Its `type` is the register's —
`country-code`, `generic`, `generic-restricted`, `infrastructure` or `sponsored` — and
its `unicode` the form the register displays, `.рф` for `.xn--p1ai` and the key itself
for an ASCII one, which selects the row too, so `misc.tld[.рф]` renders `.xn--p1ai`. A
draw spans the whole zone, `.arpa` and `.zuerich` alike, so pin `misc.tld[.com]` where
a fixture needs one a reader recognises.
`misc.loglevel` is the eight syslog severities, rendering the keyword a configuration
writes, `err` and `info`, keyed by the numerical code a PRI encodes and selectable by
either, so `misc.loglevel[3]` and `misc.loglevel[err]` are one row.
`misc.loglevel.severity` is the name RFC 5424 spells, `Error` beside `err`; it
doesn't select anything; the code and the keyword do.

## Territories

The table is called `territory` because ISO 3166-1 codes territories, not sovereign
states: Greenland and Åland have codes of their own. `misc.territory.sovereign` names the
state a territory belongs to: `DK` for Greenland, `FI` for Åland. A sovereign state names
itself, and so does a territory its source names no state for, such as Western Sahara, `EH`.
`misc.territory[EH].tld` is empty, as the root zone has never delegated `.eh`, so a draw of `misc.territory.tld` is empty once in 241.

## Time zones

`misc.timezone` is every zone tzdb gives a shipped territory, from one apiece for most
of them to dozens for the largest, weighted by the population GeoNames records in each,
so `misc.territory[US].timezone` draws `America/New_York` far more often than
`America/Nome`. It links to `misc.territory`, so `misc.territory[SE].timezone` is
`Europe/Stockholm` and a drawn territory and zone agree. Its `offset` is the zone's
*standard* offset, so do not pair it with a drawn `misc.datetime`: in a zone that
observes DST it is the wrong one half the year, which is what storing a zone name
avoids. A zone tzdb named recently — `Europe/Kyiv`, `America/Ciudad_Juarez` — is
rejected outright by a consumer resolving it against older tzdata, so where the
consumer validates the zone, pin one rather than draw it. There is no `UTC` row, tzdb
giving that name no territory — spell it as the text `"UTC"`.

## Odd names

People assume too much about names. Two tables of edge cases hold names that break such an assumption,
and each row's `breaks` column says which:

- `misc.edge-name`: made-up names a form should accept, such as `Ng`, `Nagy Borbála`, `Solheim, Ingrid`
  and `Ida Null`. Its kind is `invented`. `breaks` holds the false belief the name breaks. No name is
  taken from a person, though a real person may have it. W3C's
  [Personal names around the world](https://www.w3.org/International/questions/qa-personal-names) and
  the articles on names that [awesome-falsehood](https://github.com/kdeldycke/awesome-falsehood)
  lists describe many of these beliefs.
- `misc.edge-name-invalid`: names a validator should refuse, such as an empty name, a name of digits
  and a name with markup. Its kind is `invalid`. `breaks` holds the rule the name breaks.

[`docs/shipped-paths.md`](../shipped-paths.md) lists the kind of every path, and the README's
[Every shipped path](../../README.md#every-shipped-path) says what `invalid` means.

`as n` keeps the drawn row, so the name and what it breaks agree:

```sh
echo '{/misc.edge-name as n}{n} breaks "{n.breaks}"' | fejkdata
```

No other path reads these tables, so no other path draws an odd name. To mix them in at a weight of your own, give a choice the weights:

```json
[
  { "format": "{/en_US.person}", "weight": 9 },
  { "format": "{/misc.edge-name}", "weight": 1 }
]
```

## Names in other scripts

`misc.edge-name-script` holds real names, a handful each in Han, Arabic, Cyrillic, Greek, Hebrew,
Devanagari and Thai, from Wikidata. Its kind is `real`. `script` names the script and `romanized` holds
the name in Latin letters, which `slugify` turns into the local part of an email:

```sh
echo '{/misc.edge-name-script as n}{n} ({n.script}) <{slugify(n.romanized)}@example.com>' | fejkdata
```

## Odd strings

`misc.edge-string` holds strings that often break software, such as `null`, `1/2`, `=1+1`, a zero-width
space, a right-to-left override, an emoji of several code points and an SQL injection. Its kind is
`invented`. Each row has a kind of its own, and `misc.edge-string-kind` selects the rows of one:

```sh
echo '{/misc.edge-string-kind[sql-injection].edge-string}' | fejkdata
```

The kinds are `command-injection`, `emoji`, `file-inclusion`, `human-injection`, `ios`, `japanese-emoticons`, `known-vulnerabilities`, `lookalike`, `lowercase-length`, `numeric`, `ogham`, `quotes`, `reserved`, `right-to-left`, `script-injection`, `scunthorpe`, `server-code-injection`, `special-characters`, `sql-injection`, `terminal-escape`, `trick-unicode`, `two-byte`, `unicode`, `unicode-accents`, `unicode-font`, `unicode-numbers`, `unicode-symbols`, `unicode-union`, `unwanted-interpolation`, `upside-down`, `windows-filenames`, `zalgo`.

Most strings come from the
[Big List of Naughty Strings](https://github.com/minimaxir/big-list-of-naughty-strings), and a few are
written by hand. Some are rude, and some are attack strings, so feed them only to systems you may test.
A few `terminal-escape` strings hold raw escape codes, which change your terminal when printed to it.

`misc.edge-string-control` holds the strings with a tab, a line break, a NUL, or a space at either end.
JSON, `csv` and `pgcopy` carry them as they are, and `tsv` writes a space for a tab or a line break.
