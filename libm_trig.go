package wren

// Correctly rounded sin, cos, tan, asin, acos, atan and atan2.
//
// The C Wren VM calls the platform libm; on x86-64 Linux that is glibc, whose
// versions of these functions are correctly rounded (CR) for almost every
// input (in a sweep of 20000 random inputs per function, 99.9% or more of
// glibc's results were CR). Go's math package is less accurate (math.Acos is
// off by hundreds of ulps near 1), and with Wren's %.14g number formatting
// those errors show. Rather than port glibc's LGPL code, this file computes
// the CR result, which equals glibc's whenever glibc's is CR.
//
// Method: evaluate in double-double arithmetic (about 100 bits) with an error
// bound, and round to float64 only if the whole error interval rounds to the
// same float64 (Ziv's strategy). Otherwise, which is extremely rare, compute
// again with math/big at 300 bits. Special values (zeros, infinities, NaNs and
// glibc's small-argument shortcuts) follow glibc's results, NaN bits included.

import (
	"math"
	"math/big"
	"sync"
)

// --- double-double arithmetic ------------------------------------------------

type dd struct{ hi, lo float64 }

func twoSum(a, b float64) (s, e float64) {
	s = a + b
	bb := s - a
	e = (a - (s - bb)) + (b - bb)
	return
}

func fastTwoSum(a, b float64) (s, e float64) {
	s = a + b
	e = b - (s - a)
	return
}

func twoProd(a, b float64) (p, e float64) {
	p = float64(a * b)
	e = math.FMA(a, b, -p)
	return
}

func ddAdd(x, y dd) dd {
	s, e := twoSum(x.hi, y.hi)
	t, f := twoSum(x.lo, y.lo)
	e += t
	s, e = fastTwoSum(s, e)
	e += f
	s, e = fastTwoSum(s, e)
	return dd{s, e}
}

func ddNeg(x dd) dd { return dd{-x.hi, -x.lo} }

func ddSub(x, y dd) dd { return ddAdd(x, ddNeg(y)) }

func ddMul(x, y dd) dd {
	p, e := twoProd(x.hi, y.hi)
	e += float64(x.hi*y.lo) + float64(x.lo*y.hi)
	p, e = fastTwoSum(p, e)
	return dd{p, e}
}

func ddMulF(x dd, y float64) dd {
	p, e := twoProd(x.hi, y)
	e += float64(x.lo * y)
	p, e = fastTwoSum(p, e)
	return dd{p, e}
}

func ddDiv(x, y dd) dd {
	q1 := x.hi / y.hi
	r := ddSub(x, ddMulF(y, q1))
	q2 := r.hi / y.hi
	r = ddSub(r, ddMulF(y, q2))
	q3 := r.hi / y.hi
	s, e := fastTwoSum(q1, q2)
	return ddAdd(dd{s, e}, dd{q3, 0})
}

func ddSqrt(x dd) dd {
	s := math.Sqrt(x.hi)
	p, e := twoProd(s, s)
	r := ((x.hi - p) - e + x.lo) / (2 * s)
	hi, lo := fastTwoSum(s, r)
	return dd{hi, lo}
}

// ddRound rounds v to float64 if every value within a relative error of eps
// around v rounds to the same float64.
func ddRound(v dd, eps float64) (float64, bool) {
	e := math.Abs(v.hi) * eps
	a := v.hi + (v.lo + e)
	b := v.hi + (v.lo - e)
	return a, a == b
}

// --- constants and tables -----------------------------------------------------

// 2/pi, pi/2 and pi in double-double, and pi/2 in three parts for argument
// reduction. Set by trigInit from the big.Float value of pi.
var (
	trigOnce                    sync.Once
	ddPio2, ddPi, ddTwoOverPi   dd
	pio2Parts                   [3]float64
	sinTab, cosTab              [52]dd // sin(k/64), cos(k/64)
	atanTab                     [65]dd // atan(k/64)
	invOdd                      [10]dd // 1/(2i+1)
	invFact                     [16]dd // 1/i!
	bigPi, bigPio2, bigTwoOverP *big.Float
)

