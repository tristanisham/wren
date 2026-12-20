package main

// Port of test/api/*.c: the foreign bindings and host-driven tests used by
// the API tests in test/api and test/benchmark.

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	wren "github.com/tristanisham/wren/internal/vm"
)

var testName string

// api_tests.c ---------------------------------------------------------------

func apiTestBindForeignMethod(vm *wren.VM, module, className string, isStatic bool, signature string) wren.ForeignMethodFn {
	if !strings.HasPrefix(module, "./test/") {
		return nil
	}

	// For convenience, concatenate all of the method qualifiers into a
	// single signature string.
	fullName := ""
	if isStatic {
		fullName += "static "
	}
	fullName += className + "." + signature

	binders := []func(string) wren.ForeignMethodFn{
		benchmarkBindMethod,
		callCallsForeignBindMethod,
		errorBindMethod,
		getVariableBindMethod,
		foreignClassBindMethod,
		handleBindMethod,
		listsBindMethod,
		mapsBindMethod,
		newVMBindMethod,
		resolutionBindMethod,
		slotsBindMethod,
		userDataBindMethod,
	}
	for _, bind := range binders {
		if method := bind(fullName); method != nil {
			return method
		}
	}

	fmt.Fprintf(os.Stderr, "Unknown foreign method '%s' for test '%s'\n", fullName, testName)
	exit(1)
	return nil
}

func apiTestBindForeignClass(vm *wren.VM, module, className string) wren.ForeignClassMethods {
	var methods wren.ForeignClassMethods
	// The C code compares only the first 7 characters ("./test/").
	if !strings.HasPrefix(module, "./test/") {
		return methods
	}

	foreignClassBindClass(className, &methods)
	if methods.Allocate != nil {
		return methods
	}

	resetStackAfterForeignConstructBindClass(className, &methods)
	if methods.Allocate != nil {
		return methods
	}

	slotsBindClass(className, &methods)
	if methods.Allocate != nil {
		return methods
	}

	fmt.Fprintf(os.Stderr, "Unknown foreign class '%s' for test '%s'\n", className, testName)
	exit(1)
	return methods
}

func apiTestRun(vm *wren.VM, inTestName string) int {
	testName = inTestName
	switch {
	case strings.Contains(inTestName, "/call.wren"):
		return callRunTests(vm)
	case strings.Contains(inTestName, "/call_calls_foreign.wren"):
		return callCallsForeignRunTests(vm)
	case strings.Contains(inTestName, "/call_wren_call_root.wren"):
		return callWrenCallRootRunTests(vm)
	case strings.Contains(inTestName, "/reset_stack_after_call_abort.wren"):
		return resetStackAfterCallAbortRunTests(vm)
	case strings.Contains(inTestName, "/reset_stack_after_foreign_construct.wren"):
		return resetStackAfterForeignConstructRunTests(vm)
	}
	return 0
}

// Helpers for treating foreign storage like the C structs the tests use.

func getF64(b []byte, i int) float64 {
	return math.Float64frombits(binary.LittleEndian.Uint64(b[i*8:]))
}

func setF64(b []byte, i int, v float64) {
	binary.LittleEndian.PutUint64(b[i*8:], math.Float64bits(v))
}

// formatG formats v like C's printf("%g").
func formatG(v float64) string {
	switch {
	case math.IsNaN(v):
		return "nan"
	case math.IsInf(v, 1):
		return "inf"
	case math.IsInf(v, -1):
		return "-inf"
	}
	return strconv.FormatFloat(v, 'g', 6, 64)
}

// cpuClock stands in for C's clock() / CLOCKS_PER_SEC.
var processStart = time.Now()

func cpuClock() float64 { return time.Since(processStart).Seconds() }

// benchmark.c ---------------------------------------------------------------

func benchArguments(vm *wren.VM) {
	result := 0.0

	result += vm.GetSlotDouble(1)
	result += vm.GetSlotDouble(2)
	result += vm.GetSlotDouble(3)
	result += vm.GetSlotDouble(4)

	vm.SetSlotDouble(0, result)
}

const benchTestScript = "class Test {\n" +
	"  static method(a, b, c, d) { a + b + c + d }\n" +
	"}\n"

