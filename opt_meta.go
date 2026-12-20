package wren

// Port of src/optional/wren_opt_meta.c.

func metaCompile(vm *VM) {
	source := vm.GetSlotString(1)
	isExpression := vm.GetSlotBool(2)
	printErrors := vm.GetSlotBool(3)

	// TODO: Allow passing in module?
	// Look up the module surrounding the callsite. This is brittle. The -2
	// walks up the callstack assuming that the meta module has one level of
	// indirection before hitting the user's code. Any change to meta may
	// require this constant to be tweaked.
	currentFiber := vm.fiber
	fn := currentFiber.frames[currentFiber.numFrames-2].closure.fn
	module := fn.module.name.value

	closure := vm.compileSource(&module, source, isExpression, printErrors)

	// Return the result. We can't use the public API for this since we have
	// a bare ObjClosure.
	if closure == nil {
		vm.fiber.stack[vm.apiStack] = nullVal
	} else {
		vm.fiber.stack[vm.apiStack] = objVal(closure)
	}
}

func metaGetModuleVariables(vm *VM) {
	vm.EnsureSlots(3)

	moduleValue := mapGet(vm.modules, vm.fiber.stack[vm.apiStack+1])
	if moduleValue.isUndefined() {
		vm.fiber.stack[vm.apiStack] = nullVal
		return
	}

	module := moduleValue.asModule()
	names := newList(vm, module.variableNames.count())
	vm.fiber.stack[vm.apiStack] = objVal(names)

	for i := range names.elements {
		names.elements[i] = objVal(module.variableNames.data[i])
	}
}

func metaBindForeignMethod(vm *VM, className string, isStatic bool, signature string) ForeignMethodFn {
	// There is only one foreign method in the meta module.
	if signature == "compile_(_,_,_)" {
		return metaCompile
	}

	if signature == "getModuleVariables_(_)" {
		return metaGetModuleVariables
	}

	return nil
}