const bigPiPrec = 1600 // enough to reduce any finite double (2^1024)
const bigPrec = 300    // fallback working precision

func bigToDD(f *big.Float) dd {
	hi, _ := f.Float64()
	r := new(big.Float).SetPrec(f.Prec()).Sub(f, big.NewFloat(hi))
	lo, _ := r.Float64()
	return dd{hi, lo}
}

// bigAtanInv returns atan(1/k) by its Taylor series.
func bigAtanInv(k int64, prec uint) *big.Float {
	nf := func() *big.Float { return new(big.Float).SetPrec(prec) }
	kk := nf().SetInt64(k * k)
	term := nf().Quo(nf().SetInt64(1), nf().SetInt64(k))
	sum := nf().Set(term)
	for n := int64(1); ; n++ {
		term.Quo(term, kk)
		t := nf().Quo(term, nf().SetInt64(2*n+1))
		if n%2 == 1 {
			sum.Sub(sum, t)
		} else {
			sum.Add(sum, t)
		}
		if term.MantExp(nil) < -int(prec)-8 {
			return sum
		}
	}
}

func trigInit() {
	p := uint(bigPiPrec + 64)
	nf := func() *big.Float { return new(big.Float).SetPrec(p) }
	// Machin: pi = 16 atan(1/5) - 4 atan(1/239).
	pi := nf().Sub(nf().Mul(nf().SetInt64(16), bigAtanInv(5, p)),
		nf().Mul(nf().SetInt64(4), bigAtanInv(239, p)))
	bigPi = pi
	bigPio2 = nf().Quo(pi, nf().SetInt64(2))
	bigTwoOverP = nf().Quo(nf().SetInt64(2), pi)
	ddPi = bigToDD(pi)
	ddPio2 = bigToDD(bigPio2)
	ddTwoOverPi = bigToDD(bigTwoOverP)
	rest := nf().Set(bigPio2)
	for i := range pio2Parts {
		pio2Parts[i], _ = rest.Float64()
		rest.Sub(rest, big.NewFloat(pio2Parts[i]))
	}
	for k := range sinTab {
		a := new(big.Float).SetPrec(bigPrec).SetFloat64(float64(k) / 64)
		s, c := bigSinCos(a)
		sinTab[k], cosTab[k] = bigToDD(s), bigToDD(c)
	}
	for k := range atanTab {
		a := new(big.Float).SetPrec(bigPrec).SetFloat64(float64(k) / 64)
		atanTab[k] = bigToDD(bigAtan(a))
	}
	one := new(big.Float).SetPrec(bigPrec).SetInt64(1)
	for i := range invOdd {
		invOdd[i] = bigToDD(new(big.Float).SetPrec(bigPrec).Quo(one, big.NewFloat(float64(2*i+1))))
	}
	fact := new(big.Float).SetPrec(bigPrec).SetInt64(1)
	for i := range invFact {
		if i > 0 {
			fact.Mul(fact, big.NewFloat(float64(i)))
		}
		invFact[i] = bigToDD(new(big.Float).SetPrec(bigPrec).Quo(one, fact))
	}
}

// --- math/big fallback ---------------------------------------------------------

// bigSinCos returns sin(r) and cos(r) for a small |r| (about pi/4 or less).
func bigSinCos(r *big.Float) (s, c *big.Float) {
	nf := func() *big.Float { return new(big.Float).SetPrec(bigPrec) }
	r2 := nf().Mul(r, r)
	s, c = nf().Set(r), nf().SetInt64(1)
	if r.Sign() == 0 {
		return
	}
	ts, tc := nf().Set(r), nf().SetInt64(1)
	for i := int64(1); ; i++ {
		ts.Mul(ts, r2)
		ts.Quo(ts, nf().SetInt64(-(2*i)*(2*i+1)))
		tc.Mul(tc, r2)
		tc.Quo(tc, nf().SetInt64(-(2*i-1)*(2*i)))
		s.Add(s, ts)
		c.Add(c, tc)
		if ts.Sign() == 0 || ts.MantExp(nil) < s.MantExp(nil)-bigPrec-8 {
			if tc.Sign() == 0 || tc.MantExp(nil) < -bigPrec-8 {
				return
			}
		}
	}
}

