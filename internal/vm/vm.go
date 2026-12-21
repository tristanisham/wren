package vm

import (
	"math"
	"strings"
	"sync/atomic"
	"time"
)

// Port of wren_vm.h / wren_vm.c.

// VM is a single virtual machine for executing Wren code.
//
// Wren has no global state, so all state stored by a running interpreter
// lives here. A VM must only be used from one goroutine at a time.
type VM struct {
	boolClass   *ObjClass
	classClass  *ObjClass
	fiberClass  *ObjClass
	fnClass     *ObjClass
	listClass   *ObjClass
	mapClass    *ObjClass
	nullClass   *ObjClass
	numClass    *ObjClass
	objectClass *ObjClass
	rangeClass  *ObjClass
	stringClass *ObjClass

	// The fiber that is currently running.
	fiber *ObjFiber

	// The loaded modules. Each key is an ObjString (except for the main
	// module, whose key is null) for the module's name and the value is the
	// ObjModule for the module.
	modules *ObjMap

	// The most recently imported module. More specifically, the module whose
	// code has most recently finished executing.
	lastModule *ObjModule

	// The number of bytes that are known to be currently allocated, and the
	// threshold for the next collection.
	bytesAllocated int
	nextGC         int

	// The list of handles to values that the host is holding on to.
	handles *Handle

	// Index into fiber.stack of the first slot visible to the embedding API,
	// or -1 when no foreign call is in progress (the C API's NULL).
	apiStack int

	config Configuration

	// All method names used anywhere in the program.
	methodNames SymbolTable

	// Foreign objects whose class has a finalizer, in allocation order.
	finalizable []*ObjForeign

	// numOps maps a method symbol to the numOp the interpreter computes
	// inline when the receiver and the argument are both numbers (0 for
	// every other symbol). Set once by initializeCore.
	numOps    []uint8
	notSymbol int

	// interrupt is set by Interrupt (from any goroutine) to the message of
	// the runtime error to raise.
	interrupt atomic.Pointer[string]

	// Mark epoch for the current collection.
	markEpoch uint32
	gray      []Value

	// Strings allocated before the String class existed. Their class is
	// patched once core is initialized.
	bootStrings []*ObjString

	startTime time.Time
}

func (vm *VM) captureUpvalue(fiber *ObjFiber, slot int) *ObjUpvalue {
	// If there are no open upvalues at all, we must need a new one.
	if fiber.openUpvalues == nil {
		fiber.openUpvalues = newUpvalue(vm, &fiber.stack[slot], slot)
		return fiber.openUpvalues
	}

	var prevUpvalue *ObjUpvalue
	upvalue := fiber.openUpvalues

	// Walk towards the bottom of the stack until we find a previously
	// existing upvalue or pass where it should be.
	for upvalue != nil && upvalue.slot > slot {
		prevUpvalue = upvalue
		upvalue = upvalue.next
	}

	// Found an existing upvalue for this local.
	if upvalue != nil && upvalue.slot == slot {
		return upvalue
	}

	// We've walked past this local on the stack, so there must not be an
	// upvalue for it already. Make a new one and link it in in the right
	// place to keep the list sorted.
	createdUpvalue := newUpvalue(vm, &fiber.stack[slot], slot)
	if prevUpvalue == nil {
		// The new one is the first one in the list.
		fiber.openUpvalues = createdUpvalue
	} else {
		prevUpvalue.next = createdUpvalue
	}

	createdUpvalue.next = upvalue
	return createdUpvalue
}

// closeUpvalues closes any open upvalues that have been created for stack
// slots at last and above.
func closeUpvalues(fiber *ObjFiber, last int) {
	for fiber.openUpvalues != nil && fiber.openUpvalues.slot >= last {
		upvalue := fiber.openUpvalues

		// Move the value into the upvalue itself and point the upvalue to it.
		upvalue.closed = *upvalue.value
		upvalue.value = &upvalue.closed

		// Remove it from the open upvalue list.
		fiber.openUpvalues = upvalue.next
	}
}

// findForeignMethod looks up a foreign method in moduleName on className
// with signature.
func (vm *VM) findForeignMethod(moduleName, className string, isStatic bool, signature string) ForeignMethodFn {
	var method ForeignMethodFn

	if vm.config.BindForeignMethodFn != nil {
		method = vm.config.BindForeignMethodFn(vm, moduleName, className, isStatic, signature)
	}

	// If the host didn't provide it, see if it's an optional one.
	if method == nil {
		if moduleName == "meta" {
			method = metaBindForeignMethod(vm, className, isStatic, signature)
		}
		if moduleName == "random" {
			method = randomBindForeignMethod(vm, className, isStatic, signature)
		}
	}

	return method
}

// bindMethodValue defines symbol as a method on classObj with
// implementation methodValue.
//
// Sets the current fiber's error if the method is foreign and could not be
// found.
func (vm *VM) bindMethodValue(methodType Code, symbol int, module *ObjModule, classObj *ObjClass, methodValue Value) {
	className := classObj.name.value
	if methodType == opMethodStatic {
		classObj = classObj.classObj
	}

	var method Method
	if methodValue.isString() {
		name := methodValue.asGoString()
		method.typ = methodForeign
		foreign := vm.findForeignMethod(moduleName(module), className,
			methodType == opMethodStatic, name)
		method.ext = &methodExt{foreign: foreign}

		if foreign == nil {
			vm.fiber.error = newStringVal(vm, "Could not find foreign method '"+
				name+"' for class "+classObj.name.value+" in module '"+
				moduleName(module)+"'.")
			return
		}
	} else {
		method.closure = methodValue.asClosure()
		method.typ = methodBlock

		// Patch up the bytecode now that we know the superclass.
		bindMethodCode(classObj, method.closure.fn)

		// The field indices are final now.
		code := method.closure.fn.code
		switch {
		case len(code) >= 3 && Code(code[0]) == opLoadFieldThis &&
			Code(code[2]) == opReturn:
			method.typ = methodGetter
			method.field = code[1]
		case len(code) >= 4 && Code(code[0]) == opLoadLocal1 &&
			Code(code[1]) == opStoreFieldThis && Code(code[3]) == opReturn:
			method.typ = methodSetter
			method.field = code[2]
		case len(code) >= 5 && Code(code[0]) == opConstruct &&
			Code(code[1]) >= opCall0 && Code(code[1]) <= opCall16 &&
			Code(code[4]) == opReturn:
			method.typ = methodConstructor
		}
	}

	bindMethod(vm, classObj, symbol, method)
}

