package vm

import (
	"math"
	"time"
)

// Port of wren_core.c and wren_primitive.c: the primitive methods of the
// built-in classes and the bootstrapping of the core module.

// Validation helpers (wren_primitive.c) -----------------------------------

func (vm *VM) setError(message string) bool {
	vm.fiber.error = newStringVal(vm, message)
	return false
}

// validateIndexValue validates that value is an integer within [0, count).
// Also allows negative indices which map backwards from the end. Returns the
// valid positive index value. If invalid, reports an error and returns -1
// (UINT32_MAX in the C implementation).
func validateIndexValue(vm *VM, count uint32, value float64, argName string) int {
	if !validateIntValue(vm, value, argName) {
		return -1
	}

	// Negative indices count from the end.
	if value < 0 {
		value = float64(count) + value
	}

	// Check bounds.
	if value >= 0 && value < float64(count) {
		return int(uint32(value))
	}

	vm.fiber.error = newStringVal(vm, argName+" out of bounds.")
	return -1
}

func validateFn(vm *VM, arg Value, argName string) bool {
	if arg.isClosure() {
		return true
	}
	return vm.setError(argName + " must be a function.")
}

func validateNum(vm *VM, arg Value, argName string) bool {
	if arg.isNum() {
		return true
	}
	return vm.setError(argName + " must be a number.")
}

func validateIntValue(vm *VM, value float64, argName string) bool {
	if math.Trunc(value) == value {
		return true
	}
	return vm.setError(argName + " must be an integer.")
}

func validateInt(vm *VM, arg Value, argName string) bool {
	// Make sure it's a number first.
	if !validateNum(vm, arg, argName) {
		return false
	}
	return validateIntValue(vm, arg.asNum(), argName)
}

func validateKey(vm *VM, arg Value) bool {
	if mapIsValidKey(arg) {
		return true
	}
	return vm.setError("Key must be a value type.")
}

func validateIndex(vm *VM, arg Value, count uint32, argName string) int {
	if !validateNum(vm, arg, argName) {
		return -1
	}
	return validateIndexValue(vm, count, arg.asNum(), argName)
}

func validateString(vm *VM, arg Value, argName string) bool {
	if arg.isString() {
		return true
	}
	return vm.setError(argName + " must be a string.")
}

// calculateRange: given a range and the length of a sequence, determines
// the start index, count and step of the elements to iterate. Returns -1 on
// error.
func calculateRange(vm *VM, r *ObjRange, length *uint32, step *int) int {
	*step = 0

	// Edge case: an empty range is allowed at the end of a sequence. This
	// way, list[0..-1] and list[0...list.count] can be used to copy a list
	// even when empty.
	end := float64(*length)
	if r.isInclusive {
		end = -1.0
	}
	if r.from == float64(*length) && r.to == end {
		*length = 0
		return 0
	}

	fromIdx := validateIndexValue(vm, *length, r.from, "Range start")
	if fromIdx == -1 {
		return -1
	}
	from := uint32(fromIdx)

	// Bounds check the end manually to handle exclusive ranges.
	value := r.to
	if !validateIntValue(vm, value, "Range end") {
		return -1
	}

	// Negative indices count from the end.
	if value < 0 {
		value = float64(*length) + value
	}

	// Convert the exclusive range to an inclusive one.
	if !r.isInclusive {
		// An exclusive range with the same start and end points is empty.
		if value == float64(from) {
			*length = 0
			return int(from)
		}

		// Shift the endpoint to make it inclusive, handling both increasing
		// and decreasing ranges.
		if value >= float64(from) {
			value += -1
		} else {
			value += 1
		}
	}

	// Check bounds.
	if value < 0 || value >= float64(*length) {
		vm.fiber.error = newStringVal(vm, "Range end out of bounds.")
		return -1
	}

	to := uint32(value)
	diff := int32(from - to)
	if diff < 0 {
		diff = -diff
	}
	*length = uint32(diff) + 1
	if from < to {
		*step = 1
	} else {
		*step = -1
	}
	return int(from)
}

// cInt emulates a C (int) conversion of a double on x86-64, where values
// that do not fit (and NaN) become INT_MIN.
func cInt(d float64) int {
	if d != d || d >= 2147483648.0 || d <= -2147483649.0 {
		return math.MinInt32
	}
	return int(int32(d))
}

// cModf emulates C's modf(), returning the fractional and integral parts.
// Go's math.Modf returns NaN as the fraction of an infinity; C returns a
// zero with the sign of the argument.
func cModf(x float64) (frac, integer float64) {
	if math.IsInf(x, 0) {
		return math.Copysign(0, x), x
	}
	integer, frac = math.Modf(x)
	return frac, integer
}

// Bool --------------------------------------------------------------------

func primBoolNot(vm *VM, args []Value) bool {
	args[0] = boolVal(!args[0].asBool())
	return true
}

func primBoolToString(vm *VM, args []Value) bool {
	if args[0].asBool() {
		args[0] = newStringVal(vm, "true")
	} else {
		args[0] = newStringVal(vm, "false")
	}
	return true
}

// Class -------------------------------------------------------------------

func primClassName(vm *VM, args []Value) bool {
	args[0] = objVal(args[0].asClass().name)
	return true
}

func primClassSupertype(vm *VM, args []Value) bool {
	classObj := args[0].asClass()

	// Object has no superclass.
	if classObj.superclass == nil {
		args[0] = nullVal
		return true
	}

	args[0] = objVal(classObj.superclass)
	return true
}

func primClassToString(vm *VM, args []Value) bool {
	args[0] = objVal(args[0].asClass().name)
	return true
}

func primClassAttributes(vm *VM, args []Value) bool {
	args[0] = args[0].asClass().attributes
	return true
}

// Fiber -------------------------------------------------------------------

func primFiberNew(vm *VM, args []Value) bool {
	if !validateFn(vm, args[1], "Argument") {
		return false
	}

	closure := args[1].asClosure()
	if closure.fn.arity > 1 {
		return vm.setError("Function cannot take more than one parameter.")
	}

	args[0] = objVal(newFiber(vm, closure))
	return true
}

func primFiberAbort(vm *VM, args []Value) bool {
	vm.fiber.error = args[1]

	// If the error is explicitly null, it's not really an abort.
	return args[1].isNull()
}

