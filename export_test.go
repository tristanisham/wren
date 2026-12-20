package wren

// LiveHandles reports the number of handles v holds, for tests.
func LiveHandles(v *VM) int { return len(v.handles) + len(v.temps) }
