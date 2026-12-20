package wren_test

import (
	"errors"
	"math"
	"testing"

	"github.com/tristanisham/wren"
)

type userID int64

func TestToNumber(t *testing.T) {
	ok := func(f float64, err error) bool { return err == nil }
	bad := func(f float64, err error) bool { return errors.Is(err, wren.ErrNotRepresentable) }
	for _, tc := range []struct {
		name string
		good bool
	}{
		{"2^53", ok(wren.ToNumber(int64(1) << 53))},
		{"2^53+1", bad(wren.ToNumber(int64(1)<<53 + 1))},
		{"2^62 (a power of two)", ok(wren.ToNumber(int64(1) << 62))},
		{"MaxInt64", bad(wren.ToNumber(int64(math.MaxInt64)))},
		{"MinInt64", ok(wren.ToNumber(int64(math.MinInt64)))},
		{"-2^53-1", bad(wren.ToNumber(-(int64(1) << 53) - 1))},
		{"MaxUint64", bad(wren.ToNumber(uint64(math.MaxUint64)))},
		{"2^63 unsigned", ok(wren.ToNumber(uint64(1) << 63))},
		{"int8", ok(wren.ToNumber(int8(-128)))},
		{"named type", ok(wren.ToNumber(userID(42)))},
		{"named type 2^53+1", bad(wren.ToNumber(userID(1<<53 + 1)))},
		{"float32", ok(wren.ToNumber(float32(0.1)))},
		{"NaN", ok(wren.ToNumber(math.NaN()))},
	} {
		if !tc.good {
			t.Errorf("ToNumber %s: wrong result", tc.name)
		}
	}
	if f, _ := wren.ToNumber(float32(0.1)); f != float64(float32(0.1)) {
		t.Errorf("float32 converted to %v", f)
	}
}

func TestFromNumber(t *testing.T) {
	check := func(name string, got any, err error, want any) {
		t.Helper()
		if want == nil {
			if !errors.Is(err, wren.ErrNotRepresentable) {
				t.Errorf("%s: got %v, %v; want ErrNotRepresentable", name, got, err)
			}
			return
		}
		if err != nil || got != want {
			t.Errorf("%s: got %v (%T), %v; want %v", name, got, got, err, want)
		}
	}
	i8, err := wren.FromNumber[int8](127)
	check("int8 127", i8, err, int8(127))
	i8, err = wren.FromNumber[int8](128)
	check("int8 128", i8, err, nil)
	i8, err = wren.FromNumber[int8](-128)
	check("int8 -128", i8, err, int8(-128))
	i8, err = wren.FromNumber[int8](-129)
	check("int8 -129", i8, err, nil)
	n, err := wren.FromNumber[int](1.5)
	check("int 1.5", n, err, nil)
	n, err = wren.FromNumber[int](math.NaN())
	check("int NaN", n, err, nil)
	n, err = wren.FromNumber[int](math.Inf(1))
	check("int +Inf", n, err, nil)
	n, err = wren.FromNumber[int](math.Copysign(0, -1))
	check("int -0", n, err, 0)
	u8, err := wren.FromNumber[uint8](-1)
	check("uint8 -1", u8, err, nil)
	i64, err := wren.FromNumber[int64](0x1p63)
	check("int64 2^63", i64, err, nil)
	i64, err = wren.FromNumber[int64](-0x1p63)
	check("int64 -2^63", i64, err, int64(math.MinInt64))
	u64, err := wren.FromNumber[uint64](0x1p64)
	check("uint64 2^64", u64, err, nil)
	u64, err = wren.FromNumber[uint64](0x1p63)
	check("uint64 2^63", u64, err, uint64(1)<<63)
	f32, err := wren.FromNumber[float32](1e39)
	check("float32 1e39", f32, err, nil)
	f32, err = wren.FromNumber[float32](math.Inf(-1))
	check("float32 -Inf", f32, err, float32(math.Inf(-1)))
	f32, err = wren.FromNumber[float32](0.1)
	check("float32 0.1", f32, err, float32(0.1))
	id, err := wren.FromNumber[userID](7)
	check("named type", id, err, userID(7))
}

func TestNumbersAcrossTheAPI(t *testing.T) {
	v, out := newVM(t)
	err := v.Define("main", "Host", wren.Class{Methods: map[string]wren.Func{
		"static half(_)": func(args []any) (any, error) {
			n, err := wren.Arg[int](args, 1)
			if err != nil {
				return nil, err
			}
			return n / 2, nil
		},
		"static big()": func(args []any) (any, error) { return uint64(math.MaxUint64), nil },
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := v.Interpret("main", `class Host {
  foreign static half(n)
  foreign static big()
}
class Id {
  static of(x) { x }
}
var count = 12
var name = "x"
System.print(Host.half(9))
System.print(Fiber.new { Host.half(1.5) }.try())
System.print(Fiber.new { Host.half("a") }.try())
`); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "4\nwren: number not representable: 1.5 does not fit in int\nwren: argument 1 is a string, not a number\n" {
		t.Errorf("output %q", got)
	}

	// A Func returning a number Wren cannot hold is a runtime error that
	// unwraps to ErrNotRepresentable.
	err = v.Interpret("main", "Host.big()")
	var re *wren.RuntimeError
	if !errors.As(err, &re) || !errors.Is(err, wren.ErrNotRepresentable) {
		t.Errorf("big(): %v", err)
	}

	// Call arguments are checked the same way, in every container.
	id, _ := v.Lookup("main", "Id")
	for _, arg := range []any{int64(1<<53 + 1), []int64{1, 1<<53 + 1}, map[string]uint64{"a": math.MaxUint64}} {
		if _, err := id.Call("of(_)", arg); !errors.Is(err, wren.ErrNotRepresentable) {
			t.Errorf("Call with %v: %v", arg, err)
		}
	}

	// Generic methods.
	if n, err := v.VariableNumber[uint16]("main", "count"); n != 12 || err != nil {
		t.Errorf("VariableNumber = %v, %v", n, err)
	}
	if _, err := v.VariableNumber[int]("main", "name"); err == nil {
		t.Error("VariableNumber of a string succeeded")
	}
	if n, err := id.CallNumber[int64]("of(_)", int64(1)<<60); n != 1<<60 || err != nil {
		t.Errorf("CallNumber = %v, %v", n, err)
	}
	if _, err := id.CallNumber[int8]("of(_)", 300); !errors.Is(err, wren.ErrNotRepresentable) {
		t.Errorf("CallNumber[int8](300): %v", err)
	}
	if _, err := wren.Arg[int]([]any{1.0}, 3); err == nil {
		t.Error("Arg out of range succeeded")
	}
}
