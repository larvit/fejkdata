# `is_IS`

`is_IS`, Icelandic, carries `first-name`, `last-name`, `person`, `sex` and `title`. `is_IS.sex` is `kona` and `karl`, and `is_IS.title` is `dr.` and `prófessor`, drawn whatever the sex. `{/is_IS.person}` renders e.g. `Guðný Þórðardóttir`.

`first-name` holds the commonest 101 men's names and the commonest 101 women's, each with the count that [Statistics Iceland](https://statice.is) published for the people living in Iceland on 1 January 2023 (CC BY 4.0), and more names without a published count. A program showing the first names credits "Source: Statistics Iceland". A name spelt in several ways is one row in the tables, and `first-name` keeps its first spelling with the whole count: `Ólafur` weighs 2743 and `Olav` isn't a row. Statistics Iceland publishes no count of a name below its commonest, so every other first name is a language model's recall of a name common in Iceland. The commoner ones are ranked from 102, each weighing the smallest published count times 101 over its rank, and the rarer ones share one weight. These weights are estimates. `Blær` is a name of both sexes and has a row under each. `first-name` has 409 rows for 408 names.
`is_IS.sex` carries Iceland's population on 1 January 2025 from Eurostat's table `demo_pjan`. A program showing the sex counts credits "Source: Eurostat".

## Icelandic last names

Most Icelanders bear a last name made of their father's first name, not a family's: `Jónsson` is a son of a man called `Jón`, and `Jónsdóttir` a daughter of one. No open file counts these, so `last-name` holds a language model's recall of 120 last names ending in `son`, each with its `dóttir` form. The commoner ones are ranked, each weighing 100000 over the square root of its rank, and the rarer ones share one weight. These weights are estimates too.

`last-name` links to `sex`, so a man bears a name ending in `son` and a woman the same name ending in `dóttir`, and the two share one weight. The `dóttir` form replaces `son` with `dóttir`, as `Árnason` and `Árnadóttir`. One name spells the father's genitive in full: `Sigurðsson` and `Sigurðardóttir`. A last name that is a family's, such as `Blöndal`, isn't drawn.
