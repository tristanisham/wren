// Package wren is a pure Go implementation of the Wren scripting language.
//
// It is a function-for-function port of the reference C implementation
// (src/include/wren.h). Every wrenXxx(vm, ...) function in the C API is a
// method vm.Xxx(...) on *VM here, and every configuration callback has the
// same meaning. Differences that are forced by Go are documented on the
// affected declarations:
//
//   - Memory is managed by the Go garbage collector. ReallocateFn is accepted
//     for source compatibility but never called.
//   - C strings become Go strings. Where C used a NULL pointer to signal
//     "not found" (resolveModuleFn, loadModuleFn), the Go callback returns an
//     extra ok bool.
//   - Foreign object storage is a []byte of the requested size, the
//     equivalent of the void* buffer the C API hands out.
package vm

import "time"

// The Wren semantic version number components.
const (
	VersionMajor = 0
	VersionMinor = 4
	VersionPatch = 0

	// VersionString is a human-friendly string representation of the version.
	VersionString = "0.4.0"

	// VersionNumber is a monotonically increasing numeric representation of
	// the version number. Use this if you want to do range checks over
	// versions.
	VersionNumber = VersionMajor*1000000 + VersionMinor*1000 + VersionPatch
)

// GetVersionNumber returns the current Wren version number.
//
// Can be used to range checks over versions.
func GetVersionNumber() int { return VersionNumber }

// ReallocateFn is the C API's memory allocation hook. Memory in this
// implementation is managed by the Go runtime, so the function is never
// called; the type exists so configurations can be ported unchanged.
type ReallocateFn func(memory []byte, newSize int, userData any) []byte

// ForeignMethodFn is a function callable from Wren code, but implemented in
// Go.
type ForeignMethodFn func(vm *VM)

// FinalizerFn is a finalizer function for freeing resources owned by an
// instance of a foreign class. Unlike most foreign methods, finalizers do not
// have access to the VM and should not interact with it since it's in the
// middle of a garbage collection.
type FinalizerFn func(data []byte)

// ResolveModuleFn gives the host a chance to canonicalize the imported
// module name, potentially taking into account the (previously resolved)
// name of the module that contains the import. Typically, this is used to
// implement relative imports.
//
// Return ok == false to indicate the module could not be resolved (the C
// API's NULL).
type ResolveModuleFn func(vm *VM, importer, name string) (resolved string, ok bool)

// LoadModuleCompleteFn is called after loadModuleFn is called for module
// name. The original returned result is handed back to you in this
// callback, so that you can free memory if appropriate.
type LoadModuleCompleteFn func(vm *VM, name string, result LoadModuleResult)

// LoadModuleResult is the result of a LoadModuleFn call.
//
// Source is the source code for the module. OnComplete is an optional
// callback that will be called once Wren is done with the result.
type LoadModuleResult struct {
	Source     string
	OnComplete LoadModuleCompleteFn
	UserData   any
}

// LoadModuleFn loads and returns the source code for the module name.
// Return ok == false if the module could not be found (the C API's NULL
// source).
type LoadModuleFn func(vm *VM, name string) (result LoadModuleResult, ok bool)

// BindForeignMethodFn returns a pointer to a foreign method on className in
// module with signature. Return nil if not found.
type BindForeignMethodFn func(vm *VM, module, className string, isStatic bool, signature string) ForeignMethodFn

// WriteFn displays a string of text to the user.
type WriteFn func(vm *VM, text string)

// ErrorType is the kind of error being reported to an ErrorFn.
type ErrorType int

const (
	// ErrorCompile is a syntax or resolution error detected at compile time.
	ErrorCompile ErrorType = iota
	// ErrorRuntime is the error message for a runtime error.
	ErrorRuntime
	// ErrorStackTrace is one entry of a runtime error's stack trace.
	ErrorStackTrace
)

// ErrorFn reports an error to the user.
//
// An error detected during compile time is reported by calling this once
// with type ErrorCompile, the resolved name of the module and line where the
// error occurs, and the compiler's error message.
//
// A runtime error is reported by calling this once with type ErrorRuntime,
// no module or line, and the runtime error's message. After that, a series
// of ErrorStackTrace calls are made for each line in the stack trace. Each
// of those has the resolved module and line where the method or function is
// defined and message is the name of the method or function.
//
// Where the C API passes NULL for module, module is "".
type ErrorFn func(vm *VM, typ ErrorType, module string, line int, message string)

