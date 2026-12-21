package vm

import "unsafe"

// Port of the garbage-collection parts of wren_vm.c and wren_value.c.
//
// Memory itself is managed by the Go runtime. What remains of Wren's
// collector is the mark phase, which is needed to keep the observable
// behavior of foreign finalizers: a foreign object whose class has a
// finalizer is finalized when a collection finds it unreachable, exactly
// like the C implementation frees (and finalizes) it.

// The gray stack holds object Values (pointer and type tag), so that marking
// needs no interface conversions or dynamic calls.

// grayPtr marks the object at p, of type t, as reachable and pushes it on
// the gray stack, unless it was already marked in this collection. p must
// not be nil.
func (vm *VM) grayPtr(p unsafe.Pointer, t ObjType) {
	h := (*Obj)(p)
	// Stop if the object is already darkened so we don't get stuck in a
	// cycle.
	if h.mark == vm.markEpoch {
		return
	}
	h.mark = vm.markEpoch
	vm.gray = append(vm.gray, Value{p: p, bits: objBits | uint64(t)})
}

// grayValue marks value as reachable. If it is not an object, does nothing.
func (vm *VM) grayValue(value Value) {
	if value.isObj() {
		vm.grayPtr(value.p, value.objKind())
	}
}

func (vm *VM) grayValues(values []Value) {
	epoch := vm.markEpoch
	for _, v := range values {
		if !v.isObj() {
			continue
		}
		if h := v.header(); h.mark != epoch {
			h.mark = epoch
			vm.gray = append(vm.gray, v)
		}
	}
}

// grayClass, grayString, ... gray a possibly nil concrete pointer.
func (vm *VM) grayClass(c *ObjClass) {
	if c != nil {
		vm.grayPtr(unsafe.Pointer(c), objClass)
	}
}

func (vm *VM) grayString(s *ObjString) {
	if s != nil {
		vm.grayPtr(unsafe.Pointer(s), objString)
	}
}

func (vm *VM) grayClosure(c *ObjClosure) {
	if c != nil {
		vm.grayPtr(unsafe.Pointer(c), objClosure)
	}
}

func (vm *VM) grayFn(fn *ObjFn) {
	if fn != nil {
		vm.grayPtr(unsafe.Pointer(fn), objFn)
	}
}

func (vm *VM) grayFiber(f *ObjFiber) {
	if f != nil {
		vm.grayPtr(unsafe.Pointer(f), objFiber)
	}
}

func (vm *VM) grayModule(m *ObjModule) {
	if m != nil {
		vm.grayPtr(unsafe.Pointer(m), objModule)
	}
}

func (vm *VM) grayUpvalue(u *ObjUpvalue) {
	if u != nil {
		vm.grayPtr(unsafe.Pointer(u), objUpvalue)
	}
}

func (vm *VM) grayMap(m *ObjMap) {
	if m != nil {
		vm.grayPtr(unsafe.Pointer(m), objMap)
	}
}

func (vm *VM) blackenSymbolTable(t *SymbolTable) {
	for _, s := range t.data {
		vm.grayString(s)
	}

	// Keep track of how much memory is still in use.
	vm.bytesAllocated += len(t.data) * sizeValue
}

func (vm *VM) blackenClass(classObj *ObjClass) {
	// The metaclass.
	vm.grayClass(classObj.classObj)

	// The superclass.
	vm.grayClass(classObj.superclass)

	// Method function objects.
	for i := range classObj.methods {
		if c := classObj.methods[i].closure; c != nil {
			vm.grayClosure(c)
		}
	}

	vm.grayString(classObj.name)

	if !classObj.attributes.isNull() {
		vm.grayValue(classObj.attributes)
	}

	// Keep track of how much memory is still in use.
	vm.bytesAllocated += sizeClass + len(classObj.methods)*sizeMethod
}

func (vm *VM) blackenClosure(closure *ObjClosure) {
	// Mark the function.
	vm.grayFn(closure.fn)

	// Mark the upvalues.
	for _, u := range closure.upvalues {
		vm.grayUpvalue(u)
	}

	// Keep track of how much memory is still in use.
	vm.bytesAllocated += sizeClosure + len(closure.upvalues)*8
}