func moduleName(module *ObjModule) string {
	if module.name == nil {
		return ""
	}
	return module.name.value
}

func (vm *VM) callForeign(fiber *ObjFiber, foreign ForeignMethodFn, numArgs int) {
	vm.apiStack = fiber.stackTop - numArgs

	foreign(vm)

	// Discard the stack slots for the arguments and temporaries but leave
	// one for the result.
	fiber.stackTop = vm.apiStack + 1

	vm.apiStack = -1
}

// runtimeError handles the current fiber having aborted because of an error.
//
// Walks the call chain of fibers, aborting each one until it hits a fiber
// that handles the error. If none do, tells the VM to stop.
func (vm *VM) runtimeError() {
	current := vm.fiber
	errorValue := current.error

	for current != nil {
		// Every fiber along the call chain gets aborted with the same error.
		current.error = errorValue

		// If the caller ran this fiber using "try", give it the error and
		// stop.
		if current.state == fiberTry {
			// Make the caller's try method return the error message.
			current.caller.stack[current.caller.stackTop-1] = vm.fiber.error
			vm.fiber = current.caller
			return
		}

		// Otherwise, unhook the caller since we will never resume and return
		// to it.
		caller := current.caller
		current.caller = nil
		current = caller
	}

	// If we got here, nothing caught the error, so show the stack trace.
	debugPrintStackTrace(vm)
	vm.fiber = nil
	vm.apiStack = -1
}

// methodNotFound aborts the current fiber with an appropriate method not
// found error for a method with symbol on classObj.
func (vm *VM) methodNotFound(classObj *ObjClass, symbol int) {
	vm.fiber.error = newStringVal(vm, classObj.name.value+" does not implement '"+
		vm.methodNames.data[symbol].value+"'.")
}

// getModule looks up the previously loaded module with name.
func (vm *VM) getModule(name Value) *ObjModule {
	moduleValue := mapGet(vm.modules, name)
	if moduleValue.isUndefined() {
		return nil
	}
	return moduleValue.asModule()
}

func (vm *VM) compileInModule(name Value, source string, isExpression, printErrors bool) *ObjClosure {
	// See if the module has already been loaded.
	module := vm.getModule(name)
	if module == nil {
		var nameString *ObjString
		if !name.isNull() {
			nameString = name.asString()
		}
		module = newModule(vm, nameString)

		// Store it in the VM's module registry so we don't load the same
		// module multiple times.
		mapSet(vm, vm.modules, name, objVal(module))

		// Implicitly import the core module.
		coreModule := vm.getModule(nullVal)
		for i := 0; i < len(coreModule.variables); i++ {
			defineVariable(vm, module, coreModule.variableNames.data[i].value,
				coreModule.variables[i], nil)
		}
	}

	fn := compile(vm, module, source, isExpression, printErrors)
	if fn == nil {
		// TODO: Should we still store the module even if it didn't compile?
		return nil
	}

	return newClosure(vm, fn)
}

// validateSuperclass verifies that superclassValue is a valid object to
// inherit from. That means it must be a class and cannot be the class of
// any built-in type.
//
// Also validates that it doesn't result in a class with too many fields and
// the other limitations foreign classes have.
//
// If successful, returns null. Otherwise, returns a string for the runtime
// error message.
func (vm *VM) validateSuperclass(name Value, superclassValue Value, numFields int) Value {
	// Make sure the superclass is a class.
	if !superclassValue.isClass() {
		return newStringVal(vm, "Class '"+name.asGoString()+
			"' cannot inherit from a non-class object.")
	}

	// Make sure it doesn't inherit from a sealed built-in type. Primitive
	// methods on these classes assume the instance is one of the other Obj*
	// types and will fail horribly if it's actually an ObjInstance.
	superclass := superclassValue.asClass()
	if superclass == vm.classClass ||
		superclass == vm.fiberClass ||
		superclass == vm.fnClass || // Includes OBJ_CLOSURE.
		superclass == vm.listClass ||
		superclass == vm.mapClass ||
		superclass == vm.rangeClass ||
		superclass == vm.stringClass ||
		superclass == vm.boolClass ||
		superclass == vm.nullClass ||
		superclass == vm.numClass {
		return newStringVal(vm, "Class '"+name.asGoString()+
			"' cannot inherit from built-in class '"+superclass.name.value+"'.")
	}

	if superclass.numFields == -1 {
		return newStringVal(vm, "Class '"+name.asGoString()+
			"' cannot inherit from foreign class '"+superclass.name.value+"'.")
	}

	if numFields == -1 && superclass.numFields > 0 {
		return newStringVal(vm, "Foreign class '"+name.asGoString()+
			"' may not inherit from a class with fields.")
	}

	if superclass.numFields+numFields > maxFields {
		return newStringVal(vm, "Class '"+name.asGoString()+
			"' may not have more than 255 fields, including inherited ones.")
	}

	return nullVal
}

func (vm *VM) bindForeignClass(classObj *ObjClass, module *ObjModule) {
	var methods ForeignClassMethods

	// Check the optional built-in module first so the host can override it.
	if vm.config.BindForeignClassFn != nil {
		methods = vm.config.BindForeignClassFn(vm, moduleName(module), classObj.name.value)
	}

	// If the host didn't provide it, see if it's a built in optional module.
	if methods.Allocate == nil && methods.Finalize == nil && methods.FinalizeValue == nil {
		if moduleName(module) == "random" {
			methods = randomBindForeignClass(vm, moduleName(module), classObj.name.value)
		}
	}

	symbol := vm.methodNames.ensure(vm, "<allocate>")
	if methods.Allocate != nil {
		bindMethod(vm, classObj, symbol, Method{typ: methodForeign, ext: &methodExt{foreign: methods.Allocate}})
	}

	// Add the symbol even if there is no finalizer so we can ensure that the
	// symbol itself is always in the symbol table.
	symbol = vm.methodNames.ensure(vm, "<finalize>")
	if methods.Finalize != nil || methods.FinalizeValue != nil {
		bindMethod(vm, classObj, symbol, Method{typ: methodForeign, ext: &methodExt{
			finalizer: methods.Finalize, finalizerValue: methods.FinalizeValue}})
	}
}

