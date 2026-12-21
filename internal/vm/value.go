package vm

import (
	"math"
	"slices"
	"unsafe"
)

// This file is a port of wren_value.h / wren_value.c.
//
// The C implementation stores every value in a single NaN-tagged 64-bit word.
// Go's garbage collector cannot see pointers hidden inside integers, so a
// Value here is a small struct: the NaN-tagged bits for numbers and the
// singleton values (null, true, false, undefined), plus a GC-visible pointer
// for heap objects. Scalar identity is bitwise, including the sign of zero.

const (
	signBit uint64 = 1 << 63
	qnan    uint64 = 0x7ffc000000000000

	tagNaN       = 0
	tagNull      = 1
	tagFalse     = 2
	tagTrue      = 3
	tagUndefined = 4

	maskTag = 7

	nullBits      = qnan | tagNull
	falseBits     = qnan | tagFalse
	trueBits      = qnan | tagTrue
	undefinedBits = qnan | tagUndefined
	objBits       = qnan | signBit
)

// Value is any Wren value.
//
// For a heap object, p points to it and bits is objBits plus the object's
// ObjType, so that type tests are a single comparison and the object header
// (every object struct embeds Obj as its first field) is one load away. For
// every other value p is nil and bits holds the NaN-tagged bits. p is an
// unsafe.Pointer rather than an interface to keep Value at 16 bytes and avoid
// dynamic dispatch; the pointer is still visible to the Go garbage collector.
type Value struct {
	p    unsafe.Pointer
	bits uint64
}

// objTypeMask covers the ObjType stored in the low bits of an object's bits.
const objTypeMask = 0xf

var (
	nullVal      = Value{bits: nullBits}
	falseVal     = Value{bits: falseBits}
	trueVal      = Value{bits: trueBits}
	undefinedVal = Value{bits: undefinedBits}
)

// ObjType identifies the kind of a heap object.
type ObjType int

const (
	objClass ObjType = iota
	objClosure
	objFiber
	objFn
	objForeign
	objInstance
	objList
	objMap
	objModule
	objRange
	objString
	objUpvalue
)

// Obj is the header shared by every heap-allocated object.
type Obj struct {
	classObj *ObjClass
	// mark is the GC epoch in which this object was last reached. It is used
	// only to decide which foreign objects to finalize; memory itself is
	// managed by the Go runtime.
	mark uint32
}

// Object is implemented by every heap object type.
type Object interface {
	header() *Obj
	objType() ObjType
}

func (o *Obj) header() *Obj { return o }

func numVal(n float64) Value { return Value{bits: math.Float64bits(n)} }

// A NaN from Go can carry an arbitrary payload, including a Wren tag or
// the empty-slot marker. Normalize only payloads that overlap the tag
// space when quieted by arithmetic.
func hostNumber(n float64) Value {
	const quietBit = 1 << 51
	if (math.Float64bits(n)|quietBit)&qnan == qnan {
		return numVal(doubleNaN)
	}
	return numVal(n)
}

func objVal(o Object) Value {
	return Value{p: ifaceData(o), bits: objBits | uint64(o.objType())}
}

// ifaceData returns the pointer stored in a non-empty interface holding a
// pointer type (every Object implementation is a pointer).
func ifaceData(o Object) unsafe.Pointer {
	return (*[2]unsafe.Pointer)(unsafe.Pointer(&o))[1]
}
func boolVal(b bool) Value {
	if b {
		return trueVal
	}
	return falseVal
}

func (v Value) isNum() bool       { return v.bits&qnan != qnan }
func (v Value) isObj() bool       { return v.bits&^objTypeMask == objBits }
func (v Value) isFalse() bool     { return v.bits == falseBits }
func (v Value) isNull() bool      { return v.bits == nullBits }
func (v Value) isUndefined() bool { return v.bits == undefinedBits }
func (v Value) isBool() bool      { return v.bits == trueBits || v.bits == falseBits }
func (v Value) asBool() bool      { return v.bits == trueBits }
func (v Value) asNum() float64    { return math.Float64frombits(v.bits) }
func (v Value) tag() int          { return int(v.bits & maskTag) }

// objKind returns the ObjType of an object value; only meaningful if isObj.
func (v Value) objKind() ObjType { return ObjType(v.bits & objTypeMask) }

func (v Value) is(t ObjType) bool { return v.bits == objBits|uint64(t) }

func (v Value) isClass() bool    { return v.is(objClass) }
func (v Value) isClosure() bool  { return v.is(objClosure) }
func (v Value) isFiber() bool    { return v.is(objFiber) }
func (v Value) isFn() bool       { return v.is(objFn) }
func (v Value) isForeign() bool  { return v.is(objForeign) }
func (v Value) isInstance() bool { return v.is(objInstance) }
func (v Value) isList() bool     { return v.is(objList) }
func (v Value) isMap() bool      { return v.is(objMap) }
func (v Value) isRange() bool    { return v.is(objRange) }
func (v Value) isString() bool   { return v.is(objString) }