func (vm *VM) blackenFiber(fiber *ObjFiber) {
	// Stack functions.
	for i := 0; i < fiber.numFrames; i++ {
		vm.grayClosure(fiber.frames[i].closure)
		vm.grayClosure(fiber.frames[i].stub)
	}

	// Stack variables.
	vm.grayValues(fiber.stack[:fiber.stackTop])

	// Open upvalues.
	for upvalue := fiber.openUpvalues; upvalue != nil; upvalue = upvalue.next {
		vm.grayUpvalue(upvalue)
	}

	// The caller.
	vm.grayFiber(fiber.caller)
	vm.grayValue(fiber.error)

	// Keep track of how much memory is still in use.
	vm.bytesAllocated += sizeFiber + len(fiber.frames)*sizeFrame + len(fiber.stack)*sizeValue
}

func (vm *VM) blackenFn(fn *ObjFn) {
	// Mark the constants.
	vm.grayValues(fn.constants)

	// Mark the module it belongs to, in case it's been unloaded.
	vm.grayModule(fn.module)

	// Keep track of how much memory is still in use.
	vm.bytesAllocated += sizeFn + len(fn.code) + len(fn.constants)*sizeValue
	// The debug line number buffer.
	vm.bytesAllocated += len(fn.code) * 4
}

func (vm *VM) blackenForeign(foreign *ObjForeign) {
	// TODO: Keep track of how much memory the foreign object uses. We can
	// store this in each foreign object, but it will balloon the size. We
	// may not want that much overhead. One option would be to let the
	// foreign class register a C function that returns a size for the
	// object. That way the VM doesn't always have to explicitly store it.
	vm.bytesAllocated += sizeForeign + len(foreign.data)
}

func (vm *VM) blackenInstance(instance *ObjInstance) {
	vm.grayClass(instance.classObj)

	// Mark the fields.
	vm.grayValues(instance.fields)

	// Keep track of how much memory is still in use.
	vm.bytesAllocated += sizeInstance + len(instance.fields)*sizeValue
}

func (vm *VM) blackenList(list *ObjList) {
	// Mark the elements.
	vm.grayValues(list.elements)

	// Keep track of how much memory is still in use.
	vm.bytesAllocated += sizeList + (cap(list.elements)+cap(list.scalars))*sizeValue
}

func (vm *VM) blackenMap(m *ObjMap) {
	// Mark the entries.
	for i := range m.entries {
		entry := &m.entries[i]
		if entry.key.isUndefined() {
			continue
		}

		vm.grayValue(entry.key)
		vm.grayValue(entry.value)
	}

	// Keep track of how much memory is still in use.
	vm.bytesAllocated += sizeMap + len(m.entries)*sizeEntry + len(m.dense)*sizeValue
}

func (vm *VM) blackenModule(module *ObjModule) {
	// Top-level variables.
	vm.grayValues(module.variables)

	vm.blackenSymbolTable(&module.variableNames)

	vm.grayString(module.name)

	// Keep track of how much memory is still in use.
	vm.bytesAllocated += sizeModule
}

func (vm *VM) blackenRange(r *ObjRange) {
	// Keep track of how much memory is still in use.
	vm.bytesAllocated += sizeRange
}

func (vm *VM) blackenString(s *ObjString) {
	// Keep track of how much memory is still in use.
	vm.bytesAllocated += sizeString + len(s.value) + 1
}

func (vm *VM) blackenUpvalue(upvalue *ObjUpvalue) {
	// Mark the closed-over object (in case it is closed).
	vm.grayValue(upvalue.closed)

	// Keep track of how much memory is still in use.
	vm.bytesAllocated += sizeUpvalue
}