// ForeignClassMethods holds the allocator and finalizer for a foreign class.
type ForeignClassMethods struct {
	// Allocate is the callback invoked when the foreign object is created.
	//
	// This must be provided. Inside the body of this, it must call
	// SetSlotNewForeign() exactly once.
	Allocate ForeignMethodFn

	// Finalize is the callback invoked when the garbage collector is about
	// to collect a foreign object's memory.
	//
	// This may be nil if the foreign class does not need to finalize.
	Finalize FinalizerFn

	// FinalizeValue is like Finalize, for instances created with
	// SetSlotNewForeignValue: it receives the Go value the object holds.
	// It is not part of the C API.
	FinalizeValue func(value any)
}

// BindForeignClassFn returns a pair of pointers to the foreign methods used
// to allocate and finalize the data for instances of className in resolved
// module.
type BindForeignClassFn func(vm *VM, module, className string) ForeignClassMethods

// Configuration configures a new VM.
type Configuration struct {
	// ReallocateFn is accepted for compatibility with the C API but unused:
	// the Go runtime manages memory.
	ReallocateFn ReallocateFn

	// ResolveModuleFn canonicalizes imported module names. If nil, names are
	// used as-is.
	ResolveModuleFn ResolveModuleFn

	// LoadModuleFn is called when an import statement needs the source of a
	// module that has not been loaded yet. If nil (or if it reports not
	// found) only the built-in optional modules can be imported.
	LoadModuleFn LoadModuleFn

	// BindForeignMethodFn is called when a foreign method is declared in a
	// class. If nil, only built-in foreign methods can be bound.
	BindForeignMethodFn BindForeignMethodFn

	// BindForeignClassFn is called when a foreign class is declared.
	BindForeignClassFn BindForeignClassFn

	// WriteFn is called by System.print() and friends. If nil, output is
	// discarded.
	WriteFn WriteFn

	// ErrorFn reports compile and runtime errors. If nil, errors are not
	// reported.
	ErrorFn ErrorFn

	// InitialHeapSize is the number of bytes Wren will allocate before
	// triggering the first garbage collection.
	//
	// Memory is managed by the Go runtime; this only controls how often
	// unreachable foreign objects are detected and finalized.
	InitialHeapSize int

	// MinHeapSize is the lower bound for the collection threshold after a
	// garbage collection.
	MinHeapSize int

	// HeapGrowthPercent sets how much the collection threshold grows after
	// each collection, as a percentage of the live heap.
	HeapGrowthPercent int

	// UserData is arbitrary data the host can attach to the VM.
	UserData any

	// KeepNUL passes text to WriteFn whole. By default it is cut at the first
	// NUL byte, as the C API's const char* is. Not part of the C API.
	KeepNUL bool
}

// InterpretResult is the outcome of interpreting or calling code.
type InterpretResult int

const (
	ResultSuccess      InterpretResult = iota // the code ran to completion
	ResultCompileError                        // the source did not compile
	ResultRuntimeError                        // a runtime error aborted the fiber
)

// Type is the type of an object stored in a slot.
//
// This is not necessarily the object's *class*, but instead its low level
// representation type.
type Type int

const (
	TypeBool    Type = iota // a Bool
	TypeNum                 // a Num
	TypeForeign             // an instance of a foreign class
	TypeList                // a List
	TypeMap                 // a Map
	TypeNull                // null
	TypeString              // a String

	// TypeUnknown is for an object of a type that isn't accessible by the
	// API.
	TypeUnknown
)

// Handle is a reference to a Wren object that the host can hold on to. A
// handle keeps the object alive until it is released by ReleaseHandle.
type Handle struct {
	value Value
	prev  *Handle
	next  *Handle
}

// InitConfiguration initializes configuration with all of its default
// values.
//
// Call this before setting the particular fields you care about.
func InitConfiguration(configuration *Configuration) {
	*configuration = Configuration{
		InitialHeapSize:   1024 * 1024 * 10,
		MinHeapSize:       1024 * 1024,
		HeapGrowthPercent: 50,
	}
}