// runFiber transfers execution to fiber coming from the current fiber whose
// stack has args.
//
// isCall is true if fiber is being called and not transferred.
//
// hasValue is true if a value in args is being passed to the new fiber.
// Otherwise, `null` is implicitly being passed.
func runFiber(vm *VM, fiber *ObjFiber, args []Value, isCall, hasValue bool, verb string) bool {
	if hasError(fiber) {
		return vm.setError("Cannot " + verb + " an aborted fiber.")
	}

	if isCall {
		// You can't call a called fiber, but you can transfer directly to it,
		// which is why this check is gated on `isCall`. This way, after
		// resuming a suspended fiber, it will run and then return to the
		// fiber that called it and so on.
		if fiber.caller != nil {
			return vm.setError("Fiber has already been called.")
		}

		if fiber.state == fiberRoot {
			return vm.setError("Cannot call root fiber.")
		}

		// Remember who ran it.
		fiber.caller = vm.fiber
	}

	if fiber.numFrames == 0 {
		return vm.setError("Cannot " + verb + " a finished fiber.")
	}

	// When the calling fiber resumes, we'll store the result of the call in
	// its stack. If the call has two arguments (the fiber and the value), we
	// only need one slot for the result, so discard the other slot now.
	if hasValue {
		vm.fiber.stackTop--
	}

	value := nullVal
	if hasValue {
		value = args[1]
	}

	if fiber.numFrames == 1 && fiber.frames[0].ip == 0 {
		// The fiber is being started for the first time. If its function
		// takes a parameter, bind an argument to it.
		if fiber.frames[0].closure.fn.arity == 1 {
			fiber.stack[fiber.stackTop] = value
			fiber.stackTop++
		}
	} else {
		// The fiber is being resumed, make yield() or transfer() return the
		// result.
		fiber.stack[fiber.stackTop-1] = value
	}

	vm.fiber = fiber
	return false
}

func primFiberCall(vm *VM, args []Value) bool {
	return runFiber(vm, args[0].asFiber(), args, true, false, "call")
}

func primFiberCall1(vm *VM, args []Value) bool {
	return runFiber(vm, args[0].asFiber(), args, true, true, "call")
}

func primFiberCurrent(vm *VM, args []Value) bool {
	args[0] = objVal(vm.fiber)
	return true
}

func primFiberError(vm *VM, args []Value) bool {
	args[0] = args[0].asFiber().error
	return true
}

func primFiberIsDone(vm *VM, args []Value) bool {
	f := args[0].asFiber()
	args[0] = boolVal(f.numFrames == 0 || hasError(f))
	return true
}

func primFiberSuspend(vm *VM, args []Value) bool {
	// Switching to a null fiber tells the interpreter to stop and exit.
	vm.fiber = nil
	vm.apiStack = -1
	return false
}

func primFiberTransfer(vm *VM, args []Value) bool {
	return runFiber(vm, args[0].asFiber(), args, false, false, "transfer to")
}

func primFiberTransfer1(vm *VM, args []Value) bool {
	return runFiber(vm, args[0].asFiber(), args, false, true, "transfer to")
}

func primFiberTransferError(vm *VM, args []Value) bool {
	runFiber(vm, args[0].asFiber(), args, false, true, "transfer to")
	vm.fiber.error = args[1]
	return false
}

func primFiberTry(vm *VM, args []Value) bool {
	runFiber(vm, args[0].asFiber(), args, true, false, "try")

	// If we're switching to a valid fiber to try, remember that we're trying
	// it.
	if !hasError(vm.fiber) {
		vm.fiber.state = fiberTry
	}
	return false
}

func primFiberTry1(vm *VM, args []Value) bool {
	runFiber(vm, args[0].asFiber(), args, true, true, "try")

	// If we're switching to a valid fiber to try, remember that we're trying
	// it.
	if !hasError(vm.fiber) {
		vm.fiber.state = fiberTry
	}
	return false
}

func primFiberYield(vm *VM, args []Value) bool {
	current := vm.fiber
	vm.fiber = current.caller

	// Unhook this fiber from the one that called it.
	current.caller = nil
	current.state = fiberOther

	if vm.fiber != nil {
		// Make the caller's run method return null.
		vm.fiber.stack[vm.fiber.stackTop-1] = nullVal
	}

	return false
}

func primFiberYield1(vm *VM, args []Value) bool {
	current := vm.fiber
	vm.fiber = current.caller

	// Unhook this fiber from the one that called it.
	current.caller = nil
	current.state = fiberOther

	if vm.fiber != nil {
		// Make the caller's run method return the argument passed to yield.
		vm.fiber.stack[vm.fiber.stackTop-1] = args[1]

		// When the yielding fiber resumes, we'll store the result of the
		// yield call in its stack. Since Fiber.yield(value) has two arguments
		// (the Fiber class and the value) and we only need one slot for the
		// result, discard the other slot now.
		current.stackTop--
	}

	return false
}

// Fn ----------------------------------------------------------------------

func primFnNew(vm *VM, args []Value) bool {
	if !validateFn(vm, args[1], "Argument") {
		return false
	}

	// The block argument is already a function, so just return it.
	args[0] = args[1]
	return true
}

func primFnArity(vm *VM, args []Value) bool {
	args[0] = numVal(float64(args[0].asClosure().fn.arity))
	return true
}

// makeFnCall returns the Fn.call primitive for numArgs arguments.
func makeFnCall(numArgs int) Primitive {
	return func(vm *VM, args []Value) bool {
		// +1 to include the function itself.
		vm.callFunction(vm.fiber, args[0].asClosure(), numArgs+1)
		return false
	}
}

func primFnToString(vm *VM, args []Value) bool {
	args[0] = newStringVal(vm, "<fn>")
	return true
}

// List --------------------------------------------------------------------

// primListFilled creates a new list of size args[1], with all elements
// initialized to args[2].
func primListFilled(vm *VM, args []Value) bool {
	if !validateInt(vm, args[1], "Size") {
		return false
	}
	if args[1].asNum() < 0 {
		return vm.setError("Size cannot be negative.")
	}

	size := toUint32(args[1].asNum())
	list := newList(vm, int(size))

	for i := range list.elements {
		list.elements[i] = args[2]
	}

	args[0] = objVal(list)
	return true
}

func primListNew(vm *VM, args []Value) bool {
	args[0] = objVal(newList(vm, 0))
	return true
}

func primListAdd(vm *VM, args []Value) bool {
	listAppend(vm, args[0].asList(), args[1])
	args[0] = args[1]
	return true
}

// primListAddCore adds an element to the list and then returns the list
// itself. This is called by the compiler when compiling list literals
// instead of using add() to minimize stack churn.
func primListAddCore(vm *VM, args []Value) bool {
	listAppend(vm, args[0].asList(), args[1])

	// Return the list.
	return true
}

func primListClear(vm *VM, args []Value) bool {
	list := args[0].asList()
	list.elements, list.scalars = nil, nil
	args[0] = nullVal
	return true
}

func primListCount(vm *VM, args []Value) bool {
	args[0] = numVal(float64(args[0].asList().count()))
	return true
}

func primListInsert(vm *VM, args []Value) bool {
	list := args[0].asList()

	// count + 1 here so you can "insert" at the very end.
	index := validateIndex(vm, args[1], uint32(list.count()+1), "Index")
	if index == -1 {
		return false
	}

	listInsert(vm, list, args[2], index)
	args[0] = args[2]
	return true
}