// ptr returns the object pointer after checking that v holds an object of
// type t. The check keeps the conversions below memory-safe: a wrong
// conversion panics, as the interface type assertions it replaces did,
// instead of reinterpreting memory.
func (v Value) ptr(t ObjType) unsafe.Pointer {
	if v.bits != objBits|uint64(t) {
		badObj(v, t)
	}
	return v.p
}

//go:noinline
func badObj(v Value, t ObjType) {
	panic("wren: internal error: value is not an object of type " + objTypeNames[t])
}

var objTypeNames = [...]string{"class", "closure", "fiber", "fn", "foreign", "instance", "list", "map", "module", "range", "string", "upvalue"}

func (v Value) asClass() *ObjClass       { return (*ObjClass)(v.ptr(objClass)) }
func (v Value) asClosure() *ObjClosure   { return (*ObjClosure)(v.ptr(objClosure)) }
func (v Value) asFiber() *ObjFiber       { return (*ObjFiber)(v.ptr(objFiber)) }
func (v Value) asFn() *ObjFn             { return (*ObjFn)(v.ptr(objFn)) }
func (v Value) asForeign() *ObjForeign   { return (*ObjForeign)(v.ptr(objForeign)) }
func (v Value) asInstance() *ObjInstance { return (*ObjInstance)(v.ptr(objInstance)) }
func (v Value) asList() *ObjList         { return (*ObjList)(v.ptr(objList)) }
func (v Value) asMap() *ObjMap           { return (*ObjMap)(v.ptr(objMap)) }
func (v Value) asModule() *ObjModule     { return (*ObjModule)(v.ptr(objModule)) }
func (v Value) asRange() *ObjRange       { return (*ObjRange)(v.ptr(objRange)) }
func (v Value) asString() *ObjString     { return (*ObjString)(v.ptr(objString)) }
func (v Value) asGoString() string       { return v.asString().value }

// header returns the header of an object value.
func (v Value) header() *Obj { return (*Obj)(v.p) }

// object returns the object v holds as an Object, or nil. It is for code off
// the hot paths that wants a type switch.
func (v Value) object() Object {
	if !v.isObj() {
		return nil
	}
	switch v.objKind() {
	case objClass:
		return (*ObjClass)(v.p)
	case objClosure:
		return (*ObjClosure)(v.p)
	case objFiber:
		return (*ObjFiber)(v.p)
	case objFn:
		return (*ObjFn)(v.p)
	case objForeign:
		return (*ObjForeign)(v.p)
	case objInstance:
		return (*ObjInstance)(v.p)
	case objList:
		return (*ObjList)(v.p)
	case objMap:
		return (*ObjMap)(v.p)
	case objModule:
		return (*ObjModule)(v.p)
	case objRange:
		return (*ObjRange)(v.p)
	case objString:
		return (*ObjString)(v.p)
	case objUpvalue:
		return (*ObjUpvalue)(v.p)
	}
	panic("unreachable")
}

func isFalsyValue(v Value) bool { return v.bits == falseBits || v.bits == nullBits }

// ObjString is an immutable string of bytes (usually, but not necessarily,
// UTF-8).
type ObjString struct {
	Obj
	value string
	hash  uint32
}

func (*ObjString) objType() ObjType { return objString }

// ObjUpvalue is a variable captured by a closure. While open, value points
// at the stack slot; once closed it points at closed.
type ObjUpvalue struct {
	Obj
	value  *Value
	closed Value
	next   *ObjUpvalue
	// slot is the index of the captured stack slot while the upvalue is open.
	slot int
}

func (*ObjUpvalue) objType() ObjType { return objUpvalue }

// Primitive is a built-in method implemented in Go that operates directly on
// the fiber's stack.
type Primitive func(vm *VM, args []Value) bool

// FnDebug holds debug information for a compiled function.
type FnDebug struct {
	name        string
	sourceLines []int
}

// ObjModule is a loaded module and its top-level variables.
type ObjModule struct {
	Obj
	variables     []Value
	variableNames SymbolTable
	name          *ObjString // nil for the core module.
}

func (*ObjModule) objType() ObjType { return objModule }

// ObjFn is a compiled function: bytecode plus constants.
type ObjFn struct {
	Obj
	code        []byte
	constants   []Value
	module      *ObjModule
	maxSlots    int
	numUpvalues int
	arity       int
	debug       *FnDebug
}

func (*ObjFn) objType() ObjType { return objFn }

// ObjClosure is a function together with its captured upvalues.
type ObjClosure struct {
	Obj
	fn       *ObjFn
	upvalues []*ObjUpvalue
}