func benchCall(vm *wren.VM) {
	iterations := int(vm.GetSlotDouble(1))

	// Since the VM is not re-entrant, we can't call from within this foreign
	// method. Instead, make a new VM to run the call test in.
	var config wren.Configuration
	wren.InitConfiguration(&config)
	otherVM := wren.NewVM(&config)

	otherVM.Interpret("main", benchTestScript)

	method := otherVM.MakeCallHandle("method(_,_,_,_)")

	otherVM.EnsureSlots(1)
	otherVM.GetVariable("main", "Test", 0)
	testClass := otherVM.GetSlotHandle(0)

	startTime := cpuClock()

	result := 0.0
	for i := 0; i < iterations; i++ {
		otherVM.EnsureSlots(5)
		otherVM.SetSlotHandle(0, testClass)
		otherVM.SetSlotDouble(1, 1.0)
		otherVM.SetSlotDouble(2, 2.0)
		otherVM.SetSlotDouble(3, 3.0)
		otherVM.SetSlotDouble(4, 4.0)

		otherVM.Call(method)

		result += otherVM.GetSlotDouble(0)
	}

	elapsed := cpuClock() - startTime

	otherVM.ReleaseHandle(testClass)
	otherVM.ReleaseHandle(method)
	otherVM.Free()

	if result == (1.0+2.0+3.0+4.0)*float64(iterations) {
		vm.SetSlotDouble(0, elapsed)
	} else {
		// Got the wrong result.
		vm.SetSlotBool(0, false)
	}
}

func benchmarkBindMethod(signature string) wren.ForeignMethodFn {
	switch signature {
	case "static Benchmark.arguments(_,_,_,_)":
		return benchArguments
	case "static Benchmark.call(_)":
		return benchCall
	}
	return nil
}

// call.c --------------------------------------------------------------------

func callRunTests(vm *wren.VM) int {
	vm.EnsureSlots(1)
	vm.GetVariable("./test/api/call", "Call", 0)
	callClass := vm.GetSlotHandle(0)

	noParams := vm.MakeCallHandle("noParams")
	zero := vm.MakeCallHandle("zero()")
	one := vm.MakeCallHandle("one(_)")
	two := vm.MakeCallHandle("two(_,_)")
	unary := vm.MakeCallHandle("-")
	binary := vm.MakeCallHandle("-(_)")
	subscript := vm.MakeCallHandle("[_,_]")
	subscriptSet := vm.MakeCallHandle("[_,_]=(_)")

	// Different arity.
	vm.EnsureSlots(1)
	vm.SetSlotHandle(0, callClass)
	vm.Call(noParams)

	vm.EnsureSlots(1)
	vm.SetSlotHandle(0, callClass)
	vm.Call(zero)

	vm.EnsureSlots(2)
	vm.SetSlotHandle(0, callClass)
	vm.SetSlotDouble(1, 1.0)
	vm.Call(one)

	vm.EnsureSlots(3)
	vm.SetSlotHandle(0, callClass)
	vm.SetSlotDouble(1, 1.0)
	vm.SetSlotDouble(2, 2.0)
	vm.Call(two)

	// Operators.
	vm.EnsureSlots(1)
	vm.SetSlotHandle(0, callClass)
	vm.Call(unary)

	vm.EnsureSlots(2)
	vm.SetSlotHandle(0, callClass)
	vm.SetSlotDouble(1, 1.0)
	vm.Call(binary)

	vm.EnsureSlots(3)
	vm.SetSlotHandle(0, callClass)
	vm.SetSlotDouble(1, 1.0)
	vm.SetSlotDouble(2, 2.0)
	vm.Call(subscript)

	vm.EnsureSlots(4)
	vm.SetSlotHandle(0, callClass)
	vm.SetSlotDouble(1, 1.0)
	vm.SetSlotDouble(2, 2.0)
	vm.SetSlotDouble(3, 3.0)
	vm.Call(subscriptSet)

	// Returning a value.
	getValue := vm.MakeCallHandle("getValue()")
	vm.EnsureSlots(1)
	vm.SetSlotHandle(0, callClass)
	vm.Call(getValue)
	printf("slots after call: %d\n", vm.GetSlotCount())
	value := vm.GetSlotHandle(0)

	// Different argument types.
	vm.EnsureSlots(3)
	vm.SetSlotHandle(0, callClass)
	vm.SetSlotBool(1, true)
	vm.SetSlotBool(2, false)
	vm.Call(two)

	vm.EnsureSlots(3)
	vm.SetSlotHandle(0, callClass)
	vm.SetSlotDouble(1, 1.2)
	vm.SetSlotDouble(2, 3.4)
	vm.Call(two)

	vm.EnsureSlots(3)
	vm.SetSlotHandle(0, callClass)
	vm.SetSlotString(1, "string")
	vm.SetSlotString(2, "another")
	vm.Call(two)

	vm.EnsureSlots(3)
	vm.SetSlotHandle(0, callClass)
	vm.SetSlotNull(1)
	vm.SetSlotHandle(2, value)
	vm.Call(two)

	// Truncate a string, or allow null bytes.
	vm.EnsureSlots(3)
	vm.SetSlotHandle(0, callClass)
	vm.SetSlotBytes(1, []byte("string")[:3])
	vm.SetSlotBytes(2, []byte("b\x00y\x00t\x00e"))
	vm.Call(two)

	// Call ignores with extra temporary slots on stack.
	vm.EnsureSlots(10)
	vm.SetSlotHandle(0, callClass)
	for i := 1; i < 10; i++ {
		vm.SetSlotDouble(i, float64(i)*0.1)
	}
	vm.Call(one)

	vm.ReleaseHandle(callClass)
	vm.ReleaseHandle(noParams)
	vm.ReleaseHandle(zero)
	vm.ReleaseHandle(one)
	vm.ReleaseHandle(two)
	vm.ReleaseHandle(getValue)
	vm.ReleaseHandle(value)
	vm.ReleaseHandle(unary)
	vm.ReleaseHandle(binary)
	vm.ReleaseHandle(subscript)
	vm.ReleaseHandle(subscriptSet)

	return 0
}