// endClass completes the process for creating a new class.
//
// The class attributes instance and the class itself should be on the top
// of the fiber's stack.
//
// This process handles moving the attribute data for a class from compile
// time to runtime, since it now has all the attributes associated with a
// class, including for methods.
func (vm *VM) endClass() {
	// Pull the attributes and class off the stack.
	attributes := vm.fiber.stack[vm.fiber.stackTop-2]
	classValue := vm.fiber.stack[vm.fiber.stackTop-1]

	// Remove the stack items.
	vm.fiber.stackTop -= 2

	classObj := classValue.asClass()
	classObj.attributes = attributes
}

// createClass creates a new class.
//
// If numFields is -1, the class is a foreign class. The name and superclass
// should be on top of the fiber's stack. After calling this, the top of the
// stack will contain the new class.
//
// Aborts the current fiber if an error occurs.
func (vm *VM) createClass(numFields int, module *ObjModule) {
	// Pull the name and superclass off the stack.
	name := vm.fiber.stack[vm.fiber.stackTop-2]
	superclass := vm.fiber.stack[vm.fiber.stackTop-1]

	// We have two values on the stack and we are going to leave one, so
	// discard the other slot.
	vm.fiber.stackTop--

	vm.fiber.error = vm.validateSuperclass(name, superclass, numFields)
	if hasError(vm.fiber) {
		return
	}

	classObj := newClass(vm, superclass.asClass(), numFields, name.asString())
	vm.fiber.stack[vm.fiber.stackTop-1] = objVal(classObj)

	if numFields == -1 {
		vm.bindForeignClass(classObj, module)
	}
}

func (vm *VM) createForeign(fiber *ObjFiber, stackStart int) {
	classObj := fiber.stack[stackStart].asClass()

	// TODO: Don't look up every time.
	symbol := vm.methodNames.find("<allocate>")

	// The class should have an allocator.
	if symbol == -1 || symbol >= len(classObj.methods) ||
		classObj.methods[symbol].typ != methodForeign {
		panic("Class should have allocator.")
	}
	method := &classObj.methods[symbol]

	// Pass the constructor arguments to the allocator as well.
	vm.apiStack = stackStart

	method.ext.foreign(vm)

	vm.apiStack = -1
}

func classHasFinalizer(vm *VM, classObj *ObjClass) bool {
	symbol := vm.methodNames.find("<finalize>")
	if symbol == -1 || symbol >= len(classObj.methods) {
		return false
	}
	return classObj.methods[symbol].typ != methodNone
}

func finalizeForeign(vm *VM, foreign *ObjForeign) {
	// TODO: Don't look up every time.
	symbol := vm.methodNames.find("<finalize>")
	if symbol == -1 {
		return
	}

	// If there are no finalizers, don't finalize it.
	classObj := foreign.classObj
	if symbol >= len(classObj.methods) {
		return
	}

	method := &classObj.methods[symbol]
	if method.typ == methodNone {
		return
	}
	if method.ext.finalizer != nil {
		method.ext.finalizer(foreign.data)
	}
	if method.ext.finalizerValue != nil {
		method.ext.finalizerValue(foreign.value)
	}
}

// resolveModule lets the host resolve an imported module name if it wants
// to.
func (vm *VM) resolveModule(name Value) Value {
	// If the host doesn't care to resolve, leave the name alone.
	if vm.config.ResolveModuleFn == nil {
		return name
	}

	fiber := vm.fiber
	fn := fiber.frames[fiber.numFrames-1].closure.fn
	importer := fn.module.name

	importerName := ""
	if importer != nil {
		importerName = importer.value
	}
	resolved, ok := vm.config.ResolveModuleFn(vm, importerName, name.asGoString())
	if !ok {
		importerValue := "(null)"
		if importer != nil {
			importerValue = importer.value
		}
		vm.fiber.error = newStringVal(vm, "Could not resolve module '"+
			name.asGoString()+"' imported from '"+importerValue+"'.")
		return nullVal
	}

	// If they resolved to the exact same string, we don't need to copy it.
	if resolved == name.asGoString() {
		return name
	}

	return newStringVal(vm, resolved)
}

func (vm *VM) importModule(name Value) Value {
	name = vm.resolveModule(name)
	if hasError(vm.fiber) {
		return nullVal
	}

	// If the module is already loaded, we don't need to do anything.
	existing := mapGet(vm.modules, name)
	if !existing.isUndefined() {
		return existing
	}

	var result LoadModuleResult
	found := false

	// Let the host try to provide the module.
	if vm.config.LoadModuleFn != nil {
		result, found = vm.config.LoadModuleFn(vm, name.asGoString())
	}

	// If the host didn't provide it, see if it's a built in optional module.
	if !found {
		result.OnComplete = nil
		nameString := name.asGoString()
		if nameString == "meta" {
			result.Source = metaSource
			found = true
		}
		if nameString == "random" {
			result.Source = randomSource
			found = true
		}
	}

	if !found {
		vm.fiber.error = newStringVal(vm, "Could not load module '"+name.asGoString()+"'.")
		return nullVal
	}

	moduleClosure := vm.compileInModule(name, result.Source, false, true)

	// Now that we're done, give the result back in case there's cleanup to
	// do.
	if result.OnComplete != nil {
		result.OnComplete(vm, name.asGoString(), result)
	}

	if moduleClosure == nil {
		vm.fiber.error = newStringVal(vm, "Could not compile module '"+name.asGoString()+"'.")
		return nullVal
	}

	// Return the closure that executes the module.
	return objVal(moduleClosure)
}

func (vm *VM) getModuleVariable(module *ObjModule, variableName Value) Value {
	variable := variableName.asString()
	variableEntry := module.variableNames.find(variable.value)

	// It's a runtime error if the imported variable does not exist.
	if variableEntry != -1 {
		return module.variables[variableEntry]
	}

	vm.fiber.error = newStringVal(vm, "Could not find a variable named '"+
		variable.value+"' in module '"+moduleName(module)+"'.")
	return nullVal
}

func checkArity(vm *VM, value Value, numArgs int) bool {
	fn := value.asClosure().fn

	// We only care about missing arguments, not extras. The "- 1" is because
	// numArgs includes the receiver, the function itself, which we don't
	// want to count.
	if numArgs-1 >= fn.arity {
		return true
	}

	vm.fiber.error = newStringVal(vm, "Function expects more arguments.")
	return false
}

