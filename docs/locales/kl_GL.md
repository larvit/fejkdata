# `kl_GL`

`kl_GL`, Greenlandic (Kalaallisut), carries `cpr`, `first-name`, `individ`, `last-name`, `person`, `sex` and `title`, built like [`da_DK`'s](da_DK.md):
`kl_GL.sex` is `arnaq` and `angut`, and `kl_GL.title` is `dr.` and `prof.`, drawn whatever the sex. `{/kl_GL.person}` renders e.g. `Ib Zeeb`.

`first-name` and `last-name` hold the names of [Statistics Greenland](https://bank.stat.gl)'s tables NAXT5 and NAXT1, each weighted
by its bearers in 2026. A table counts a name only where more than 24 people bear it, and NAXT5 counts a sex apart, so
`first-name` lists a name under each sex where more than 24 people of that sex bear it. A rarer name is in neither table.
`first-name` has 458 rows, one per name and sex, for 454 names, and `last-name` has 261. Two labels are left out: the register's placeholder
`Ikke-navngivet`, Danish for a person not yet named, and the surname `Uitsatikitsek'`, which ends in an apostrophe. `kl_GL.sex`
carries the people of Greenland on 1 January 2026 from the table BEXSTA. A program showing these names or counts credits
"Source: Statistics Greenland".

## CPR number

Greenland uses Denmark's CPR register, so `kl_GL.cpr` draws a number as [`da_DK.cpr`](da_DK.md#cpr-number)
does: `ddmmyy-ssss`, with the check digit that the CPR office's modulus 11 rule asks for. The CPR office publishes no
test series, so a number may be a living person's. The age shares are Denmark's, since fejkdata holds none for Greenland. To make a
number agree with a sex, bind `kl_GL.sex` as `s` and read `kl_GL.cpr.birth`, then `{cpr(s.individ.digit)}`, as the
[Danish template](da_DK.md#cpr-number-matched-to-a-sex) does.
