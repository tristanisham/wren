package wren

import (
	"context"
	"fmt"

	"github.com/tristanisham/wren/internal/vm"
)

// Slots is the low-level API to a VM, the Go counterpart of the slot
// functions of Wren's C API (wrenEnsureSlots, wrenGetSlotDouble,
// wrenSetSlotString, wrenCall and so on). It is optional: everything it does
// can also be done with the Go-focused API (Func, Handle.Call, Variable),
// which converts whole values for you. Slots avoids those conversions and
// copies, and gives access to lists and maps in place.
//
// Slots are numbered from 0. Inside a RawFunc, slot 0 holds the receiver and
// slots 1 and up the arguments, and the result goes in slot 0. Outside one,
// call Ensure first, set the receiver and arguments, and use Call.
//
// Using a slot at or past Count, a value of the wrong type (Float64 on a
// string, say), or a closed VM panics, like an out-of-range slice index.
// A Slots is only a view of the VM's current slots; it may be kept, but what
// it shows changes as the VM runs.
type Slots struct{ v *VM }

// Slots returns the slot API of v (see Slots).
func (v *VM) Slots() *Slots { return &Slots{v} }

// SlotType is the type of the value in a slot.
type SlotType int

// The types a slot can hold. SlotUnknown covers every other object, such as
// instances of classes that are not foreign, classes, functions and fibers.
const (
	SlotBool    = SlotType(vm.TypeBool)
	SlotNumber  = SlotType(vm.TypeNum)
	SlotForeign = SlotType(vm.TypeForeign)
	SlotList    = SlotType(vm.TypeList)
	SlotMap     = SlotType(vm.TypeMap)
	SlotNull    = SlotType(vm.TypeNull)
	SlotString  = SlotType(vm.TypeString)
	SlotUnknown = SlotType(vm.TypeUnknown)
)

// String returns the name of the slot type, such as "bool" or "list".
func (t SlotType) String() string {
	switch t {
	case SlotBool:
		return "bool"
	case SlotNumber:
		return "number"
	case SlotForeign:
		return "foreign"
	case SlotList:
		return "list"
	case SlotMap:
		return "map"
	case SlotNull:
		return "null"
	case SlotString:
		return "string"
	}
	return "unknown"
}

// w checks that the VM is open and that every slot given is in range, and
// returns the engine.
func (s *Slots) w(slots ...int) *vm.VM {
	if s.v.closed {
		panic("wren: Slots used after Close")
	}
	n := s.v.vm.GetSlotCount()
	for _, i := range slots {
		if i < 0 || i >= n {
			panic(fmt.Sprintf("wren: slot %d out of range [0:%d]", i, n))
		}
	}
	return s.v.vm
}

// want panics unless slot holds a value of type t.
func (s *Slots) want(slot int, t SlotType) *vm.VM {
	w := s.w(slot)
	if got := SlotType(w.GetSlotType(slot)); got != t {
		panic(fmt.Sprintf("wren: slot %d holds a %v, not a %v", slot, got, t))
	}
	return w
}

// Count returns the number of slots available.
func (s *Slots) Count() int { return s.w().GetSlotCount() }

// Ensure makes at least n slots available. New slots hold null.
func (s *Slots) Ensure(n int) { s.w().EnsureSlots(n) }

// Type returns the type of the value in slot.
func (s *Slots) Type(slot int) SlotType { return SlotType(s.w(slot).GetSlotType(slot)) }

// Bool returns the bool in slot.
func (s *Slots) Bool(slot int) bool { return s.want(slot, SlotBool).GetSlotBool(slot) }

// SetBool stores b in slot.
func (s *Slots) SetBool(slot int, b bool) { s.w(slot).SetSlotBool(slot, b) }

// Float64 returns the number in slot.
func (s *Slots) Float64(slot int) float64 { return s.want(slot, SlotNumber).GetSlotDouble(slot) }

// SetFloat64 stores the number f in slot.
func (s *Slots) SetFloat64(slot int, f float64) { s.w(slot).SetSlotDouble(slot, f) }

// Number returns the number in slot as T (see FromNumber).
func (s *Slots) Number[T Number](slot int) (T, error) {
	return FromNumber[T](s.Float64(slot))
}

// SetNumber stores x in slot as a number (see ToNumber). On error the slot
// is unchanged.
func (s *Slots) SetNumber[T Number](slot int, x T) error {
	f, err := ToNumber(x)
	if err != nil {
		return err
	}
	s.SetFloat64(slot, f)
	return nil
}

// String returns the string in slot.
func (s *Slots) String(slot int) string { return s.want(slot, SlotString).GetSlotString(slot) }

// SetString stores str in slot.
func (s *Slots) SetString(slot int, str string) { s.w(slot).SetSlotString(slot, str) }

// Bytes returns a copy of the bytes of the string in slot.
func (s *Slots) Bytes(slot int) []byte { return s.want(slot, SlotString).GetSlotBytes(slot) }

// SetBytes stores a string with a copy of b in slot.
func (s *Slots) SetBytes(slot int, b []byte) { s.w(slot).SetSlotBytes(slot, b) }

// SetNull stores null in slot.
func (s *Slots) SetNull(slot int) { s.w(slot).SetSlotNull(slot) }

// NewList stores a new, empty list in slot.
func (s *Slots) NewList(slot int) { s.w(slot).SetSlotNewList(slot) }

// ListCount returns the number of elements of the list in slot.
func (s *Slots) ListCount(slot int) int { return s.want(slot, SlotList).GetListCount(slot) }