// callFunction pushes closure onto fiber's callstack to invoke it. Expects
// numArgs arguments (including the receiver) to be on the top of the stack
// already.
func (vm *VM) callFunction(fiber *ObjFiber, closure *ObjClosure, numArgs int) {
	// Grow the call frame array if needed.
	if fiber.numFrames+1 > len(fiber.frames) {
		max := len(fiber.frames) * 2
		vm.bytesAllocated += (max - len(fiber.frames)) * sizeFrame
		frames := make([]CallFrame, max)
		copy(frames, fiber.frames)
		if len(fiber.frames) == initialCallFrames {
			clear(fiber.frames)
		}
		fiber.frames = frames
	}

	// Grow the stack if needed.
	needed := fiber.stackTop + closure.fn.maxSlots
	vm.ensureStack(fiber, needed)

	appendCallFrame(fiber, closure, fiber.stackTop-numArgs)
}

// runInterpreter is the main bytecode interpreter loop. This is where the
// magic happens. It is also, as you can imagine, highly
// performance-critical.
func (vm *VM) runInterpreter(fiber *ObjFiber) InterpretResult {
	// Remember the current fiber so we can find it if a GC happens.
	vm.fiber = fiber
	fiber.state = fiberRoot

	// Hoist these into local variables. They are accessed frequently in the
	// loop but assigned less frequently.
	var (
		frame      *CallFrame
		stackStart int
		ip         int
		fn         *ObjFn
		code       []byte

		// The current fiber's stack and stack top, cached. They are written
		// back to the fiber (fiber.stackTop = sp) before anything that can
		// read them, allocate, or switch fibers, and reloaded afterwards,
		// since calls can grow (reallocate) the stack.
		stack []Value
		sp    int
	)

	frame, stackStart, ip, fn, code = frameState(fiber)
	stack, sp = fiber.stack, fiber.stackTop

	var (
		numArgs  int
		symbol   int
		argStart int
		classObj *ObjClass
		cond     bool
	)

	for {
		instruction := Code(codeAt(code, ip))
		ip++

		switch instruction {
		case opLoadLocal0, opLoadLocal1, opLoadLocal2, opLoadLocal3,
			opLoadLocal4, opLoadLocal5, opLoadLocal6, opLoadLocal7, opLoadLocal8:
			*slotAt(stack, sp) = *slotAt(stack, stackStart+int(instruction-opLoadLocal0))
			sp++

			// The pairs below are the most common ones in running code.
			// Handling the second instruction here saves a trip through
			// the switch, whose single indirect jump predicts poorly.
			next := Code(codeAt(code, ip))
			if next >= opLoadLocal0 && next <= opLoadLocal8 {
				*slotAt(stack, sp) = *slotAt(stack, stackStart+int(next-opLoadLocal0))
				sp++
				ip++
				next = Code(codeAt(code, ip))
			}
			if next >= opCall0 && next <= opCall16 {
				ip++
				if next == opCall1 {
					goto doCall1
				}
				instruction = next
				goto doCall
			}
			if next == opConstant {
				ip++
				goto loadConstant
			}
			if next == opReturn {
				ip++
				goto doReturn
			}

		case opLoadLocal:
			*slotAt(stack, sp) = *slotAt(stack, stackStart+int(codeAt(code, ip)))
			ip++
			sp++

		case opLoadFieldThis:
			field := codeAt(code, ip)
			ip++
			instance := slotAt(stack, stackStart).asInstance()
			*slotAt(stack, sp) = instance.fields[field]
			sp++
			switch Code(codeAt(code, ip)) {
			case opReturn:
				ip++
				goto doReturn
			case opConstant:
				ip++
				goto loadConstant
			case opCall0:
				ip++
				instruction = opCall0
				goto doCall
			case opCall1:
				ip++
				goto doCall1
			}

		case opPop:
			sp--

		case opNull:
			*slotAt(stack, sp) = nullVal
			sp++

		case opFalse:
			*slotAt(stack, sp) = falseVal
			sp++

		case opTrue:
			*slotAt(stack, sp) = trueVal
			sp++

		case opStoreLocal:
			*slotAt(stack, stackStart+int(codeAt(code, ip))) = *slotAt(stack, sp-1)
			ip++
			switch Code(codeAt(code, ip)) {
			case opPop:
				ip++
				sp--
			case opJumpIf:
				// The loop condition of a for statement.
				sp--
				if isFalsyValue(*slotAt(stack, sp)) {
					ip += 3 + (int(codeAt(code, ip+1))<<8 | int(codeAt(code, ip+2)))
				} else {
					ip += 3
				}
			}

		case opConstant:
			goto loadConstant

		case opCall1:
			goto doCall1

		case opCall0, opCall2, opCall3, opCall4, opCall5, opCall6,
			opCall7, opCall8, opCall9, opCall10, opCall11, opCall12, opCall13,
			opCall14, opCall15, opCall16:
			goto doCall

		case opSuper0, opSuper1, opSuper2, opSuper3, opSuper4, opSuper5,
			opSuper6, opSuper7, opSuper8, opSuper9, opSuper10, opSuper11,
			opSuper12, opSuper13, opSuper14, opSuper15, opSuper16:
			// Add one for the implicit receiver argument.
			numArgs = int(instruction-opSuper0) + 1
			symbol = int(codeAt(code, ip))<<8 | int(codeAt(code, ip+1))
			ip += 2

			// The receiver is the first argument.
			argStart = sp - numArgs

			// The superclass is stored in a constant.
			classObj = fn.constants[int(codeAt(code, ip))<<8|int(codeAt(code, ip+1))].asClass()
			ip += 2
			goto completeCall

		case opLoadUpvalue:
			upvalues := frame.closure.upvalues
			*slotAt(stack, sp) = *upvalues[codeAt(code, ip)].value
			ip++
			sp++

		case opStoreUpvalue:
			upvalues := frame.closure.upvalues
			*upvalues[codeAt(code, ip)].value = *slotAt(stack, sp-1)
			ip++

		case opLoadModuleVar:
			*slotAt(stack, sp) = fn.module.variables[int(codeAt(code, ip))<<8|int(codeAt(code, ip+1))]
			ip += 2
			sp++
			if next := Code(codeAt(code, ip)); next >= opCall0 && next <= opCall16 {
				ip++
				if next == opCall1 {
					goto doCall1
				}
				instruction = next
				goto doCall
			}

		case opStoreModuleVar:
			fn.module.variables[int(codeAt(code, ip))<<8|int(codeAt(code, ip+1))] = *slotAt(stack, sp-1)
			ip += 2
			if Code(codeAt(code, ip)) == opPop {
				ip++
				sp--
			}

		case opStoreFieldThis:
			field := codeAt(code, ip)
			ip++
			instance := slotAt(stack, stackStart).asInstance()
			instance.fields[field] = *slotAt(stack, sp-1)
			if Code(codeAt(code, ip)) == opPop {
				ip++
				sp--
			}

		case opLoadField:
			field := codeAt(code, ip)
			ip++
			receiver := *slotAt(stack, sp-1)
			instance := receiver.asInstance()
			*slotAt(stack, sp-1) = instance.fields[field]

		case opStoreField:
			field := codeAt(code, ip)
			ip++
			sp--
			receiver := *slotAt(stack, sp)
			instance := receiver.asInstance()
			instance.fields[field] = *slotAt(stack, sp-1)

		case opJump:
			offset := int(codeAt(code, ip))<<8 | int(codeAt(code, ip+1))
			ip += 2
			ip += offset

		case opLoop:
			// Jump back to the top of the loop.
			offset := int(codeAt(code, ip))<<8 | int(codeAt(code, ip+1))
			ip += 2
			// Checked before jumping, so that ip still points into the loop
			// for the stack trace (a loop can start at instruction 0).
			if vm.interrupt.Load() != nil {
				fiber.stackTop = sp
				if vm.interrupted(fiber) {
					goto runtimeErr
				}
			}
			ip -= offset

		case opJumpIf:
			offset := int(codeAt(code, ip))<<8 | int(codeAt(code, ip+1))
			ip += 2
			sp--
			if isFalsyValue(*slotAt(stack, sp)) {
				ip += offset
			}

		case opForIter:
			// See forStatement in the compiler. This computes exactly what
			// primListIterate/primRangeIterate and the iteratorValue
			// primitives would, in the cases where they cannot fail;
			// otherwise it falls through to the generic code.
			seq := *slotAt(stack, stackStart+int(codeAt(code, ip)))
			iterSlot := slotAt(stack, stackStart+int(codeAt(code, ip+1)))
			iter := *iterSlot
			end := ip + 4
			if !iter.isNull() && !iter.isNum() {
				ip = end
				continue
			}
			switch {
			case seq.is(objList):
				list := seq.asList()
				var next int
				if iter.isNull() {
					if list.count() == 0 {
						goto forIterExit
					}
					next = 0
				} else {
					index := iter.asNum()
					if math.Trunc(index) != index {
						// Not an integer: the generic code reports it.
						ip = end
						continue
					}
					if index < 0 || index >= float64(list.count()-1) {
						goto forIterExit
					}
					next = int(index) + 1
				}
				*iterSlot = numVal(float64(next))
				*slotAt(stack, sp) = list.at(next)
				sp++
				ip = end + int(codeAt(code, ip+2))
				continue

			case seq.is(objRange):
				r := seq.asRange()
				if r.from == r.to && !r.isInclusive {
					goto forIterExit
				}
				var iterator float64
				if iter.isNull() {
					iterator = r.from
				} else {
					iterator = iter.asNum()
					if r.from < r.to {
						iterator++
						if iterator > r.to {
							goto forIterExit
						}
					} else {
						iterator--
						if iterator < r.to {
							goto forIterExit
						}
					}
					if !r.isInclusive && iterator == r.to {
						goto forIterExit
					}
				}
				*iterSlot = numVal(iterator)
				*slotAt(stack, sp) = numVal(iterator)
				sp++
				ip = end + int(codeAt(code, ip+2))
				continue

			default:
				ip = end
				continue
			}
		forIterExit:
			// What STORE_LOCAL and JUMP_IF do with a false result.
			*iterSlot = falseVal
			{
				j := end + int(codeAt(code, ip+3)) + 1
				ip = j + 2 + (int(codeAt(code, j))<<8 | int(codeAt(code, j+1)))
			}

		case opAnd:
			offset := int(codeAt(code, ip))<<8 | int(codeAt(code, ip+1))
			ip += 2
			if isFalsyValue(*slotAt(stack, sp-1)) {
				// Short-circuit the right hand side.
				ip += offset
			} else {
				// Discard the condition and evaluate the right hand side.
				sp--
			}

		case opOr:
			offset := int(codeAt(code, ip))<<8 | int(codeAt(code, ip+1))
			ip += 2
			if isFalsyValue(*slotAt(stack, sp-1)) {
				// Discard the condition and evaluate the right hand side.
				sp--
			} else {
				// Short-circuit the right hand side.
				ip += offset
			}

		case opCloseUpvalue:
			// Close the upvalue for the local if we have one.
			closeUpvalues(fiber, sp-1)
			sp--

		case opReturn:
			goto doReturn

		case opConstruct:
			fiber.stackTop = sp
			*slotAt(stack, stackStart) = newInstance(vm, slotAt(stack, stackStart).asClass())

		case opForeignConstruct:
			fiber.stackTop = sp
			vm.createForeign(fiber, stackStart)
			if hasError(fiber) {
				goto runtimeErr
			}
			stack, sp = fiber.stack, fiber.stackTop

		case opClosure:
			// Create the closure and push it on the stack before creating
			// upvalues so that it doesn't get collected.
			function := fn.constants[int(codeAt(code, ip))<<8|int(codeAt(code, ip+1))].asFn()
			ip += 2
			fiber.stackTop = sp
			closure := newClosure(vm, function)
			*slotAt(stack, sp) = objVal(closure)
			sp++
			fiber.stackTop = sp

			// Capture upvalues, if any.
			for i := 0; i < function.numUpvalues; i++ {
				isLocal := codeAt(code, ip)
				index := int(codeAt(code, ip+1))
				ip += 2
				if isLocal != 0 {
					// Make an new upvalue to close over the parent's local
					// variable.
					closure.upvalues[i] = vm.captureUpvalue(fiber, frame.stackStart+index)
				} else {
					// Use the same upvalue as the current call frame.
					closure.upvalues[i] = frame.closure.upvalues[index]
				}
			}

		case opEndClass:
			fiber.stackTop = sp
			vm.endClass()
			if hasError(fiber) {
				goto runtimeErr
			}
			stack, sp = fiber.stack, fiber.stackTop

		case opClass:
			numFields := int(codeAt(code, ip))
			ip++
			fiber.stackTop = sp
			vm.createClass(numFields, nil)
			if hasError(fiber) {
				goto runtimeErr
			}
			stack, sp = fiber.stack, fiber.stackTop

		case opForeignClass:
			fiber.stackTop = sp
			vm.createClass(-1, fn.module)
			if hasError(fiber) {
				goto runtimeErr
			}
			stack, sp = fiber.stack, fiber.stackTop

		case opMethodInstance, opMethodStatic:
			sym := int(codeAt(code, ip))<<8 | int(codeAt(code, ip+1))
			ip += 2
			cls := slotAt(stack, sp-1).asClass()
			method := *slotAt(stack, sp-2)
			fiber.stackTop = sp
			vm.bindMethodValue(instruction, sym, fn.module, cls, method)
			if hasError(fiber) {
				goto runtimeErr
			}
			sp -= 2

		case opEndModule:
			vm.lastModule = fn.module
			*slotAt(stack, sp) = nullVal
			sp++

		case opImportModule:
			// Make a slot on the stack for the module's fiber to place the
			// return value. It will be popped after this fiber is resumed.
			// Store the imported module's closure in the slot in case a GC
			// happens when invoking the closure.
			name := fn.constants[int(codeAt(code, ip))<<8|int(codeAt(code, ip+1))]
			ip += 2
			frame.ip = ip
			fiber.stackTop = sp
			imported := vm.importModule(name)
			stack, sp = fiber.stack, fiber.stackTop
			*slotAt(stack, sp) = imported
			sp++
			fiber.stackTop = sp
			if hasError(fiber) {
				goto runtimeErr
			}

			// If we get a closure, call it to execute the module body.
			if imported.isClosure() {
				frame.ip = ip
				vm.callFunction(fiber, imported.asClosure(), 1)
				frame, stackStart, ip, fn, code = frameState(fiber)
				stack, sp = fiber.stack, fiber.stackTop
			} else {
				// The module has already been loaded. Remember it so we can
				// import variables from it if needed.
				vm.lastModule = imported.asModule()
			}

		case opImportVariable:
			variable := fn.constants[int(codeAt(code, ip))<<8|int(codeAt(code, ip+1))]
			ip += 2
			fiber.stackTop = sp
			result := vm.getModuleVariable(vm.lastModule, variable)
			if hasError(fiber) {
				goto runtimeErr
			}
			*slotAt(stack, sp) = result
			sp++

		case opEnd:
			// A CODE_END should always be preceded by a CODE_RETURN. If we
			// get here, the compiler generated wrong code.
			panic("unreachable: CODE_END")

		default:
			panic("unknown opcode")
		}
		continue

	loadConstant:
		*slotAt(stack, sp) = fn.constants[int(codeAt(code, ip))<<8|int(codeAt(code, ip+1))]
		ip += 2
		sp++
		switch Code(codeAt(code, ip)) {
		case opCall1:
			ip++
			goto doCall1
		case opConstant:
			ip++
			goto loadConstant
		}
		continue

	doCall:
		// A call instruction other than CALL_1; instruction holds it.
		// Add one for the implicit receiver argument.
		numArgs = int(instruction-opCall0) + 1
		symbol = int(codeAt(code, ip))<<8 | int(codeAt(code, ip+1))
		ip += 2

		// The receiver is the first argument.
		argStart = sp - numArgs
		classObj = getClass(vm, *slotAt(stack, argStart))
		if classObj == vm.boolClass && symbol == vm.notSymbol {
			v := slotAt(stack, argStart)
			*v = boolVal(v.isFalse())
			continue
		}
		goto completeCall

	doCall1:
		{
			symbol = int(codeAt(code, ip))<<8 | int(codeAt(code, ip+1))
			ip += 2

			// Operators on two numbers, and equality of strings, inline.
			// The methods of Num and String cannot be redefined, so this
			// is what the primitives in their method tables would compute.
			a, b := *slotAt(stack, sp-2), *slotAt(stack, sp-1)
			if symbol < len(vm.numOps) {
				op := vm.numOps[symbol]
				if a.isNum() && b.isNum() {
					x, y := a.asNum(), b.asNum()
					var r float64
					switch op {
					case numOpAdd:
						r = x + y
					case numOpSub:
						r = x - y
					case numOpMul:
						r = x * y
					case numOpDiv:
						r = x / y
					case numOpLt:
						cond = x < y
						goto compared
					case numOpGt:
						cond = x > y
						goto compared
					case numOpLe:
						cond = x <= y
						goto compared
					case numOpGe:
						cond = x >= y
						goto compared
					case numOpEq:
						cond = x == y
						goto compared
					case numOpNe:
						cond = x != y
						goto compared
					default:
						goto slowCall1
					}
					sp--
					*slotAt(stack, sp-1) = numVal(r)
					switch Code(codeAt(code, ip)) {
					case opReturn:
						ip++
						goto doReturn
					case opCall1:
						ip++
						goto doCall1
					}
					continue
				}
				if a.isString() {
					// String inherits Object's == and !=.
					switch op {
					case numOpAdd:
						if b.isString() {
							sp--
							*slotAt(stack, sp-1), ip = vm.concatStrings(a.asGoString(), b.asGoString(), symbol, fn, ip, stack[stackStart:])
							continue
						}
					case numOpEq:
						cond = valuesEqual(a, b)
						goto compared
					case numOpNe:
						cond = !valuesEqual(a, b)
						goto compared
					}
				}
				if op >= numOpIterate && a.isObj() {
					// Iteration, subscripts and add on the built-in
					// sequence types, which cannot be subclassed: call
					// the primitive directly instead of looking it up.
					// These primitives only succeed or set an error.
					var prim Primitive
					switch a.objKind() {
					case objRange:
						switch op {
						case numOpIterate:
							prim = primRangeIterate
						case numOpIteratorValue:
							prim = primRangeIteratorValue
						}
					case objList:
						switch op {
						case numOpIterate:
							prim = primListIterate
						case numOpIteratorValue:
							prim = primListIteratorValue
						case numOpSubscript:
							prim = primListSubscript
						case numOpListAdd:
							prim = primListAdd
						}
					case objMap:
						if op == numOpSubscript {
							prim = primMapSubscript
						}
					}
					if prim != nil {
						fiber.stackTop = sp
						if !prim(vm, stack[sp-2:]) {
							goto runtimeErr
						}
						sp--
						continue
					}
				}
			}
		slowCall1:
			numArgs = 2
			argStart = sp - 2
			classObj = getClass(vm, a)
			goto completeCall
		}

	compared:
		// A comparison is usually the condition of an if or a loop: do the
		// conditional jump that follows here, instead of pushing the boolean
		// and dispatching again.
		if Code(codeAt(code, ip)) == opJumpIf {
			sp -= 2
			if cond {
				ip += 3
			} else {
				ip += 3 + (int(codeAt(code, ip+1))<<8 | int(codeAt(code, ip+2)))
			}
			continue
		}
		sp--
		*slotAt(stack, sp-1) = boolVal(cond)
		continue

	doReturn:
		{
			sp--
			result := *slotAt(stack, sp)
			fiber.numFrames--

			// Close any upvalues still in scope.
			if fiber.openUpvalues != nil {
				closeUpvalues(fiber, stackStart)
			}

			// If the fiber is complete, end it.
			if fiber.numFrames == 0 {
				// See if there's another fiber to return to. If not, we're
				// done.
				if fiber.caller == nil {
					// Store the final result value at the beginning of the
					// stack so the host can get it.
					*slotAt(stack, 0) = result
					fiber.stackTop = 1
					return ResultSuccess
				}

				fiber.stackTop = sp
				resumingFiber := fiber.caller
				fiber.caller = nil
				fiber = resumingFiber
				vm.fiber = resumingFiber

				// Store the result in the resuming fiber.
				fiber.stack[fiber.stackTop-1] = result

				frame, stackStart, ip, fn, code = frameState(fiber)
				stack, sp = fiber.stack, fiber.stackTop
			} else {
				// Store the result of the block in the first slot, which is
				// where the caller expects it.
				*slotAt(stack, stackStart) = result

				// Discard the stack slots for the call frame (leaving one
				// slot for the result) and go back to the caller's frame.
				sp = stackStart + 1
				frame = &fiber.frames[fiber.numFrames-1]
				stackStart = frame.stackStart
				ip = frame.ip
				fn = frame.closure.fn
				code = fn.code

				goto afterCall
			}
		}
		continue

	afterCall:
		{
			// What the caller most often does with the result.
			next := Code(codeAt(code, ip))
			if next >= opCall0 && next <= opCall16 {
				ip++
				if next == opCall1 {
					goto doCall1
				}
				instruction = next
				goto doCall
			}
			switch next {
			case opPop:
				ip++
				sp--
			case opReturn:
				ip++
				goto doReturn
			}
		}
		continue

	completeCall:
		{
			// If the class's method table doesn't include the symbol, bail.
			if symbol >= len(classObj.methods) || classObj.methods[symbol].typ == methodNone {
				vm.methodNotFound(classObj, symbol)
				goto runtimeErr
			}
			method := &classObj.methods[symbol]

			switch method.typ {
			case methodPrimitive:
				fiber.stackTop = sp
				if method.primitive(vm, stack[argStart:]) {
					// The result is now in the first arg slot. Discard the
					// other stack slots. (Primitives that return true do
					// not touch the fiber's stack.)
					sp -= numArgs - 1
					if Code(codeAt(code, ip)) == opJumpIf {
						sp--
						if isFalsyValue(*slotAt(stack, sp)) {
							ip += 3 + (int(codeAt(code, ip+1))<<8 | int(codeAt(code, ip+2)))
						} else {
							ip += 3
						}
					}
				} else {
					// An error, fiber switch, or call frame change occurred.
					frame.ip = ip

					// If we don't have a fiber to switch to, stop
					// interpreting.
					fiber = vm.fiber
					if fiber == nil {
						return ResultSuccess
					}
					if hasError(fiber) {
						goto runtimeErr
					}
					frame, stackStart, ip, fn, code = frameState(fiber)
					stack, sp = fiber.stack, fiber.stackTop
				}

			case methodFunctionCall:
				fiber.stackTop = sp
				if !checkArity(vm, *slotAt(stack, argStart), numArgs) {
					goto runtimeErr
				}
				frame.ip = ip
				method.primitive(vm, stack[argStart:])
				frame, stackStart, ip, fn, code = frameState(fiber)
				stack, sp = fiber.stack, fiber.stackTop

			case methodForeign:
				fiber.stackTop = sp
				vm.callForeign(fiber, method.ext.foreign, numArgs)
				if hasError(fiber) {
					goto runtimeErr
				}
				stack, sp = fiber.stack, fiber.stackTop

			case methodGetter:
				// The receiver of a method that uses fields is an instance.
				*slotAt(stack, argStart) = slotAt(stack, argStart).asInstance().fields[method.field]
				sp = argStart + 1
				goto afterCall

			case methodSetter:
				value := *slotAt(stack, argStart+1)
				slotAt(stack, argStart).asInstance().fields[method.field] = value
				*slotAt(stack, argStart) = value
				sp = argStart + 1

			case methodConstructor:
				// What the stub would do, without its call frame: replace
				// the class with a new instance and call the initializer.
				{
					stub := method.closure
					classObj = slotAt(stack, argStart).asClass()
					initSymbol := int(stub.fn.code[2])<<8 | int(stub.fn.code[3])
					if initSymbol >= len(classObj.methods) ||
						classObj.methods[initSymbol].typ != methodBlock {
						// Not expected; run the stub as an ordinary method.
						goto constructorStub
					}
					if vm.interrupt.Load() != nil && vm.interrupted(fiber) {
						goto runtimeErr
					}
					closure := classObj.methods[initSymbol].closure
					fiber.stackTop = sp
					*slotAt(stack, argStart) = newInstance(vm, classObj)
					frame.ip = ip
					fn = closure.fn
					if fiber.numFrames == len(fiber.frames) || sp+fn.maxSlots > len(stack) {
						vm.callFunction(fiber, closure, numArgs)
						fiber.frames[fiber.numFrames-1].stub = stub
						frame, stackStart, ip, fn, code = frameState(fiber)
						stack, sp = fiber.stack, fiber.stackTop
						continue
					}
					frame = &fiber.frames[fiber.numFrames]
					fiber.numFrames++
					stackStart = argStart
					frame.stackStart = stackStart
					frame.closure = closure
					frame.ip = 0
					frame.stub = stub
					ip = 0
					code = fn.code
					break
				}
			constructorStub:
				fallthrough

			case methodBlock:
				if vm.interrupt.Load() != nil && vm.interrupted(fiber) {
					goto runtimeErr
				}
				// What callFunction does, on the cached registers: push a
				// call frame for the closure and switch to it.
				closure := method.closure
				frame.ip = ip
				fn = closure.fn
				if fiber.numFrames == len(fiber.frames) || sp+fn.maxSlots > len(stack) {
					fiber.stackTop = sp
					vm.callFunction(fiber, closure, numArgs)
					frame, stackStart, ip, fn, code = frameState(fiber)
					stack, sp = fiber.stack, fiber.stackTop
					continue
				}
				frame = &fiber.frames[fiber.numFrames]
				fiber.numFrames++
				stackStart = sp - numArgs
				frame.stackStart = stackStart
				frame.closure = closure
				frame.ip = 0
				frame.stub = nil
				ip = 0
				code = fn.code

			default:
				panic("unreachable")
			}
		}
		continue

	runtimeErr:
		frame.ip = ip
		vm.runtimeError()
		if vm.fiber == nil {
			return ResultRuntimeError
		}
		fiber = vm.fiber
		frame, stackStart, ip, fn, code = frameState(fiber)
		stack, sp = fiber.stack, fiber.stackTop
	}
}

