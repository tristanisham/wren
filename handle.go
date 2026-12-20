package wren

import (
	"context"
	"fmt"
	"strings"

	"github.com/tristanisham/wren/internal/vm"
)

// Handle refers to a Wren object, such as a class, an instance or a
// function, and keeps it alive. Release a handle when it is no longer
// needed; Close releases the handles that remain.
type Handle struct {
	v    *VM
	h    *vm.Handle // nil once released
	temp bool       // an argument of the running Func (see Retain)
}

func (v *VM) newHandle(h *vm.Handle, temp bool) *Handle {
	hh := &Handle{v: v, h: h, temp: temp}
	if temp {
		v.temps = append(v.temps, hh)
	} else {
		v.handles[hh] = struct{}{}
	}
	return hh
}

func (v *VM) wrapOwned(h *vm.Handle) any { return v.newHandle(h, false) }
func (v *VM) wrapTemp(h *vm.Handle) any  { return v.newHandle(h, true) }

// unwrap gives the internal VM the value behind a *Handle or an Instance
// when converting Go values to Wren.
func (v *VM) unwrap(x any) (*vm.Handle, bool, error) {
	switch t := x.(type) {
	case *Handle:
		if t == nil || t.h == nil {
			return nil, false, fmt.Errorf("wren: released handle")
		}
		if t.v != v {
			return nil, false, fmt.Errorf("wren: handle belongs to another VM")
		}
		return t.h, true, nil
	case instance:
		h, err := v.newInstance(t)
		if err != nil {
			return nil, false, err
		}
		return h.h, true, nil
	}
	return nil, false, nil
}

// Release releases the handle. It is safe to call more than once.
func (h *Handle) Release() {
	if h.h == nil {
		return
	}
	if !h.v.closed {
		h.v.vm.ReleaseHandle(h.h)
	}
	delete(h.v.handles, h)
	h.h = nil
}

// Retain makes a handle received as an argument of a Func usable after the
// Func returns. Such handles are otherwise released when it returns. Retain
// returns h; other handles are unaffected.
func (h *Handle) Retain() *Handle {
	if h.temp && h.h != nil {
		h.temp = false
		h.v.handles[h] = struct{}{}
	}
	return h
}

// Call calls the method with the given signature on the object, with args
// converted to Wren as described in the package documentation, and returns
// the result converted to Go. A signature is the method name followed by
// the parameter list, as in "update(_,_)", "count", "count=(_)", "[_]",
// "+(_)" or "-". To call a constructor, call it on the class: for example
// Call("new(_)", 1) on a handle from Lookup.
func (h *Handle) Call(signature string, args ...any) (any, error) {
	return h.CallContext(context.Background(), signature, args...)
}

// CallContext is like Call, but stops the Wren code when ctx is done, like
// InterpretContext.
func (h *Handle) CallContext(ctx context.Context, signature string, args ...any) (any, error) {
	v := h.v
	if err := v.check(); err != nil {
		return nil, err
	}
	if h.h == nil {
		return nil, fmt.Errorf("wren: call on a released handle")
	}
	if n := arity(signature); n != len(args) {
		return nil, fmt.Errorf("wren: %q takes %d arguments, got %d", signature, n, len(args))
	}
	ch, ok := v.callHandles[signature]
	if !ok {
		ch = v.vm.MakeCallHandle(signature)
		v.callHandles[signature] = ch
	}
	// Instances among args get temporary handles; the slots keep them
	// alive during the call.
	defer v.releaseTemps()
	v.vm.EnsureSlots(len(args) + 1)
	v.vm.SetSlotHandle(0, h.h)
	for i, a := range args {
		if err := v.vm.SetSlotGo(i+1, a, v.unwrap); err != nil {
			return nil, fmt.Errorf("wren: argument %d of %s: %w", i+1, signature, err)
		}
	}
	if err := v.run(ctx, func() vm.InterpretResult { return v.vm.Call(ch) }); err != nil {
		return nil, err
	}
	return v.vm.GetSlotGo(0, v.wrapOwned), nil
}

// String describes the handle for debugging.
func (h *Handle) String() string {
	if h.h == nil {
		return "wren.Handle(released)"
	}
	return "wren.Handle"
}

// arity returns the number of parameters in a method signature: the
// underscores in its parameter list. Names can contain underscores too.
func arity(signature string) int {
	i := strings.IndexAny(signature, "([")
	if i < 0 {
		return 0
	}
	return strings.Count(signature[i:], "_")
}
