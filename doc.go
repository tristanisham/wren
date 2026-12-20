// Package wren embeds the Wren scripting language (https://wren.io) in Go
// programs, in pure Go.
//
// A VM runs Wren code:
//
//	v := wren.New()
//	defer v.Close()
//	if err := v.Interpret("main", `System.print("Hello, world!")`); err != nil {
//		log.Fatal(err)
//	}
//
// Errors are returned as values: a *CompileError lists what did not compile,
// a *RuntimeError has the message and the stack trace of an uncaught Wren
// error.
//
// Code can be stopped with a context in two ways: a VM made with
// NewWithContext stops whatever it runs once its context is done, and
// InterpretContext and Handle.CallContext stop one call. A VM made with New
// has no context of its own (context.Background()).
//
// # Calling Wren from Go
//
// Lookup returns a *Handle to a top-level variable, usually a class, and
// Handle.Call calls a method on it:
//
//	greeter, err := v.Lookup("main", "Greeter")
//	...
//	res, err := greeter.Call("greet(_)", "Go") // res is a Go value
//
// # Calling Go from Wren
//
// Define binds Go functions (Func) to methods declared foreign in Wren, and
// a Go value to each instance of a foreign class. Imports are loaded with
// WithModules (an fs.FS) or WithModuleLoader. System.print writes to
// os.Stdout, or the io.Writer given with WithOutput.
//
// # Values
//
// Values cross between Wren and Go as follows:
//
//	Wren                       Go
//	null                       nil
//	true, false                bool
//	numbers                    float64 (from Go: any Number, exactly; see below)
//	strings                    string (from Go: string or []byte)
//	List                       []any (from Go: any slice or array)
//	Map                        map[any]any (from Go: any map)
//	foreign class instances    the Go value from Class.New (*Handle if nil)
//	other objects              *Handle
//
// Lists and maps are copied, so changes on one side are not seen on the
// other. Wren strings are byte strings and need not be valid UTF-8. Map keys
// from Go must convert to null, booleans, numbers, strings or handles to
// classes or ranges. To create a foreign object from Go, pass or return an
// Instance.
//
// # Numbers
//
// Wren numbers are float64s, which hold integers exactly only up to 2^53
// (and larger ones that are multiples of a high enough power of two). Go
// integers are converted exactly or not at all: an int64 or uint64 that a
// float64 cannot hold is an error wrapping ErrNotRepresentable, wherever Go
// values become Wren values. The generic functions ToNumber, FromNumber and
// Arg, and the generic methods VM.VariableNumber, Handle.CallNumber,
// Slots.Number and Slots.SetNumber, convert between Wren numbers and any Go
// Number type with the same checks, so a Wren 1.5 or 300 is an error as an
// int or an int8 rather than a silently wrong value.
//
// # The slot API
//
// For code that wants to avoid converting and copying whole values, Slots is
// the low-level API of Wren's C embedding interface: numbered slots holding
// Wren values, lists and maps used in place, and calls set up slot by slot.
// Class.RawNew and Class.RawMethods implement foreign classes and methods on
// slots, and VM.Slots gives the slots outside of them. The two APIs can be
// mixed, in one class and across calls; handles work with both.
//
// # Implementation
//
// The compiler, interpreter and core library are a function-for-function
// port of the C implementation of Wren 0.4.0 (in internal/vm) and pass its
// whole test suite with identical output. The math functions follow
// glibc's results, which is what the C implementation prints on Linux (see
// GO.md for the exceptions). Memory is managed by the Go garbage collector.
package wren
