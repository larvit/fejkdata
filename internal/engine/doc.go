// Package engine loads a generator's data and draws from it: it runs every load through one
// pipeline, the stages of internal/engine/load and internal/engine/fence in order, draws
// through internal/engine/render, and loads an indexed category on the first call reaching it.
//
// Vocabulary
//
//   - draw — one item taken from a choice, or one row from a table: `render.drawItem`,
//     `render.drawThroughChoices`, `render.renderEnv.drawRowOf`. Every {…} draws afresh, bar a read of a name.
//   - expansion — one render of one format: `render.expand`.
//   - template — the text that describes a value, compiled into a `tree.Template`. A record
//     template is one whose JSON object gives a column per field. A run's template is neither: it
//     is a category that holds a record, named by its path, as in `fejkdata.Emit` and --emit.
//   - render — one walk of the tree from an entry point, sharing one `render.rewordFakes`:
//     `Generator.Fake`, `FakeRecord`, `Template.Fake` and `RecordTemplate.Fake`
//     start one each, and `FakeStruct` one per record.
//   - env — what a render reads names and rows through: `render.renderEnv`.
//   - spelling — what a token reads, as written: a name, a path into a field or a reference.
//   - read — one spelling a token reads, split into head and tail: one alternative of {a|b},
//     one operand of a builtin or one name of a where clause. A named read goes through a
//     name; any other is fresh, drawn afresh unless a name's pick holds its level:
//     `tree.Read`, `tree.ReadKind`.
//   - scope — where a name is bound: a category, one repeat iteration or one choice item's render: `tree.NameScope`.
//   - named pick — the draw a token such as {/person as p} binds to a name, drawn
//     on its first read and kept while its scope renders: `tree.NameBinding`,
//     `render.namedPick`, `render.pickFrame`.
//   - level, pick key, addressed key — `tree.PickKey`.
//   - slot — the number a load gives a pick key of a name. A named pick keeps what it drew
//     at a level, the variant and the value read, at the slot of the level's key:
//     `tree.PickSlots`, `load.placeFreshReads`, `render.levelDraw`.
//   - pin — fixing which row of a table one path, or one named pick, uses:
//     `tree.PinSet`, `render.namedPick.pins`, `render.followStep`.
//   - link — a table's tie to its parent table, each row to its parent row:
//     `load.linkParent`.
//   - family — a table and every table reaching it through a chain of parent
//     links.
//   - resolve — tying a reference or a name to what it names in the assembled tree:
//     `load.CompileTemplates`, `load.resolveRefs`.
//   - head — the string a read starts from: a field or a name as written, or a
//     reference's category path with its sigil, /sv_SE.address: `tree.Read.Head`. The node it names is
//     the read's start: `tree.Template.StartOf`, `tree.NameTarget.Start`.
//   - fence — a load-time check, run over each category, template or struct as it
//     loads or compiles, so rendering a compiled tree cannot fail.
package engine
