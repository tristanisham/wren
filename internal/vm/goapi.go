package vm

// Additions to the C-style API for the idiomatic package github.com/tristanisham/wren.
// None of these exist in the C implementation.

import (
	"fmt"
	"reflect"
)

// SetSlotNewForeignValue creates a new instance of the foreign class stored
// in classSlot that holds the Go value v (and no byte storage), and stores it
// in slot. Use it in place of SetSlotNewForeign.
func (vm *VM) SetSlotNewForeignValue(slot, classSlot int, v any) {
	vm.SetSlotNewForeign(slot, classSlot, 0)
	vm.slot(slot).asForeign().value = v
}

// GetSlotForeignValue returns the Go value held by the foreign object in
// slot (nil for one created by SetSlotNewForeign).
func (vm *VM) GetSlotForeignValue(slot int) any {
	return vm.slot(slot).asForeign().value
}

// Interrupt asks the VM to stop running Wren code. It may be called from any
// goroutine. The next time the running code loops or calls a method
// implemented in Wren, the current fiber aborts with a runtime error whose
// message is message. The request stays in effect, so code that catches the
// error with Fiber.try is interrupted again, until ClearInterrupt is called.
func (vm *VM) Interrupt(message string) {
	vm.interrupt.Store(&message)
}

// ClearInterrupt withdraws a request made with Interrupt.
func (vm *VM) ClearInterrupt() {
	vm.interrupt.Store(nil)
}

// interrupted reports whether Interrupt was called, and if so sets the
// current fiber's error.
func (vm *VM) interrupted(fiber *ObjFiber) bool {
	msg := vm.interrupt.Load()
	if msg == nil {
		return false
	}
	fiber.error = newStringVal(vm, *msg)
	return true
}

// isValidKey reports whether v can be used as a map key.
func isValidKey(v Value) bool {
	return v.isBool() || v.isClass() || v.isNull() || v.isNum() || v.isRange() || v.isString()
}

// GetSlotGo converts the value in slot to Go: null to nil, booleans to bool,
// numbers to float64, strings to string, lists to []any, maps to
// map[any]any, and instances of foreign classes made with
// SetSlotNewForeignValue to the Go value they hold. Lists and maps are
// copied, recursively. Any other object (instances, classes, functions,
// fibers, ranges) is passed to wrap as a new handle, and the result of wrap
// is used.
func (vm *VM) GetSlotGo(slot int, wrap func(*Handle) any) any {
	c := toGo{vm: vm, wrap: wrap, lists: map[*ObjList][]any{}, maps: map[*ObjMap]map[any]any{}}
	return c.value(*vm.slot(slot))
}

type toGo struct {
	vm    *VM
	wrap  func(*Handle) any
	lists map[*ObjList][]any
	maps  map[*ObjMap]map[any]any
}

func (c *toGo) value(v Value) any {
	switch {
	case v.isNull():
		return nil
	case v.isBool():
		return v.asBool()
	case v.isNum():
		return v.asNum()
	case v.isString():
		return v.asCString()
	case v.isList():
		list := v.asList()
		if s, ok := c.lists[list]; ok {
			return s
		}
		s := make([]any, len(list.elements))
		c.lists[list] = s
		for i, e := range list.elements {
			s[i] = c.value(e)
		}
		return s
	case v.isMap():
		m := v.asMap()
		if gm, ok := c.maps[m]; ok {
			return gm
		}
		gm := make(map[any]any, m.count)
		c.maps[m] = gm
		for _, e := range m.entries {
			if e.key.isUndefined() {
				continue
			}
			gm[c.value(e.key)] = c.value(e.value)
		}
		return gm
	case v.isForeign() && v.asForeign().value != nil:
		return v.asForeign().value
	}
	return c.wrap(c.vm.makeHandle(v))
}

// SetSlotGo converts v to a Wren value and stores it in slot. It accepts nil,
// bool, all integer and floating-point types (as numbers), string, []byte (as
// a string), slices and arrays (as lists), maps (as maps; keys must convert
// to null, booleans, numbers, strings, ranges or classes) and values for
// which unwrap reports ok, using the handle it returns. It returns an error
// for anything else, or the error unwrap returns.
func (vm *VM) SetSlotGo(slot int, v any, unwrap func(any) (h *Handle, ok bool, err error)) error {
	c := fromGo{vm: vm, unwrap: unwrap}
	val, err := c.value(v, 0)
	if err != nil {
		return err
	}
	*vm.slot(slot) = val
	return nil
}

type fromGo struct {
	vm     *VM
	unwrap func(any) (*Handle, bool, error)
}

const maxGoDepth = 1000

func (c *fromGo) value(v any, depth int) (Value, error) {
	if depth > maxGoDepth {
		return nullVal, fmt.Errorf("value nested more than %d levels deep (cyclic?)", maxGoDepth)
	}
	if c.unwrap != nil {
		if h, ok, err := c.unwrap(v); err != nil {
			return nullVal, err
		} else if ok {
			return h.value, nil
		}
	}
	switch x := v.(type) {
	case nil:
		return nullVal, nil
	case bool:
		return boolVal(x), nil
	case float64:
		return numVal(x), nil
	case int:
		return numVal(float64(x)), nil
	case string:
		return newStringVal(c.vm, x), nil
	case []byte:
		return newStringVal(c.vm, string(x)), nil
	case []any:
		list := newList(c.vm, len(x))
		for i, e := range x {
			ev, err := c.value(e, depth+1)
			if err != nil {
				return nullVal, err
			}
			list.elements[i] = ev
		}
		return objVal(list), nil
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Bool:
		return boolVal(rv.Bool()), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return numVal(float64(rv.Int())), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return numVal(float64(rv.Uint())), nil
	case reflect.Float32, reflect.Float64:
		return numVal(rv.Float()), nil
	case reflect.String:
		return newStringVal(c.vm, rv.String()), nil
	case reflect.Slice, reflect.Array:
		if rv.Kind() == reflect.Slice && rv.IsNil() {
			return nullVal, nil
		}
		list := newList(c.vm, rv.Len())
		for i := range rv.Len() {
			ev, err := c.value(rv.Index(i).Interface(), depth+1)
			if err != nil {
				return nullVal, err
			}
			list.elements[i] = ev
		}
		return objVal(list), nil
	case reflect.Map:
		if rv.IsNil() {
			return nullVal, nil
		}
		m := newMap(c.vm)
		it := rv.MapRange()
		for it.Next() {
			k, err := c.value(it.Key().Interface(), depth+1)
			if err != nil {
				return nullVal, err
			}
			if !isValidKey(k) {
				return nullVal, fmt.Errorf("map key %v (%T) is not a valid Wren map key", it.Key(), it.Key().Interface())
			}
			ev, err := c.value(it.Value().Interface(), depth+1)
			if err != nil {
				return nullVal, err
			}
			mapSet(c.vm, m, k, ev)
		}
		return objVal(m), nil
	}
	return nullVal, fmt.Errorf("cannot convert %T to a Wren value", v)
}