func primListIterate(vm *VM, args []Value) bool {
	list := args[0].asList()

	// If we're starting the iteration, return the first index.
	if args[1].isNull() {
		if list.count() == 0 {
			args[0] = falseVal
			return true
		}
		args[0] = numVal(0)
		return true
	}

	if !validateInt(vm, args[1], "Iterator") {
		return false
	}

	// Stop if we're out of bounds.
	index := args[1].asNum()
	if index < 0 || index >= float64(list.count()-1) {
		args[0] = falseVal
		return true
	}

	// Otherwise, move to the next index.
	args[0] = numVal(index + 1)
	return true
}

func primListIteratorValue(vm *VM, args []Value) bool {
	list := args[0].asList()
	index := validateIndex(vm, args[1], uint32(list.count()), "Iterator")
	if index == -1 {
		return false
	}

	args[0] = list.at(index)
	return true
}

func primListRemoveAt(vm *VM, args []Value) bool {
	list := args[0].asList()
	index := validateIndex(vm, args[1], uint32(list.count()), "Index")
	if index == -1 {
		return false
	}

	args[0] = listRemoveAt(list, index)
	return true
}

func primListRemoveValue(vm *VM, args []Value) bool {
	list := args[0].asList()
	index := listIndexOf(list, args[1])
	if index == -1 {
		args[0] = nullVal
		return true
	}
	args[0] = listRemoveAt(list, index)
	return true
}

func primListIndexOf(vm *VM, args []Value) bool {
	list := args[0].asList()
	args[0] = numVal(float64(listIndexOf(list, args[1])))
	return true
}

func primListSwap(vm *VM, args []Value) bool {
	list := args[0].asList()
	indexA := validateIndex(vm, args[1], uint32(list.count()), "Index 0")
	if indexA == -1 {
		return false
	}
	indexB := validateIndex(vm, args[2], uint32(list.count()), "Index 1")
	if indexB == -1 {
		return false
	}

	if a := list.scalars; a != nil {
		a[indexA], a[indexB] = a[indexB], a[indexA]
	} else {
		list.elements[indexA], list.elements[indexB] = list.elements[indexB], list.elements[indexA]
	}

	args[0] = nullVal
	return true
}

func primListSubscript(vm *VM, args []Value) bool {
	list := args[0].asList()

	if args[1].isNum() {
		index := validateIndex(vm, args[1], uint32(list.count()), "Subscript")
		if index == -1 {
			return false
		}

		args[0] = list.at(index)
		return true
	}

	if !args[1].isRange() {
		return vm.setError("Subscript must be a number or a range.")
	}

	var step int
	count := uint32(list.count())
	start := calculateRange(vm, args[1].asRange(), &count, &step)
	if start == -1 {
		return false
	}

	result := newList(vm, int(count))
	for i := 0; i < int(count); i++ {
		result.elements[i] = list.at(start + i*step)
	}

	args[0] = objVal(result)
	return true
}

func primListSubscriptSetter(vm *VM, args []Value) bool {
	list := args[0].asList()
	index := validateIndex(vm, args[1], uint32(list.count()), "Subscript")
	if index == -1 {
		return false
	}

	list.set(vm, index, args[2])
	args[0] = args[2]
	return true
}

// Map ---------------------------------------------------------------------

func primMapNew(vm *VM, args []Value) bool {
	args[0] = objVal(newMap(vm))
	return true
}

func primMapSubscript(vm *VM, args []Value) bool {
	if !validateKey(vm, args[1]) {
		return false
	}

	value := mapGet(args[0].asMap(), args[1])
	if value.isUndefined() {
		args[0] = nullVal
		return true
	}

	args[0] = value
	return true
}

func primMapSubscriptSetter(vm *VM, args []Value) bool {
	if !validateKey(vm, args[1]) {
		return false
	}

	mapSet(vm, args[0].asMap(), args[1], args[2])
	args[0] = args[2]
	return true
}

// primMapAddCore adds an entry to the map and then returns the map itself.
// This is called by the compiler when compiling map literals instead of
// using [_]=(_) to minimize stack churn.
func primMapAddCore(vm *VM, args []Value) bool {
	if !validateKey(vm, args[1]) {
		return false
	}

	mapSet(vm, args[0].asMap(), args[1], args[2])

	// Return the map itself.
	return true
}

func primMapClear(vm *VM, args []Value) bool {
	mapClear(args[0].asMap())
	args[0] = nullVal
	return true
}

func primMapContainsKey(vm *VM, args []Value) bool {
	if !validateKey(vm, args[1]) {
		return false
	}

	args[0] = boolVal(!mapGet(args[0].asMap(), args[1]).isUndefined())
	return true
}

func primMapCount(vm *VM, args []Value) bool {
	args[0] = numVal(float64(args[0].asMap().count))
	return true
}

func primMapIterate(vm *VM, args []Value) bool {
	m := args[0].asMap()

	if m.count == 0 {
		args[0] = falseVal
		return true
	}

	// If we're starting the iteration, start at the first used entry.
	index := uint32(0)

	// Otherwise, start one past the last entry we stopped at.
	if !args[1].isNull() {
		if !validateInt(vm, args[1], "Iterator") {
			return false
		}

		if args[1].asNum() < 0 {
			args[0] = falseVal
			return true
		}
		index = toUint32(args[1].asNum())

		if index >= m.capacity {
			args[0] = falseVal
			return true
		}

		// Advance the iterator.
		index++
	}

	// Find a used entry, if any.
	for ; index < m.capacity; index++ {
		if !m.entryAt(index).key.isUndefined() {
			args[0] = numVal(float64(index))
			return true
		}
	}

	// If we get here, walked all of the entries.
	args[0] = falseVal
	return true
}

func primMapRemove(vm *VM, args []Value) bool {
	if !validateKey(vm, args[1]) {
		return false
	}

	args[0] = mapRemoveKey(vm, args[0].asMap(), args[1])
	return true
}

func primMapKeyIteratorValue(vm *VM, args []Value) bool {
	m := args[0].asMap()
	index := validateIndex(vm, args[1], m.capacity, "Iterator")
	if index == -1 {
		return false
	}

	entry := m.entryAt(uint32(index))
	if entry.key.isUndefined() {
		return vm.setError("Invalid map iterator.")
	}

	args[0] = entry.key
	return true
}

func primMapValueIteratorValue(vm *VM, args []Value) bool {
	m := args[0].asMap()
	index := validateIndex(vm, args[1], m.capacity, "Iterator")
	if index == -1 {
		return false
	}

	entry := m.entryAt(uint32(index))
	if entry.key.isUndefined() {
		return vm.setError("Invalid map iterator.")
	}

	args[0] = entry.value
	return true
}

// Null --------------------------------------------------------------------

func primNullNot(vm *VM, args []Value) bool {
	args[0] = trueVal
	return true
}

func primNullToString(vm *VM, args []Value) bool {
	args[0] = newStringVal(vm, "null")
	return true
}

// Num ---------------------------------------------------------------------