// call_calls_foreign.c --------------------------------------------------------

func callCallsForeignAPI(vm *wren.VM) {
	// Grow the slot array. This should trigger the stack to be moved.
	vm.EnsureSlots(10)
	vm.SetSlotNewList(0)

	for i := 1; i < 10; i++ {
		vm.SetSlotDouble(i, float64(i))
		vm.InsertInList(0, -1, i)
	}
}

func callCallsForeignBindMethod(signature string) wren.ForeignMethodFn {
	if signature == "static CallCallsForeign.api()" {
		return callCallsForeignAPI
	}
	return nil
}

func callCallsForeignRunTests(vm *wren.VM) int {
	vm.EnsureSlots(1)
	vm.GetVariable("./test/api/call_calls_foreign", "CallCallsForeign", 0)
	apiClass := vm.GetSlotHandle(0)
	call := vm.MakeCallHandle("call(_)")

	vm.EnsureSlots(2)
	vm.SetSlotHandle(0, apiClass)
	vm.SetSlotString(1, "parameter")

	printf("slots before %d\n", vm.GetSlotCount())
	vm.Call(call)

	// We should have a single slot count for the return.
	printf("slots after %d\n", vm.GetSlotCount())

	vm.ReleaseHandle(call)
	vm.ReleaseHandle(apiClass)
	return 0
}

// call_wren_call_root.c ---------------------------------------------------------

func callWrenCallRootRunTests(vm *wren.VM) int {
	exitCode := 0
	vm.EnsureSlots(1)
	vm.GetVariable("./test/api/call_wren_call_root", "Test", 0)
	testClass := vm.GetSlotHandle(0)

	run := vm.MakeCallHandle("run()")

	vm.EnsureSlots(1)
	vm.SetSlotHandle(0, testClass)
	result := vm.Call(run)
	if result == wren.ResultRuntimeError {
		exitCode = exSoftware
	} else {
		printf("Missing runtime error.\n")
	}

	vm.ReleaseHandle(testClass)
	vm.ReleaseHandle(run)
	return exitCode
}

// error.c ---------------------------------------------------------------------

func errorRuntimeError(vm *wren.VM) {
	vm.EnsureSlots(1)
	vm.SetSlotString(0, "Error!")
	vm.AbortFiber(0)
}

func errorBindMethod(signature string) wren.ForeignMethodFn {
	if signature == "static Error.runtimeError" {
		return errorRuntimeError
	}
	return nil
}

// foreign_class.c ---------------------------------------------------------------

var finalized = 0

func apiFinalized(vm *wren.VM) {
	vm.SetSlotDouble(0, float64(finalized))
}

func counterAllocate(vm *wren.VM) {
	value := vm.SetSlotNewForeign(0, 0, 8)
	setF64(value, 0, 0)
}

func counterIncrement(vm *wren.VM) {
	value := vm.GetSlotForeign(0)
	increment := vm.GetSlotDouble(1)

	setF64(value, 0, getF64(value, 0)+increment)
}

func counterValue(vm *wren.VM) {
	value := getF64(vm.GetSlotForeign(0), 0)
	vm.SetSlotDouble(0, value)
}

func pointAllocate(vm *wren.VM) {
	coordinates := vm.SetSlotNewForeign(0, 0, 8*3)

	// This gets called by both constructors, so sniff the slot count to see
	// which one was invoked.
	if vm.GetSlotCount() == 1 {
		setF64(coordinates, 0, 0.0)
		setF64(coordinates, 1, 0.0)
		setF64(coordinates, 2, 0.0)
	} else {
		setF64(coordinates, 0, vm.GetSlotDouble(1))
		setF64(coordinates, 1, vm.GetSlotDouble(2))
		setF64(coordinates, 2, vm.GetSlotDouble(3))
	}
}

func pointTranslate(vm *wren.VM) {
	coordinates := vm.GetSlotForeign(0)
	setF64(coordinates, 0, getF64(coordinates, 0)+vm.GetSlotDouble(1))
	setF64(coordinates, 1, getF64(coordinates, 1)+vm.GetSlotDouble(2))
	setF64(coordinates, 2, getF64(coordinates, 2)+vm.GetSlotDouble(3))
}

