// exp, log, log2 and pow, ported from Arm optimized-routines (v24.01), which
// glibc 2.39 also uses. Copyright (c) 2018-2023, Arm Limited. Used under the
// MIT option of its "MIT OR Apache-2.0 WITH LLVM-exception" license; the full
// MIT notice is in libm_data.go.
//
// Why this exists: the C Wren VM calls the platform libm, and on x86-64 Linux
// that is glibc. Go's math package uses different algorithms, so results can
// differ in the last bit. Wren prints numbers with %.14g, so a one-bit
// difference does show when a result sits near a rounding boundary (for
// example pow often differs). To reproduce the C build's output these
// functions follow glibc's code and glibc's x86-64 FMA variant (the one that
// glibc selects on CPUs with FMA and AVX2) operation for operation:
//
//   - Every multiply-add that GCC fused into an FMA instruction in that build
//     is written as math.FMA here. The placement was read from the
//     disassembly of __ieee754_exp_fma, __ieee754_log_fma, __log2_fma and
//     __ieee754_pow_fma in Ubuntu's glibc 2.39, not guessed from the source.
//   - Every other product is wrapped in float64(...), which the Go
//     specification says rounds it, so the Go compiler cannot fuse it.
//
// On CPUs without FMA, glibc uses a different (non-FMA) code path, so a C
// build on such a machine can print different digits than this port does.

package wren

import "math"

// --- exp --------------------------------------------------------------------

const expTableBits = 7
const expN = 1 << expTableBits

func top12(x float64) uint32 { return uint32(math.Float64bits(x) >> 52) }

// mathOflow and mathUflow mirror glibc's __math_oflow / __math_uflow results.
func mathOflow(sign uint32) float64 {
	if sign != 0 {
		return math.Inf(-1)
	}
	return math.Inf(1)
}

// mathInvalid mirrors glibc's __math_invalid: (x - x) / (x - x), computed at
// run time so the hardware picks the NaN bits (for example the negative
// "default NaN" on x86, or x itself, quieted, when x is a NaN). Wren can
// observe NaN bits: maps hash numbers by their bits.
//
//go:noinline
func mathInvalid(x float64) float64 {
	y := x - x
	return y / y
}

func mathUflow(sign uint32) float64 {
	if sign != 0 {
		return math.Copysign(0, -1)
	}
	return 0
}

// expSpecialCase handles results that may overflow or underflow. It mirrors
// specialcase() in exp.c. powVariant selects pow.c's variant, which also handles
// negative results (sign_bias).
func expSpecialCase(tmp float64, sbits, ki uint64, powVariant bool) float64 {
	if ki&0x80000000 == 0 {
		// k > 0: the exponent of scale might have overflowed by <= 460.
		sbits -= 1009 << 52
		scale := math.Float64frombits(sbits)
		return 0x1p1009 * math.FMA(scale, tmp, scale)
	}
	// k < 0: need special care in the subnormal range.
	sbits += 1022 << 52
	scale := math.Float64frombits(sbits)
	st := float64(scale * tmp)
	y := scale + st
	var small bool
	if powVariant {
		small = math.Abs(y) < 1.0
	} else {
		small = y < 1.0
	}
	if small {
		one := 1.0
		if powVariant && y < 0.0 {
			one = -1.0
		}
		lo := scale - y + st
		hi := one + y
		lo = one - hi + y + lo
		y = (hi + lo) - one
		if y == 0 {
			if powVariant {
				y = math.Float64frombits(sbits & 0x8000000000000000)
			} else {
				y = 0
			}
		}
	}
	return 0x1p-1022 * y
}

