package wren

// Port of wren_debug.c (the parts used outside of debug builds).

// debugPrintStackTrace prints the stack trace of the current fiber.
//
// Used when a fiber throws a runtime error which is not caught.
func debugPrintStackTrace(vm *VM) {
	// Bail if the host doesn't enable printing errors.
	if vm.config.ErrorFn == nil {
		return
	}

	fiber := vm.fiber
	if fiber.error.isString() {
		vm.config.ErrorFn(vm, ErrorRuntime, "", -1, cString(fiber.error.asCString()))
	} else {
		// TODO: Print something a little useful here. Maybe the name of the
		// error's class?
		vm.config.ErrorFn(vm, ErrorRuntime, "", -1, "[error object]")
	}

	for i := fiber.numFrames - 1; i >= 0; i-- {
		frame := &fiber.frames[i]
		fn := frame.closure.fn

		// Skip over stub functions for calling methods from the C API.
		if fn.module == nil {
			continue
		}

		// The built-in core module has no name. We explicitly omit it from
		// stack traces since we don't want to highlight to a user the
		// implementation detail of what part of the core module is written
		// in C and what is Wren.
		if fn.module.name == nil {
			continue
		}

		// -1 because IP has advanced past the instruction that it just
		// executed.
		line := fn.debug.sourceLines[frame.ip-1]
		vm.config.ErrorFn(vm, ErrorStackTrace, cString(fn.module.name.value), line,
			cString(fn.debug.name))
	}
}