// frameState loads the interpreter's cached registers from the fiber's top
// call frame (LOAD_FRAME in the C implementation).
func frameState(fiber *ObjFiber) (*CallFrame, int, int, *ObjFn, []byte) {
	frame := &fiber.frames[fiber.numFrames-1]
	fn := frame.closure.fn
	return frame, frame.stackStart, frame.ip, fn, fn.code
}

func (vm *VM) makeHandle(value Value) *Handle {
	// Make a handle for it.
	handle := &Handle{value: value}

	// Add it to the front of the linked list of handles.
	if vm.handles != nil {
		vm.handles.prev = handle
	}
	handle.prev = nil
	handle.next = vm.handles
	vm.handles = handle

	return handle
}

func (vm *VM) interpret(module *string, source string) InterpretResult {
	closure := vm.compileSource(module, source, false, true)
	if closure == nil {
		return ResultCompileError
	}

	fiber := newFiber(vm, closure)
	vm.apiStack = -1

	return vm.runInterpreter(fiber)
}

// compileSource compiles source in the context of module and wraps it in a
// new closure. A nil module means the core module.
func (vm *VM) compileSource(module *string, source string, isExpression, printErrors bool) *ObjClosure {
	nameValue := nullVal
	if module != nil {
		nameValue = newStringVal(vm, *module)
	}

	// The source is used whole: a NUL byte in it is an ordinary character
	// (see atEnd in the compiler), not the end of the source as in C.
	return vm.compileInModule(nameValue, source, isExpression, printErrors)
}