// NewVM creates a new Wren virtual machine using the given configuration.
// Wren will copy the configuration data, so the argument passed to this can
// be freed after calling this. If configuration is nil, uses a default
// configuration.
func NewVM(configuration *Configuration) *VM {
	vm := &VM{apiStack: -1, startTime: time.Now()}
	if configuration != nil {
		vm.config = *configuration
	} else {
		InitConfiguration(&vm.config)
	}

	vm.nextGC = vm.config.InitialHeapSize
	vm.modules = newMap(vm)
	initializeCore(vm)
	return vm
}

// Free disposes of all resources in use by vm, which was previously created
// by a call to NewVM. Finalizers of any remaining foreign objects are run.
func (vm *VM) Free() {
	// Run the finalizers of every foreign object still alive, most recently
	// allocated first, as the C implementation's object list would.
	vm.freeAll()
	vm.methodNames.clear()
	vm.modules = nil
	vm.fiber = nil
	vm.handles = nil
}

// CollectGarbage immediately runs the garbage collector.
//
// Memory is reclaimed by the Go runtime; this traces the Wren heap exactly
// like the C collector and finalizes foreign objects that are no longer
// reachable.
func (vm *VM) CollectGarbage() { vm.collectGarbage() }

// Interpret runs source, a string of Wren source code in a new fiber in vm
// in the context of resolved module.
func (vm *VM) Interpret(module, source string) InterpretResult {
	return vm.interpret(&module, source)
}

// MakeCallHandle creates a handle that can be used to invoke a method with
// signature on using a receiver and arguments that are set up on the stack.
//
// This handle can be used repeatedly to directly invoke that method from Go
// code using Call.
//
// When you are done with this handle, it must be released using
// ReleaseHandle.
func (vm *VM) MakeCallHandle(signature string) *Handle {
	signatureLength := len(signature)
	if signatureLength == 0 {
		panic("Signature cannot be empty.")
	}

	// Count the number parameters the method expects.
	numParams := 0
	if signature[signatureLength-1] == ')' {
		for i := signatureLength - 1; i > 0 && signature[i] != '('; i-- {
			if signature[i] == '_' {
				numParams++
			}
		}
	}

	// Count subscript arguments.
	if signature[0] == '[' {
		for i := 0; i < signatureLength && signature[i] != ']'; i++ {
			if signature[i] == '_' {
				numParams++
			}
		}
	}

	// Add the signature to the method table.
	method := vm.methodNames.ensure(vm, signature)

	// Create a little stub function that assumes the arguments are on the
	// stack and calls the method.
	fn := newFunction(vm, nil, numParams+1)

	// Wrap the function in a closure and then in a handle. Do this here so
	// it doesn't get collected as we fill it in.
	value := vm.makeHandle(objVal(fn))
	value.value = objVal(newClosure(vm, fn))

	fn.code = append(fn.code,
		byte(opCall0)+byte(numParams),
		byte((method>>8)&0xff),
		byte(method&0xff),
		byte(opReturn),
		byte(opEnd))
	fn.debug.sourceLines = append(fn.debug.sourceLines, 0, 0, 0, 0, 0)
	functionBindName(fn, signature)

	return value
}

// Call calls method, using the receiver and arguments previously set up on
// the stack.
//
// method must have been created by a call to MakeCallHandle. The arguments
// to the method must be already on the stack. The receiver should be in
// slot 0 with the remaining arguments following it, in order. It is an error
// if the number of arguments provided does not match the method's signature.
//
// After this returns, you can access the return value from slot 0 on the
// stack.
func (vm *VM) Call(method *Handle) InterpretResult {
	if method == nil {
		panic("Method cannot be nil.")
	}
	if !method.value.isClosure() {
		panic("Method must be a method handle.")
	}
	if vm.fiber == nil || vm.apiStack == -1 {
		panic("Must set up arguments for call first.")
	}
	if vm.fiber.numFrames != 0 {
		panic("Can not call from a foreign method.")
	}

	closure := method.value.asClosure()

	// Discard any extra temporary slots. We take for granted that the stub
	// function has exactly one slot for each argument.
	vm.apiStack = -1
	vm.fiber.stackTop = closure.fn.maxSlots

	vm.callFunction(vm.fiber, closure, 0)
	result := vm.runInterpreter(vm.fiber)

	// If the call didn't abort, then set up the API stack to point to the
	// beginning of the stack so the host can access the call's return value.
	if vm.fiber != nil {
		vm.apiStack = 0
	}
	return result
}