func pointToString(vm *wren.VM) {
	coordinates := vm.GetSlotForeign(0)
	result := "(" + formatG(getF64(coordinates, 0)) + ", " +
		formatG(getF64(coordinates, 1)) + ", " +
		formatG(getF64(coordinates, 2)) + ")"
	vm.SetSlotString(0, result)
}

func resourceAllocate(vm *wren.VM) {
	value := vm.SetSlotNewForeign(0, 0, 4)
	binary.LittleEndian.PutUint32(value, 123)
}

func resourceFinalize(data []byte) {
	// Make sure we get the right data back.
	if binary.LittleEndian.Uint32(data) != 123 {
		exit(1)
	}

	finalized++
}

func badClassAllocate(vm *wren.VM) {
	vm.EnsureSlots(1)
	vm.SetSlotString(0, "Something went wrong")
	vm.AbortFiber(0)
}

func foreignClassBindMethod(signature string) wren.ForeignMethodFn {
	switch signature {
	case "static ForeignClass.finalized":
		return apiFinalized
	case "Counter.increment(_)":
		return counterIncrement
	case "Counter.value":
		return counterValue
	case "Point.translate(_,_,_)":
		return pointTranslate
	case "Point.toString":
		return pointToString
	}
	return nil
}

func foreignClassBindClass(className string, methods *wren.ForeignClassMethods) {
	switch className {
	case "Counter":
		methods.Allocate = counterAllocate
	case "Point":
		methods.Allocate = pointAllocate
	case "Resource":
		methods.Allocate = resourceAllocate
		methods.Finalize = resourceFinalize
	case "BadClass":
		methods.Allocate = badClassAllocate
	}
}

// get_variable.c ------------------------------------------------------------------

func getVariableA(vm *wren.VM) {
	vm.GetVariable("./test/api/get_variable", "A", 0)
}

func getVariableOtherSlot(vm *wren.VM) {
	vm.EnsureSlots(3)
	vm.GetVariable("./test/api/get_variable", "B", 2)

	// Move it into return position.
	s := vm.GetSlotString(2)
	vm.SetSlotString(0, s)
}

func getVariableOtherModule(vm *wren.VM) {
	vm.GetVariable("./test/api/get_variable_module", "Variable", 0)
}

func hasVariable(vm *wren.VM) {
	module := vm.GetSlotString(1)
	variable := vm.GetSlotString(2)

	result := vm.HasVariable(module, variable)
	vm.EnsureSlots(1)
	vm.SetSlotBool(0, result)
}

func hasModule(vm *wren.VM) {
	module := vm.GetSlotString(1)

	result := vm.HasModule(module)
	vm.EnsureSlots(1)
	vm.SetSlotBool(0, result)
}

func getVariableBindMethod(signature string) wren.ForeignMethodFn {
	switch signature {
	case "static GetVariable.beforeDefined()",
		"static GetVariable.afterDefined()",
		"static GetVariable.afterAssigned()":
		return getVariableA
	case "static GetVariable.otherSlot()":
		return getVariableOtherSlot
	case "static GetVariable.otherModule()":
		return getVariableOtherModule
	case "static Has.variable(_,_)":
		return hasVariable
	case "static Has.module(_)":
		return hasModule
	}
	return nil
}

// handle.c ------------------------------------------------------------------------

var savedHandle *wren.Handle

func handleSetValue(vm *wren.VM) {
	savedHandle = vm.GetSlotHandle(1)
}

func handleGetValue(vm *wren.VM) {
	vm.SetSlotHandle(0, savedHandle)
	vm.ReleaseHandle(savedHandle)
}

func handleBindMethod(signature string) wren.ForeignMethodFn {
	switch signature {
	case "static Handle.value=(_)":
		return handleSetValue
	case "static Handle.value":
		return handleGetValue
	}
	return nil
}

// lists.c -------------------------------------------------------------------------

func listsNewList(vm *wren.VM) {
	vm.SetSlotNewList(0)
}

// insertNumber stores a double in a slot then inserts it into the list at
// slot zero.
func insertNumber(vm *wren.VM, index int, value float64) {
	vm.SetSlotDouble(1, value)
	vm.InsertInList(0, index, 1)
}

// appendNumber stores a double in a slot then appends it to the list at
// slot zero.
func appendNumber(vm *wren.VM, value float64) {
	vm.SetSlotDouble(1, value)
	vm.InsertInList(0, -1, 1)
}