// findVariable returns the value of the module-level variable named name in
// module.
func findVariable(module *ObjModule, name string) Value {
	symbol := module.variableNames.find(name)
	return module.variables[symbol]
}

// declareVariable adds a new implicitly declared top-level variable named
// name to module based on a use site occurring on line.
//
// Does not check to see if a variable with that name is already declared or
// defined. Returns the symbol for the new variable or -2 if there are too
// many variables defined.
func declareVariable(vm *VM, module *ObjModule, name string, line int) int {
	if len(module.variables) == maxModuleVars {
		return -2
	}

	// Implicitly defined variables get a "value" that is the line where the
	// variable is first used. We'll use that later to report an error on
	// the right line.
	module.variables = append(module.variables, numVal(float64(line)))
	return module.variableNames.add(vm, name)
}

// defineVariable adds a new top-level variable named name to module, and
// optionally populates line with the line of the implicit first use (line
// can be nil).
//
// Returns the symbol for the new variable, -1 if a variable with the given
// name is already defined, -2 if there are too many variables defined.
// Returns -3 if this is a top-level lowercase variable (localname) that was
// used before being defined.
func defineVariable(vm *VM, module *ObjModule, name string, value Value, line *int) int {
	if len(module.variables) == maxModuleVars {
		return -2
	}

	// See if the variable is already explicitly or implicitly declared.
	symbol := module.variableNames.find(name)

	if symbol == -1 {
		// Brand new variable.
		symbol = module.variableNames.add(vm, name)
		module.variables = append(module.variables, value)
	} else if module.variables[symbol].isNum() {
		// An implicitly declared variable's value will always be a number.
		// Now we have a real definition.
		if line != nil {
			*line = int(module.variables[symbol].asNum())
		}
		module.variables[symbol] = value

		// If this was a localname we want to error if it was referenced
		// before this definition.
		if isLocalName(name) {
			symbol = -3
		}
	} else {
		// Already explicitly declared.
		symbol = -1
	}

	return symbol
}