// expInline computes exp(x+xtail) * (sign_bias ? -1 : 1). It mirrors
// exp_inline() in pow.c; with xtail == 0 and signBias == 0 it is exp().
func expInline(x, xtail float64, signBias uint32, hasTail bool) float64 {
	abstop := top12(x) & 0x7ff
	if abstop-top12(0x1p-54) >= top12(512.0)-top12(0x1p-54) {
		if abstop-top12(0x1p-54) >= 0x80000000 {
			// Avoid spurious underflow for tiny x.
			one := 1.0 + x
			if signBias != 0 {
				return -one
			}
			return one
		}
		if abstop >= top12(1024.0) {
			if !hasTail {
				// exp() itself handles -inf, inf and nan here.
				if math.Float64bits(x) == math.Float64bits(math.Inf(-1)) {
					return 0
				}
				if abstop >= top12(math.Inf(1)) {
					return 1.0 + x
				}
			}
			if math.Float64bits(x)>>63 != 0 {
				return mathUflow(signBias)
			}
			return mathOflow(signBias)
		}
		// Large x is special cased below.
		abstop = 0
	}

	// exp(x) = 2^(k/N) * exp(r), with exp(r) in [2^(-1/2N),2^(1/2N)].
	kd := math.FMA(x, expInvLn2N, expShift)
	ki := math.Float64bits(kd)
	kd -= expShift
	r := math.FMA(kd, expNegln2loN, math.FMA(kd, expNegln2hiN, x))
	if hasTail {
		r = xtail + r
	}
	// 2^(k/N) ~= scale * (1 + tail).
	idx := 2 * (ki % expN)
	top := (ki + uint64(signBias)) << (52 - expTableBits)
	tail := math.Float64frombits(expTab[idx])
	sbits := expTab[idx+1] + top
	// exp(x) = 2^(k/N) * exp(r) ~= scale + scale * (tail + exp(r) - 1).
	r2 := float64(r * r)
	c2, c3, c4, c5 := expPoly[0], expPoly[1], expPoly[2], expPoly[3]
	tmp := math.FMA(float64(r2*r2), math.FMA(r, c5, c4),
		math.FMA(math.FMA(r, c3, c2), r2, tail+r))
	if abstop == 0 {
		return expSpecialCase(tmp, sbits, ki, hasTail)
	}
	scale := math.Float64frombits(sbits)
	return math.FMA(scale, tmp, scale)
}

// libmExp is glibc's exp().
func libmExp(x float64) float64 { return expInline(x, 0, 0, false) }

// --- log --------------------------------------------------------------------

const logTableBits = 7
const logN = 1 << logTableBits
const logOff = 0x3fe6000000000000

// libmLog is glibc's log().
func libmLog(x float64) float64 {
	ix := math.Float64bits(x)
	top := uint32(ix >> 48)
	const lo = 0x3fee000000000000 // asuint64(1.0 - 0x1p-4)
	const hi = 0x3ff1090000000000 // asuint64(1.0 + 0x1.09p-4)
	if ix-lo < hi-lo {
		// Handle close to 1.0 inputs separately.
		if ix == 0x3ff0000000000000 {
			return 0
		}
		B := &logPoly1
		r := x - 1.0
		r2 := float64(r * r)
		r3 := float64(r * r2)
		p := math.FMA(math.FMA(math.FMA(r3, B[10],
			math.FMA(r2, B[9], math.FMA(r, B[8], B[7]))), r3,
			math.FMA(r2, B[6], math.FMA(r, B[5], B[4]))), r3,
			math.FMA(r2, B[3], math.FMA(r, B[2], B[1])))
		t := math.FMA(r, 0x1p27, r)    // r + w, with w = r * 0x1p27
		rhi := math.FMA(-0x1p27, r, t) // r + w - w
		rlo := r - rhi
		rhi2 := float64(rhi * rhi)
		hiv := math.FMA(rhi2, B[0], r)     // r + rhi*rhi*B0
		lov := math.FMA(rhi2, B[0], r-hiv) // r - hi + w
		lov = math.FMA(float64(B[0]*rlo), rhi+r, lov)
		y := math.FMA(p, r3, lov)
		return hiv + y
	}
	if top-0x0010 >= 0x7ff0-0x0010 {
		// x < 0x1p-1022 or inf or nan.
		if ix*2 == 0 {
			return math.Inf(-1)
		}
		if ix == 0x7ff0000000000000 {
			return x
		}
		if top&0x8000 != 0 || top&0x7ff0 == 0x7ff0 {
			return mathInvalid(x)
		}
		// x is subnormal, normalize it.
		ix = math.Float64bits(x * 0x1p52)
		ix -= 52 << 52
	}
	tmp := ix - logOff
	i := (tmp >> (52 - logTableBits)) % logN
	k := int64(tmp) >> 52
	iz := ix - (tmp & (0xfff << 52))
	invc := logTab[2*i]
	logc := logTab[2*i+1]
	z := math.Float64frombits(iz)
	kd := float64(k)
	A := &logPoly
	r := math.FMA(z, invc, -1.0)
	w := math.FMA(kd, logLn2hi, logc)
	hiv := w + r
	lov := math.FMA(kd, logLn2lo, w-hiv+r)
	r2 := float64(r * r)
	q := math.FMA(math.FMA(r, A[4], A[3]), r2, math.FMA(r, A[2], A[1]))
	y := math.FMA(float64(r*r2), q, math.FMA(r2, A[0], lov))
	return y + hiv
}