func primNumFromString(vm *VM, args []Value) bool {
	if !validateString(vm, args[1], "Argument") {
		return false
	}

	s := args[1].asGoString()

	// Corner case: Can't parse an empty string.
	if len(s) == 0 {
		args[0] = nullVal
		return true
	}

	number, end, erange := strtod(s)

	// Skip past any trailing whitespace.
	for end < len(s) && s[end] != 0 && isSpace(s[end]) {
		end++
	}

	if erange {
		return vm.setError("Number literal is too large.")
	}

	// We must have consumed the entire string. Otherwise, it contains
	// non-number characters and we can't parse it.
	if end < len(s) {
		args[0] = nullVal
		return true
	}

	args[0] = numVal(number)
	return true
}

func numConstant(value float64) Primitive {
	return func(vm *VM, args []Value) bool {
		args[0] = numVal(value)
		return true
	}
}

// numInfix defines a primitive on Num that calls infix op and returns a
// number.
func numInfix(op func(a, b float64) float64) Primitive {
	return func(vm *VM, args []Value) bool {
		if !validateNum(vm, args[1], "Right operand") {
			return false
		}
		args[0] = numVal(op(args[0].asNum(), args[1].asNum()))
		return true
	}
}

// numCompare defines a primitive on Num that calls infix op and returns a
// bool.
func numCompare(op func(a, b float64) bool) Primitive {
	return func(vm *VM, args []Value) bool {
		if !validateNum(vm, args[1], "Right operand") {
			return false
		}
		args[0] = boolVal(op(args[0].asNum(), args[1].asNum()))
		return true
	}
}

// numBitwise defines a primitive on Num that calls infix bitwise op.
func numBitwise(op func(a, b uint32) uint32) Primitive {
	return func(vm *VM, args []Value) bool {
		if !validateNum(vm, args[1], "Right operand") {
			return false
		}
		left := toUint32(args[0].asNum())
		right := toUint32(args[1].asNum())
		args[0] = numVal(float64(op(left, right)))
		return true
	}
}

// numFn defines a primitive method on Num that returns the result of fn.
func numFn(fn func(float64) float64) Primitive {
	return func(vm *VM, args []Value) bool {
		args[0] = numVal(fn(args[0].asNum()))
		return true
	}
}

func primNumMod(vm *VM, args []Value) bool {
	if !validateNum(vm, args[1], "Right operand") {
		return false
	}
	args[0] = numVal(math.Mod(args[0].asNum(), args[1].asNum()))
	return true
}

func primNumEqEq(vm *VM, args []Value) bool {
	if !args[1].isNum() {
		args[0] = falseVal
		return true
	}
	args[0] = boolVal(args[0].asNum() == args[1].asNum())
	return true
}

func primNumBangEq(vm *VM, args []Value) bool {
	if !args[1].isNum() {
		args[0] = trueVal
		return true
	}
	args[0] = boolVal(args[0].asNum() != args[1].asNum())
	return true
}

func primNumBitwiseNot(vm *VM, args []Value) bool {
	// Bitwise operators always work on 32-bit unsigned ints.
	args[0] = numVal(float64(^toUint32(args[0].asNum())))
	return true
}

func primNumDotDot(vm *VM, args []Value) bool {
	if !validateNum(vm, args[1], "Right hand side of range") {
		return false
	}

	from := args[0].asNum()
	to := args[1].asNum()
	args[0] = newRange(vm, from, to, true)
	return true
}

func primNumDotDotDot(vm *VM, args []Value) bool {
	if !validateNum(vm, args[1], "Right hand side of range") {
		return false
	}

	from := args[0].asNum()
	to := args[1].asNum()
	args[0] = newRange(vm, from, to, false)
	return true
}

func primNumAtan2(vm *VM, args []Value) bool {
	if !validateNum(vm, args[1], "x value") {
		return false
	}

	args[0] = numVal(libmAtan2(args[0].asNum(), args[1].asNum()))
	return true
}

func primNumMin(vm *VM, args []Value) bool {
	if !validateNum(vm, args[1], "Other value") {
		return false
	}

	value := args[0].asNum()
	other := args[1].asNum()
	if value <= other {
		args[0] = numVal(value)
	} else {
		args[0] = numVal(other)
	}
	return true
}

func primNumMax(vm *VM, args []Value) bool {
	if !validateNum(vm, args[1], "Other value") {
		return false
	}

	value := args[0].asNum()
	other := args[1].asNum()
	if value > other {
		args[0] = numVal(value)
	} else {
		args[0] = numVal(other)
	}
	return true
}

func primNumClamp(vm *VM, args []Value) bool {
	if !validateNum(vm, args[1], "Min value") {
		return false
	}
	if !validateNum(vm, args[2], "Max value") {
		return false
	}

	value := args[0].asNum()
	min := args[1].asNum()
	max := args[2].asNum()
	result := value
	if value < min {
		result = min
	} else if value > max {
		result = max
	}
	args[0] = numVal(result)
	return true
}

func primNumPow(vm *VM, args []Value) bool {
	if !validateNum(vm, args[1], "Power value") {
		return false
	}

	args[0] = numVal(libmPow(args[0].asNum(), args[1].asNum()))
	return true
}

func primNumFraction(vm *VM, args []Value) bool {
	frac, _ := cModf(args[0].asNum())
	args[0] = numVal(frac)
	return true
}

func primNumIsInfinity(vm *VM, args []Value) bool {
	args[0] = boolVal(math.IsInf(args[0].asNum(), 0))
	return true
}

func primNumIsInteger(vm *VM, args []Value) bool {
	value := args[0].asNum()
	if math.IsNaN(value) || math.IsInf(value, 0) {
		args[0] = falseVal
		return true
	}
	args[0] = boolVal(math.Trunc(value) == value)
	return true
}

func primNumIsNan(vm *VM, args []Value) bool {
	args[0] = boolVal(math.IsNaN(args[0].asNum()))
	return true
}

func primNumSign(vm *VM, args []Value) bool {
	value := args[0].asNum()
	if value > 0 {
		args[0] = numVal(1)
	} else if value < 0 {
		args[0] = numVal(-1)
	} else {
		args[0] = numVal(0)
	}
	return true
}

func primNumToString(vm *VM, args []Value) bool {
	args[0] = numToString(vm, args[0].asNum())
	return true
}

func primNumTruncate(vm *VM, args []Value) bool {
	_, integer := cModf(args[0].asNum())
	args[0] = numVal(integer)
	return true
}

// Object ------------------------------------------------------------------

func primObjectSame(vm *VM, args []Value) bool {
	args[0] = boolVal(valuesEqual(args[1], args[2]))
	return true
}

func primObjectNot(vm *VM, args []Value) bool {
	args[0] = falseVal
	return true
}

func primObjectEqEq(vm *VM, args []Value) bool {
	args[0] = boolVal(valuesEqual(args[0], args[1]))
	return true
}

