package wren

import (
	"math"
	"strconv"
)

// Numeric helpers that reproduce the C library behavior the reference
// implementation relies on (printf("%.14g"), strtod, strtoll and the x86-64
// semantics of casting a double to uint32_t).

// doubleNaN is the quiet NaN the C implementation uses for Num.nan.
var doubleNaN = math.Float64frombits(0x7ff8000000000000)

// formatNum formats a number the way wrenNumToString does.
func formatNum(value float64) string {
	if math.IsNaN(value) {
		return "nan"
	}
	if math.IsInf(value, 1) {
		return "infinity"
	}
	if math.IsInf(value, -1) {
		return "-infinity"
	}
	// %.14g: matches C's %g (trailing zeros removed, two-digit exponent).
	return strconv.FormatFloat(value, 'g', 14, 64)
}

// toUint32 converts a double to uint32 the way a C cast compiles on x86-64:
// through a truncating conversion to a 64-bit signed integer.
func toUint32(d float64) uint32 { return uint32(int64(d)) }

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\v' || c == '\f' || c == '\r'
}

func isDigitByte(c byte) bool { return c >= '0' && c <= '9' }

func isHexDigit(c byte) bool {
	return isDigitByte(c) || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func lower(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + 'a' - 'A'
	}
	return c
}

func hasPrefixFold(s string, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	for i := 0; i < len(prefix); i++ {
		if lower(s[i]) != prefix[i] {
			return false
		}
	}
	return true
}

// strtod emulates C's strtod: it parses the longest prefix of s that forms a
// floating point number. It returns the value, the number of bytes consumed
// (0 if no conversion could be performed) and whether errno would have been
// set to ERANGE.
func strtod(s string) (float64, int, bool) {
	i := 0
	for i < len(s) && isSpace(s[i]) {
		i++
	}
	neg := false
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		neg = s[i] == '-'
		i++
	}
	rest := s[i:]

	sign := func(f float64) float64 {
		if neg {
			return -f
		}
		return f
	}

	// Infinity and NaN.
	if hasPrefixFold(rest, "inf") {
		n := 3
		if hasPrefixFold(rest, "infinity") {
			n = 8
		}
		return sign(math.Inf(1)), i + n, false
	}
	if hasPrefixFold(rest, "nan") {
		n := 3
		if n < len(rest) && rest[n] == '(' {
			j := n + 1
			for j < len(rest) && (isDigitByte(rest[j]) || (lower(rest[j]) >= 'a' && lower(rest[j]) <= 'z') || rest[j] == '_') {
				j++
			}
			if j < len(rest) && rest[j] == ')' {
				n = j + 1
			}
		}
		return sign(doubleNaN), i + n, false
	}

	// Hexadecimal floating point.
	if len(rest) >= 2 && rest[0] == '0' && lower(rest[1]) == 'x' {
		j := 2
		mantStart := j
		digits := 0
		nonZero := false
		for j < len(rest) && isHexDigit(rest[j]) {
			if rest[j] != '0' {
				nonZero = true
			}
			j++
			digits++
		}
		if j < len(rest) && rest[j] == '.' {
			k := j + 1
			frac := 0
			for k < len(rest) && isHexDigit(rest[k]) {
				if rest[k] != '0' {
					nonZero = true
				}
				k++
				frac++
			}
			if digits+frac > 0 {
				j = k
				digits += frac
			}
		}
		if digits > 0 {
			mantissa := rest[mantStart:j]
			exp := "p0"
			if j < len(rest) && lower(rest[j]) == 'p' {
				k := j + 1
				if k < len(rest) && (rest[k] == '+' || rest[k] == '-') {
					k++
				}
				if k < len(rest) && isDigitByte(rest[k]) {
					for k < len(rest) && isDigitByte(rest[k]) {
						k++
					}
					exp = rest[j:k]
					j = k
				}
			}
			text := "0x" + mantissa + exp
			if len(mantissa) > 0 && mantissa[0] == '.' {
				text = "0x0" + mantissa + exp
			}
			f, err := strconv.ParseFloat(text, 64)
			erange := isRangeErr(err) || (nonZero && isTiny(f))
			return sign(f), i + j, erange
		}
		// Just "0" followed by 'x' with no digits: parse the "0".
		return sign(0), i + 1, false
	}

	// Decimal.
	j := 0
	digits := 0
	nonZero := false
	for j < len(rest) && isDigitByte(rest[j]) {
		if rest[j] != '0' {
			nonZero = true
		}
		j++
		digits++
	}
	if j < len(rest) && rest[j] == '.' {
		k := j + 1
		frac := 0
		for k < len(rest) && isDigitByte(rest[k]) {
			if rest[k] != '0' {
				nonZero = true
			}
			k++
			frac++
		}
		if digits+frac > 0 {
			j = k
			digits += frac
		}
	}
	if digits == 0 {
		return 0, 0, false
	}
	if j < len(rest) && lower(rest[j]) == 'e' {
		k := j + 1
		if k < len(rest) && (rest[k] == '+' || rest[k] == '-') {
			k++
		}
		if k < len(rest) && isDigitByte(rest[k]) {
			for k < len(rest) && isDigitByte(rest[k]) {
				k++
			}
			j = k
		}
	}
	f, err := strconv.ParseFloat(rest[:j], 64)
	erange := isRangeErr(err) || (nonZero && isTiny(f))
	return sign(f), i + j, erange
}

func isRangeErr(err error) bool {
	if err == nil {
		return false
	}
	if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
		return true
	}
	return false
}

// isTiny reports whether f underflowed (zero or subnormal), which glibc
// reports with ERANGE.
func isTiny(f float64) bool {
	f = math.Abs(f)
	return f < 2.2250738585072014e-308
}

// strtollHex emulates strtoll(s, NULL, 16) where s starts with "0x". It
// returns the value and whether the result overflowed (ERANGE).
func strtollHex(s string) (int64, bool) {
	i := 0
	if len(s) >= 2 && s[0] == '0' && lower(s[1]) == 'x' && len(s) > 2 && isHexDigit(s[2]) {
		i = 2
	}
	var value uint64
	overflow := false
	for ; i < len(s) && isHexDigit(s[i]); i++ {
		c := lower(s[i])
		var d uint64
		if c >= 'a' {
			d = uint64(c-'a') + 10
		} else {
			d = uint64(c - '0')
		}
		if value > (math.MaxInt64-d)/16 {
			overflow = true
		}
		if !overflow {
			value = value*16 + d
		}
	}
	if overflow {
		return math.MaxInt64, true
	}
	return int64(value), false
}