// --- log2 -------------------------------------------------------------------

const log2TableBits = 6
const log2N = 1 << log2TableBits
const log2Off = 0x3fe6000000000000

// libmLog2 is glibc's log2().
func libmLog2(x float64) float64 {
	ix := math.Float64bits(x)
	top := uint32(ix >> 48)
	lo := math.Float64bits(1.0 - 0x1.5b51p-5)
	hi := math.Float64bits(1.0 + 0x1.6ab2p-5)
	if ix-lo < hi-lo {
		// Handle close to 1.0 inputs separately.
		if ix == 0x3ff0000000000000 {
			return 0
		}
		B := &log2Poly1
		r := x - 1.0
		hiv := float64(r * log2Invln2hi)
		lov := math.FMA(r, log2Invln2lo, math.FMA(log2Invln2hi, r, -hiv))
		r2 := float64(r * r)
		r4 := float64(r2 * r2)
		b01 := math.FMA(r, B[1], B[0])
		y := math.FMA(b01, r2, hiv)
		lov += math.FMA(b01, r2, hiv-y)
		q1 := math.FMA(math.FMA(r, B[5], B[4]), r2, math.FMA(r, B[3], B[2]))
		q2 := math.FMA(math.FMA(r, B[9], B[8]), r2, math.FMA(r, B[7], B[6]))
		lov = math.FMA(math.FMA(q2, r4, q1), r4, lov)
		return y + lov
	}
	if top-0x0010 >= 0x7ff0-0x0010 {
		if ix*2 == 0 {
			return math.Inf(-1)
		}
		if ix == 0x7ff0000000000000 {
			return x
		}
		if top&0x8000 != 0 || top&0x7ff0 == 0x7ff0 {
			return mathInvalid(x)
		}
		ix = math.Float64bits(x * 0x1p52)
		ix -= 52 << 52
	}
	tmp := ix - log2Off
	i := (tmp >> (52 - log2TableBits)) % log2N
	k := int64(tmp) >> 52
	iz := ix - (tmp & (0xfff << 52))
	invc := log2Tab[2*i]
	logc := log2Tab[2*i+1]
	z := math.Float64frombits(iz)
	kd := float64(k)
	A := &log2Poly
	r := math.FMA(z, invc, -1.0)
	t1 := float64(log2Invln2hi * r)
	t2 := math.FMA(r, log2Invln2lo, math.FMA(log2Invln2hi, r, -t1))
	t3 := kd + logc
	hiv := t1 + t3
	lov := t3 - hiv + t1 + t2
	r2 := float64(r * r)
	r4 := float64(r2 * r2)
	p := math.FMA(math.FMA(r, A[5], A[4]), r4,
		math.FMA(math.FMA(r, A[3], A[2]), r2, math.FMA(r, A[1], A[0])))
	y := math.FMA(r2, p, lov)
	return y + hiv
}

// --- pow --------------------------------------------------------------------

const powLogTableBits = 7
const powLogN = 1 << powLogTableBits
const powLogOff = 0x3fe6955500000000
const powSignBias = 0x800 << expTableBits

