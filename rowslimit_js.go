//go:build js && wasm

package fejkdata

// maxReadRows is the most bytes the rows a run's templates read of each other take together,
// counting readCellCost for each cell beside its text. The WebAssembly build's memory ends at
// 4 GB, and running out ends the whole Go program, so every later call fails too.
const maxReadRows = 1 << 29

// ErrReadRows marks a run whose templates read more than 512 MB of each other's rows, counting
// 32 bytes a cell beside its text. Only the WebAssembly build refuses such a run.
var ErrReadRows = errReadRows