func primObjectBangEq(vm *VM, args []Value) bool {
	args[0] = boolVal(!valuesEqual(args[0], args[1]))
	return true
}

func primObjectIs(vm *VM, args []Value) bool {
	if !args[1].isClass() {
		return vm.setError("Right operand must be a class.")
	}

	classObj := getClass(vm, args[0])
	baseClassObj := args[1].asClass()

	// Walk the superclass chain looking for the class.
	for {
		if baseClassObj == classObj {
			args[0] = trueVal
			return true
		}

		classObj = classObj.superclass
		if classObj == nil {
			break
		}
	}

	args[0] = falseVal
	return true
}

func primObjectToString(vm *VM, args []Value) bool {
	name := args[0].header().classObj.name
	args[0] = newStringVal(vm, "instance of "+name.value)
	return true
}

func primObjectType(vm *VM, args []Value) bool {
	args[0] = objVal(getClass(vm, args[0]))
	return true
}

// Range -------------------------------------------------------------------

func primRangeFrom(vm *VM, args []Value) bool {
	args[0] = numVal(args[0].asRange().from)
	return true
}

func primRangeTo(vm *VM, args []Value) bool {
	args[0] = numVal(args[0].asRange().to)
	return true
}

// cFmin and cFmax emulate C's fmin/fmax, which return the non-NaN argument
// if exactly one argument is NaN.
func cFmin(x, y float64) float64 {
	if math.IsNaN(x) {
		return y
	}
	if math.IsNaN(y) {
		return x
	}
	return math.Min(x, y)
}

func cFmax(x, y float64) float64 {
	if math.IsNaN(x) {
		return y
	}
	if math.IsNaN(y) {
		return x
	}
	return math.Max(x, y)
}

func primRangeMin(vm *VM, args []Value) bool {
	r := args[0].asRange()
	args[0] = numVal(cFmin(r.from, r.to))
	return true
}

func primRangeMax(vm *VM, args []Value) bool {
	r := args[0].asRange()
	args[0] = numVal(cFmax(r.from, r.to))
	return true
}

func primRangeIsInclusive(vm *VM, args []Value) bool {
	args[0] = boolVal(args[0].asRange().isInclusive)
	return true
}

func primRangeIterate(vm *VM, args []Value) bool {
	r := args[0].asRange()

	// Special case: empty range.
	if r.from == r.to && !r.isInclusive {
		args[0] = falseVal
		return true
	}

	// Start the iteration.
	if args[1].isNull() {
		args[0] = numVal(r.from)
		return true
	}

	if !validateNum(vm, args[1], "Iterator") {
		return false
	}

	iterator := args[1].asNum()

	// Iterate towards [to] from [from].
	if r.from < r.to {
		iterator++
		if iterator > r.to {
			args[0] = falseVal
			return true
		}
	} else {
		iterator--
		if iterator < r.to {
			args[0] = falseVal
			return true
		}
	}

	if !r.isInclusive && iterator == r.to {
		args[0] = falseVal
		return true
	}

	args[0] = numVal(iterator)
	return true
}

func primRangeIteratorValue(vm *VM, args []Value) bool {
	// Assume the iterator is a number so that is the value of the range.
	args[0] = args[1]
	return true
}

func primRangeToString(vm *VM, args []Value) bool {
	r := args[0].asRange()

	from := formatNum(r.from)
	to := formatNum(r.to)
	op := "..."
	if r.isInclusive {
		op = ".."
	}

	args[0] = newStringVal(vm, from+op+to)
	return true
}

// String ------------------------------------------------------------------

func primStringFromCodePoint(vm *VM, args []Value) bool {
	if !validateInt(vm, args[1], "Code point") {
		return false
	}

	codePoint := cInt(args[1].asNum())
	if codePoint < 0 {
		return vm.setError("Code point cannot be negative.")
	} else if codePoint > 0x10ffff {
		return vm.setError("Code point cannot be greater than 0x10ffff.")
	}

	args[0] = stringFromCodePoint(vm, codePoint)
	return true
}

func primStringFromByte(vm *VM, args []Value) bool {
	if !validateInt(vm, args[1], "Byte") {
		return false
	}
	b := cInt(args[1].asNum())
	if b < 0 {
		return vm.setError("Byte cannot be negative.")
	} else if b > 0xff {
		return vm.setError("Byte cannot be greater than 0xff.")
	}
	args[0] = stringFromByte(vm, byte(b))
	return true
}

func primStringByteAt(vm *VM, args []Value) bool {
	s := args[0].asGoString()

	index := validateIndex(vm, args[1], uint32(len(s)), "Index")
	if index == -1 {
		return false
	}

	args[0] = numVal(float64(s[index]))
	return true
}

func primStringByteCount(vm *VM, args []Value) bool {
	args[0] = numVal(float64(len(args[0].asGoString())))
	return true
}

func primStringCodePointAt(vm *VM, args []Value) bool {
	s := args[0].asGoString()

	index := validateIndex(vm, args[1], uint32(len(s)), "Index")
	if index == -1 {
		return false
	}

	// If we are in the middle of a UTF-8 sequence, indicate that.
	if s[index]&0xc0 == 0x80 {
		args[0] = numVal(-1)
		return true
	}

	// Decode the UTF-8 sequence.
	args[0] = numVal(float64(utf8Decode(s[index:])))
	return true
}

func primStringContains(vm *VM, args []Value) bool {
	if !validateString(vm, args[1], "Argument") {
		return false
	}

	s := args[0].asGoString()
	search := args[1].asGoString()

	args[0] = boolVal(stringFind(s, search, 0) != -1)
	return true
}

func primStringEndsWith(vm *VM, args []Value) bool {
	if !validateString(vm, args[1], "Argument") {
		return false
	}

	s := args[0].asGoString()
	search := args[1].asGoString()

	// Edge case: If the search string is longer then return false right
	// away.
	if len(search) > len(s) {
		args[0] = falseVal
		return true
	}

	args[0] = boolVal(s[len(s)-len(search):] == search)
	return true
}

func primStringIndexOf1(vm *VM, args []Value) bool {
	if !validateString(vm, args[1], "Argument") {
		return false
	}

	s := args[0].asGoString()
	search := args[1].asGoString()

	args[0] = numVal(float64(stringFind(s, search, 0)))
	return true
}

func primStringIndexOf2(vm *VM, args []Value) bool {
	if !validateString(vm, args[1], "Argument") {
		return false
	}

	s := args[0].asGoString()
	search := args[1].asGoString()
	start := validateIndex(vm, args[2], uint32(len(s)), "Start")
	if start == -1 {
		return false
	}

	args[0] = numVal(float64(stringFind(s, search, start)))
	return true
}