func (*ObjClosure) objType() ObjType { return objClosure }

// CallFrame is one activation record on a fiber's call stack.
type CallFrame struct {
	ip         int
	closure    *ObjClosure
	stackStart int

	// stub is the constructor stub this frame's initializer was called
	// from when the interpreter ran the stub without a frame of its own
	// (see methodConstructor), so that stack traces can still show it.
	stub *ObjClosure
}

// FiberState tracks how a fiber was invoked.
type FiberState int

const (
	fiberTry FiberState = iota
	fiberRoot
	fiberOther
)

// ObjFiber is a coroutine: its own value stack and call frames.
type ObjFiber struct {
	Obj
	stack        []Value
	stackTop     int
	frames       []CallFrame
	numFrames    int
	openUpvalues *ObjUpvalue
	caller       *ObjFiber
	error        Value
	state        FiberState
}

func (*ObjFiber) objType() ObjType { return objFiber }

// MethodType is the kind of implementation behind a method slot.
type MethodType uint8

const (
	methodNone MethodType = iota
	methodPrimitive
	methodFunctionCall
	methodForeign
	methodBlock

	// Not in the C implementation: methods written in Wren whose code
	// starts with LOAD_FIELD_THIS field; RETURN (a getter) or LOAD_LOCAL_1;
	// STORE_FIELD_THIS field; RETURN (a setter). The interpreter does what
	// that code does without a call frame. closure is still set.
	methodGetter
	methodSetter

	// methodConstructor is the static method a constructor compiles to:
	// CONSTRUCT; CALL_n initializer; RETURN. The interpreter allocates the
	// instance and calls the initializer directly, recording the stub in
	// the initializer's call frame.
	methodConstructor
)

// Method is an entry in a class's method table.
type Method struct {
	typ MethodType
	// field is the field a methodGetter or methodSetter reads or writes.
	field     uint8
	primitive Primitive
	closure   *ObjClosure
	// ext holds what only foreign methods need, to keep the entries of
	// method tables, which the interpreter indexes on every call, small.
	ext *methodExt
}

type methodExt struct {
	foreign   ForeignMethodFn
	finalizer FinalizerFn
	// finalizerValue is the finalizer for foreign classes whose instances
	// hold Go values (ForeignClassMethods.FinalizeValue).
	finalizerValue func(value any)
}

// ObjClass is a class (including metaclasses).
type ObjClass struct {
	Obj
	superclass *ObjClass
	numFields  int
	methods    []Method
	name       *ObjString
	attributes Value
}

func (*ObjClass) objType() ObjType { return objClass }

// ObjForeign is an instance of a foreign class. Its data is owned by the
// host application.
type ObjForeign struct {
	Obj
	data  []byte
	value any // Go value, for SetSlotNewForeignValue
}

func (*ObjForeign) objType() ObjType { return objForeign }

// ObjInstance is an instance of a Wren class.
type ObjInstance struct {
	Obj
	fields []Value
}

func (*ObjInstance) objType() ObjType { return objInstance }

// Instances with their fields in the same allocation (see newInstance).
// ObjInstance must come first: a pointer to it is the object pointer.
type (
	instance2 struct {
		ObjInstance
		f [2]Value
	}
	instance3 struct {
		ObjInstance
		f [3]Value
	}
	instance4 struct {
		ObjInstance
		f [4]Value
	}
	instance8 struct {
		ObjInstance
		f [8]Value
	}
)

// ObjList is a growable list of values.
type ObjList struct {
	Obj
	// Only one backing slice is live. A list built from numbers, booleans
	// and null needs no pointers for the garbage collector to trace.
	elements []Value
	scalars  []uint64
}

func (*ObjList) objType() ObjType { return objList }

// MapEntry is one slot in a map's open-addressed hash table.
type MapEntry struct {
	key   Value
	value Value
}

// ObjMap normally uses open addressing with linear probing. Dense integer
// keys with scalar values can use the key itself as an array index.
type ObjMap struct {
	Obj
	capacity uint32
	count    uint32
	entries  []MapEntry
	dense    []uint64
}

func (*ObjMap) objType() ObjType { return objMap }

// ObjRange is a numeric range.
type ObjRange struct {
	Obj
	from        float64
	to          float64
	isInclusive bool
}

func (*ObjRange) objType() ObjType { return objRange }

const (
	minCapacity = 16
	growFactor  = 2

	initialCallFrames = 1
	smallStack        = 8
)

