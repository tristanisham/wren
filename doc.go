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
// error. InterpretContext and Handle.CallContext stop the Wren code when
// their context is done.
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
//	numbers                    float64 (from Go: any integer or float type)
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
// # Implementation
//
// The compiler, interpreter and core library are a function-for-function
// port of the C implementation of Wren 0.4.0 (in internal/vm) and pass its
// whole test suite with identical output. The math functions follow
// glibc's results, which is what the C implementation prints on Linux (see
// GO.md for the exceptions). Memory is managed by the Go garbage collector.
package wren