// ReleaseHandle releases the reference stored in handle. After calling
// this, handle can no longer be used.
func (vm *VM) ReleaseHandle(handle *Handle) {
	if handle == nil {
		panic("Handle cannot be nil.")
	}

	// Update the VM's head pointer if we're releasing the first handle.
	if vm.handles == handle {
		vm.handles = handle.next
	}

	// Unlink it from the list.
	if handle.prev != nil {
		handle.prev.next = handle.next
	}
	if handle.next != nil {
		handle.next.prev = handle.prev
	}

	// Clear it out. This isn't strictly necessary since we're going to free
	// it, but it makes for easier debugging.
	handle.prev = nil
	handle.next = nil
	handle.value = nullVal
}

// GetSlotCount returns the number of slots available to the current foreign
// method.
func (vm *VM) GetSlotCount() int {
	if vm.apiStack == -1 {
		return 0
	}
	return vm.fiber.stackTop - vm.apiStack
}

// EnsureSlots ensures that the foreign method stack has at least numSlots
// available for use, growing the stack if needed.
//
// Does not shrink the stack if it has more than enough slots.
//
// It is an error to call this from a finalizer.
func (vm *VM) EnsureSlots(numSlots int) {
	// If we don't have a fiber accessible, create one for the API to use.
	if vm.apiStack == -1 {
		vm.fiber = newFiber(vm, nil)
		vm.apiStack = 0
	}

	currentSize := vm.fiber.stackTop - vm.apiStack
	if currentSize >= numSlots {
		return
	}

	// Grow the stack if needed.
	needed := vm.apiStack + numSlots
	vm.ensureStack(vm.fiber, needed)

	vm.fiber.stackTop = vm.apiStack + numSlots
}

func (vm *VM) slot(slot int) *Value { return &vm.fiber.stack[vm.apiStack+slot] }

// GetSlotType gets the type of the object in slot.
func (vm *VM) GetSlotType(slot int) Type {
	v := *vm.slot(slot)
	switch {
	case v.isBool():
		return TypeBool
	case v.isNum():
		return TypeNum
	case v.isForeign():
		return TypeForeign
	case v.isList():
		return TypeList
	case v.isMap():
		return TypeMap
	case v.isNull():
		return TypeNull
	case v.isString():
		return TypeString
	}
	return TypeUnknown
}

// GetSlotBool reads a boolean value from slot.
//
// It is an error to call this if the slot does not contain a boolean value.
func (vm *VM) GetSlotBool(slot int) bool {
	v := *vm.slot(slot)
	if !v.isBool() {
		panic("Slot must hold a bool.")
	}
	return v.asBool()
}

// GetSlotBytes reads a byte array from slot.
//
// The returned slice is a copy; modifying it does not change the string.
//
// It is an error to call this if the slot does not contain a string.
func (vm *VM) GetSlotBytes(slot int) []byte {
	return []byte(vm.slot(slot).asCString())
}

// GetSlotDouble reads a number from slot.
//
// It is an error to call this if the slot does not contain a number.
func (vm *VM) GetSlotDouble(slot int) float64 {
	v := *vm.slot(slot)
	if !v.isNum() {
		panic("Slot must hold a number.")
	}
	return v.asNum()
}

// GetSlotForeign reads the foreign object's data from slot.
//
// The returned slice aliases the object's storage, like the void* the C API
// returns.
//
// It is an error to call this if the slot does not contain an instance of a
// foreign class.
func (vm *VM) GetSlotForeign(slot int) []byte {
	return vm.slot(slot).asForeign().data
}

// GetSlotString reads a string from slot.
//
// It is an error to call this if the slot does not contain a string.
func (vm *VM) GetSlotString(slot int) string {
	return vm.slot(slot).asCString()
}