func listsInsert(vm *wren.VM) {
	vm.SetSlotNewList(0)

	vm.EnsureSlots(2)

	// Appending.
	insertNumber(vm, 0, 1.0)
	insertNumber(vm, 1, 2.0)
	insertNumber(vm, 2, 3.0)

	// Inserting.
	insertNumber(vm, 0, 4.0)
	insertNumber(vm, 1, 5.0)
	insertNumber(vm, 2, 6.0)

	// Negative indexes.
	insertNumber(vm, -1, 7.0)
	insertNumber(vm, -2, 8.0)
	insertNumber(vm, -3, 9.0)
}

func listsGet(vm *wren.VM) {
	listSlot := 1
	index := int(vm.GetSlotDouble(2))

	vm.GetListElement(listSlot, index, 0)
}

func listsSet(vm *wren.VM) {
	vm.SetSlotNewList(0)

	vm.EnsureSlots(2)

	appendNumber(vm, 1.0)
	appendNumber(vm, 2.0)
	appendNumber(vm, 3.0)
	appendNumber(vm, 4.0)

	// list[2] = 33
	vm.SetSlotDouble(1, 33)
	vm.SetListElement(0, 2, 1)

	// list[-1] = 44
	vm.SetSlotDouble(1, 44)
	vm.SetListElement(0, -1, 1)
}

func listsBindMethod(signature string) wren.ForeignMethodFn {
	switch signature {
	case "static Lists.newList()":
		return listsNewList
	case "static Lists.insert()":
		return listsInsert
	case "static Lists.set()":
		return listsSet
	case "static Lists.get(_,_)":
		return listsGet
	}
	return nil
}

// maps.c --------------------------------------------------------------------------

func mapsNewMap(vm *wren.VM) {
	vm.SetSlotNewMap(0)
}

func mapsInvalidInsert(vm *wren.VM) {
	vm.SetSlotNewMap(0)

	vm.EnsureSlots(3)
	// Foreign Class is in slot 1
	vm.SetSlotString(2, "England")
	vm.SetMapValue(0, 1, 2) // expect this to cause errors
}

func mapsInsert(vm *wren.VM) {
	vm.SetSlotNewMap(0)

	vm.EnsureSlots(3)

	// Insert String
	vm.SetSlotString(1, "England")
	vm.SetSlotString(2, "London")
	vm.SetMapValue(0, 1, 2)

	// Insert Double
	vm.SetSlotDouble(1, 1.0)
	vm.SetSlotDouble(2, 42.0)
	vm.SetMapValue(0, 1, 2)

	// Insert Boolean
	vm.SetSlotBool(1, false)
	vm.SetSlotBool(2, true)
	vm.SetMapValue(0, 1, 2)

	// Insert Null
	vm.SetSlotNull(1)
	vm.SetSlotNull(2)
	vm.SetMapValue(0, 1, 2)

	// Insert List
	vm.SetSlotString(1, "Empty")
	vm.SetSlotNewList(2)
	vm.SetMapValue(0, 1, 2)
}

func mapsRemoveKey(vm *wren.VM) {
	vm.EnsureSlots(3)

	vm.SetSlotString(2, "key")
	vm.RemoveMapValue(1, 2, 0)
}

func mapsCountWren(vm *wren.VM) {
	count := vm.GetMapCount(1)
	vm.SetSlotDouble(0, float64(count))
}

func mapsCountAPI(vm *wren.VM) {
	mapsInsert(vm)
	count := vm.GetMapCount(0)
	vm.SetSlotDouble(0, float64(count))
}

func mapsContainsWren(vm *wren.VM) {
	result := vm.GetMapContainsKey(1, 2)
	vm.SetSlotBool(0, result)
}

func mapsContainsAPI(vm *wren.VM) {
	mapsInsert(vm)

	vm.EnsureSlots(1)
	vm.SetSlotString(1, "England")

	result := vm.GetMapContainsKey(0, 1)
	vm.SetSlotBool(0, result)
}

func mapsContainsAPIFalse(vm *wren.VM) {
	mapsInsert(vm)

	vm.EnsureSlots(1)
	vm.SetSlotString(1, "DefinitelyNotARealKey")

	result := vm.GetMapContainsKey(0, 1)
	vm.SetSlotBool(0, result)
}

func mapsBindMethod(signature string) wren.ForeignMethodFn {
	switch signature {
	case "static Maps.newMap()":
		return mapsNewMap
	case "static Maps.insert()":
		return mapsInsert
	case "static Maps.remove(_)":
		return mapsRemoveKey
	case "static Maps.count(_)":
		return mapsCountWren
	case "static Maps.count()":
		return mapsCountAPI
	case "static Maps.contains()":
		return mapsContainsAPI
	case "static Maps.containsFalse()":
		return mapsContainsAPIFalse
	case "static Maps.contains(_,_)":
		return mapsContainsWren
	case "static Maps.invalidInsert(_)":
		return mapsInvalidInsert
	}
	return nil
}

