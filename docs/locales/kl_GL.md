# `kl_GL`

`kl_GL`, Greenlandic (Kalaallisut), carries `cpr`, `first-name`, `individ`, `last-name`, `person`, `sex` and `title`, built like [`da_DK`'s](da_DK.md):
`kl_GL.sex` is `arnaq` and `angut`, and `kl_GL.title` is `dr.` and `prof.`, drawn whatever the sex. `{/kl_GL.person}` renders e.g. `Nuka Petersen`.

`first-name` and `last-name` hold each name that more than 24 people bear in Greenland, each weighted by its bearers in 2026, from
[Statistics Greenland](https://bank.stat.gl)'s tables NAXT5 and NAXT1. The first names carry the sex of their bearers. A name borne
by fewer people is in neither table, so each holds the commoner names alone: 458 first names under a sex and 261 last names.
The register's placeholder `Ikke-navngivet`, Danish for a person not yet named, is left out. Many names are Danish, such as `Hans`
and `Petersen`, since Danish names are common in Greenland. `kl_GL.sex` carries the people of Greenland on 1 January 2026 from the table
BEXSTA. A program showing these counts credits "Source: Statistics Greenland".

## CPR number

Greenland uses Denmark's CPR register, so `kl_GL.cpr` draws a number as [`da_DK.cpr`](da_DK.md#cpr-number)
does: `ddmmyy-ssss`, with the check digit that the CPR office's modulus 11 rule asks for, and not synthetic, so
it may be a living person's. The age shares are Denmark's, since fejkdata holds none for Greenland. To make a
number agree with a sex, bind `kl_GL.sex` as `s` and read `kl_GL.cpr.birth`, then `{cpr(s.individ.digit)}`, as the
[Danish template](da_DK.md#cpr-number-matched-to-a-sex) does.