// Approximate sizes used for heap accounting (the trigger for finalizing
// unreachable foreign objects). They mirror the C struct sizes on 64-bit.
const (
	sizeObj      = 24
	sizeValue    = 8
	sizeClass    = sizeObj + 48
	sizeMethod   = 16
	sizeClosure  = sizeObj + 8
	sizeFiber    = sizeObj + 64
	sizeFrame    = 24
	sizeFn       = sizeObj + 72
	sizeInstance = sizeObj
	sizeList     = sizeObj + 16
	sizeMap      = sizeObj + 16
	sizeEntry    = 16
	sizeModule   = sizeObj + 40
	sizeRange    = sizeObj + 24
	sizeString   = sizeObj + 8
	sizeUpvalue  = sizeObj + 24
	sizeForeign  = sizeObj
)

func newSingleClass(vm *VM, numFields int, name *ObjString) *ObjClass {
	vm.bytesAllocated += sizeClass
	return &ObjClass{numFields: numFields, name: name, attributes: nullVal}
}

func bindSuperclass(vm *VM, subclass, superclass *ObjClass) {
	subclass.superclass = superclass

	// Include the superclass in the total number of fields.
	if subclass.numFields != -1 {
		subclass.numFields += superclass.numFields
	}

	// Inherit methods from its superclass.
	subclass.methods = slices.Clone(superclass.methods)
	vm.bytesAllocated += len(subclass.methods) * sizeMethod
}

func newClass(vm *VM, superclass *ObjClass, numFields int, name *ObjString) *ObjClass {
	// Create the metaclass.
	metaclassName := newString(vm, name.value+" metaclass")
	metaclass := newSingleClass(vm, 0, metaclassName)
	metaclass.classObj = vm.classClass

	// Metaclasses always inherit Class and do not parallel the non-metaclass
	// hierarchy.
	bindSuperclass(vm, metaclass, vm.classClass)

	classObj := newSingleClass(vm, numFields, name)
	classObj.classObj = metaclass
	bindSuperclass(vm, classObj, superclass)
	return classObj
}

func bindMethod(vm *VM, classObj *ObjClass, symbol int, method Method) {
	// Make sure the buffer is big enough to contain the symbol's index.
	if extra := symbol + 1 - len(classObj.methods); extra > 0 {
		classObj.methods = append(classObj.methods, make([]Method, extra)...)
		vm.bytesAllocated += extra * sizeMethod
	}
	classObj.methods[symbol] = method
}

func newClosure(vm *VM, fn *ObjFn) *ObjClosure {
	vm.bytesAllocated += sizeClosure + 8*fn.numUpvalues
	var c *ObjClosure
	if fn.numUpvalues == 1 {
		x := new(struct {
			ObjClosure
			captured [1]*ObjUpvalue
		})
		c = &x.ObjClosure
		c.upvalues = x.captured[:]
	} else {
		c = &ObjClosure{}
		if fn.numUpvalues > 0 {
			c.upvalues = make([]*ObjUpvalue, fn.numUpvalues)
		}
	}
	c.fn = fn
	c.classObj = vm.fnClass
	return c
}

func newFiber(vm *VM, closure *ObjClosure) *ObjFiber {
	stackCapacity := 1
	if closure != nil {
		stackCapacity = powerOf2Ceil(closure.fn.maxSlots + 1)
	}
	vm.bytesAllocated += sizeFiber + initialCallFrames*sizeFrame + max(stackCapacity, smallStack)*sizeValue

	// A short-lived fiber often runs just one frame. Keep that frame
	// and a small stack in the same allocation as the fiber.
	var fiber *ObjFiber
	if stackCapacity <= smallStack {
		x := new(struct {
			ObjFiber
			first [initialCallFrames]CallFrame
			slots [smallStack]Value
		})
		fiber = &x.ObjFiber
		fiber.frames = x.first[:]
		fiber.stack = x.slots[:]
	} else {
		fiber = &ObjFiber{
			stack:  make([]Value, stackCapacity),
			frames: make([]CallFrame, initialCallFrames),
		}
	}
	fiber.error = nullVal
	fiber.state = fiberOther
	fiber.classObj = vm.fiberClass

	if closure != nil {
		// Initialize the first call frame.
		appendCallFrame(fiber, closure, 0)

		// The first slot always holds the closure.
		fiber.stack[0] = objVal(closure)
		fiber.stackTop = 1
	}
	return fiber
}

func appendCallFrame(fiber *ObjFiber, closure *ObjClosure, stackStart int) {
	frame := &fiber.frames[fiber.numFrames]
	fiber.numFrames++
	frame.stackStart = stackStart
	frame.closure = closure
	frame.ip = 0
	frame.stub = nil
}

func (vm *VM) ensureStack(fiber *ObjFiber, needed int) {
	if len(fiber.stack) >= needed {
		return
	}
	capacity := powerOf2Ceil(needed)
	vm.bytesAllocated += (capacity - len(fiber.stack)) * sizeValue

	newStack := make([]Value, capacity)
	copy(newStack, fiber.stack)
	// Release references in the embedded stack.
	if len(fiber.stack) == smallStack {
		clear(fiber.stack)
	}
	fiber.stack = newStack

	// Open upvalues point directly into the stack; rebase them. Frames, the
	// API stack and the stack top are indexes and need no fixing up.
	for upvalue := fiber.openUpvalues; upvalue != nil; upvalue = upvalue.next {
		upvalue.value = &fiber.stack[upvalue.slot]
	}
}

