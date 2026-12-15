//go:build !js || !wasm

package fejkdata

import "math"

// maxReadRows sets no limit: only the js/wasm build, which the npm package ships, has one.
const maxReadRows = math.MaxInt