// bigAtan returns atan(t).
func bigAtan(t *big.Float) *big.Float {
	nf := func() *big.Float { return new(big.Float).SetPrec(bigPrec) }
	if t.Sign() < 0 {
		return nf().Neg(bigAtan(nf().Neg(t)))
	}
	if t.Sign() == 0 {
		return nf()
	}
	one := nf().SetInt64(1)
	if t.Cmp(one) > 0 {
		trigOnce.Do(trigInit)
		return nf().Sub(bigPio2, bigAtan(nf().Quo(one, t)))
	}
	// Halve the angle 4 times: atan(t) = 2 atan(t / (1 + sqrt(1 + t^2))).
	u := nf().Set(t)
	for i := 0; i < 4; i++ {
		d := nf().Mul(u, u)
		d.Add(d, one)
		d.Sqrt(d)
		d.Add(d, one)
		u.Quo(u, d)
	}
	u2 := nf().Mul(u, u)
	sum := nf().Set(u)
	term := nf().Set(u)
	for n := int64(1); ; n++ {
		term.Mul(term, u2)
		term.Neg(term)
		x := nf().Quo(term, nf().SetInt64(2*n+1))
		sum.Add(sum, x)
		if term.Sign() == 0 || term.MantExp(nil) < sum.MantExp(nil)-bigPrec-8 {
			break
		}
	}
	return sum.Mul(sum, nf().SetInt64(16))
}

// bigReduce returns r and n with x = n*(pi/2) + r, |r| <= pi/4 (about), and
// n mod 4.
func bigReduce(x float64) (*big.Float, int) {
	trigOnce.Do(trigInit)
	p := uint(bigPiPrec)
	q := new(big.Float).SetPrec(p).SetFloat64(x)
	q.Mul(q, bigTwoOverP)
	h := new(big.Float).SetPrec(p).SetFloat64(0.5)
	if q.Sign() < 0 {
		h.Neg(h)
	}
	n, _ := new(big.Float).SetPrec(p).Add(q, h).Int(nil)
	q.Sub(q, new(big.Float).SetPrec(p).SetInt(n))
	q.Mul(q, bigPio2)
	r := new(big.Float).SetPrec(bigPrec).Set(q)
	return r, int(new(big.Int).And(n, big.NewInt(3)).Int64())
}

func bigF64(f *big.Float) float64 {
	v, _ := f.Float64()
	return v
}

func bigTrig(x float64, fn byte) float64 {
	r, n := bigReduce(x)
	s, c := bigSinCos(r)
	nf := func() *big.Float { return new(big.Float).SetPrec(bigPrec) }
	switch fn {
	case 's':
		switch n {
		case 0:
			return bigF64(s)
		case 1:
			return bigF64(c)
		case 2:
			return bigF64(nf().Neg(s))
		}
		return bigF64(nf().Neg(c))
	case 'c':
		switch n {
		case 0:
			return bigF64(c)
		case 1:
			return bigF64(nf().Neg(s))
		case 2:
			return bigF64(nf().Neg(c))
		}
		return bigF64(s)
	}
	if n&1 == 0 {
		return bigF64(nf().Quo(s, c))
	}
	return bigF64(nf().Neg(nf().Quo(c, s)))
}

// bigAtan2Pos returns atan2(y, x) for y >= 0 and x > 0 (exact inputs).
func bigAtan2Pos(y, x *big.Float) *big.Float {
	return bigAtan(new(big.Float).SetPrec(bigPrec).Quo(y, x))
}

// --- sin, cos, tan ---------------------------------------------------------------