func hasError(fiber *ObjFiber) bool { return !fiber.error.isNull() }

func (vm *VM) newForeign(classObj *ObjClass, size int) *ObjForeign {
	vm.bytesAllocated += sizeForeign + size
	vm.maybeCollectForeign()
	foreign := &ObjForeign{data: make([]byte, size)}
	foreign.classObj = classObj
	if classHasFinalizer(vm, classObj) {
		vm.finalizable = append(vm.finalizable, foreign)
	}
	return foreign
}

func newFunction(vm *VM, module *ObjModule, maxSlots int) *ObjFn {
	vm.bytesAllocated += sizeFn
	fn := &ObjFn{module: module, maxSlots: maxSlots, debug: &FnDebug{}}
	fn.classObj = vm.fnClass
	return fn
}

func functionBindName(fn *ObjFn, name string) {
	fn.debug.name = name
}

func newInstance(vm *VM, classObj *ObjClass) Value {
	vm.bytesAllocated += sizeInstance + classObj.numFields*sizeValue
	// Allocate the fields together with the instance when there are few
	// enough of them: one allocation instead of two.
	var instance *ObjInstance
	switch n := classObj.numFields; {
	case n == 0:
		instance = &ObjInstance{}
	case n <= 2:
		x := &instance2{}
		instance = &x.ObjInstance
		instance.fields = x.f[:n]
	case n == 3:
		x := &instance3{}
		instance = &x.ObjInstance
		instance.fields = x.f[:]
	case n <= 4:
		x := &instance4{}
		instance = &x.ObjInstance
		instance.fields = x.f[:n]
	case n <= 8:
		x := &instance8{}
		instance = &x.ObjInstance
		instance.fields = x.f[:n]
	default:
		instance = &ObjInstance{fields: make([]Value, n)}
	}
	instance.classObj = classObj
	for i := range instance.fields {
		instance.fields[i] = nullVal
	}
	return objVal(instance)
}

func newList(vm *VM, numElements int) *ObjList {
	vm.bytesAllocated += sizeList + numElements*sizeValue
	list := &ObjList{}
	list.classObj = vm.listClass
	if numElements > 0 {
		list.elements = make([]Value, numElements)
	}
	return list
}

func (l *ObjList) count() int { return len(l.elements) + len(l.scalars) }

func (l *ObjList) at(i int) Value {
	if l.scalars != nil {
		return Value{bits: l.scalars[i]}
	}
	return l.elements[i]
}

// Expand once, when the first object needs a GC-visible pointer.
func (l *ObjList) expand(vm *VM, capacity int) {
	l.elements = make([]Value, len(l.scalars), capacity)
	vm.bytesAllocated += cap(l.elements) * sizeValue
	for i, bits := range l.scalars {
		l.elements[i].bits = bits
	}
	l.scalars = nil
}

func (l *ObjList) set(vm *VM, i int, v Value) {
	if l.scalars != nil {
		if v.p == nil {
			l.scalars[i] = v.bits
			return
		}
		l.expand(vm, cap(l.scalars))
	}
	l.elements[i] = v
}

func growList[T any](vm *VM, items []T) []T {
	n := len(items)
	capacity := max(4, 2*n)
	vm.bytesAllocated += (capacity - n) * sizeValue
	next := make([]T, n, capacity)
	copy(next, items)
	return next
}

func listAppend(vm *VM, list *ObjList, value Value) {
	if list.elements == nil {
		if value.p == nil {
			if len(list.scalars) == cap(list.scalars) {
				list.scalars = growList(vm, list.scalars)
			}
			list.scalars = append(list.scalars, value.bits)
			return
		}
		if list.scalars != nil {
			list.expand(vm, max(cap(list.scalars), 2*len(list.scalars)))
		}
	}
	if len(list.elements) == cap(list.elements) {
		list.elements = growList(vm, list.elements)
	}
	list.elements = append(list.elements, value)
}

func listInsert(vm *VM, list *ObjList, value Value, index int) {
	n := list.count()
	listAppend(vm, list, value)
	if index == n {
		return
	}
	if a := list.scalars; a != nil {
		copy(a[index+1:], a[index:n])
		a[index] = value.bits
	} else {
		copy(list.elements[index+1:], list.elements[index:n])
		list.elements[index] = value
	}
}

func listIndexOf(list *ObjList, value Value) int {
	for i := range list.count() {
		if valuesEqual(list.at(i), value) {
			return i
		}
	}
	return -1
}