func primStringIterate(vm *VM, args []Value) bool {
	s := args[0].asGoString()

	// If we're starting the iteration, return the first index.
	if args[1].isNull() {
		if len(s) == 0 {
			args[0] = falseVal
			return true
		}
		args[0] = numVal(0)
		return true
	}

	if !validateInt(vm, args[1], "Iterator") {
		return false
	}

	if args[1].asNum() < 0 {
		args[0] = falseVal
		return true
	}
	index := toUint32(args[1].asNum())

	// Advance to the beginning of the next UTF-8 sequence.
	for {
		index++
		if index >= uint32(len(s)) {
			args[0] = falseVal
			return true
		}
		if s[index]&0xc0 != 0x80 {
			break
		}
	}

	args[0] = numVal(float64(index))
	return true
}

func primStringIterateByte(vm *VM, args []Value) bool {
	s := args[0].asGoString()

	// If we're starting the iteration, return the first index.
	if args[1].isNull() {
		if len(s) == 0 {
			args[0] = falseVal
			return true
		}
		args[0] = numVal(0)
		return true
	}

	if !validateInt(vm, args[1], "Iterator") {
		return false
	}

	if args[1].asNum() < 0 {
		args[0] = falseVal
		return true
	}
	index := toUint32(args[1].asNum())

	// Advance to the next byte.
	index++
	if index >= uint32(len(s)) {
		args[0] = falseVal
		return true
	}

	args[0] = numVal(float64(index))
	return true
}

func primStringIteratorValue(vm *VM, args []Value) bool {
	str := args[0].asString()
	index := validateIndex(vm, args[1], uint32(len(str.value)), "Iterator")
	if index == -1 {
		return false
	}

	args[0] = stringCodePointAt(vm, str, index)
	return true
}

func primStringStartsWith(vm *VM, args []Value) bool {
	if !validateString(vm, args[1], "Argument") {
		return false
	}

	s := args[0].asGoString()
	search := args[1].asGoString()

	// Edge case: If the search string is longer then return false right
	// away.
	if len(search) > len(s) {
		args[0] = falseVal
		return true
	}

	args[0] = boolVal(s[:len(search)] == search)
	return true
}

func primStringPlus(vm *VM, args []Value) bool {
	if !validateString(vm, args[1], "Right operand") {
		return false
	}
	args[0] = newStringVal(vm, args[0].asGoString()+args[1].asGoString())
	return true
}

func primStringSubscript(vm *VM, args []Value) bool {
	str := args[0].asString()

	if args[1].isNum() {
		index := validateIndex(vm, args[1], uint32(len(str.value)), "Subscript")
		if index == -1 {
			return false
		}

		args[0] = stringCodePointAt(vm, str, index)
		return true
	}

	if !args[1].isRange() {
		return vm.setError("Subscript must be a number or a range.")
	}

	var step int
	count := uint32(len(str.value))
	start := calculateRange(vm, args[1].asRange(), &count, &step)
	if start == -1 {
		return false
	}

	args[0] = newStringFromRange(vm, str, start, int(count), step)
	return true
}

func primStringToString(vm *VM, args []Value) bool {
	return true
}

// System ------------------------------------------------------------------

func primSystemClock(vm *VM, args []Value) bool {
	// The C implementation reports processor time via clock(). Where the
	// platform has no equivalent, report the time elapsed since the VM was
	// created instead.
	if t, ok := processClock(); ok {
		args[0] = numVal(t)
	} else {
		args[0] = numVal(time.Since(vm.startTime).Seconds())
	}
	return true
}

func primSystemGC(vm *VM, args []Value) bool {
	vm.collectGarbage()
	args[0] = nullVal
	return true
}

func primSystemWriteString(vm *VM, args []Value) bool {
	if vm.config.WriteFn != nil {
		vm.config.WriteFn(vm, args[1].asGoString())
	}

	args[0] = args[1]
	return true
}

// Bootstrapping -------------------------------------------------------------

// primitive binds a primitive method named name on cls.
func (vm *VM) primitive(cls *ObjClass, name string, fn Primitive) {
	symbol := vm.methodNames.ensure(vm, name)
	bindMethod(vm, cls, symbol, Method{typ: methodPrimitive, primitive: fn})
}

// functionCall binds a function-call primitive named name on cls.
func (vm *VM) functionCall(cls *ObjClass, name string, fn Primitive) {
	symbol := vm.methodNames.ensure(vm, name)
	bindMethod(vm, cls, symbol, Method{typ: methodFunctionCall, primitive: fn})
}

// defineClass creates either the Object or Class class in the core module
// with name.
func defineClass(vm *VM, module *ObjModule, name string) *ObjClass {
	nameString := newString(vm, name)

	classObj := newSingleClass(vm, 0, nameString)

	defineVariable(vm, module, name, objVal(classObj), nil)

	return classObj
}

