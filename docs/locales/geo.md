# `geo`

The `geo` namespace holds one tree per country under its alpha-2 code: five [linked tables](../../README.md#linked-tables) named alike, and an `address` record binding one locality and drawing its postal code and its street inside it. In every country but `geo.SE` a street has one row per postal code it runs under, with that code in its `postal-code` column, and the record prints the street beside the code of the row it draws. A locale's `address` prints that record, and each of its columns describes the address printed.

| Table | `geo.DE` | `geo.DK` | `geo.EE` | `geo.FI` | `geo.FR` | `geo.LT` | `geo.LV` | `geo.NO` | `geo.SE` | `geo.US` | Weight |
|-------|----------|----------|----------|----------|----------|----------|----------|----------|----------|----------|--------|
| `region` | Land, by code (`BY`) or name | region, by code or name | maakond, by EHAK code (`0037`) or name | maakunta, by code or name | région, by INSEE code (`84`) or name | apskritis, by its code in the Address Register (`10`) or name | novads or state city, by ATVK code (`0051000`) or name | fylke, by code or name | län, by code or name | state, by USPS abbreviation or name; `code` is the FIPS code | population |
| `municipality` | Kreis, by code or name | kommune, by code or name | vald or linn, by EHAK code (`0198`) or name | kunta, by code or name, with its `swedish-name` | département, by code (`2A`) or name | savivaldybė, by its code in the register (`13`) or name | pagasts or pilsēta, by ATVK code (`0048460`) or name | kommune, by code or name | kommun, by code or name | county, by FIPS code or name | population |
| `locality` | place name within a Kreis, by code: every one with a street and an accuracy, GeoNames' measure of how exactly it knows the point | postdistrikt, by name: every one with a street address in Danmarks Adresseregister | asustusüksus, or a linn whole, by EHAK code (`0784`): every one with a street in the address data | postitoimipaikka, by name, with its `swedish-name`: every one with a street in Posti's basic address file under a normal postinumero with residents | commune, by INSEE code (`75056`): every one with people and a street in the Base Adresse Nationale | gyvenamoji vietovė, by its code in the register (`31003`): every one with an address on a street | pilsēta or ciems, by its code in the State Address Register (`100003003`): every one with an address on a street | poststed, by name: every one with a street address in Kartverket's register | postort, by name; [`geo-se.py`](../../data-import/geo-se.py)'s `localities` picks the candidates, and one with no street is dropped | incorporated place, by GEOID or name; Hawaii has none | DE: the population of the Gemeinde of its name, else a share of what its Kreis has left, by postal codes, as [below](#german-places); DK and NO: the kommune's population, shared out over its postdistrikter or poststeder by their addresses; EE, LT and LV: its population, with [exceptions](#estonian-places); FI: its postinumerot's residents; FR: the commune's population; SE: tätort population, the kommun's where the postort names it, the småort's where one holds the postort's centre, else 200; US: place population |
| `postal-code` | Postleitzahl, one row per place it holds: every one a shipped place holds | postnummer with a street address, by code | sihtnumber, one row per place it holds | normal postinumero with a street and residents, by code | code postal, one row per commune it holds | pašto kodas, written `LT-04339`, one row per place it holds | pasta indekss, written `LV-1050`, one row per place it holds | postnummer with a street address, by code | postnummer with street delivery, by code | ZCTA, by code | DE: one; DK, EE, FR, LT, LV and NO: addresses; FI: residents in Statistics Finland's Paavo; SE: one; US: address ranges |
| `street` | street name from OpenStreetMap, per place the tenth its source lists most often, at least ten, or all it has, one row per Postleitzahl | street name, every one in Danmarks Adresseregister, one row per postnummer | street name, every one that ends in a kind of street, such as `tn` or `tee`, one row per sihtnumber | street name, every one [`geo-fi.py`](../../data-import/geo-fi.py)'s `street_name` accepts that runs under a postinumero with residents, with its `swedish-name`, one row per postinumero | street name, per commune the tenth with most addresses, at least ten, or all it has, one row per code postal | street name, every one with a numbered address, one row per pašto kodas | street name, every one with a numbered address, one row per pasta indekss | street name, every one [`geo-no.py`](../../data-import/geo-no.py)'s `street_name` accepts, one row per postnummer | gatunamn, every one [`geo-se.py`](../../data-import/geo-se.py)'s `street_name` accepts | street name, per place the quarter with most address ranges, at least ten, one row per ZCTA | DE: one; DK, EE, FR, LT, LV and NO: addresses under the row's postal code; FI: ranges in Posti's basic address file under the row's postal code; SE: segments; US: address ranges under the row's postal code |

## Across countries

What ports across countries is the five table names, their `name` column, selection by name, and the `address` record's columns: `street`, `street-number`, `postal-code`, `locality`, `municipality` and `region`. The record's `region` is a US state's abbreviation, and elsewhere the region's name. A locality in `geo.DE`, `geo.EE`, `geo.FR`, `geo.LT` or `geo.LV` is selected by its code alone, since place names repeat. Every other column of a table is the country's own, `code` on a Swedish region but `abbr` on a US one.

## Danish places

`da_DK.address` prints `geo.DK.address`, such as `Vestergade 12\n8000 Aarhus C`. A postdistrikt such
as `København K` holds many postnumre. A kommune's `code` is four digits, `0101`, as the address register
writes it, and a region's is `1084`, as DAGI, the register of Denmark's divisions, writes it. Christiansø ships no place: its addresses lie in the
postdistrikt Gudhjem, on Bornholm. A Danish street sits under each postdistrikt where it has an address, as one row for each postnummer its addresses
there carry, and `{/geo.DK.address}` prints the street beside the postnummer of the row it draws.

## Estonian places

`et_EE.address` prints `geo.EE.address`, such as `Sarapuu tn 70\n76901 Tabasalu alevik`. A delivery letter
is written in lower case, as in `2b`. A postal code and a street weigh their addresses in the Land and Spatial
Development Board's address data. A region, a municipality and a locality weigh their people in Statistics Estonia's
census of 31 December 2021: a locality its own count, and a municipality and a region the counts of every settlement
in them. The census withholds a count under three, which weighs 2. Four localities formed since the census weigh
estimates, a language model's guesses of their people: Keskküla, Kohtla-Uueküla, Koplimetsa küla and Raadi alev. A region, a municipality and a locality are selected by their four-digit code in EHAK, the
board's classification of Estonia's divisions.
A locality is an asustusüksus: a küla, an alevik, an alev or a linn inside a vald. A linn that governs itself is one
locality under its own code, and its linnaosad are no places, so Tallinn is `0784` whole. A street's name ends in its
kind, written as the address data writes it: `tn`, `mnt` and `pst` for tänav, maantee and puiestee, and `tee`, `allee`,
`põik`, `väljak` and `plats` in full. Most külad have no street: an address there is a farm's name, such as `Antsu`. A
locality with no street is left out, which leaves 1,131 localities holding 78% of the addresses, and leaves out four
island municipalities whole: Kihnu, Muhu, Ruhnu and Vormsi. A letter to a küla names its vald and its maakond, which
the record's `municipality` and `region` columns hold. An Estonian street sits under each locality where it has an
address, as one row for each sihtnumber its addresses there carry, and `{/geo.EE.address}` prints the street beside the
sihtnumber of the row it draws. A program showing the places credits "Haldus- ja asustusjaotus: Maa- ja Ruumiamet 01.11.2026" and "Source:
Statistics Estonia", and passes the population columns on under [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/), as
[DATA-LICENSES.md](../../DATA-LICENSES.md) describes.

## Finnish places

`fi_FI.address` prints `geo.FI.address`, such as `Huvilakatu 34\n00700 Helsinki`. A delivery letter
is written in lower case, as in `12a`. Posti's files hold no street on Åland, so Åland ships no place. Posti
writes a postitoimipaikka in capitals, `HEINOLA KK`, and `geo.FI` writes it as a place name, `Heinola kk`.
A kunta's `code` is three digits, `091`, and a maakunta's two, `01`, as Statistics Finland writes them.
A postitoimipaikka, a kunta and a street each have a `swedish-name`. A postitoimipaikka's is the Swedish name
Posti gives its postinumerot most often, written as a place name, such as `Helsingfors` for `Helsinki`. A kunta's is
Statistics Finland's, such as `Åbo` for `Turku`. A street's is the one Posti gives it most often in its
postitoimipaikka, such as `Nylandsvägen` for `Uudenmaantie`. Where the source gives none, `swedish-name` holds the
Finnish name. A Finnish street sits under each postitoimipaikka where Posti lists it, as one row for each
postinumero with residents that Posti lists it under, and `{/geo.FI.address}` prints the street beside the postinumero
of the row it draws. A row weighs the street's ranges under its postinumero.

## French places

`fr_FR.address` prints `geo.FR.address`, such as `12 Rue du Sapin\n14490 Balleroy-sur-Drôme`. A region is a
région, a municipality a département, and a locality a commune, selected by its INSEE code: `{/geo.FR.locality[2A004]}`
prints `Ajaccio`. The names, the divisions and each commune's population are those of
[INSEE](https://www.insee.fr/fr/statistiques/8680726)'s legal populations of 2023, counting the people whose usual home
is in the commune. The postal codes are the ones the [Base Adresse Nationale](https://adresse.data.gouv.fr/) files a
commune's addresses under, each weighted by its addresses there. Both sources file Paris, Lyon and Marseille by
arrondissement. `geo.FR` holds each as one commune, `75056`, `69123` and `13055`, with all its arrondissements' people
and postal codes, as a letter addresses `75011 Paris`. A commune with no people, or with no address under a postal code,
ships no place. INSEE's file leaves out Mayotte and the overseas collectivities, such as Saint-Pierre-et-Miquelon, so
they ship none either. A région overseas keeps its own time zone, in its `timezone` column.

A street is a street name that the Base Adresse Nationale holds for a commune, with an address that has
a house number of 1 to 9999. A name that [`geo.py`](../../data-import/geo.py)'s `cleanly_written` refuses, such as an
empty one, is left out. A commune ships the tenth of its street names with most addresses, at least ten, or all of them
where it has fewer. A commune with no street ships no place. Paris, Lyon and Marseille hold their arrondissements'
streets together. A street is one row for each postal code those addresses carry, weighted by the ones under that code,
and `{/geo.FR.address}` prints the street beside the postal code of the row it draws.

A street number runs from 1 to 9999. One, two, three and four digits are each drawn in the share of the Base Adresse
Nationale's addresses that have as many. About one in twenty-five ends in ` bis`, as theirs do. A `ter`, a `quater` or a
letter is never drawn. The number doesn't depend on the street.

## German places

`de_DE.address` prints `geo.DE.address`, such as `Dorfstraße 12\n01945 Tettau`. The places and postal codes are
[GeoNames](https://www.geonames.org/)' Postleitzahlen. A region is a Land, a municipality a Kreis, and a locality a place
name within a Kreis. A locality's `code` is its Kreis's `code` and its name in ASCII, with umlauts and ß written out, as
`12066-tettau`, so a refresh of GeoNames' file leaves it where it was. Two villages of one name in a Kreis are one locality, at the mean of their points. A Kreis takes its name from Destatis' [Gemeindeverzeichnis](https://www.destatis.de/DE/Themen/Laender-Regionen/Regionales/Gemeindeverzeichnis/_inhalt.html) of the end of 2025, matched by its code. What follows a comma is dropped, and the kind of Kreis goes before the name unless the name says it already: `Landkreis Traunstein`, `Kreis Dithmarschen`, `Stadtkreis Stuttgart` and `Kreisfreie Stadt Salzgitter`, but `Heidekreis`, `Rhein-Kreis Neuss`, `Region Hannover` and `Städteregion Aachen`. A program showing a Kreis's name or a `population` credits "© Statistisches Bundesamt (Destatis), 2026", names the licence [Datenlizenz Deutschland – Namensnennung 2.0](https://www.govdata.de/dl-de/by-2-0) (`dl-de/by-2-0`), links it, and says that the kind is added to a Kreis's name, that what follows a comma is dropped, and that a place's weight is Destatis' count of its Gemeinde's people or a share of what its Kreis has left. All of Hamburg and of Berlin is one place each, as a letter addresses it. GeoNames gives each place an
accuracy, its measure of how exactly it knows the point. A row without one is mostly a firm's or an office's own
Postleitzahl and ships no place. Jungholz, which is Austrian, ships none either. GeoNames publishes no population, so the
people come from the Gemeindeverzeichnis, whose Gemeinde lines count them on 31 December 2025, by the 2022 census. A Gemeinde is
a town or village with its own council, and a Kreis is a group of them. A Kreis weighs the people of its Gemeinden and a Land the sum of its Kreise's.

A locality weighs the people of the Gemeinde of its name in its Kreis, and Gemeinden of one name add up. A Gemeinde's
name is what comes before its first comma or slash: `Trostberg, Stadt` is Trostberg and `Bautzen / Budyšin, Stadt` is Bautzen.
A place whose name has the bracket too, as `Reinfeld (Holstein)` does, matches a Gemeinde of that name; any other place
matches it without the bracket, so `Naumburg (Saale), Stadt` is the Gemeinde of Naumburg. 95% of Germany's people live in a
Gemeinde that has a place of its name. A place without a Gemeinde of its name, such as an Ortsteil, a village within a
Gemeinde, shares by its postal codes what its Kreis has left once the people of the places that have one are taken away. A
Kreis with no such place has nowhere to share its remaining people, so the localities add up to 0.4% fewer people than the
Kreise. Every place weighs at least one.

The streets are [OpenStreetMap](https://www.openstreetmap.org/)'s, as
[OpenPLZ](https://www.openplzapi.org/) extracts them. The extract gives each street its postal code and its Gemeinde, and
its borough and suburb where OpenStreetMap maps one. A street lies in a place that its postal code names in the Gemeinde's
Kreis. Where the postal code names several, it lies in the one that bears the suburb's name, the borough's or the
Gemeinde's, the first of them that fits. So `Bahnhofstraße` in Reinfeld lies in `Reinfeld (Holstein)`. A street that fits no
place is left out. The extract writes `Straße` as `Str.`, and `geo.DE.street` spells it out again. A name with a quotation
mark, a bracket, a colon or a mark that joins two names, such as a slash or a dash between spaces, is left out. So is a
mapper's note such as `ohne Namen`, and a cycle route, an access road or a numbered section of a road.

A place ships a tenth of its street names, at least ten, or all of them where it has fewer. The names the extract lists
most often in the place come first, as a street has a row for each postal code, borough and suburb it crosses. The names
held by the largest number of places in Germany come next. A name that makes the cut ships with each postal code it runs
under in the place, as one row each, and the address prints the code of the row it drew. The extract counts no
addresses, so each row is drawn as often as another, and a name under three postal codes is drawn three times as
often as one under a single code. A place with no street ships no place. That leaves 11,387 of the 13,110 places
GeoNames has an accuracy for, holding 98.7% of the people, and 8,054 of their 8,173 postal codes.

A program showing a street credits "© OpenStreetMap contributors", names the licence
[Open Database License 1.0](https://opendatacommons.org/licenses/odbl/1-0/) (ODbL), and links it. A database made from
`geo.DE.street` stays under the ODbL. A house number is drawn, not read from a source, and the weights of its lengths are estimates.

## Latvian places

`lv_LV.address` prints `geo.LV.address`, such as `Strautu ceļš 32\nJelgava, LV-3001`: the postal code follows the
locality after a comma, as the Universal Postal Union's guide to Latvian addresses writes it. A postal code and a street weigh
their addresses in the State Land Service's State Address Register: a building is one address, and each apartment in
it one more. A region, a municipality and a locality weigh their people at the start of 2026, as the Central
Statistical Bureau's experimental table RIG010 counts them. The table writes a count of one to ten as 5. A ciems the
table doesn't count, one in thirty, shares, by its addresses, the people of its pagasts that the table counts under no
ciems, with the houses outside every ciems. The register holds no level above the novads, so a region is a novads or one of the seven state cities,
such as Rīga. A municipality is a pagasts or a pilsēta, and a locality a pilsēta or a ciems: a pilsēta is both, and a
state city all three. A name is written as the register writes it, `Talsu nov.` and `Abavas pag.`. A region and a
municipality keep their seven-digit codes in ATVK, the classification of Latvia's territories. A ciems has none, so a
locality keeps its nine-digit code in the register. An address on a street is a house number, and one straight under a
ciems or a pagasts is a house's name, such as `Riņņi`. A locality with no numbered address on a street is left out,
which leaves 819 localities holding 83% of the addresses, and leaves out 141 pagasti whole. A house number may end in a
capital letter, as in `4A`; a korpuss, as in `195 k-1`, is never drawn. A Latvian street sits under each locality where
it has a numbered address, as one row for each pasta indekss its addresses there carry, and `{/geo.LV.address}` prints
the street beside the pasta indekss of the row it draws. A program showing the places credits "Izmantoti Valsts adrešu reģistra informācijas
sistēmas dati" and "Centrālā statistikas pārvalde, Oficiālās statistikas portāls", links [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) and says the data was changed, as
[DATA-LICENSES.md](../../DATA-LICENSES.md) describes.

## Lithuanian places

`lt_LT.address` prints `geo.LT.address`, such as `Pramonės g. 30\nLT-17107 Šalčininkai`: the postal code stands left
of the locality, after `LT-`, as the Universal Postal Union's guide to Lithuanian addresses writes it. A postal code and
a street weigh their addresses in the Centre of Registers' Address Register: an address is one, and each of the premises
at it, such as an apartment, one more. A municipality weighs its residents at the start of 2026, as the State Data Agency's
table M3010202 counts them, and a region its municipalities'. The table counts no locality, so a locality weighs its
share, by its addresses, of its municipality's residents. A region is an apskritis, a municipality a savivaldybė, and a locality a
gyvenamoji vietovė, such as a miestas, a kaimas or a viensėdis. Each keeps its code in the register, `10` for
Vilniaus apskritis, `13` for Vilniaus miesto savivaldybė and `31003` for Vilnius. The register names an apskritis and a
savivaldybė in the genitive, `Vilniaus`, so `geo.LT` names each with its kind. A locality keeps its nominative name. A
street's name ends in the short form of its kind, as an address writes it: `g.` for gatvė, `pr.` for prospektas, `al.`
for alėja, `tak.` for takas. An address in a small kaimas is a number with no street. A locality with no street is left
out, which leaves 7,066 localities holding 97% of the addresses, in all sixty municipalities. A letter to a locality
that is not its municipality's seat names the municipality after the postal code. The record's `municipality` column
holds that name. A house number may end in a capital letter, as in `17A`; a korpusas is never drawn. The register's files
hold no point, so a Lithuanian locality has no `lat` or `lon`. A Lithuanian street sits under each locality where it
has a numbered address, as one row for each pašto kodas its addresses there carry, and `{/geo.LT.address}` prints the
street beside the pašto kodas of the row it draws. A program showing the places credits "VĮ Registrų centras, Adresų registras" and "Valstybės duomenų agentūra", links
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) and says the data was changed, as
[DATA-LICENSES.md](../../DATA-LICENSES.md) describes.

## Norwegian places

`nb_NO.address` prints `geo.NO.address`, such as `Thorstein Stenbeks vei 65\n3613 Kongsberg`.
Svalbard has no kommune in Statistics Norway's classification, so it ships no place.
Kartverket's register spells a poststed in capitals, `MO I RANA`, and `geo.NO` writes it as a
place name, `Mo i Rana`. A kommune or fylke that has an official name in more than one language,
such as `Trondheim - Tråante`, ships the Norwegian one, `Trondheim`, which Kartverket writes.
Kommuner that share a name keep Statistics Norway's fylke in brackets, `Herøy (Nordland)` and
`Herøy (Møre og Romsdal)`, so each name selects one. A Norwegian street sits under each poststed
where it has an address, as one row for each postnummer its addresses there carry, and
`{/geo.NO.address}` prints the street beside the postnummer of the row it draws.

## Swedish places

`geo.SE.region[Skåne län].municipality` draws a kommun in Skåne, `geo.SE.locality[Lund].street` a street in Lund.

Do not assert that a Swedish street lies in its postort: GeoNames gives a postal code a point and a postort no area, so the import places each road segment by distance, leaning towards the postort a tätort is named after, and a street may sit under a neighbouring one.

## US places

`geo.US.region[IL].locality[Springfield]` settles which Springfield. The US places come
from the incorporated places that hold most of some postal code's land: a tenth of them,
drawn with odds by population, every state capital but Honolulu, and every place of
100,000 or more. A smaller city may be missing, so look one up in
[`locality.tsv`](../../data/geo/US/locality.tsv) before selecting it. A region row
carries its `timezone`, the state's predominant zone, and a locality its `lat` and
`lon`. A US street sits under each place where it has an address range, as one row for
each ZCTA its ranges there carry, and `{/geo.US.address}` prints the street beside the
ZCTA of the row it draws.
