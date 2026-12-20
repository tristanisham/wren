//go:build linux || darwin || freebsd || netbsd || openbsd || dragonfly

package wren

import "syscall"

// processClock returns the processor time used by the process, in seconds,
// like C's clock() / CLOCKS_PER_SEC. ok is false if it is unavailable.
func processClock() (float64, bool) {
	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		return 0, false
	}
	usec := (int64(ru.Utime.Sec)+int64(ru.Stime.Sec))*1000000 +
		int64(ru.Utime.Usec) + int64(ru.Stime.Usec)
	return float64(usec) / 1000000, true
}