// ListElement copies element index of the list in listSlot to dst.
// Negative indexes count from the end.
func (s *Slots) ListElement(listSlot, index, dst int) {
	s.want(listSlot, SlotList)
	s.w(dst).GetListElement(listSlot, index, dst)
}

// SetListElement sets element index of the list in listSlot to the value in
// src. Negative indexes count from the end.
func (s *Slots) SetListElement(listSlot, index, src int) {
	s.want(listSlot, SlotList)
	s.w(src).SetListElement(listSlot, index, src)
}

// InsertInList inserts the value in src into the list in listSlot before
// index; -1 appends.
func (s *Slots) InsertInList(listSlot, index, src int) {
	s.want(listSlot, SlotList)
	s.w(src).InsertInList(listSlot, index, src)
}

// NewMap stores a new, empty map in slot.
func (s *Slots) NewMap(slot int) { s.w(slot).SetSlotNewMap(slot) }

// MapCount returns the number of entries of the map in slot.
func (s *Slots) MapCount(slot int) int { return s.want(slot, SlotMap).GetMapCount(slot) }

// MapContainsKey reports whether the map in mapSlot has the key in keySlot.
func (s *Slots) MapContainsKey(mapSlot, keySlot int) bool {
	s.want(mapSlot, SlotMap)
	return s.w(keySlot).GetMapContainsKey(mapSlot, keySlot)
}

// MapValue copies the value for the key in keySlot of the map in mapSlot to
// dst (null if the key is absent).
func (s *Slots) MapValue(mapSlot, keySlot, dst int) {
	s.want(mapSlot, SlotMap)
	s.w(keySlot, dst).GetMapValue(mapSlot, keySlot, dst)
}

// SetMapValue sets the key in keySlot of the map in mapSlot to the value in
// src.
func (s *Slots) SetMapValue(mapSlot, keySlot, src int) {
	s.want(mapSlot, SlotMap)
	s.w(keySlot, src).SetMapValue(mapSlot, keySlot, src)
}

// RemoveMapValue removes the key in keySlot from the map in mapSlot and
// stores the removed value (or null) in dst.
func (s *Slots) RemoveMapValue(mapSlot, keySlot, dst int) {
	s.want(mapSlot, SlotMap)
	s.w(keySlot, dst).RemoveMapValue(mapSlot, keySlot, dst)
}

// Variable stores the top-level variable name of module in slot.
func (s *Slots) Variable(module, name string, slot int) error {
	w := s.w(slot)
	if !w.HasModule(module) {
		return fmt.Errorf("wren: no module %q", module)
	}
	if !w.HasVariable(module, name) {
		return fmt.Errorf("wren: module %q has no variable %q", module, name)
	}
	w.GetVariable(module, name, slot)
	return nil
}

// Handle returns a new handle to the value in slot. Release it when done
// (Close releases those that remain).
func (s *Slots) Handle(slot int) *Handle {
	return s.v.newHandle(s.w(slot).GetSlotHandle(slot), false)
}

// SetHandle stores the value h refers to in slot.
func (s *Slots) SetHandle(slot int, h *Handle) {
	w := s.w(slot)
	if h == nil || h.h == nil {
		panic("wren: SetHandle with a released handle")
	}
	if h.v != s.v {
		panic("wren: SetHandle with a handle of another VM")
	}
	w.SetSlotHandle(slot, h.h)
}

// Foreign returns the Go value held by the foreign object in slot.
func (s *Slots) Foreign(slot int) any {
	return s.want(slot, SlotForeign).GetSlotForeignValue(slot)
}

// SetNewForeign stores in slot a new instance of the foreign class in
// classSlot, holding value. Neither the Wren constructor nor Class.New runs.
func (s *Slots) SetNewForeign(slot, classSlot int, value any) error {
	w := s.w(slot, classSlot)
	if !w.IsSlotForeignClass(classSlot) {
		return fmt.Errorf("wren: slot %d does not hold a foreign class", classSlot)
	}
	w.SetSlotNewForeignValue(slot, classSlot, value)
	return nil
}

// Go returns the value in slot converted to Go, as for the arguments of a
// Func; objects without a Go form are returned as handles you must release.
func (s *Slots) Go(slot int) any { return s.w(slot).GetSlotGo(slot, s.v.wrapOwned) }

// SetGo converts x to Wren, as for the results of a Func, and stores it in
// slot.
func (s *Slots) SetGo(slot int, x any) error {
	err := s.w(slot).SetSlotGo(slot, x, s.v.unwrap)
	s.v.releaseTemps()
	return err
}

// Abort aborts the current fiber with the value in slot as its error, as
// Fiber.abort does. Use it inside a RawFunc, which should then return nil.
func (s *Slots) Abort(slot int) { s.w(slot).AbortFiber(slot) }

// Call calls the method signature on the receiver in slot 0 with the
// arguments in slots 1 and up, and leaves the result in slot 0. It is the
// slot form of Handle.Call. It cannot be used inside a Func or RawFunc.
func (s *Slots) Call(signature string) error {
	return s.CallContext(context.Background(), signature)
}

// CallContext is Call with a context, as for Handle.CallContext.
func (s *Slots) CallContext(ctx context.Context, signature string) error {
	v := s.v
	if err := v.check(); err != nil {
		return err
	}
	if n, have := arity(signature)+1, v.vm.GetSlotCount(); have < n {
		return fmt.Errorf("wren: %q needs %d slots (receiver and arguments), have %d", signature, n, have)
	}
	ch, ok := v.callHandles[signature]
	if !ok {
		ch = v.vm.MakeCallHandle(signature)
		v.callHandles[signature] = ch
	}
	return v.run(ctx, func() vm.InterpretResult { return v.vm.Call(ch) })
}
