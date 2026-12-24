# `sv_AX`

`sv_AX`, Swedish on Åland, carries `first-name`, `henkilotunnus`, `last-name`, `person`, `phone`, `phone-fixed`, `phone-mobile`, `sex` and `title`. `sv_AX.sex` is `kvinna` and `man`, and `sv_AX.title` is `dr` and `prof`, with weights of ours. `{/sv_AX.person}` renders e.g. `Ragnar Sjöblom`.

## Åland names

The counts are those of Ålands statistik- och utredningsbyrå (ÅSUB) on 31 December 2025. `first-name` holds 218 female and 233 male first names, and `last-name` 205 last names. ÅSUB publishes the first names that 50 people or more bear, with no sex, and the 50 commonest last names, beside the commonest ones of each municipality. Every other name is a language model's recall of names common on Åland, and its count is an estimate, never above the smallest published count of its list.

A first name's sex is that of ÅSUB's sheet of the 50 commonest women's or men's names that lists it, and ours for the rest. A last name that only a municipality's list holds counts its bearers in those municipalities alone.

A program showing these names credits "Källa: ÅSUB" under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) and states that the recalled names and their counts are estimates.

`sv_AX.sex` carries Åland's population on 31 December 2025 from ÅSUB's table BE001, with the same credit.

## Åland phone numbers

A fixed number is under area code 018, Åland's, with a subscriber number of 5 to 7 digits opening with 2 to 8, as [Traficom's numbering regulation 32 V/2025](https://www.traficom.fi/sites/default/files/media/regulation/M_32_V_2025.pdf) gives for the area. A mobile number is Finland's, as `fi_FI.phone-mobile` draws it: see [`fi_FI`](fi_FI.md#finnish-phone-numbers). `sv_AX.phone` draws ten mobile numbers for each fixed one. A drawn number may be a living person's.

## Åland henkilötunnus

`sv_AX.henkilotunnus` is `fi_FI.henkilotunnus`, drawn with the individual numbers 900 to 999, which DVV doesn't issue to anyone: see [`fi_FI`](fi_FI.md#henkilötunnus).
