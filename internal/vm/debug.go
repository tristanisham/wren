package vm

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
		vm.printStackFrame(frame.closure.fn, frame.ip)

		// A constructor stub the interpreter ran without a frame of its
		// own, stopped after its CONSTRUCT and CALL instructions.
		if frame.stub != nil {
			vm.printStackFrame(frame.stub.fn, constructorStubIP)
		}
	}
}

// constructorStubIP is where a constructor stub's ip is while its
// initializer runs: past CONSTRUCT (1 byte) and CALL_n (3 bytes).
const constructorStubIP = 4

// printStackFrame reports one stack trace line for fn stopped at ip.
func (vm *VM) printStackFrame(fn *ObjFn, ip int) {
	// Skip over stub functions for calling methods from the C API.
	if fn.module == nil {
		return
	}

	// The built-in core module has no name. We explicitly omit it from
	// stack traces since we don't want to highlight to a user the
	// implementation detail of what part of the core module is written
	// in C and what is Wren.
	if fn.module.name == nil {
		return
	}

	// -1 because IP has advanced past the instruction that it just
	// executed.
	line := fn.debug.sourceLines[ip-1]
	vm.config.ErrorFn(vm, ErrorStackTrace, cString(fn.module.name.value), line,
		cString(fn.debug.name))
}
