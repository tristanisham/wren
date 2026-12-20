package wren

// Value is a Go representation of a Wren value. A nil Value denotes Wren null.
// Wren strings are byte strings and can contain embedded NUL bytes.
type Value interface{ wrenValue() }

type Bool bool
type Number float64
type String string

func (Bool) wrenValue()   {}
func (Number) wrenValue() {}
func (String) wrenValue() {}

// Reference keeps a non-scalar Wren value alive. It belongs to the VM that
// returned it. Close it when no longer needed, or let VM.Close release it.
type Reference struct {
	owner *VM
}

func (*Reference) wrenValue() {}

// Close releases the reference. This is safe to call repeatedly outside a VM
// operation. A reference supplied as a foreign-method argument expires when
// that method returns and cannot be retained.
func (r *Reference) Close() error {
	if r == nil || r.owner == nil {
		return nil
	}
	if r.owner.active {
		return ErrBusy
	}
	r.owner.release(r)
	return nil
}
