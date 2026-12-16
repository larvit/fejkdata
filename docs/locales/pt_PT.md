# `pt_PT`

`pt_PT`, Portuguese as written in Portugal, carries `first-name`, `last-name`, `nif`, `person`, `sex` and `title`. `pt_PT.sex` is `mulher` and `homem`, and `pt_PT.title` is `Arq.`, `Dr.`, `Eng.` and `Prof.` for a man and `Arq.ª`, `Dr.ª`, `Eng.ª` and `Prof.ª` for a woman. A title's share is an estimate. `{/pt_PT.person}` renders e.g. `Marcos Andrade`.

## Portuguese tax numbers

`pt_PT.nif` is a número de identificação fiscal (NIF), the tax number Portugal's forms ask a person for: 9 digits, such as `269491880`. Its first digit is 1, 2 or 3, which persons hold. The last is a check digit: the first eight digits are weighted 9 down to 2 and summed, and the check digit is 11 less that sum mod 11, or 0 where that gives 10 or 11. python-stdnum's `pt.nif` checks it so.

No series of test numbers was found, so a drawn NIF is valid and may be a living person's.

## Portuguese names

A first name is one of two kinds. The first kind is the names counted by Portugal's registry institute, the Instituto dos Registos e do Notariado (IRN). It publishes the 20 names of each sex registered most in each year from 2017 to 2023. A name's weight is the sum of its counts over the years that list it. These count the names registered then, not the names people bear today, so `Santiago` weighs more than `António`. Every other first name, and every last name, is a language model's recall of a name common in Portugal. Its count is an estimate.

`person` holds one last name, though the Portuguese usually carry two or more. `{/pt_PT.last-name.name unique 2 joined ' '}` draws two, such as `Anjos Ceia`.

A program showing or passing on the first-name counts credits "Source: Instituto dos Registos e do Notariado, Registo de Nomes", names the licence, CC BY-SA, links the [female](https://dados.gov.pt/datasets/nomesfeminino-2) and [male](https://dados.gov.pt/datasets/nomesmasculino-2) datasets, and says the data was changed: the counts are summed over the years, and recalled names with estimated counts are added. A program passing on the table or a change to it shares it under CC BY-SA.

`pt_PT.sex` carries Portugal's population on 1 January 2025 from Eurostat's table `demo_pjan`. A program showing the sex counts credits "Source: Eurostat, https://ec.europa.eu/eurostat/databrowser/view/demo_pjan/default/table, 16 December 2026".