func listRemoveAt(list *ObjList, index int) Value {
	removed := list.at(index)
	if list.scalars != nil {
		list.scalars = slices.Delete(list.scalars, index, index+1)
	} else {
		list.elements = slices.Delete(list.elements, index, index+1)
	}
	return removed
}

func newMap(vm *VM) *ObjMap {
	vm.bytesAllocated += sizeMap
	m := &ObjMap{}
	m.classObj = vm.mapClass
	return m
}

func hashBits(hash uint64) uint32 {
	// From v8's ComputeLongHash() which in turn cites:
	// Thomas Wang, Integer Hash Functions.
	hash = ^hash + (hash << 18)
	hash = hash ^ (hash >> 31)
	hash = hash * 21
	hash = hash ^ (hash >> 11)
	hash = hash + (hash << 6)
	hash = hash ^ (hash >> 22)
	return uint32(hash & 0x3fffffff)
}

func hashNumber(num float64) uint32 { return hashBits(math.Float64bits(num)) }

func hashObject(object Object) uint32 {
	switch o := object.(type) {
	case *ObjClass:
		// Classes just use their name.
		return hashObject(o.name)
	case *ObjFn:
		// Allow bare (non-closure) functions so that we can use a map to find
		// existing constants in a function's constant table.
		return hashNumber(float64(o.arity)) ^ hashNumber(float64(len(o.code)))
	case *ObjRange:
		return hashNumber(o.from) ^ hashNumber(o.to)
	case *ObjString:
		return o.hashCode()
	}
	panic("Only immutable objects can be hashed.")
}

func hashValue(value Value) uint32 {
	if value.isObj() {
		if value.isString() {
			// The common case, without going through an interface.
			return value.asString().hashCode()
		}
		return hashObject(value.object())
	}
	return hashBits(value.bits)
}

// findEntry looks for an entry with key in entries. Returns the index of the
// entry and whether it was found. If not found, the index is where the key
// should be inserted (or -1 if the map is empty).
func findEntry(entries []MapEntry, capacity uint32, key Value) (int, bool) {
	if capacity == 0 {
		return -1, false
	}

	// The capacity is always a power of two (it starts at minCapacity and
	// only doubles or halves), so the modulo is a mask.
	mask := capacity - 1
	if capacity&mask != 0 {
		panic("wren: map capacity is not a power of two")
	}
	startIndex := hashValue(key) & mask
	index := startIndex
	tombstone := -1

	for {
		entry := &entries[index]
		if entry.key.isUndefined() {
			// If we found an empty slot, the key is not in the table. If we
			// found a slot that contains a deleted key, we have to keep
			// looking.
			if entry.value.isFalse() {
				// We found an empty slot.
				if tombstone != -1 {
					return tombstone, false
				}
				return int(index), false
			}
			// We found a tombstone.
			if tombstone == -1 {
				tombstone = int(index)
			}
		} else if valuesEqual(entry.key, key) {
			return int(index), true
		}

		index = (index + 1) & mask
		if index == startIndex {
			break
		}
	}

	return tombstone, false
}

func insertEntry(entries []MapEntry, capacity uint32, key, value Value) bool {
	index, found := findEntry(entries, capacity, key)
	entries[index].value = value
	if found {
		return false
	}
	entries[index].key = key
	return true
}

func resizeMap(vm *VM, m *ObjMap, capacity uint32) {
	vm.bytesAllocated += int(capacity) * sizeEntry
	entries := make([]MapEntry, capacity)
	for i := range entries {
		entries[i].key = undefinedVal
		entries[i].value = falseVal
	}

	// Re-add the existing entries.
	for i := uint32(0); i < m.capacity; i++ {
		entry := m.entryAt(i)
		if entry.key.isUndefined() {
			continue
		}
		insertEntry(entries, capacity, entry.key, entry.value)
	}

	m.dense = nil
	m.entries = entries
	m.capacity = capacity
}

// denseIndex rejects negative zero as well as negative and fractional keys.
// Wren map keys compare by their bits, so +0 and -0 must stay distinct.
func denseIndex(key Value) (uint32, bool) {
	n := key.asNum()
	i := uint32(n)
	return i, numVal(float64(i)).bits == key.bits
}

func (m *ObjMap) entryAt(i uint32) MapEntry {
	if m.dense == nil {
		return m.entries[i]
	}
	if bits := m.dense[i]; bits != undefinedBits {
		return MapEntry{numVal(float64(i)), Value{bits: bits}}
	}
	return MapEntry{key: undefinedVal}
}