// GetSlotHandle creates a handle for the value stored in slot.
//
// This will prevent the object that is referred to from being garbage
// collected until the handle is released by calling ReleaseHandle().
func (vm *VM) GetSlotHandle(slot int) *Handle {
	return vm.makeHandle(*vm.slot(slot))
}

// SetSlotBool stores the boolean value in slot.
func (vm *VM) SetSlotBool(slot int, value bool) { *vm.slot(slot) = boolVal(value) }

// SetSlotBytes stores the array length of bytes in slot.
//
// The bytes are copied to a new string within Wren's heap, so you can free
// memory used by them after this is called.
func (vm *VM) SetSlotBytes(slot int, bytes []byte) {
	*vm.slot(slot) = newStringVal(vm, string(bytes))
}

// SetSlotDouble stores the numeric value in slot.
func (vm *VM) SetSlotDouble(slot int, value float64) { *vm.slot(slot) = numVal(value) }

// SetSlotNewForeign creates a new instance of the foreign class stored in
// classSlot with size bytes of raw storage and places the resulting object
// in slot.
//
// This does not invoke the foreign class's constructor on the new instance.
// If you need that to happen, call the constructor from Wren, which will
// then call the allocator foreign method. In there, call this to create the
// object and then the constructor will be invoked when the allocator
// returns.
//
// Returns the storage for the foreign object.
func (vm *VM) SetSlotNewForeign(slot, classSlot int, size int) []byte {
	classValue := *vm.slot(classSlot)
	if !classValue.isClass() {
		panic("Slot must hold a class.")
	}
	classObj := classValue.asClass()
	if classObj.numFields != -1 {
		panic("Class must be a foreign class.")
	}

	foreign := vm.newForeign(classObj, size)
	*vm.slot(slot) = objVal(foreign)
	return foreign.data
}

// SetSlotNewList stores a new empty list in slot.
func (vm *VM) SetSlotNewList(slot int) { *vm.slot(slot) = objVal(newList(vm, 0)) }

// SetSlotNewMap stores a new empty map in slot.
func (vm *VM) SetSlotNewMap(slot int) { *vm.slot(slot) = objVal(newMap(vm)) }

// SetSlotNull stores null in slot.
func (vm *VM) SetSlotNull(slot int) { *vm.slot(slot) = nullVal }

// SetSlotString stores the string text in slot.
//
// The text is copied to a new string within Wren's heap. As in C, the
// string ends at the first NUL byte, if any. Use SetSlotBytes to store a
// string containing NUL bytes.
func (vm *VM) SetSlotString(slot int, text string) {
	*vm.slot(slot) = newStringVal(vm, cString(text))
}

// SetSlotHandle stores the value captured in handle in slot.
//
// This does not release the handle for the value.
func (vm *VM) SetSlotHandle(slot int, handle *Handle) {
	if handle == nil {
		panic("Handle cannot be nil.")
	}
	*vm.slot(slot) = handle.value
}

// GetListCount returns the number of elements in the list stored in slot.
func (vm *VM) GetListCount(slot int) int {
	return len(vm.slot(slot).asList().elements)
}

// GetListElement reads element index from the list in listSlot and stores
// it in elementSlot.
func (vm *VM) GetListElement(listSlot, index, elementSlot int) {
	elements := vm.slot(listSlot).asList().elements
	usedIndex := validateIndexRaw(len(elements), int64(index))
	if usedIndex == -1 {
		panic("Index out of bounds.")
	}
	*vm.slot(elementSlot) = elements[usedIndex]
}

// SetListElement sets the value stored at index in the list at listSlot,
// to the value from elementSlot.
func (vm *VM) SetListElement(listSlot, index, elementSlot int) {
	list := vm.slot(listSlot).asList()
	usedIndex := validateIndexRaw(len(list.elements), int64(index))
	if usedIndex == -1 {
		panic("Index out of bounds.")
	}
	list.elements[usedIndex] = *vm.slot(elementSlot)
}