// new_vm.c ------------------------------------------------------------------------

func newVMNullConfig(vm *wren.VM) {
	otherVM := wren.NewVM(nil)

	// We should be able to execute code.
	result := otherVM.Interpret("main", "1 + 2")
	vm.SetSlotBool(0, result == wren.ResultSuccess)

	otherVM.Free()
}

func newVMMultipleInterpretCalls(vm *wren.VM) {
	otherVM := wren.NewVM(nil)

	correct := true

	// Handles should be valid across calls into Wren code.
	absMethod := otherVM.MakeCallHandle("abs")

	result := otherVM.Interpret("main", "import \"random\" for Random")
	correct = correct && result == wren.ResultSuccess

	for i := 0; i < 5; i++ {
		// Calling EnsureSlots() before Interpret() should not introduce
		// problems later.
		otherVM.EnsureSlots(2)

		// Calling a foreign function should succeed.
		result = otherVM.Interpret("main", "Random.new(12345)")
		correct = correct && result == wren.ResultSuccess

		otherVM.EnsureSlots(2)
		otherVM.SetSlotDouble(0, float64(-i))
		result = otherVM.Call(absMethod)
		correct = correct && result == wren.ResultSuccess

		absValue := otherVM.GetSlotDouble(0)
		correct = correct && absValue == float64(i)
	}

	vm.SetSlotBool(0, correct)

	otherVM.ReleaseHandle(absMethod)
	otherVM.Free()
}

func newVMBindMethod(signature string) wren.ForeignMethodFn {
	switch signature {
	case "static VM.nullConfig()":
		return newVMNullConfig
	case "static VM.multipleInterpretCalls()":
		return newVMMultipleInterpretCalls
	}
	return nil
}

// reset_stack_after_call_abort.c --------------------------------------------------

func resetStackAfterCallAbortRunTests(vm *wren.VM) int {
	vm.EnsureSlots(1)
	vm.GetVariable("./test/api/reset_stack_after_call_abort", "Test", 0)
	testClass := vm.GetSlotHandle(0)

	abortFiber := vm.MakeCallHandle("abortFiber()")
	afterAbort := vm.MakeCallHandle("afterAbort(_,_)")

	vm.EnsureSlots(1)
	vm.SetSlotHandle(0, testClass)
	vm.Call(abortFiber)

	vm.EnsureSlots(3)
	vm.SetSlotHandle(0, testClass)
	vm.SetSlotDouble(1, 1.0)
	vm.SetSlotDouble(2, 2.0)
	vm.Call(afterAbort)

	vm.ReleaseHandle(testClass)
	vm.ReleaseHandle(abortFiber)
	vm.ReleaseHandle(afterAbort)
	return 0
}

// reset_stack_after_foreign_construct.c -------------------------------------------

func resetStackCounterAllocate(vm *wren.VM) {
	counter := vm.SetSlotNewForeign(0, 0, 8)
	setF64(counter, 0, vm.GetSlotDouble(1))
}

func resetStackAfterForeignConstructBindClass(className string, methods *wren.ForeignClassMethods) {
	if className == "ResetStackForeign" {
		methods.Allocate = resetStackCounterAllocate
	}
}

func resetStackAfterForeignConstructRunTests(vm *wren.VM) int {
	vm.EnsureSlots(1)
	vm.GetVariable("./test/api/reset_stack_after_foreign_construct", "Test", 0)
	testClass := vm.GetSlotHandle(0)

	callConstruct := vm.MakeCallHandle("callConstruct()")
	afterConstruct := vm.MakeCallHandle("afterConstruct(_,_)")

	vm.EnsureSlots(1)
	vm.SetSlotHandle(0, testClass)
	vm.Call(callConstruct)

	vm.EnsureSlots(3)
	vm.SetSlotHandle(0, testClass)
	vm.SetSlotDouble(1, 1.0)
	vm.SetSlotDouble(2, 2.0)
	vm.Call(afterConstruct)

	vm.ReleaseHandle(testClass)
	vm.ReleaseHandle(callConstruct)
	vm.ReleaseHandle(afterConstruct)

	return 0
}

// resolution.c --------------------------------------------------------------------

func resolutionWriteFn(vm *wren.VM, text string) {
	stdout.WriteString(text)
}

func resolutionReportError(vm *wren.VM, typ wren.ErrorType, module string, line int, message string) {
	if typ == wren.ErrorRuntime {
		printf("%s\n", message)
	}
}

func resolutionLoadModule(vm *wren.VM, module string) (wren.LoadModuleResult, bool) {
	printf("loading %s\n", module)

	var source string
	if module == "main/baz/bang" {
		source = "import \"foo|bar\""
	} else {
		source = "System.print(\"ok\")"
	}

	return wren.LoadModuleResult{Source: source}, true
}

