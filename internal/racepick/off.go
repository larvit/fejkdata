//go:build !racepick

package racepick

// Workers goes in each function that starts a goroutine outside a test file.
func Workers() {}
