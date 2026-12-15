//go:build !js || !wasm

package fejkdata

import "math"

// maxReadRows sets no limit: only the WebAssembly build's memory ends at 4 GB.
const maxReadRows = math.MaxInt
