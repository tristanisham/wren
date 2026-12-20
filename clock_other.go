//go:build !(linux || darwin || freebsd || netbsd || openbsd || dragonfly)

package wren

// processClock is unavailable on this platform; System.clock falls back to
// the time elapsed since the VM was created.
func processClock() (float64, bool) { return 0, false }