func runTestVM(vm *wren.VM, configuration *wren.Configuration, source string) {
	configuration.WriteFn = resolutionWriteFn
	configuration.ErrorFn = resolutionReportError
	configuration.LoadModuleFn = resolutionLoadModule

	otherVM := wren.NewVM(configuration)

	// We should be able to execute code.
	result := otherVM.Interpret("main", source)
	if result != wren.ResultSuccess {
		vm.SetSlotString(0, "error")
	} else {
		vm.SetSlotString(0, "success")
	}

	otherVM.Free()
}

func resolutionNoResolver(vm *wren.VM) {
	var configuration wren.Configuration
	wren.InitConfiguration(&configuration)

	// Should default to no resolution function.
	if configuration.ResolveModuleFn != nil {
		vm.SetSlotString(0, "Did not have null resolve function.")
		return
	}

	runTestVM(vm, &configuration, "import \"foo/bar\"")
}

func resolveToNull(vm *wren.VM, importer, name string) (string, bool) {
	return "", false
}

func resolutionReturnsNull(vm *wren.VM) {
	var configuration wren.Configuration
	wren.InitConfiguration(&configuration)

	configuration.ResolveModuleFn = resolveToNull
	runTestVM(vm, &configuration, "import \"foo/bar\"")
}

func resolveChange(vm *wren.VM, importer, name string) (string, bool) {
	// Concatenate importer and name, then replace "|" with "/".
	return strings.ReplaceAll(importer+"/"+name, "|", "/"), true
}

func resolutionChangesString(vm *wren.VM) {
	var configuration wren.Configuration
	wren.InitConfiguration(&configuration)

	configuration.ResolveModuleFn = resolveChange
	runTestVM(vm, &configuration, "import \"foo|bar\"")
}

func resolutionShared(vm *wren.VM) {
	var configuration wren.Configuration
	wren.InitConfiguration(&configuration)

	configuration.ResolveModuleFn = resolveChange
	runTestVM(vm, &configuration, "import \"foo|bar\"\nimport \"foo/bar\"")
}

func resolutionImporter(vm *wren.VM) {
	var configuration wren.Configuration
	wren.InitConfiguration(&configuration)

	configuration.ResolveModuleFn = resolveChange
	runTestVM(vm, &configuration, "import \"baz|bang\"")
}

func resolutionBindMethod(signature string) wren.ForeignMethodFn {
	switch signature {
	case "static Resolution.noResolver()":
		return resolutionNoResolver
	case "static Resolution.returnsNull()":
		return resolutionReturnsNull
	case "static Resolution.changesString()":
		return resolutionChangesString
	case "static Resolution.shared()":
		return resolutionShared
	case "static Resolution.importer()":
		return resolutionImporter
	}
	return nil
}

// slots.c -------------------------------------------------------------------------

func slotsNoSet(vm *wren.VM) {
	// Do nothing.
}

func slotsGetSlots(vm *wren.VM) {
	result := true
	if vm.GetSlotBool(1) != true {
		result = false
	}

	bytes := vm.GetSlotBytes(2)
	if len(bytes) != 5 {
		result = false
	}
	if string(bytes) != "by\x00te" {
		result = false
	}

	if vm.GetSlotDouble(3) != 1.5 {
		result = false
	}
	if vm.GetSlotString(4) != "str" {
		result = false
	}

	handle := vm.GetSlotHandle(5)

	if result {
		// Otherwise, return the value so we can tell if we captured it
		// correctly.
		vm.SetSlotHandle(0, handle)
	} else {
		// If anything failed, return false.
		vm.SetSlotBool(0, false)
	}

	vm.ReleaseHandle(handle)
}

func slotsSetSlots(vm *wren.VM) {
	handle := vm.GetSlotHandle(1)

	vm.SetSlotBool(1, true)
	vm.SetSlotBytes(2, []byte("by\x00te"))
	vm.SetSlotDouble(3, 1.5)
	vm.SetSlotString(4, "str")
	vm.SetSlotNull(5)

	// Read the slots back to make sure they were set correctly.

	result := true
	if vm.GetSlotBool(1) != true {
		result = false
	}

	bytes := vm.GetSlotBytes(2)
	if len(bytes) != 5 {
		result = false
	}
	if string(bytes) != "by\x00te" {
		result = false
	}

	if vm.GetSlotDouble(3) != 1.5 {
		result = false
	}
	if vm.GetSlotString(4) != "str" {
		result = false
	}

	if vm.GetSlotType(5) != wren.TypeNull {
		result = false
	}

	if result {
		// Move the value into the return position.
		vm.SetSlotHandle(0, handle)
	} else {
		// If anything failed, return false.
		vm.SetSlotBool(0, false)
	}

	vm.ReleaseHandle(handle)
}

