//go:build linux && (amd64 || arm64)

package engine

import (
	"math"

	"modernc.org/libc"
)

// ccgo v4.27 parses this GCC intrinsic but cannot link it against libc.
func wrenCbrt(_ *libc.TLS, value float64) float64 { return math.Cbrt(value) }