func initializeCore(vm *VM) {
	coreModule := newModule(vm, nil)

	// The core module's key is null in the module map.
	mapSet(vm, vm.modules, nullVal, objVal(coreModule))

	// Define the root Object class. This has to be done a little specially
	// because it has no superclass.
	vm.objectClass = defineClass(vm, coreModule, "Object")
	vm.primitive(vm.objectClass, "!", primObjectNot)
	vm.primitive(vm.objectClass, "==(_)", primObjectEqEq)
	vm.primitive(vm.objectClass, "!=(_)", primObjectBangEq)
	vm.primitive(vm.objectClass, "is(_)", primObjectIs)
	vm.primitive(vm.objectClass, "toString", primObjectToString)
	vm.primitive(vm.objectClass, "type", primObjectType)

	// Now we can define Class, which is a subclass of Object.
	vm.classClass = defineClass(vm, coreModule, "Class")
	bindSuperclass(vm, vm.classClass, vm.objectClass)
	vm.primitive(vm.classClass, "name", primClassName)
	vm.primitive(vm.classClass, "supertype", primClassSupertype)
	vm.primitive(vm.classClass, "toString", primClassToString)
	vm.primitive(vm.classClass, "attributes", primClassAttributes)

	// Finally, we can define Object's metaclass which is a subclass of Class.
	objectMetaclass := defineClass(vm, coreModule, "Object metaclass")

	// Wire up the metaclass relationships now that all three classes are
	// built.
	vm.objectClass.classObj = objectMetaclass
	objectMetaclass.classObj = vm.classClass
	vm.classClass.classObj = vm.classClass

	// Do this after wiring up the metaclasses so objectMetaclass doesn't get
	// collected.
	bindSuperclass(vm, objectMetaclass, vm.classClass)

	vm.primitive(objectMetaclass, "same(_,_)", primObjectSame)

	// The rest of the classes can now be defined normally.
	vm.interpret(nil, coreModuleSource)

	vm.boolClass = findVariable(coreModule, "Bool").asClass()
	vm.primitive(vm.boolClass, "toString", primBoolToString)
	vm.primitive(vm.boolClass, "!", primBoolNot)

	vm.fiberClass = findVariable(coreModule, "Fiber").asClass()
	fiberMeta := vm.fiberClass.classObj
	vm.primitive(fiberMeta, "new(_)", primFiberNew)
	vm.primitive(fiberMeta, "abort(_)", primFiberAbort)
	vm.primitive(fiberMeta, "current", primFiberCurrent)
	vm.primitive(fiberMeta, "suspend()", primFiberSuspend)
	vm.primitive(fiberMeta, "yield()", primFiberYield)
	vm.primitive(fiberMeta, "yield(_)", primFiberYield1)
	vm.primitive(vm.fiberClass, "call()", primFiberCall)
	vm.primitive(vm.fiberClass, "call(_)", primFiberCall1)
	vm.primitive(vm.fiberClass, "error", primFiberError)
	vm.primitive(vm.fiberClass, "isDone", primFiberIsDone)
	vm.primitive(vm.fiberClass, "transfer()", primFiberTransfer)
	vm.primitive(vm.fiberClass, "transfer(_)", primFiberTransfer1)
	vm.primitive(vm.fiberClass, "transferError(_)", primFiberTransferError)
	vm.primitive(vm.fiberClass, "try()", primFiberTry)
	vm.primitive(vm.fiberClass, "try(_)", primFiberTry1)

	vm.fnClass = findVariable(coreModule, "Fn").asClass()
	vm.primitive(vm.fnClass.classObj, "new(_)", primFnNew)

	vm.primitive(vm.fnClass, "arity", primFnArity)

	callName := "call("
	for i := 0; i <= maxParameters; i++ {
		name := callName + ")"
		vm.functionCall(vm.fnClass, name, makeFnCall(i))
		if i == 0 {
			callName += "_"
		} else {
			callName += ",_"
		}
	}

	vm.primitive(vm.fnClass, "toString", primFnToString)

	vm.nullClass = findVariable(coreModule, "Null").asClass()
	vm.primitive(vm.nullClass, "!", primNullNot)
	vm.primitive(vm.nullClass, "toString", primNullToString)

	vm.numClass = findVariable(coreModule, "Num").asClass()
	numMeta := vm.numClass.classObj
	vm.primitive(numMeta, "fromString(_)", primNumFromString)
	vm.primitive(numMeta, "infinity", numConstant(math.Inf(1)))
	vm.primitive(numMeta, "nan", numConstant(doubleNaN))
	vm.primitive(numMeta, "pi", numConstant(3.14159265358979323846264338327950288))
	vm.primitive(numMeta, "tau", numConstant(6.28318530717958647692528676655900577))
	vm.primitive(numMeta, "largest", numConstant(math.MaxFloat64))
	vm.primitive(numMeta, "smallest", numConstant(2.2250738585072014e-308))
	vm.primitive(numMeta, "maxSafeInteger", numConstant(9007199254740991.0))
	vm.primitive(numMeta, "minSafeInteger", numConstant(-9007199254740991.0))
	vm.primitive(vm.numClass, "-(_)", numInfix(func(a, b float64) float64 { return a - b }))
	vm.primitive(vm.numClass, "+(_)", numInfix(func(a, b float64) float64 { return a + b }))
	vm.primitive(vm.numClass, "*(_)", numInfix(func(a, b float64) float64 { return a * b }))
	vm.primitive(vm.numClass, "/(_)", numInfix(func(a, b float64) float64 { return a / b }))
	vm.primitive(vm.numClass, "<(_)", numCompare(func(a, b float64) bool { return a < b }))
	vm.primitive(vm.numClass, ">(_)", numCompare(func(a, b float64) bool { return a > b }))
	vm.primitive(vm.numClass, "<=(_)", numCompare(func(a, b float64) bool { return a <= b }))
	vm.primitive(vm.numClass, ">=(_)", numCompare(func(a, b float64) bool { return a >= b }))
	vm.primitive(vm.numClass, "&(_)", numBitwise(func(a, b uint32) uint32 { return a & b }))
	vm.primitive(vm.numClass, "|(_)", numBitwise(func(a, b uint32) uint32 { return a | b }))
	vm.primitive(vm.numClass, "^(_)", numBitwise(func(a, b uint32) uint32 { return a ^ b }))
	// Shifting a 32-bit value by 32 or more is undefined in C; x86 masks the
	// count to its low five bits, which is replicated here.
	vm.primitive(vm.numClass, "<<(_)", numBitwise(func(a, b uint32) uint32 { return a << (b & 31) }))
	vm.primitive(vm.numClass, ">>(_)", numBitwise(func(a, b uint32) uint32 { return a >> (b & 31) }))
	vm.primitive(vm.numClass, "abs", numFn(math.Abs))
	vm.primitive(vm.numClass, "acos", numFn(libmAcos))
	vm.primitive(vm.numClass, "asin", numFn(libmAsin))
	vm.primitive(vm.numClass, "atan", numFn(libmAtan))
	vm.primitive(vm.numClass, "cbrt", numFn(math.Cbrt))
	vm.primitive(vm.numClass, "ceil", numFn(math.Ceil))
	vm.primitive(vm.numClass, "cos", numFn(libmCos))
	vm.primitive(vm.numClass, "floor", numFn(math.Floor))
	vm.primitive(vm.numClass, "-", numFn(func(x float64) float64 { return -x }))
	vm.primitive(vm.numClass, "round", numFn(math.Round))
	vm.primitive(vm.numClass, "min(_)", primNumMin)
	vm.primitive(vm.numClass, "max(_)", primNumMax)
	vm.primitive(vm.numClass, "clamp(_,_)", primNumClamp)
	vm.primitive(vm.numClass, "sin", numFn(libmSin))
	vm.primitive(vm.numClass, "sqrt", numFn(math.Sqrt))
	vm.primitive(vm.numClass, "tan", numFn(libmTan))
	vm.primitive(vm.numClass, "log", numFn(libmLog))
	vm.primitive(vm.numClass, "log2", numFn(libmLog2))
	vm.primitive(vm.numClass, "exp", numFn(libmExp))
	vm.primitive(vm.numClass, "%(_)", primNumMod)
	vm.primitive(vm.numClass, "~", primNumBitwiseNot)
	vm.primitive(vm.numClass, "..(_)", primNumDotDot)
	vm.primitive(vm.numClass, "...(_)", primNumDotDotDot)
	vm.primitive(vm.numClass, "atan(_)", primNumAtan2)
	vm.primitive(vm.numClass, "pow(_)", primNumPow)
	vm.primitive(vm.numClass, "fraction", primNumFraction)
	vm.primitive(vm.numClass, "isInfinity", primNumIsInfinity)
	vm.primitive(vm.numClass, "isInteger", primNumIsInteger)
	vm.primitive(vm.numClass, "isNan", primNumIsNan)
	vm.primitive(vm.numClass, "sign", primNumSign)
	vm.primitive(vm.numClass, "toString", primNumToString)
	vm.primitive(vm.numClass, "truncate", primNumTruncate)

	// These are defined just so that 0 and -0 are equal, which is specified
	// by IEEE 754 even though they have different bit representations.
	vm.primitive(vm.numClass, "==(_)", primNumEqEq)
	vm.primitive(vm.numClass, "!=(_)", primNumBangEq)

	vm.stringClass = findVariable(coreModule, "String").asClass()
	stringMeta := vm.stringClass.classObj
	vm.primitive(stringMeta, "fromCodePoint(_)", primStringFromCodePoint)
	vm.primitive(stringMeta, "fromByte(_)", primStringFromByte)
	vm.primitive(vm.stringClass, "+(_)", primStringPlus)
	vm.primitive(vm.stringClass, "[_]", primStringSubscript)
	vm.primitive(vm.stringClass, "byteAt_(_)", primStringByteAt)
	vm.primitive(vm.stringClass, "byteCount_", primStringByteCount)
	vm.primitive(vm.stringClass, "codePointAt_(_)", primStringCodePointAt)
	vm.primitive(vm.stringClass, "contains(_)", primStringContains)
	vm.primitive(vm.stringClass, "endsWith(_)", primStringEndsWith)
	vm.primitive(vm.stringClass, "indexOf(_)", primStringIndexOf1)
	vm.primitive(vm.stringClass, "indexOf(_,_)", primStringIndexOf2)
	vm.primitive(vm.stringClass, "iterate(_)", primStringIterate)
	vm.primitive(vm.stringClass, "iterateByte_(_)", primStringIterateByte)
	vm.primitive(vm.stringClass, "iteratorValue(_)", primStringIteratorValue)
	vm.primitive(vm.stringClass, "startsWith(_)", primStringStartsWith)
	vm.primitive(vm.stringClass, "toString", primStringToString)

	vm.listClass = findVariable(coreModule, "List").asClass()
	listMeta := vm.listClass.classObj
	vm.primitive(listMeta, "filled(_,_)", primListFilled)
	vm.primitive(listMeta, "new()", primListNew)
	vm.primitive(vm.listClass, "[_]", primListSubscript)
	vm.primitive(vm.listClass, "[_]=(_)", primListSubscriptSetter)
	vm.primitive(vm.listClass, "add(_)", primListAdd)
	vm.primitive(vm.listClass, "addCore_(_)", primListAddCore)
	vm.primitive(vm.listClass, "clear()", primListClear)
	vm.primitive(vm.listClass, "count", primListCount)
	vm.primitive(vm.listClass, "insert(_,_)", primListInsert)
	vm.primitive(vm.listClass, "iterate(_)", primListIterate)
	vm.primitive(vm.listClass, "iteratorValue(_)", primListIteratorValue)
	vm.primitive(vm.listClass, "removeAt(_)", primListRemoveAt)
	vm.primitive(vm.listClass, "remove(_)", primListRemoveValue)
	vm.primitive(vm.listClass, "indexOf(_)", primListIndexOf)
	vm.primitive(vm.listClass, "swap(_,_)", primListSwap)

	vm.mapClass = findVariable(coreModule, "Map").asClass()
	vm.primitive(vm.mapClass.classObj, "new()", primMapNew)
	vm.primitive(vm.mapClass, "[_]", primMapSubscript)
	vm.primitive(vm.mapClass, "[_]=(_)", primMapSubscriptSetter)
	vm.primitive(vm.mapClass, "addCore_(_,_)", primMapAddCore)
	vm.primitive(vm.mapClass, "clear()", primMapClear)
	vm.primitive(vm.mapClass, "containsKey(_)", primMapContainsKey)
	vm.primitive(vm.mapClass, "count", primMapCount)
	vm.primitive(vm.mapClass, "remove(_)", primMapRemove)
	vm.primitive(vm.mapClass, "iterate(_)", primMapIterate)
	vm.primitive(vm.mapClass, "keyIteratorValue_(_)", primMapKeyIteratorValue)
	vm.primitive(vm.mapClass, "valueIteratorValue_(_)", primMapValueIteratorValue)

	vm.rangeClass = findVariable(coreModule, "Range").asClass()
	vm.primitive(vm.rangeClass, "from", primRangeFrom)
	vm.primitive(vm.rangeClass, "to", primRangeTo)
	vm.primitive(vm.rangeClass, "min", primRangeMin)
	vm.primitive(vm.rangeClass, "max", primRangeMax)
	vm.primitive(vm.rangeClass, "isInclusive", primRangeIsInclusive)
	vm.primitive(vm.rangeClass, "iterate(_)", primRangeIterate)
	vm.primitive(vm.rangeClass, "iteratorValue(_)", primRangeIteratorValue)
	vm.primitive(vm.rangeClass, "toString", primRangeToString)

	systemClass := findVariable(coreModule, "System").asClass()
	vm.primitive(systemClass.classObj, "clock", primSystemClock)
	vm.primitive(systemClass.classObj, "gc()", primSystemGC)
	vm.primitive(systemClass.classObj, "writeString_(_)", primSystemWriteString)

	// While bootstrapping the core types and running the core module, a
	// number of string objects have been created, many of which were
	// instantiated before stringClass was stored in the VM. Some of them
	// *must* be created first -- the ObjClass for string itself has a
	// reference to the ObjString for its name.
	//
	// These all currently have a nil classObj pointer, so go back and assign
	// them now that the string class is known.
	for _, s := range vm.bootStrings {
		s.classObj = vm.stringClass
	}
	vm.bootStrings = nil

	vm.initNumOps()
}