// Try packing at the second table growth, once there are enough keys to
// judge density. A failed attempt costs at most one small table scan.
func (m *ObjMap) tryPack(vm *VM) bool {
	for _, e := range m.entries {
		if e.key.isUndefined() {
			continue
		}
		if i, ok := denseIndex(e.key); !ok || i >= m.capacity || e.value.p != nil {
			return false
		}
	}
	m.growDense(vm, m.capacity)
	for _, e := range m.entries {
		if !e.key.isUndefined() {
			m.dense[uint32(e.key.asNum())] = e.value.bits
		}
	}
	m.entries = nil
	return true
}

func (m *ObjMap) growDense(vm *VM, capacity uint32) {
	vm.bytesAllocated += int(capacity) * sizeValue
	a := make([]uint64, capacity)
	n := copy(a, m.dense)
	for i := n; i < len(a); i++ {
		a[i] = undefinedBits
	}
	m.dense = a
	m.capacity = capacity
}

// Keep the load factor at or below 75% without overflowing uint32.
func mapLimit(capacity uint32) uint32 { return capacity - capacity/4 }

func (m *ObjMap) unpack(vm *VM) {
	capacity := uint32(minCapacity)
	for m.count+1 > mapLimit(capacity) {
		capacity *= 2
	}
	resizeMap(vm, m, capacity)
}

func mapGet(m *ObjMap, key Value) Value {
	if m.dense != nil {
		if i, ok := denseIndex(key); ok && i < m.capacity {
			return Value{bits: m.dense[i]}
		}
		return undefinedVal
	}
	index, found := findEntry(m.entries, m.capacity, key)
	if found {
		return m.entries[index].value
	}
	return undefinedVal
}

func mapSet(vm *VM, m *ObjMap, key, value Value) {
	if m.dense != nil || (m.capacity == 2*minCapacity && m.count == mapLimit(m.capacity) && m.tryPack(vm)) {
		if i, ok := denseIndex(key); ok && value.p == nil {
			if i >= m.capacity && i/2 < m.capacity && m.count >= m.capacity/2 {
				m.growDense(vm, 2*m.capacity)
			}
			if i < m.capacity {
				if m.dense[i] == undefinedBits {
					m.count++
				}
				m.dense[i] = value.bits
				return
			}
		}
		m.unpack(vm)
	}
	if m.count+1 > mapLimit(m.capacity) {
		capacity := m.capacity * growFactor
		if capacity < minCapacity {
			capacity = minCapacity
		}
		resizeMap(vm, m, capacity)
	}

	if insertEntry(m.entries, m.capacity, key, value) {
		m.count++
	}
}

func mapClear(m *ObjMap) {
	m.dense = nil
	m.entries = nil
	m.capacity = 0
	m.count = 0
}

func mapRemoveKey(vm *VM, m *ObjMap, key Value) Value {
	if m.dense != nil {
		v := mapGet(m, key)
		if v.isUndefined() {
			return nullVal
		}
		m.dense[uint32(key.asNum())] = undefinedBits
		m.count--
		if m.count == 0 {
			mapClear(m)
		} else if m.count < m.capacity/8 {
			m.unpack(vm)
		}
		return v
	}
	index, found := findEntry(m.entries, m.capacity, key)
	if !found {
		return nullVal
	}

	// Remove the entry from the map. Set this value to true, which marks it
	// as a deleted slot.
	entry := &m.entries[index]
	value := entry.value
	entry.key = undefinedVal
	entry.value = trueVal

	m.count--

	if m.count == 0 {
		// Removed the last item, so free the array.
		mapClear(m)
	} else if m.capacity > minCapacity &&
		m.count < m.capacity/4 {
		capacity := m.capacity / growFactor
		if capacity < minCapacity {
			capacity = minCapacity
		}
		// The map is getting empty, so shrink the entry array back down.
		resizeMap(vm, m, capacity)
	}

	return value
}

func newModule(vm *VM, name *ObjString) *ObjModule {
	vm.bytesAllocated += sizeModule
	return &ObjModule{name: name}
}

func newRange(vm *VM, from, to float64, isInclusive bool) Value {
	vm.bytesAllocated += sizeRange
	r := &ObjRange{from: from, to: to, isInclusive: isInclusive}
	r.classObj = vm.rangeClass
	return objVal(r)
}

// Most strings never become keys. Hash on first use, caching the result
// for repeated lookups and rehashes. A zero hash is safe to recompute.
func (s *ObjString) hashCode() uint32 {
	if s.hash == 0 {
		s.hash = hashString(s.value)
	}
	return s.hash
}

// hashString computes the FNV-1a hash of s. The C implementation reads the
// bytes as (signed) char, so bytes >= 0x80 are sign-extended before being
// mixed in; that is replicated here so that map ordering matches.
func hashString(s string) uint32 {
	hash := uint32(2166136261)
	for i := 0; i < len(s); i++ {
		hash ^= uint32(int32(int8(s[i])))
		hash *= 16777619
	}
	return hash
}

