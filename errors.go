package wren

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrClosed    = errors.New("wren: VM is closed")
	ErrBusy      = errors.New("wren: VM is already executing")
	ErrUndefined = errors.New("wren: variable is undefined")
	ErrReference = errors.New("wren: reference belongs to another VM or is closed")
	ErrCompile   = errors.New("wren: compilation failed")
	ErrRuntime   = errors.New("wren: execution failed")
)

// DiagnosticKind identifies a compiler diagnostic, a runtime error, or a stack frame.
type DiagnosticKind uint8

const (
	CompileError DiagnosticKind = iota
	RuntimeError
	StackFrame
)

// Diagnostic records a message reported by the Wren VM. An unavailable source
// line is negative.
type Diagnostic struct {
	Kind    DiagnosticKind
	Module  string
	Line    int
	Message string
}

// ScriptError preserves Wren's diagnostics and supports errors.Is with
// ErrCompile or ErrRuntime.
type ScriptError struct {
	Kind        error
	Diagnostics []Diagnostic
}

func (e *ScriptError) Unwrap() error { return e.Kind }

func (e *ScriptError) Error() string {
	var b strings.Builder
	b.WriteString(e.Kind.Error())
	for _, d := range e.Diagnostics {
		b.WriteByte('\n')
		if d.Module != "" && d.Line >= 0 {
			fmt.Fprintf(&b, "%s:%d: ", d.Module, d.Line)
		}
		if d.Kind == StackFrame {
			b.WriteString("in ")
		}
		b.WriteString(d.Message)
	}
	return b.String()
}
