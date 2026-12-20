package wren

import (
	"bufio"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
)

// ddRelDiff returns |a - b| / |b| for double-doubles.
func ddRelDiff(a, b dd) float64 {
	return math.Abs((a.hi-b.hi)+(a.lo-b.lo)) / math.Abs(b.hi)
}

// TestLibmQuickPhaseError checks that the quick first phase of the
// correctly rounded functions stays well inside the error bound that its
// rounding test assumes. A violation would not always show as a wrong
// result, so it is measured directly against the full double-double path.
func TestLibmQuickPhaseError(t *testing.T) {
	trigOnce.Do(trigInit)
	r := rand.New(rand.NewSource(1))
	n := 200000
	if testing.Short() {
		n = 20000
	}
	var worstTrig, worstAtan float64
	for i := 0; i < n; i++ {
		// Reduced arguments as trigReduce produces them, |r| <= pi/4.
		x := (r.Float64()*2 - 1) * math.Pi / 4
		if i%3 == 0 {
			x = math.Ldexp(r.Float64(), -1-r.Intn(40)) * math.Copysign(1, x)
		}
		red := dd{x, x * 0x1p-54 * (r.Float64()*2 - 1)}
		if x == 0 {
			continue
		}
		s1, c1 := sinCosQuick(red)
		s2, c2 := sinCosDD(red)
		for _, fn := range []byte{'s', 'c', 't'} {
			for nq := 0; nq < 2; nq++ {
				d := ddRelDiff(trigPick(s1, c1, nq, fn), trigPick(s2, c2, nq, fn))
				worstTrig = math.Max(worstTrig, d)
			}
		}

		// atan2Pos on double-double inputs, as asin, acos, atan and atan2
		// call it.
		a := r.Float64()
		y, xx := dd{a, 0}, asinSqrtDD(a)
		if i%2 == 0 {
			y, xx = dd{math.Ldexp(r.Float64(), -r.Intn(30)), 0}, dd{r.Float64() + 0.01, 0}
		}
		if y.hi == 0 {
			continue
		}
		worstAtan = math.Max(worstAtan, ddRelDiff(atan2Pos(y, xx, true), atan2Pos(y, xx, false)))
		worstAtan = math.Max(worstAtan, ddRelDiff(atan2Pos(xx, y, true), atan2Pos(xx, y, false)))
	}
	t.Logf("worst quick-phase relative error: trig 2^%.1f, atan 2^%.1f",
		math.Log2(worstTrig), math.Log2(worstAtan))
	if worstTrig > trigQuickEps/16 {
		t.Errorf("trig quick phase error 2^%.1f exceeds bound/16", math.Log2(worstTrig))
	}
	if worstAtan > atanQuickEps/16 {
		t.Errorf("atan quick phase error 2^%.1f exceeds bound/16", math.Log2(worstAtan))
	}
}

// TestLibmMatchesGlibc compares against results recorded from glibc 2.39
// (x86-64, FMA code path), the libm the C Wren VM uses on Linux. For exp,
// log, log2 and pow every recorded case must match bit for bit. The
// correctly rounded trig functions are not expected to match glibc where
// glibc itself is not correctly rounded; such cases were left out of the
// file when it was generated (they were checked against a 200-bit mpmath
// oracle).
func TestLibmMatchesGlibc(t *testing.T) {
	f, err := os.Open("testdata/libm_glibc.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	fns := map[string]func(x, y float64) float64{
		"exp":   func(x, _ float64) float64 { return libmExp(x) },
		"log":   func(x, _ float64) float64 { return libmLog(x) },
		"log2":  func(x, _ float64) float64 { return libmLog2(x) },
		"pow":   libmPow,
		"sin":   func(x, _ float64) float64 { return libmSin(x) },
		"cos":   func(x, _ float64) float64 { return libmCos(x) },
		"tan":   func(x, _ float64) float64 { return libmTan(x) },
		"asin":  func(x, _ float64) float64 { return libmAsin(x) },
		"acos":  func(x, _ float64) float64 { return libmAcos(x) },
		"atan":  func(x, _ float64) float64 { return libmAtan(x) },
		"atan2": libmAtan2,
	}
	parse := func(s string) float64 {
		u, err := strconv.ParseUint(s, 16, 64)
		if err != nil {
			t.Fatal(err)
		}
		return math.Float64frombits(u)
	}
	sc := bufio.NewScanner(f)
	cases, fails := 0, 0
	for sc.Scan() {
		line := sc.Text()
		if line == "" || line[0] == '#' {
			continue
		}
		p := strings.Fields(line)
		fn := fns[p[0]]
		if fn == nil {
			t.Fatalf("unknown function in %q", line)
		}
		x, y := parse(p[1]), 0.0
		want := p[len(p)-1]
		if len(p) == 4 {
			y = parse(p[2])
		}
		got := strconv.FormatUint(math.Float64bits(fn(x, y)), 16)
		got = strings.Repeat("0", 16-len(got)) + got
		cases++
		if got != want {
			fails++
			if fails <= 20 {
				t.Errorf("%s: got %s, glibc %s", line, got, want)
			}
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if cases < 1000 {
		t.Fatalf("only %d cases read", cases)
	}
	if fails > 0 {
		t.Errorf("%d of %d cases differ from glibc", fails, cases)
	}
}

var benchSink float64

func benchInputs(scale float64) []float64 {
	r := rand.New(rand.NewSource(1))
	v := make([]float64, 1024)
	for i := range v {
		v[i] = (r.Float64()*2 - 1) * scale
	}
	return v
}

func BenchmarkLibmSin(b *testing.B) {
	v := benchInputs(10)
	for i := 0; i < b.N; i++ {
		benchSink += libmSin(v[i&1023])
	}
}

func BenchmarkGoMathSin(b *testing.B) {
	v := benchInputs(10)
	for i := 0; i < b.N; i++ {
		benchSink += math.Sin(v[i&1023])
	}
}

func BenchmarkLibmAcos(b *testing.B) {
	v := benchInputs(1)
	for i := 0; i < b.N; i++ {
		benchSink += libmAcos(v[i&1023])
	}
}

func BenchmarkLibmPow(b *testing.B) {
	v := benchInputs(10)
	for i := 0; i < b.N; i++ {
		benchSink += libmPow(math.Abs(v[i&1023]), 1.7)
	}
}

func BenchmarkGoMathPow(b *testing.B) {
	v := benchInputs(10)
	for i := 0; i < b.N; i++ {
		benchSink += math.Pow(math.Abs(v[i&1023]), 1.7)
	}
}