func isLocalName(name string) bool {
	return len(name) > 0 && name[0] >= 'a' && name[0] <= 'z'
}

// concatStrings folds a chain like prefix + " " + name into one allocation
// for the text. Only consume side-effect-free loads followed by String.+.
// Leave any other operand to normal dispatch, including type errors.
func (vm *VM) concatStrings(a, b string, symbol int, fn *ObjFn, ip int, locals []Value) (Value, int) {
	var parts [8]string
	parts[0], parts[1] = a, b
	n := 2
	code := fn.code
	for n < len(parts) {
		next := Code(code[ip])
		var arg Value
		call := ip + 1
		switch {
		case next == opConstant:
			arg = fn.constants[int(code[ip+1])<<8|int(code[ip+2])]
			call += 2
		case next >= opLoadLocal0 && next <= opLoadLocal8:
			arg = locals[next-opLoadLocal0]
		default:
			goto done
		}
		if !arg.isString() || Code(code[call]) != opCall1 || int(code[call+1])<<8|int(code[call+2]) != symbol {
			break
		}
		parts[n] = arg.asGoString()
		n++
		ip = call + 3
	}
done:
	if n == 2 {
		return newStringVal(vm, a+b), ip
	}
	return newStringVal(vm, strings.Join(parts[:n], "")), ip
}
