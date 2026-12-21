package wren

import (
	"errors"
	"fmt"
	"strings"
)

// ErrClosed is returned by methods of a VM after Close.
var ErrClosed = errors.New("wren: VM is closed")

// ErrReentrant is returned when a VM is used while it is already running
// Wren code, for example by calling Interpret or Handle.Call from inside a
// Func. Wren does not support that.
var ErrReentrant = errors.New("wren: VM is already running")

// Diagnostic is one error found while compiling Wren source.
type Diagnostic struct {
	Module  string // module name ("" for the core module)
	Line    int
	Message string // for example "Error at 'x': Expected expression."
}

// String formats d as "module:line: message".
func (d Diagnostic) String() string {
	return fmt.Sprintf("%s:%d: %s", d.Module, d.Line, d.Message)
}

// CompileError is returned by Interpret when the source does not compile.
type CompileError struct {
	Diagnostics []Diagnostic
}

// Error returns the diagnostics, one per line, or "wren: compile error" if
// there are none.
func (e *CompileError) Error() string {
	if len(e.Diagnostics) == 0 {
		return "wren: compile error"
	}
	lines := make([]string, len(e.Diagnostics))
	for i, d := range e.Diagnostics {
		lines[i] = d.String()
	}
	return strings.Join(lines, "\n")
}

// Frame is one entry of a runtime error's stack trace.
type Frame struct {
	Module   string
	Line     int
	Function string // for example "Foo.bar(_)" or "(script)"
}

// String formats f as "module:line in function".
func (f Frame) String() string {
	return fmt.Sprintf("%s:%d in %s", f.Module, f.Line, f.Function)
}

// RuntimeError is returned when Wren code aborts with an error that no
// fiber catches: a failed operation, Fiber.abort, an error returned by a Func,
// or a cancelled context.
type RuntimeError struct {
	// Message is the error as Wren reports it, for example
	// "Index out of bounds.". Fiber.abort can abort with any object; for
	// anything but a string, Message is "[error object]", as in C Wren.
	Message string

	// Stack is the call stack at the point of the error, innermost first.
	Stack []Frame

	causes []error
}

// Error returns the message, prefixed with "module:line: " of the innermost
// stack frame if there is one.
func (e *RuntimeError) Error() string {
	if len(e.Stack) > 0 {
		f := e.Stack[0]
		return fmt.Sprintf("%s:%d: %s", f.Module, f.Line, e.Message)
	}
	return e.Message
}

// Unwrap returns the errors behind e, if any: the error a Func or module
// loader returned, the context's error for a cancelled run, or a
// *CompileError for a module that failed to compile on import. errors.Is and
// errors.As look through them.
func (e *RuntimeError) Unwrap() []error { return e.causes }