// trigReduce returns r (double-double), n mod 4 and an absolute error bound
// on r, with x = n*(pi/2) + r.
func trigReduce(x float64) (dd, int, float64) {
	ax := math.Abs(x)
	if ax <= 0x1.921fb54442d18p-1 { // pi/4
		return dd{x, 0}, 0, 0
	}
	if ax < 0x1p20 {
		n := math.Round(x * ddTwoOverPi.hi)
		a1, b1 := twoProd(n, pio2Parts[0])
		s := x - a1 // exact (Sterbenz)
		r := ddAdd(dd{s, 0}, dd{-b1, 0})
		a2, b2 := twoProd(n, pio2Parts[1])
		r = ddAdd(r, dd{-a2, -b2})
		r = ddAdd(r, dd{float64(-n * pio2Parts[2]), 0})
		err := math.Abs(n)*0x1p-158 + (math.Abs(s)+math.Abs(r.hi))*0x1p-100
		return r, int(int64(n) & 3), err
	}
	br, n := bigReduce(x)
	r := bigToDD(br)
	return r, n, math.Abs(r.hi) * 0x1p-104
}

// sinCosDD returns sin(r) and cos(r) for |r| <= pi/4 (plus a little).
func sinCosDD(r dd) (dd, dd) {
	neg := r.hi < 0
	if neg {
		r = ddNeg(r)
	}
	k := int(math.Round(r.hi * 64))
	if k >= len(sinTab) {
		k = len(sinTab) - 1
	}
	t := ddSub(r, dd{float64(k) / 64, 0})
	t2 := ddMul(t, t)
	// sin(t) = t * (1 - t2/3! + t2^2/5! - ...), cos(t) = 1 - t2/2! + ...
	sp := dd{0, 0}
	for i := 13; i >= 1; i -= 2 {
		c := invFact[i]
		if (i/2)%2 == 1 {
			c = ddNeg(c)
		}
		sp = ddAdd(ddMul(sp, t2), c)
	}
	sinT := ddMul(sp, t)
	cp := dd{0, 0}
	for i := 14; i >= 0; i -= 2 {
		c := invFact[i]
		if (i/2)%2 == 1 {
			c = ddNeg(c)
		}
		cp = ddAdd(ddMul(cp, t2), c)
	}
	cosT := cp
	s := ddAdd(ddMul(sinTab[k], cosT), ddMul(cosTab[k], sinT))
	c := ddSub(ddMul(cosTab[k], cosT), ddMul(sinTab[k], sinT))
	if neg {
		s = ddNeg(s)
	}
	return s, c
}

// sinCosQuick is the fast first phase of sinCosDD: the same table method,
// but the Taylor polynomials are evaluated in plain double precision and only
// the leading terms are kept in double-double. Its relative error is about
// 2^-66 (trigQuickEps leaves a margin; TestLibmQuickPhaseError checks it).
func sinCosQuick(r dd) (dd, dd) {
	neg := r.hi < 0
	if neg {
		r = ddNeg(r)
	}
	k := int(math.Round(r.hi * 64))
	if k >= len(sinTab) {
		k = len(sinTab) - 1
	}
	th := r.hi - float64(k)/64 // exact (Sterbenz, or k == 0)
	tl := r.lo
	t := th + tl
	t2 := float64(t * t)
	// sin(t) = t + t*ps, cos(t) = 1 + qc.
	ps := float64(t2 * (-1.0/6 + t2*(1.0/120+t2*(-1.0/5040+t2*(1.0/362880)))))
	qc := float64(t2 * (-0.5 + t2*(1.0/24+t2*(-1.0/720+t2*(1.0/40320+t2*(-1.0/3628800))))))
	sh, sl := fastTwoSum(th, tl+float64(t*ps))
	S, C := sinTab[k], cosTab[k]
	// s = S*(1+qc) + C*(sh+sl)
	p1, e1 := twoProd(C.hi, sh)
	s1, e2 := twoSum(S.hi, p1)
	sLo := e2 + e1 + S.lo + float64(S.hi*qc) + float64(C.hi*sl) + float64(C.lo*sh)
	sv, sLo := fastTwoSum(s1, sLo)
	// c = C*(1+qc) - S*(sh+sl)
	p2, e3 := twoProd(S.hi, sh)
	c1, e4 := twoSum(C.hi, -p2)
	cLo := e4 - e3 + C.lo + float64(C.hi*qc) - float64(S.hi*sl) - float64(S.lo*sh)
	cv, cLo := fastTwoSum(c1, cLo)
	sres := dd{sv, sLo}
	if neg {
		sres = ddNeg(sres)
	}
	return sres, dd{cv, cLo}
}

