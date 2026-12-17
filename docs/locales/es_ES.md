# `es_ES`

`es_ES`, Spanish, carries `dni`, `first-name`, `last-name`, `person`, `sex` and `title`. `es_ES.sex` is `mujer` and `hombre`, and `es_ES.title` is `Dr.` for a man and `Dra.` for a woman. `{/es_ES.person}` renders e.g. `Patricia Serra de León`.

## Spanish names

The first names are those of INE's file of the people of each sex bearing each name on 1 January 2025, `nombres_por_edad_media.xlsx`, and the last names those of `apellidos_frecuencia.xls`, the people bearing each name as their first surname on the same day. `first-name` holds 29,683 female and 28,738 male first names, each borne by at least 22 people, and `last-name` 58,922 last names, each borne by at least 34. A compound name, such as `María Carmen`, is one name. A Spaniard carries two surnames, so `es_ES.person` draws two from the same table.

INE writes names in capitals without accents. The import capitalises each word, keeps `de`, `del`, `la`, `las`, `los`, `y` and `i` in lower case before another word, and adds an accent or a diaeresis to a word where Wikidata's people of Spanish citizenship mostly write it, among the words 200 people or more bear. A rarer word prints as INE writes it.

A program showing these names credits "Elaboración propia con datos extraídos del sitio web del INE: www.ine.es" and states that they are INE's counts of 1 January 2025, published on 23 April 2026, under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

`es_ES.sex` carries Spain's population on 1 January 2025 from Eurostat's table `demo_pjan`. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 16 December 2026" and links the licence [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

## Spanish DNI

`es_ES.dni` is a number of a Spanish national identity card, the *Documento Nacional de Identidad* (DNI): 8 digits and a check letter, such as `62970552W`. The letter is the one at the number's remainder modulo 23 in `TRWAGMYFPDXBNJZSQVHLCKE`, as the [Interior Ministry's page on the check digit](https://web.archive.org/web/20261120012741/https://www.interior.gob.es/opencms/es/servicios-al-ciudadano/tramites-y-gestiones/dni/calculo-del-digito-de-control-del-nif-nie/) states. The eight digits are drawn evenly.

A number drawn here may be a living person's. No issuer was found to publish a series of numbers for tests, or a series it never issues. A DNI holds no date or sex. It does not draw the NIE numbers of foreigners, which open with `X`, `Y` or `Z`.

`{dni()}` writes the check letter over the last 8 digits emitted, and fewer digits read as if zeros came first, so your own template can build a number:

```json
{ "format": "{digits(8)}{dni()}" }
```

Renders e.g. `62970552W`.
