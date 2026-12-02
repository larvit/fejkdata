# `kl_GL`

`kl_GL`, Greenlandic (Kalaallisut), carries `first-name`, `last-name`, `person`, `sex` and `title`, built like [`da_DK`'s](da_DK.md):
`kl_GL.sex` is `arnaq` and `angut`, and `kl_GL.title` is `dr.` and `prof.`, drawn whatever the sex. `{/kl_GL.person}` renders e.g. `Nuka Petersen`.

`first-name` and `last-name` hold each name that more than 24 people bear in Greenland, each weighted by its bearers in 2026, from
[Statistics Greenland](https://bank.stat.gl)'s tables NAXT5 and NAXT1. The first names carry the sex of their bearers. A name borne
by fewer people is in neither table, so each holds the commoner names alone: 458 first names under a sex and 261 last names.
The register's placeholder `Ikke-navngivet`, Danish for a person not yet named, is left out. Many names are Danish, such as `Hans`
and `Petersen`, since Danish names are common in Greenland. `kl_GL.sex` carries the people of Greenland on 1 January 2026 from the table
BEXSTA. A program showing these counts credits "Source: Statistics Greenland".