func slotsSlotTypes(vm *wren.VM) {
	result := vm.GetSlotType(1) == wren.TypeBool &&
		vm.GetSlotType(2) == wren.TypeForeign &&
		vm.GetSlotType(3) == wren.TypeList &&
		vm.GetSlotType(4) == wren.TypeMap &&
		vm.GetSlotType(5) == wren.TypeNull &&
		vm.GetSlotType(6) == wren.TypeNum &&
		vm.GetSlotType(7) == wren.TypeString &&
		vm.GetSlotType(8) == wren.TypeUnknown

	vm.SetSlotBool(0, result)
}

func slotsEnsure(vm *wren.VM) {
	before := vm.GetSlotCount()

	vm.EnsureSlots(20)

	after := vm.GetSlotCount()

	// Use the slots to make sure they're available.
	for i := 0; i < 20; i++ {
		vm.SetSlotDouble(i, float64(i))
	}

	sum := 0

	for i := 0; i < 20; i++ {
		sum += int(vm.GetSlotDouble(i))
	}

	vm.SetSlotString(0, fmt.Sprintf("%d -> %d (%d)", before, after, sum))
}

func slotsEnsureOutsideForeign(vm *wren.VM) {
	// To test the behavior outside of a foreign method (which we're
	// currently in), create a new separate VM.
	var config wren.Configuration
	wren.InitConfiguration(&config)
	otherVM := wren.NewVM(&config)

	before := otherVM.GetSlotCount()

	otherVM.EnsureSlots(20)

	after := otherVM.GetSlotCount()

	// Use the slots to make sure they're available.
	for i := 0; i < 20; i++ {
		otherVM.SetSlotDouble(i, float64(i))
	}

	sum := 0

	for i := 0; i < 20; i++ {
		sum += int(otherVM.GetSlotDouble(i))
	}

	otherVM.Free()

	vm.SetSlotString(0, fmt.Sprintf("%d -> %d (%d)", before, after, sum))
}

func slotsForeignClassAllocate(vm *wren.VM) {
	vm.SetSlotNewForeign(0, 0, 4)
}

func slotsGetListCount(vm *wren.VM) {
	vm.SetSlotDouble(0, float64(vm.GetListCount(1)))
}

func slotsGetListElement(vm *wren.VM) {
	index := int(vm.GetSlotDouble(2))
	vm.GetListElement(1, index, 0)
}

func slotsGetMapValue(vm *wren.VM) {
	vm.GetMapValue(1, 2, 0)
}

func slotsBindMethod(signature string) wren.ForeignMethodFn {
	switch signature {
	case "static Slots.noSet":
		return slotsNoSet
	case "static Slots.getSlots(_,_,_,_,_)":
		return slotsGetSlots
	case "static Slots.setSlots(_,_,_,_,_)":
		return slotsSetSlots
	case "static Slots.slotTypes(_,_,_,_,_,_,_,_)":
		return slotsSlotTypes
	case "static Slots.ensure()":
		return slotsEnsure
	case "static Slots.ensureOutsideForeign()":
		return slotsEnsureOutsideForeign
	case "static Slots.getListCount(_)":
		return slotsGetListCount
	case "static Slots.getListElement(_,_)":
		return slotsGetListElement
	case "static Slots.getMapValue(_,_)":
		return slotsGetMapValue
	}
	return nil
}

func slotsBindClass(className string, methods *wren.ForeignClassMethods) {
	methods.Allocate = slotsForeignClassAllocate
}

// user_data.c ---------------------------------------------------------------------

const userData = "my user data"
const otherUserData = "other user data"

func testReallocateFn(memory []byte, newSize int, data any) []byte {
	// Never called: the Go implementation does not route allocations
	// through ReallocateFn. Kept so the configuration mirrors the C test.
	return nil
}

func userDataTest(vm *wren.VM) {
	var configuration wren.Configuration
	wren.InitConfiguration(&configuration)

	// Should default to nil.
	if configuration.UserData != nil {
		vm.SetSlotBool(0, false)
		return
	}

	configuration.ReallocateFn = testReallocateFn
	configuration.UserData = userData

	otherVM := wren.NewVM(&configuration)

	// Should be able to get it.
	if otherVM.GetUserData() != userData {
		vm.SetSlotBool(0, false)
		otherVM.Free()
		return
	}

	// Should be able to set it.
	otherVM.SetUserData(otherUserData)

	if otherVM.GetUserData() != otherUserData {
		vm.SetSlotBool(0, false)
		otherVM.Free()
		return
	}

	vm.SetSlotBool(0, true)
	otherVM.Free()
}

func userDataBindMethod(signature string) wren.ForeignMethodFn {
	if signature == "static UserData.test" {
		return userDataTest
	}
	return nil
}
