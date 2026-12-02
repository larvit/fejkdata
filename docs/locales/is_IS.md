# `is_IS`

`is_IS`, Icelandic, carries `first-name`, `last-name`, `person`, `sex` and `title`. `is_IS.sex` is `kona` and `karl`, and `is_IS.title` is `dr.` and `prófessor`, drawn whatever the sex. `{/is_IS.person}` renders e.g. `Guðrún Sigurðardóttir`.

`first-name` holds, with the counts [Statistics Iceland](https://statice.is) published for the people living in Iceland on 1 January 2023 (CC BY 4.0), the commonest 101 men's names and the commonest 101 women's, and more names without a published count. A program showing the first names credits "Source: Statistics Iceland". A name spelt in several ways is one row in the tables, and `first-name` keeps its first spelling with the whole count: `Ólafur` weighs 2743 and `Olav` isn't a row. Statistics Iceland publishes no count of a name below its commonest, so every other first name is a language model's recall of a name common in Iceland. The commoner ones are ranked, each weighing the smallest published count times 101 over its rank, counted on from 102, and the rarer ones share one weight. These weights are estimates. `Blær` is a name of both sexes and has a row under each. `first-name` has 409 rows for 408 names.
`is_IS.sex` carries Iceland's population on 1 January 2025 from Eurostat's table `demo_pjan`. A program showing the sex counts credits "Source: Eurostat".

## Icelandic last names

Most Icelanders bear a last name made of their father's name, not a family's: `Jónsson` is a son of `Jón`, and `Jónsdóttir` a daughter. No open file counts these, so `last-name` holds a language model's recall of 120 fathers' names. The commoner ones are ranked, each weighing 100000 over the square root of its rank, and the rarer ones share one weight. These weights are estimates too.

`last-name` links to `sex`, so a man bears a name ending in `son` and a woman its daughters' form, ending in `dóttir`, and the two share the father's name's weight. A daughters' form is the father's name with its `son` replaced by `dóttir`, as `Árnason` and `Árnadóttir`. Three names change a letter or spell the genitive in full: `Sigurðardóttir`, `Magnúsdóttir` and `Sigfúsdóttir`. A last name that is a family's, such as `Blöndal`, isn't drawn.
