// Package load turns parsed data into the node tree a render draws from, and finds what each
// node reads. Its passes run in this order, the first two per file and the rest over one whole
// load, as engine's pipeline calls them:
//
//  1. Compile builds each node with its syntax: Compile, CompileStruct and CompileCategory in
//     node.go, a template and its options in template.go, a table in table.go, a record's columns in columns.go, an option's datatype in
//     datatype.go. format.go proves each
//     token's grammar and field paths as it goes, with path.go walking a path.
//  2. Bind gives each name its scope: bindNames in name.go, called by the compile.
//  3. Link ties a table to its parent table: LinkTable in table.go.
//  4. Resolve ties each reference and name to what it names, then compiles each format into ops:
//     CompileTemplates in resolve.go, whose doc lists its steps. reference.go resolves a
//     reference, name.go a name and read.go an op's reads; adddays.go, alphabetdraw.go,
//     pathvalues.go, reword.go and where.go each resolve what one kind of token draws.
//  5. Settle fixes each record's columns: SettleRecords in record.go, with columnread.go finding
//     the column a template reads.
//
// Compile builds the nodes, and Link sets a table's siblings on the table. Bind, Resolve and
// Settle write what they find into the load's tree.LoadFinds, and read another pass's finds
// through it. LoadFinds.Finish then writes those into the nodes, and internal/engine/fence proves
// the finished tree. graph.go walks a node tree for any pass.
//
// The passes build and check one tree under one load's state, so their files are one package,
// more than the seven a level aims at.
package load
