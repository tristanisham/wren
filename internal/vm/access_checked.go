//go:build wren_checked

package vm

// Bounds-checked versions of the helpers in access_unchecked.go.

func codeAt(code []byte, ip int) byte { return code[ip] }

func slotAt(stack []Value, i int) *Value { return &stack[i] }
