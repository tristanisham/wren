//go:build !wren_checked

package vm

import "unsafe"

// The interpreter reads bytecode and stack slots through these helpers. This
// build skips the bounds checks: the compiler only emits bytecode whose
// operands and jumps stay inside the function, and sizes each function's
// stack (maxSlots), which callFunction makes room for before the function
// runs, as the C implementation relies on. Build with -tags wren_checked to
// use ordinary bounds-checked slice indexing instead.

func codeAt(code []byte, ip int) byte {
	return *(*byte)(unsafe.Add(unsafe.Pointer(unsafe.SliceData(code)), ip))
}

func slotAt(stack []Value, i int) *Value {
	return (*Value)(unsafe.Add(unsafe.Pointer(unsafe.SliceData(stack)), uintptr(i)*unsafe.Sizeof(Value{})))
}
