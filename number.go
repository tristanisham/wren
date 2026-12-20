package wren

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/tristanisham/wren/internal/vm"
)

// Number is any Go integer or floating-point type.
//
// Wren has a single number type, a float64. It holds every integer up to
// 2^53 in magnitude exactly, but larger integers only if they are multiples
// of a high enough power of two. The generic functions and methods that take
// a Number convert exactly or return an error wrapping ErrNotRepresentable,
// instead of silently rounding.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

// ErrNotRepresentable reports a number that cannot be converted without
// changing its value. Integers are converted from Go to Wren the same way
// wherever Go values become Wren values (Call arguments, Func results), so
// an int64 above 2^53 that a float64 cannot hold is an error there too.
var ErrNotRepresentable = vm.ErrNotRepresentable

// numKind describes T: whether it is a floating-point type, and for integer
// types whether it is signed and its size in bits.
func numKind[T Number]() (isFloat, signed bool, bits int) {
	var half T = 1
	half /= 2 // 0.5 for floats, 0 for integers
	var zero T
	// zero-1 wraps around to the maximum for unsigned types.
	return half != 0, zero-1 < 0, int(unsafe.Sizeof(zero)) * 8
}

// ToNumber converts x to a Wren number. It fails for integers that a float64
// cannot hold exactly. Floating-point values always convert (float32 to
// float64 is exact).
func ToNumber[T Number](x T) (float64, error) {
	isFloat, signed, _ := numKind[T]()
	switch {
	case isFloat:
		return float64(x), nil
	case signed:
		if !vm.ExactInt64(int64(x)) {
			return 0, fmt.Errorf("%w: %v (%T) is not exactly representable as a Wren number", ErrNotRepresentable, x, x)
		}
	default:
		if !vm.ExactUint64(uint64(x)) {
			return 0, fmt.Errorf("%w: %v (%T) is not exactly representable as a Wren number", ErrNotRepresentable, x, x)
		}
	}
	return float64(x), nil
}

// FromNumber converts the Wren number f to T. For an integer type, f must be
// a whole number within T's range (so NaN and infinities fail). For float32,
// f is rounded to the nearest float32, and fails only if a finite f is too
// large for float32.
func FromNumber[T Number](f float64) (T, error) {
	isFloat, signed, bits := numKind[T]()
	var lo, hi float64 // the range is [lo, hi)
	switch {
	case isFloat:
		if bits == 32 && !math.IsInf(f, 0) && math.IsInf(float64(float32(f)), 0) {
			return 0, fmt.Errorf("%w: %v overflows float32", ErrNotRepresentable, f)
		}
		return T(f), nil
	case signed:
		lo, hi = -math.Ldexp(1, bits-1), math.Ldexp(1, bits-1)
	default:
		lo, hi = 0, math.Ldexp(1, bits)
	}
	if !(f >= lo && f < hi) || f != math.Trunc(f) {
		var zero T
		return 0, fmt.Errorf("%w: %v does not fit in %T", ErrNotRepresentable, f, zero)
	}
	return T(f), nil
}

// Arg returns args[i], a Wren number, as T (see FromNumber). It is meant for
// the arguments of a Func: in a method call, Arg[int](args, 1) is the first
// argument after the receiver. It fails if i is out of range or the argument
// is not a number.
func Arg[T Number](args []any, i int) (T, error) {
	if i < 0 || i >= len(args) {
		return 0, fmt.Errorf("wren: no argument %d (got %d)", i, len(args))
	}
	f, ok := args[i].(float64)
	if !ok {
		return 0, fmt.Errorf("wren: argument %d is %s, not a number", i, describe(args[i]))
	}
	return FromNumber[T](f)
}

// describe names the Wren kind of a converted value for error messages.
func describe(x any) string {
	switch x.(type) {
	case nil:
		return "null"
	case bool:
		return "a bool"
	case string:
		return "a string"
	case []any:
		return "a list"
	case map[any]any:
		return "a map"
	case *Handle:
		return "an object"
	}
	return fmt.Sprintf("a foreign object (%T)", x)
}

// VariableNumber returns the top-level variable name of module, which must
// hold a number, as T (see FromNumber).
func (v *VM) VariableNumber[T Number](module, name string) (T, error) {
	x, err := v.Variable(module, name)
	if err != nil {
		return 0, err
	}
	f, ok := x.(float64)
	if !ok {
		return 0, fmt.Errorf("wren: variable %s in module %q is %s, not a number", name, module, describe(x))
	}
	return FromNumber[T](f)
}

// CallNumber is Call for a method that returns a number, converted to T
// (see FromNumber).
func (h *Handle) CallNumber[T Number](signature string, args ...any) (T, error) {
	x, err := h.Call(signature, args...)
	if err != nil {
		return 0, err
	}
	f, ok := x.(float64)
	if !ok {
		return 0, fmt.Errorf("wren: %s returned %s, not a number", signature, describe(x))
	}
	return FromNumber[T](f)
}