// powLogInline computes log(x) in double-double (hi + *tail). It mirrors
// log_inline() in pow.c.
func powLogInline(ix uint64) (hi, tail float64) {
	tmp := ix - powLogOff
	i := (tmp >> (52 - powLogTableBits)) % powLogN
	k := int64(tmp) >> 52
	iz := ix - (tmp & (0xfff << 52))
	z := math.Float64frombits(iz)
	kd := float64(k)
	invc := powLogTab[4*i]
	logc := powLogTab[4*i+2]
	logctail := powLogTab[4*i+3]
	A := &powLogPoly

	r := math.FMA(z, invc, -1.0)
	t1 := math.FMA(kd, powLogLn2hi, logc)
	t2 := t1 + r
	lo1 := math.FMA(kd, powLogLn2lo, logctail)
	lo2 := t1 - t2 + r
	ar := float64(A[0] * r)
	ar2 := float64(r * ar)
	ar3 := float64(r * ar2)
	hiv := t2 + ar2
	lo3 := math.FMA(ar, r, -ar2)
	lo4 := t2 - hiv + ar2
	q := math.FMA(math.FMA(math.FMA(r, A[6], A[5]), ar2, math.FMA(r, A[4], A[3])),
		ar2, math.FMA(r, A[2], A[1]))
	lo := math.FMA(ar3, q, lo1+lo2+lo3+lo4)
	y := hiv + lo
	return y, hiv - y + lo
}

// powCheckInt returns 0 if iy is not an integer, 1 if odd, 2 if even.
func powCheckInt(iy uint64) int {
	e := int(iy >> 52 & 0x7ff)
	if e < 0x3ff {
		return 0
	}
	if e > 0x3ff+52 {
		return 2
	}
	if iy&((1<<(0x3ff+52-e))-1) != 0 {
		return 0
	}
	if iy&(1<<(0x3ff+52-e)) != 0 {
		return 1
	}
	return 2
}

func powZeroInfNan(i uint64) bool {
	return 2*i-1 >= 2*math.Float64bits(math.Inf(1))-1
}

// libmPow is glibc's pow().
func libmPow(x, y float64) float64 {
	var signBias uint32
	ix := math.Float64bits(x)
	iy := math.Float64bits(y)
	topx := top12(x)
	topy := top12(y)
	const one = 0x3ff0000000000000
	inf := math.Float64bits(math.Inf(1))
	if topx-0x001 >= 0x7ff-0x001 || (topy&0x7ff)-0x3be >= 0x43e-0x3be {
		if powZeroInfNan(iy) {
			if 2*iy == 0 {
				return 1.0
			}
			if ix == one {
				return 1.0
			}
			if 2*ix > 2*inf || 2*iy > 2*inf {
				return x + y
			}
			if 2*ix == 2*one {
				return 1.0
			}
			if (2*ix < 2*one) == (iy>>63 == 0) {
				return 0.0 // |x|<1 && y==inf or |x|>1 && y==-inf.
			}
			return y * y
		}
		if powZeroInfNan(ix) {
			x2 := float64(x * x)
			if ix>>63 != 0 && powCheckInt(iy) == 1 {
				x2 = -x2
			}
			if iy>>63 != 0 {
				return 1 / x2
			}
			return x2
		}
		// Here x and y are non-zero finite.
		if ix>>63 != 0 {
			// Finite x < 0.
			yint := powCheckInt(iy)
			if yint == 0 {
				return mathInvalid(x)
			}
			if yint == 1 {
				signBias = powSignBias
			}
			ix &= 0x7fffffffffffffff
			topx &= 0x7ff
		}
		if (topy&0x7ff)-0x3be >= 0x43e-0x3be {
			// Note: sign_bias == 0 here because y is not odd.
			if ix == one {
				return 1.0
			}
			if topy&0x7ff < 0x3be {
				// |y| < 2^-65, x^y ~= 1 + y*log(x).
				if ix > one {
					return 1.0 + y
				}
				return 1.0 - y
			}
			if (ix > one) == (topy < 0x800) {
				return mathOflow(0)
			}
			return mathUflow(0)
		}
		if topx == 0 {
			// Normalize subnormal x so exponent becomes negative.
			ix = math.Float64bits(x * 0x1p52)
			ix &= 0x7fffffffffffffff
			ix -= 52 << 52
		}
	}

	hi, lo := powLogInline(ix)
	ehi := float64(y * hi)
	elo := math.FMA(y, lo, math.FMA(hi, y, -ehi))
	return expInline(ehi, elo, signBias, true)
}
