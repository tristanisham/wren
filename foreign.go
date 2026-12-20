package wren

import (
	"fmt"
	"strings"

	"github.com/tristanisham/wren/internal/vm"
)

// Func implements a Wren method in Go. args[0] is the receiver and args[1:]
// are the method's arguments, converted to Go as described in the package
// documentation. For an instance of a foreign class the receiver is the Go
// value returned by its Class.New. The returned value is converted to Wren;
// a non-nil error aborts the current fiber with err.Error() as the message.
//
// A Func must not call Interpret or Handle.Call on the same VM (they return
// ErrReentrant). Handles among args are released when the Func returns;
// use Handle.Retain to keep one.
type Func func(args []any) (any, error)

// Class describes a class whose methods, or whose instances' data, are
// implemented in Go. It is bound to a class declared in Wren with the
// foreign keyword:
//
//	foreign class Point {
//	  construct new(x, y) {}
//	  foreign x
//	  foreign static origin
//	}
type Class struct {
	// New creates the Go value held by a new instance, given the
	// constructor's arguments (the Wren constructor body runs after it).
	// It must be set for a "foreign class"; for a plain class with foreign
	// methods, leave it nil.
	New func(args []any) (any, error)

	// Finalize, if not nil, is called with an instance's Go value when the
	// instance is garbage collected (see VM.CollectGarbage) or the VM is
	// closed. It must not use the VM.
	Finalize func(value any)

	// Methods maps method signatures to their implementations. A
	// signature is the method name followed by the parameter list, as in
	// "x", "x=(_)", "move(_,_)", "[_]" or "+(_)"; prefix it with "static "
	// for a static method.
	Methods map[string]Func

	// RawNew and RawMethods are the low-level counterparts of New and
	// Methods: they work on the slots directly (see Slots), with no
	// conversion of arguments and results. A class may use both kinds, but
	// not New and RawNew together, nor the same signature in Methods and
	// RawMethods.
	//
	// RawNew finds the constructor's arguments in slots 1 and up and
	// returns the Go value for the new instance.
	RawNew func(s *Slots) (any, error)

	// RawMethods maps method signatures, as in Methods, to functions that
	// find the receiver in slot 0 and the arguments in slots 1 and up, and
	// leave the result in slot 0. A non-nil error aborts the fiber as for
	// a Func.
	RawMethods map[string]RawFunc
}

// RawFunc implements a Wren method on the slots; see Class.RawMethods.
type RawFunc func(s *Slots) error

// isForeign reports whether c describes a foreign class (one whose
// instances hold a Go value).
func (c *Class) isForeign() bool { return c.New != nil || c.RawNew != nil }

// binding is the Go implementation of one foreign method.
type binding struct {
	fn  Func
	raw RawFunc
}

// Define binds c to the class name declared in module. Call it before the
// module's code runs: Wren looks up foreign classes and methods when it
// executes the class declaration.
func (v *VM) Define(module, name string, c Class) error {
	if v.closed {
		return ErrClosed
	}
	k := classKey{module, name}
	if _, dup := v.classes[k]; dup {
		return fmt.Errorf("wren: class %s in module %q already defined", name, module)
	}
	if c.New != nil && c.RawNew != nil {
		return fmt.Errorf("wren: class %s sets both New and RawNew", name)
	}
	add := map[methodKey]binding{}
	key := func(sig string) (methodKey, error) {
		static := false
		if s, ok := strings.CutPrefix(sig, "static "); ok {
			static, sig = true, s
		}
		if sig == "" || strings.ContainsAny(sig, " \t\n") {
			return methodKey{}, fmt.Errorf("wren: invalid method signature %q", sig)
		}
		return methodKey{module, name, static, sig}, nil
	}
	for sig, fn := range c.Methods {
		k, err := key(sig)
		if err != nil {
			return err
		}
		if fn == nil {
			return fmt.Errorf("wren: nil Func for %s.%s", name, sig)
		}
		add[k] = binding{fn: fn}
	}
	for sig, fn := range c.RawMethods {
		k, err := key(sig)
		if err != nil {
			return err
		}
		if fn == nil {
			return fmt.Errorf("wren: nil RawFunc for %s.%s", name, sig)
		}
		if _, dup := add[k]; dup {
			return fmt.Errorf("wren: %s.%s is in both Methods and RawMethods", name, sig)
		}
		add[k] = binding{raw: fn}
	}
	for k, b := range add {
		v.methods[k] = b
	}
	cc := c
	v.classes[k] = &cc
	return nil
}