// InsertInList takes the value stored at elementSlot and inserts it into the
// list stored at listSlot at index.
//
// As in Wren, negative indexes can be used to insert from the end. To
// append an element, use -1 for the index.
func (vm *VM) InsertInList(listSlot, index, elementSlot int) {
	listValue := *vm.slot(listSlot)
	if !listValue.isList() {
		panic("Must insert into a list.")
	}
	list := listValue.asList()

	// Negative indices count from the end.
	// We don't use validateIndex() here because insert allows 1 past the end.
	if index < 0 {
		index = len(list.elements) + 1 + index
	}
	if index > len(list.elements) {
		panic("Index out of bounds.")
	}

	listInsert(vm, list, *vm.slot(elementSlot), index)
}

// GetMapCount returns the number of entries in the map stored in slot.
func (vm *VM) GetMapCount(slot int) int {
	return int(vm.slot(slot).asMap().count)
}

// GetMapContainsKey returns true if the key in keySlot is found in the map
// placed in mapSlot.
func (vm *VM) GetMapContainsKey(mapSlot, keySlot int) bool {
	key := *vm.slot(keySlot)
	if !validateKey(vm, key) {
		return false
	}
	m := vm.slot(mapSlot).asMap()
	return !mapGet(m, key).isUndefined()
}

// GetMapValue retrieves a value with the key in keySlot from the map in
// mapSlot and stores it in valueSlot.
func (vm *VM) GetMapValue(mapSlot, keySlot, valueSlot int) {
	m := vm.slot(mapSlot).asMap()
	value := mapGet(m, *vm.slot(keySlot))
	if value.isUndefined() {
		value = nullVal
	}
	*vm.slot(valueSlot) = value
}

// SetMapValue takes the value stored at valueSlot and inserts it into the
// map stored at mapSlot with key keySlot.
func (vm *VM) SetMapValue(mapSlot, keySlot, valueSlot int) {
	mapValue := *vm.slot(mapSlot)
	if !mapValue.isMap() {
		panic("Must insert into a map.")
	}
	key := *vm.slot(keySlot)
	if !validateKey(vm, key) {
		return
	}
	mapSet(vm, mapValue.asMap(), key, *vm.slot(valueSlot))
}

// RemoveMapValue removes a value from the map in mapSlot, with the key from
// keySlot, and places it in removedValueSlot. If not found, removedValueSlot
// is set to null, the same behaviour as the Wren Map API.
func (vm *VM) RemoveMapValue(mapSlot, keySlot, removedValueSlot int) {
	key := *vm.slot(keySlot)
	if !validateKey(vm, key) {
		return
	}
	m := vm.slot(mapSlot).asMap()
	removed := mapRemoveKey(vm, m, key)
	*vm.slot(removedValueSlot) = removed
}

// GetVariable looks up the top level variable with name in resolved module
// and stores it in slot.
func (vm *VM) GetVariable(module, name string, slot int) {
	moduleObj := vm.getModule(newStringVal(vm, cString(module)))
	if moduleObj == nil {
		panic("Could not find module.")
	}
	variableSlot := moduleObj.variableNames.find(cString(name))
	if variableSlot == -1 {
		panic("Could not find variable.")
	}
	*vm.slot(slot) = moduleObj.variables[variableSlot]
}

// HasVariable looks up the top level variable with name in resolved module,
// returns false if not found. The module must be imported at the time, use
// HasModule to ensure that before calling.
func (vm *VM) HasVariable(module, name string) bool {
	moduleObj := vm.getModule(newStringVal(vm, cString(module)))
	if moduleObj == nil {
		panic("Could not find module.")
	}
	return moduleObj.variableNames.find(cString(name)) != -1
}

// HasModule returns true if module has been imported/resolved before, false
// if not.
func (vm *VM) HasModule(module string) bool {
	return vm.getModule(newStringVal(vm, cString(module))) != nil
}

// AbortFiber sets the current fiber to be aborted, and uses the value in
// slot as the runtime error object.
func (vm *VM) AbortFiber(slot int) {
	vm.fiber.error = *vm.slot(slot)
}

// GetUserData returns the user data associated with the VM.
func (vm *VM) GetUserData() any { return vm.config.UserData }

// SetUserData sets user data associated with the VM.
func (vm *VM) SetUserData(userData any) { vm.config.UserData = userData }

// cString truncates s at its first NUL byte, mirroring how the C API treats
// const char* arguments.
func cString(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] == 0 {
			return s[:i]
		}
	}
	return s
}