func newString(vm *VM, text string) *ObjString {
	vm.bytesAllocated += sizeString + len(text) + 1
	s := &ObjString{value: text}
	s.classObj = vm.stringClass
	if vm.stringClass == nil {
		vm.bootStrings = append(vm.bootStrings, s)
	}
	return s
}

func newStringVal(vm *VM, text string) Value { return objVal(newString(vm, text)) }

func newStringFromRange(vm *VM, source *ObjString, start int, count int, step int) Value {
	from := source.value
	length := 0
	for i := 0; i < count; i++ {
		length += utf8DecodeNumBytes(from[start+i*step])
	}

	buf := make([]byte, 0, length)
	for i := 0; i < count; i++ {
		index := start + i*step
		codePoint := utf8Decode(from[index:])
		if codePoint != -1 {
			buf = utf8Encode(codePoint, buf)
		}
	}
	// The C implementation allocates exactly length bytes even if some code
	// points failed to decode; pad with zero bytes to match its length.
	for len(buf) < length {
		buf = append(buf, 0)
	}
	return newStringVal(vm, string(buf))
}

func numToString(vm *VM, value float64) Value {
	return newStringVal(vm, formatNum(value))
}

func stringFromCodePoint(vm *VM, value int) Value {
	return newStringVal(vm, string(utf8Encode(value, nil)))
}

func stringFromByte(vm *VM, value byte) Value {
	return newStringVal(vm, string([]byte{value}))
}

func stringCodePointAt(vm *VM, s *ObjString, index int) Value {
	codePoint := utf8Decode(s.value[index:])
	if codePoint == -1 {
		// If it isn't a valid UTF-8 sequence, treat it as a single raw byte.
		return newStringVal(vm, s.value[index:index+1])
	}
	return stringFromCodePoint(vm, codePoint)
}

// stringFind uses the Boyer-Moore-Horspool string matching algorithm, as the
// C implementation does. Returns -1 if not found.
func stringFind(haystack, needle string, start int) int {
	// Edge case: An empty needle is always found.
	if len(needle) == 0 {
		return start
	}
	// If the needle goes past the haystack it won't be found.
	if start+len(needle) > len(haystack) {
		return -1
	}
	// If the startIndex is too far it also won't be found.
	if start >= len(haystack) {
		return -1
	}

	var shift [256]int
	needleEnd := len(needle) - 1
	for i := range shift {
		shift[i] = len(needle)
	}
	for index := 0; index < needleEnd; index++ {
		shift[needle[index]] = needleEnd - index
	}

	lastChar := needle[needleEnd]
	rangeEnd := len(haystack) - len(needle)
	for index := start; index <= rangeEnd; {
		c := haystack[index+needleEnd]
		if lastChar == c && haystack[index:index+needleEnd] == needle[:needleEnd] {
			return index
		}
		index += shift[c]
	}
	return -1
}

func newUpvalue(vm *VM, value *Value, slot int) *ObjUpvalue {
	vm.bytesAllocated += sizeUpvalue
	return &ObjUpvalue{value: value, closed: nullVal, slot: slot}
}

func getClass(vm *VM, value Value) *ObjClass {
	// Most receivers reaching method dispatch are objects. Numeric
	// operators have usually been handled inline already.
	if value.p != nil {
		return value.header().classObj
	}
	if value.isNum() {
		return vm.numClass
	}
	switch value.tag() {
	case tagFalse, tagTrue:
		return vm.boolClass
	case tagNaN:
		return vm.numClass
	case tagNull:
		return vm.nullClass
	}
	panic("unreachable")
}

// valuesSame reports whether a and b are the same object or identical
// unboxed values (bitwise, as with NaN tagging).
func valuesSame(a, b Value) bool {
	return a.bits == b.bits && a.p == b.p
}

// valuesEqual reports whether a and b are equivalent. Immutable values
// (null, bools, numbers, ranges, and strings) are equal if they have the same
// data. All other values are equal if they are identical objects.
func valuesEqual(a, b Value) bool {
	if valuesSame(a, b) {
		return true
	}

	// If we get here, it's only possible for two heap-allocated immutable
	// objects to be equal.
	// Both must be objects of the same type.
	if a.bits != b.bits || !a.isObj() {
		return false
	}
	switch a.objKind() {
	case objRange:
		ao, bo := a.asRange(), b.asRange()
		return ao.from == bo.from && ao.to == bo.to && ao.isInclusive == bo.isInclusive
	case objString:
		ao, bo := a.asString(), b.asString()
		return ao.value == bo.value
	}
	return false
}

func mapIsValidKey(arg Value) bool {
	if arg.isBool() || arg.isNull() || arg.isNum() {
		return true
	}
	return arg.isClass() || arg.isRange() || arg.isString()
}