// Instance returns a value that, returned from a Func or passed to Call,
// becomes a new instance of the foreign class name in module holding value.
// The class's constructor and Class.New are not run.
func Instance(module, name string, value any) any {
	return instance{module, name, value}
}

type instance struct {
	module, class string
	value         any
}

// newInstance creates the object for an Instance and returns a temporary
// handle to it.
func (v *VM) newInstance(in instance) (*Handle, error) {
	if !v.vm.HasModule(in.module) || !v.vm.HasVariable(in.module, in.class) {
		return nil, fmt.Errorf("wren: no class %s in module %q", in.class, in.module)
	}
	c := v.classes[classKey{in.module, in.class}]
	if c == nil || !c.isForeign() {
		return nil, fmt.Errorf("wren: %s in module %q is not a foreign class defined with Define", in.class, in.module)
	}
	n := v.vm.GetSlotCount()
	v.vm.EnsureSlots(n + 1)
	v.vm.GetVariable(in.module, in.class, n)
	v.vm.SetSlotNewForeignValue(n, n, in.value)
	// Released when the Func returns, or when Call has run.
	return v.newHandle(v.vm.GetSlotHandle(n), true), nil
}

func (v *VM) bindClass(_ *vm.VM, module, name string) vm.ForeignClassMethods {
	c := v.classes[classKey{module, name}]
	if c == nil || !c.isForeign() {
		return vm.ForeignClassMethods{}
	}
	m := vm.ForeignClassMethods{
		Allocate: func(w *vm.VM) {
			if c.RawNew != nil {
				val, err := c.RawNew(&Slots{v})
				if err != nil {
					v.abort(w, err)
					return
				}
				w.SetSlotNewForeignValue(0, 0, val)
				return
			}
			n := w.GetSlotCount()
			args := make([]any, n-1)
			for i := 1; i < n; i++ {
				args[i-1] = w.GetSlotGo(i, v.wrapTemp)
			}
			val, err := c.New(args)
			v.releaseTemps()
			if err != nil {
				v.abort(w, err)
				return
			}
			w.SetSlotNewForeignValue(0, 0, val)
		},
	}
	if c.Finalize != nil {
		m.FinalizeValue = c.Finalize
	}
	return m
}

func (v *VM) bindMethod(_ *vm.VM, module, class string, static bool, signature string) vm.ForeignMethodFn {
	b, ok := v.methods[methodKey{module, class, static, signature}]
	if !ok {
		return nil
	}
	if b.raw != nil {
		raw := b.raw
		return func(w *vm.VM) {
			if err := raw(&Slots{v}); err != nil {
				v.abort(w, err)
			}
		}
	}
	fn := b.fn
	return func(w *vm.VM) {
		n := w.GetSlotCount()
		args := make([]any, n)
		for i := range n {
			args[i] = w.GetSlotGo(i, v.wrapTemp)
		}
		res, err := fn(args)
		if err == nil {
			err = w.SetSlotGo(0, res, v.unwrap)
		}
		v.releaseTemps()
		if err != nil {
			v.abort(w, err)
		}
	}
}

// releaseTemps releases the handles created for the arguments of a Func or
// constructor that has returned, except those it retained.
func (v *VM) releaseTemps() {
	for _, h := range v.temps {
		if h.temp {
			h.Release()
		}
	}
	v.temps = v.temps[:0]
}

// abort aborts the running fiber with err's message and remembers err so the
// resulting RuntimeError can wrap it.
func (v *VM) abort(w *vm.VM, err error) {
	v.goErrs = append(v.goErrs, err)
	w.EnsureSlots(1)
	w.SetSlotString(0, err.Error())
	w.AbortFiber(0)
}
