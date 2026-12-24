// Package pool counts the values a node of a finished tree can print, and weighs each by the odds
// a draw prints it. fence reads the count to refuse a unique column at load, and a run reads
// the weighing to refuse more rows than its unique columns can fill. The package itself doesn't refuse
// anything: a value it can't count is a Doubt in the Pool.
//
// Weigh's doc says what is weighed exactly, what as a bound, and what may weigh too little. How a
// draw picks its row isn't restated here: the count reads it from tree.RowPicks, as render reads
// the same moves from tree.RowWalk.
//
// Vocabulary
//
//   - pool — the values a node can print: how many, and how a draw spreads over them: `Pool`.
//   - count, weigh — a count gives how many values a pool holds, and a weighing also the odds of
//     each: `Count`, `Weigh`. The type `weighing` holds what the reads of one count share, and
//     `poolCount` how one read reaches the node it counts.
//   - path — one way a draw can take through the tree. Two paths may print one text.
//   - odds — how a draw spreads over a pool's paths, in buckets of paths of about equal odds: `odds`.
//   - certain — weighing as one value of odds 1, for what earlier reads already settle or what the
//     load can't follow. It can only raise the share the pool's likeliest values hold: `Pool.asCertain`.
//   - given — a pick of a name taken as made, so that every read of the name is counted from that
//     one pick. The node is counted once per pick, and the counts are added up by the picks' odds:
//     `given`, `pickPlan`.
//   - guide — where the pick given is of a choice's items, the read whose levels say which choices
//     those are: `given.guide`.
//   - descent — how a read picks the row it prints from, down a line of linked tables: `descent`.
//   - held — of a pool, the share of draws that its n likeliest paths take together: `Pool.Held`.
//     Of a given, the table whose row is given: `given.held`.
//     Of a column, the parent's column whose cell every text of it contains: `HeldColumn`.
//
// The files are one count, whose reads share one weighing, so they are one package, more than the
// seven a level aims at.
package pool