func (vm *VM) blackenObject(v Value) {
	switch v.objKind() {
	case objClass:
		vm.blackenClass((*ObjClass)(v.p))
	case objClosure:
		vm.blackenClosure((*ObjClosure)(v.p))
	case objFiber:
		vm.blackenFiber((*ObjFiber)(v.p))
	case objFn:
		vm.blackenFn((*ObjFn)(v.p))
	case objForeign:
		vm.blackenForeign((*ObjForeign)(v.p))
	case objInstance:
		vm.blackenInstance((*ObjInstance)(v.p))
	case objList:
		vm.blackenList((*ObjList)(v.p))
	case objMap:
		vm.blackenMap((*ObjMap)(v.p))
	case objModule:
		vm.blackenModule((*ObjModule)(v.p))
	case objRange:
		vm.blackenRange((*ObjRange)(v.p))
	case objString:
		vm.blackenString((*ObjString)(v.p))
	case objUpvalue:
		vm.blackenUpvalue((*ObjUpvalue)(v.p))
	}
}

func (vm *VM) blackenObjects() {
	for len(vm.gray) > 0 {
		// Pop an item from the gray stack.
		n := len(vm.gray) - 1
		v := vm.gray[n]
		vm.gray[n] = Value{}
		vm.gray = vm.gray[:n]

		vm.blackenObject(v)
	}
}

// collectGarbage runs a mark phase from the VM's roots and finalizes every
// registered foreign object that was not reached.
func (vm *VM) collectGarbage() {
	// The mark phase only decides which foreign objects to finalize: Go
	// frees the memory. With no foreign objects that have finalizers, a
	// collection has nothing to do. (It would also recount the live bytes
	// for the next automatic collection, which only runs once finalizable
	// objects exist; until then the count just keeps growing.)
	if len(vm.finalizable) == 0 {
		return
	}

	vm.markEpoch++
	if vm.markEpoch == 0 {
		// Wrapped around: no object can still carry this epoch's mark
		// from 2^32 collections ago in practice, but skip zero so freshly
		// allocated objects (mark 0) are never considered marked.
		vm.markEpoch = 1
	}

	// Reset this. As we mark objects, their size will be counted again so
	// that we can track how much memory is in use.
	vm.bytesAllocated = 0

	vm.grayMap(vm.modules)

	// The current fiber.
	vm.grayFiber(vm.fiber)

	// The handles.
	for handle := vm.handles; handle != nil; handle = handle.next {
		vm.grayValue(handle.value)
	}

	// Method names.
	vm.blackenSymbolTable(&vm.methodNames)

	// Now that we have grayed the roots, do a depth-first search over all of
	// the reachable objects.
	vm.blackenObjects()

	// Finalize the unreached foreign objects. The C implementation frees
	// objects from the most recently allocated to the oldest, so finalizers
	// run in that order here too.
	live := vm.finalizable[:0]
	var dead []*ObjForeign
	for _, foreign := range vm.finalizable {
		if foreign.mark == vm.markEpoch {
			live = append(live, foreign)
		} else {
			dead = append(dead, foreign)
		}
	}
	for i := len(live); i < len(vm.finalizable); i++ {
		vm.finalizable[i] = nil
	}
	vm.finalizable = live

	for i := len(dead) - 1; i >= 0; i-- {
		finalizeForeign(vm, dead[i])
	}

	// Calculate the next gc point, this is the current allocation plus a
	// configured percentage of the current allocation.
	vm.nextGC = vm.bytesAllocated + ((vm.bytesAllocated * vm.config.HeapGrowthPercent) / 100)
	if vm.nextGC < vm.config.MinHeapSize {
		vm.nextGC = vm.config.MinHeapSize
	}
}

// maybeCollectForeign runs a collection if the allocation threshold has been
// crossed and there are foreign objects that may need finalizing.
func (vm *VM) maybeCollectForeign() {
	if vm.bytesAllocated > vm.nextGC && len(vm.finalizable) > 0 {
		vm.collectGarbage()
	}
}

// freeAll finalizes every remaining foreign object, as freeing the VM does
// in the C implementation (most recently allocated first).
func (vm *VM) freeAll() {
	for i := len(vm.finalizable) - 1; i >= 0; i-- {
		finalizeForeign(vm, vm.finalizable[i])
	}
	vm.finalizable = nil
}