const trigQuickEps = 0x1p-61

//go:noinline
func nanDiv(x float64) float64 { return x / x }

//go:noinline
func nanSub(x float64) float64 { return x - x }

//go:noinline
func nanAdd(x, y float64) float64 { return x + y }

// trigPick returns sin, cos or tan of x = n*(pi/2) + r from s = sin(r) and
// c = cos(r).
func trigPick(s, c dd, n int, fn byte) dd {
	if fn == 't' {
		if n&1 == 0 {
			return ddDiv(s, c)
		}
		return ddNeg(ddDiv(c, s))
	}
	if fn == 'c' {
		n++
	}
	switch n & 3 {
	case 0:
		return s
	case 1:
		return c
	case 2:
		return ddNeg(s)
	}
	return ddNeg(c)
}

func trigEval(x float64, fn byte) float64 {
	trigOnce.Do(trigInit)
	r, n, err := trigReduce(x)
	// Relative error from the reduction, amplified at most 2x in sin and cos
	// and 4x in tan for |r| <= pi/4.
	amp := 2.0
	if fn == 't' {
		amp = 4
	}
	rel := amp * err / math.Abs(r.hi)
	s, c := sinCosQuick(r)
	if y, ok := ddRound(trigPick(s, c, n, fn), trigQuickEps+rel); ok {
		return y
	}
	s, c = sinCosDD(r)
	if y, ok := ddRound(trigPick(s, c, n, fn), 0x1p-95+rel); ok {
		return y
	}
	return bigTrig(x, fn)
}

// libmSin returns sin(x), correctly rounded.
func libmSin(x float64) float64 {
	ax := math.Abs(x)
	if ax < 0x1p-26 {
		return x
	}
	if ax > math.MaxFloat64 || x != x {
		return nanDiv(x)
	}
	return trigEval(x, 's')
}

// libmCos returns cos(x), correctly rounded.
func libmCos(x float64) float64 {
	ax := math.Abs(x)
	if ax < 0x1p-27 {
		return 1.0
	}
	if ax > math.MaxFloat64 || x != x {
		return nanDiv(x)
	}
	return trigEval(x, 'c')
}

// libmTan returns tan(x), correctly rounded.
func libmTan(x float64) float64 {
	ax := math.Abs(x)
	if ax > math.MaxFloat64 || x != x {
		return nanSub(x)
	}
	if ax < 0x1p-27 {
		return x
	}
	return trigEval(x, 't')
}

// --- atan, atan2, asin, acos ------------------------------------------------------

// atanSmallDD returns atan(t) for 0 <= t <= 1.
func atanSmallDD(t dd) dd {
	k := int(math.Round(t.hi * 64))
	c := float64(k) / 64
	// u = (t - c) / (1 + t*c), |u| <= 1/128.
	u := ddDiv(ddSub(t, dd{c, 0}), ddAdd(dd{1, 0}, ddMulF(t, c)))
	u2 := ddMul(u, u)
	p := dd{0, 0}
	for i := len(invOdd) - 1; i >= 0; i-- {
		c := invOdd[i]
		if i%2 == 1 {
			c = ddNeg(c)
		}
		p = ddAdd(ddMul(p, u2), c)
	}
	return ddAdd(atanTab[k], ddMul(p, u))
}

const atanEps = 0x1p-95