// Operators on two numbers that the interpreter computes inline instead of
// calling Num's primitives (see runInterpreter).
const (
	numOpNone = iota
	numOpAdd
	numOpSub
	numOpMul
	numOpDiv
	numOpLt
	numOpGt
	numOpLe
	numOpGe
	numOpEq
	numOpNe

	// Not operators on numbers: methods of the built-in sequence types
	// that the interpreter calls directly.
	numOpIterate
	numOpIteratorValue
	numOpSubscript
	numOpListAdd
)

func (vm *VM) initNumOps() {
	vm.notSymbol = vm.methodNames.find("!")
	ops := map[string]uint8{
		"+(_)": numOpAdd, "-(_)": numOpSub, "*(_)": numOpMul, "/(_)": numOpDiv,
		"<(_)": numOpLt, ">(_)": numOpGt, "<=(_)": numOpLe, ">=(_)": numOpGe,
		"==(_)": numOpEq, "!=(_)": numOpNe,
		"iterate(_)": numOpIterate, "iteratorValue(_)": numOpIteratorValue,
		"[_]": numOpSubscript, "add(_)": numOpListAdd,
	}
	for name, op := range ops {
		symbol := vm.methodNames.find(name)
		if symbol < 0 {
			panic("wren: no method " + name)
		}
		if op < numOpIterate && vm.numClass.methods[symbol].typ != methodPrimitive {
			panic("wren: Num has no primitive " + name)
		}
		if symbol >= len(vm.numOps) {
			vm.numOps = append(vm.numOps, make([]uint8, symbol+1-len(vm.numOps))...)
		}
		vm.numOps[symbol] = op
	}
}
