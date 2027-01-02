# `kl_GL`

`kl_GL`, Greenlandic (Kalaallisut), carries `cpr`, `first-name`, `individ`, `last-name`, `person`, `phone`, `phone-fixed`, `phone-mobile`, `sex` and `title`, built like [`da_DK`'s](da_DK.md):
`kl_GL.sex` is `arnaq` and `angut`, and `kl_GL.title` is `dr.` and `prof.`, drawn whatever the sex. `{/kl_GL.person}` renders e.g. `Ib Zeeb`.

`first-name` and `last-name` hold the names of [Statistics Greenland](https://bank.stat.gl)'s tables NAXT5 and NAXT1, each weighted
by its bearers in 2026. A table gives a count only where more than 24 people bear the name, and NAXT5 counts each sex apart.
A name with no count is left out, so a first name has a row for each sex that more than 24 people bear it under.
`first-name` has 458 rows for 454 names, and `last-name` has 261. Two names with a count are left out too: the register's
placeholder `Ikke-navngivet`, Danish for a person not yet named, and the surname `Uitsatikitsek'`, which ends in an apostrophe.
`kl_GL.sex` carries the people of Greenland on 1 January 2026 from the table BEXSTA. A program showing these names or counts
credits "Source: Statistics Greenland".

## CPR number

Greenland uses Denmark's CPR register, so `kl_GL.cpr` draws a number as [`da_DK.cpr`](da_DK.md#cpr-number)
does: `ddmmyy-ssss`, with the check digit that the CPR office's modulus 11 rule asks for. The CPR office publishes no
test series, so a number may be a living person's. The age shares are Denmark's, since fejkdata doesn't hold any for Greenland. To make a
number agree with a sex, bind `kl_GL.sex` as `s` and read `kl_GL.cpr.birth`, then `{cpr(s.individ.digit)}`, as the
[Danish template](da_DK.md#cpr-number-matched-to-a-sex) does.

## Greenlandic phone numbers

`kl_GL.phone` is a mobile number ten times as often as a fixed one, in the national form, such as `24 12 55` for a mobile and `34 12 55` for a fixed number. Its `national` field is that form, and its `international` field writes it with the country code, such as `+299 24 12 55`.

Greenland has no area codes or trunk prefix, so every number has six digits. A mobile number starts with 2, 4 or 5, and a fixed number with 3, 6, 8 or 9. These are ranges of Tele-Post's numbering plan, as the [ITU published it](https://www.itu.int/dms_pub/itu-t/oth/02/02/T02020000560002PDFE.pdf) on 29 August 2017.

A number is valid, not real: it lies in a range of the plan, and a real subscriber may hold it. So don't call or text a drawn number.

`kl_GL.phone-mobile` draws a mobile number and `kl_GL.phone-fixed` a fixed one, each in the national form. A bound number reads `national` and `international`. A bound `phone-mobile` or `phone-fixed` also reads `e164`, such as `+299241255`, and `national-number`, such as `241255`, as the [README](../../README.md#every-shipped-path) defines them.