// atanSmallQuick is the fast first phase of atanSmallDD (same method, the
// polynomial in plain double precision); relative error about 2^-66.
func atanSmallQuick(t dd) dd {
	k := int(math.Round(t.hi * 64))
	c := float64(k) / 64
	// u = (t - c) / (1 + t*c) with the numerator nh + t.lo kept unrounded.
	nh := t.hi - c // exact (Sterbenz, or c == 0)
	ph, pl := twoProd(t.hi, c)
	dh, dl := fastTwoSum(1, ph)
	dl += pl + float64(t.lo*c)
	q := nh / dh
	rr := math.FMA(-q, dh, nh) + t.lo - float64(q*dl)
	uh, ul := fastTwoSum(q, rr/dh)
	u := uh + ul
	u2 := float64(u * u)
	p := float64(u * u2 * (-1.0/3 + u2*(1.0/5+u2*(-1.0/7+u2*(1.0/9+u2*(-1.0/11+u2*(1.0/13)))))))
	A := atanTab[k]
	h, e := twoSum(A.hi, uh)
	lo := e + A.lo + ul + p
	h, lo = fastTwoSum(h, lo)
	return dd{h, lo}
}

// atan2Pos returns atan2(y, x) for y >= 0, x > 0, with the quick (about
// 2^-66) or the full double-double (about 2^-100) method.
func atan2Pos(y, x dd, quick bool) dd {
	small := atanSmallDD
	if quick {
		small = atanSmallQuick
	}
	if y.hi <= x.hi {
		return small(ddDiv(y, x))
	}
	return ddSub(ddPio2, small(ddDiv(x, y)))
}

// atanPhases rounds f(true), the quick result, if that is safe, else f(false).
// ok is false if neither can be rounded safely.
func atanPhases(f func(quick bool) dd) (float64, bool) {
	if r, ok := ddRound(f(true), atanQuickEps); ok {
		return r, true
	}
	return ddRound(f(false), atanEps)
}

const atanQuickEps = 0x1p-61

// libmAtan returns atan(x), correctly rounded.
func libmAtan(x float64) float64 {
	if x != x {
		return nanAdd(x, x)
	}
	ax := math.Abs(x)
	if ax < 0x1p-27 {
		return x
	}
	trigOnce.Do(trigInit)
	var y float64
	ok := false
	if ax > 0x1p60 {
		// atan(x) = pi/2 - 1/x + 1/(3x^3)...; the dropped terms and the
		// rounding of 1/x are below 2^-110 relative.
		y, ok = ddRound(ddSub(ddPio2, dd{1 / ax, 0}), atanEps)
	} else {
		y, ok = atanPhases(func(q bool) dd { return atan2Pos(dd{ax, 0}, dd{1, 0}, q) })
	}
	if !ok {
		y = bigF64(bigAtan(new(big.Float).SetPrec(bigPrec).SetFloat64(ax)))
	}
	return math.Copysign(y, x)
}

// libmAtan2 returns atan2(y, x), correctly rounded.
func libmAtan2(y, x float64) float64 {
	if x != x || y != y {
		return nanAdd(x, y)
	}
	trigOnce.Do(trigInit)
	pi := ddPi.hi
	pio2 := ddPio2.hi
	ax, ay := math.Abs(x), math.Abs(y)
	xneg := math.Signbit(x)
	switch {
	case y == 0:
		if xneg {
			return math.Copysign(pi, y)
		}
		return y
	case x == 0:
		return math.Copysign(pio2, y)
	case math.IsInf(x, 0):
		if math.IsInf(y, 0) {
			if xneg {
				return math.Copysign(0x1.2d97c7f3321d2p1, y) // 3pi/4
			}
			return math.Copysign(0x1.921fb54442d18p-1, y) // pi/4
		}
		if xneg {
			return math.Copysign(pi, y)
		}
		return math.Copysign(0, y)
	case math.IsInf(y, 0):
		return math.Copysign(pio2, y)
	}
	// Both finite and non-zero. Scale so the larger is near 1; the ratio is
	// unchanged.
	_, ex := math.Frexp(math.Max(ax, ay))
	sx, sy := math.Ldexp(ax, -ex), math.Ldexp(ay, -ex)
	var r float64
	ok := false
	if ay/ax < 0x1p-60 {
		// atan(t) = t - t^3/3..., and t^3/3 is far below half an ulp of t.
		// pi - t needs no such care either.
		if !xneg {
			return math.Copysign(ay/ax, y)
		}
		r, ok = ddRound(ddSub(ddPi, ddDiv(dd{sy, 0}, dd{sx, 0})), atanEps)
	} else {
		r, ok = atanPhases(func(q bool) dd {
			v := atan2Pos(dd{sy, 0}, dd{sx, 0}, q)
			if xneg {
				v = ddSub(ddPi, v)
			}
			return v
		})
	}
	if !ok {
		by := new(big.Float).SetPrec(bigPrec).SetFloat64(ay)
		bx := new(big.Float).SetPrec(bigPrec).SetFloat64(ax)
		a := bigAtan2Pos(by, bx)
		if xneg {
			a = new(big.Float).SetPrec(bigPrec).Sub(bigPi, a)
		}
		r = bigF64(a)
	}
	return math.Copysign(r, y)
}

