// Package engine loads a generator's data and draws from it: it runs every load through one
// pipeline, the stages of internal/engine/load and internal/engine/fence in order, draws
// through internal/engine/render, and loads an indexed category on the first call reaching it.
//
// # Packages
//
// The engine is cut into packages by the stage that writes or reads a node, and imports run one
// way. tree holds the node types and imports only leaf libraries. load and render each import
// tree, and neither imports the other. pool counts and weighs the values a node prints, and
// imports load, whose list of a name's texts it reads. It is no part of fence, since a run weighs
// its unique columns too. fence imports load, since its fences walk the graph load built, read its
// names and compile a path as it does, and pool, whose count it reads to refuse a unique column. fence/names
// holds the rules that refuse a read of a name, since no other fence reads the walk they share.
// engine imports them all, and the root imports engine and tree, never a stage. imports_test.go
// lists what each package may import. This cut is valid while the root holds no stage.
//
// A node is one struct, not a load-time type beside a render-time one. The tree is cyclic, since
// a category may reference itself, so a node exists before its references resolve; and tree
// alone writes a node's fields, which already gives what two types would. A read of a load's
// finds before LoadFinds.Finish is therefore an invariant panic, not a compile error. A load
// reads the categories finished before it and doesn't write them, so a lazy load that fails
// leaves every finished table as it was.
//
// Names and paths get no package across the stages: each stage keeps its part of them. What
// reads no engine type, such as a table's rows, is a leaf library under internal/. internal/
// therefore holds more directories than the technical principles' seven per level, and a reader
// finds a leaf library by its name.
//
// render reads tree through concrete pointer methods, never an interface, and passes renderEnv
// by value. That keeps the allocation gate in perf_test.go holding: a change that raises an
// allocation count is fixed, not re-pinned.
//
// The vocabulary below sits here, not in the root's package doc. It names the engine's units,
// mostly unexported, and would fill two thirds of the page a developer choosing a library reads
// first. Go doc comments have no code markup, so its names keep their backticks.
// Valid while the vocabulary's subject is the engine: one written to teach the exported API
// belongs in the root's package doc. The words of counting and weighing, such as pool, odds and
// given, are in package pool's doc.
//
// Vocabulary
//
//   - draw — one item taken from a choice, or one row from a table: `render.drawItem`,
//     `render.drawThroughChoices`, `render.renderEnv.drawRowOf`. Every {…} draws afresh, bar a read of a name.
//   - expansion — one render of one format: `render.expand`.
//   - template — the text that describes a value, compiled into a `tree.Template`. A record
//     template is one whose JSON object gives a column per field. A run's template is an entry
//     of a dataset: a record's template written there, or a category that holds one, named by its
//     path, as in `fejkdata.Emit` and --emit.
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
//     `tree.Pins`, `render.namedPick.pins`, `render.pickRow`.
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