// asinSqrtDD returns sqrt(1 - a*a) for 0 <= a < 1.
func asinSqrtDD(a float64) dd {
	s1, e1 := twoSum(1, -a)
	s2, e2 := twoSum(1, a)
	return ddSqrt(ddMul(dd{s1, e1}, dd{s2, e2}))
}

func bigSqrt1m(a float64) *big.Float {
	b := new(big.Float).SetPrec(bigPrec).SetFloat64(a)
	b.Mul(b, b)
	b.Sub(new(big.Float).SetPrec(bigPrec).SetInt64(1), b)
	return b.Sqrt(b)
}

// asinDomainNaN is glibc's asin/acos result for |x| > 1 or NaN: its wrapper
// returns the positive quiet NaN for |x| > 1 (including infinities), and the
// core function returns (x - x) / (x - x), the quieted x, for a NaN x.
func asinDomainNaN(x float64) float64 {
	if x != x {
		return nanDiv(nanSub(x))
	}
	return math.Float64frombits(0x7ff8000000000000)
}

// libmAsin returns asin(x), correctly rounded.
func libmAsin(x float64) float64 {
	ax := math.Abs(x)
	if ax < 0x1p-26 {
		return x
	}
	if !(ax < 1) {
		if ax == 1 {
			return math.Copysign(0x1.921fb54442d18p0, x)
		}
		return asinDomainNaN(x)
	}
	trigOnce.Do(trigInit)
	sq := asinSqrtDD(ax)
	r, ok := atanPhases(func(q bool) dd { return atan2Pos(dd{ax, 0}, sq, q) })
	if !ok {
		r = bigF64(bigAtan2Pos(new(big.Float).SetPrec(bigPrec).SetFloat64(ax), bigSqrt1m(ax)))
	}
	return math.Copysign(r, x)
}

// libmAcos returns acos(x), correctly rounded.
func libmAcos(x float64) float64 {
	ax := math.Abs(x)
	if ax < 0x1p-55 {
		return 0x1.921fb54442d18p0
	}
	if !(ax < 1) {
		if x == 1 {
			return 0
		}
		if x == -1 {
			return 2 * 0x1.921fb54442d18p0
		}
		return asinDomainNaN(x)
	}
	trigOnce.Do(trigInit)
	sq := asinSqrtDD(ax)
	r, ok := atanPhases(func(q bool) dd {
		v := atan2Pos(sq, dd{ax, 0}, q)
		if x < 0 {
			v = ddSub(ddPi, v)
		}
		return v
	})
	if !ok {
		a := bigAtan2Pos(bigSqrt1m(ax), new(big.Float).SetPrec(bigPrec).SetFloat64(ax))
		if x < 0 {
			a = new(big.Float).SetPrec(bigPrec).Sub(bigPi, a)
		}
		r = bigF64(a)
	}
	return r
}
