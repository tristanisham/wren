package wren_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/tristanisham/wren"
)

func mustPanic(t *testing.T, what, want string, f func()) {
	t.Helper()
	defer func() {
		t.Helper()
		r := recover()
		if r == nil {
			t.Errorf("%s: no panic", what)
		} else if s, _ := r.(string); !strings.Contains(s, want) {
			t.Errorf("%s: panic %v, want it to mention %q", what, r, want)
		}
	}()
	f()
}

type acc struct{ total float64 }

func TestRawMethods(t *testing.T) {
	v, out := newVM(t)
	var inner error
	err := v.Define("main", "Raw", wren.Class{
		RawNew: func(s *wren.Slots) (any, error) {
			n, err := s.Number[int](1)
			return &acc{float64(n)}, err
		},
		RawMethods: map[string]wren.RawFunc{
			// Sums a list in place, without copying it to Go.
			"static sum(_)": func(s *wren.Slots) error {
				n := s.ListCount(1)
				s.Ensure(3)
				total := 0.0
				for i := range n {
					s.ListElement(1, i, 2)
					if s.Type(2) != wren.SlotNumber {
						return errors.New("sum needs numbers")
					}
					total += s.Float64(2)
				}
				s.SetFloat64(0, total)
				return nil
			},
			// Changes a map in place: Wren sees the change.
			"static tag(_)": func(s *wren.Slots) error {
				s.Ensure(4)
				s.SetString(2, "seen")
				s.SetBool(3, true)
				s.SetMapValue(1, 2, 3)
				s.SetNumber(0, s.MapCount(1))
				return nil
			},
			"static fail(_)": func(s *wren.Slots) error {
				s.Abort(1) // aborts with the argument itself
				return nil
			},
			"static reenter()": func(s *wren.Slots) error {
				inner = s.Call("toString")
				return nil
			},
			"add(_)": func(s *wren.Slots) error {
				a := s.Foreign(0).(*acc)
				a.total += s.Float64(1)
				s.SetFloat64(0, a.total)
				return nil
			},
			"bytes": func(s *wren.Slots) error {
				s.SetBytes(0, []byte("a\x00b"))
				return nil
			},
		},
		Methods: map[string]wren.Func{
			"total": func(args []any) (any, error) { return args[0].(*acc).total, nil },
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	err = v.Interpret("main", `foreign class Raw {
  construct new(start) {}
  foreign static sum(list)
  foreign static tag(map)
  foreign static fail(x)
  foreign static reenter()
  foreign add(x)
  foreign bytes
  foreign total
}
System.print(Raw.sum([1, 2, 3.5]))
System.print(Fiber.new { Raw.sum([1, "x"]) }.try())
var m = {"a": 1}
System.print(Raw.tag(m))
System.print(m["seen"])
System.print(Fiber.new { Raw.fail([1, 2]) }.try())
var r = Raw.new(10)
r.add(5)
System.print(r.total)
System.print(r.bytes.bytes.toList)
Raw.reenter()
`)
	if err != nil {
		t.Fatal(err)
	}
	want := "6.5\nsum needs numbers\n2\ntrue\n[1, 2]\n15\n[97, 0, 98]\n"
	if out.String() != want {
		t.Errorf("output %q, want %q", out.String(), want)
	}
	if !errors.Is(inner, wren.ErrReentrant) {
		t.Errorf("Call inside a RawFunc: %v", inner)
	}
}

func TestSlotsCall(t *testing.T) {
	v, _ := newVM(t)
	if err := v.Interpret("main", `class Calc {
  static add(a, b) { a + b }
  static fail() { Fiber.abort("no") }
}
class Plain {}`); err != nil {
		t.Fatal(err)
	}
	s := v.Slots()
	s.Ensure(3)
	if err := s.Variable("main", "Calc", 0); err != nil {
		t.Fatal(err)
	}
	s.SetNumber(1, 2)
	s.SetNumber(2, uint8(3))
	if err := s.Call("add(_,_)"); err != nil {
		t.Fatal(err)
	}
	if n, err := s.Number[int](0); n != 5 || err != nil {
		t.Errorf("add = %v, %v", n, err)
	}

	// A runtime error is returned as usual.
	s.Ensure(1)
	s.Variable("main", "Calc", 0)
	if err := s.Call("fail()"); err == nil || err.Error() != "main:3: no" {
		t.Errorf("fail(): %v", err)
	}

	// Too few slots for the signature.
	if err := s.Call("add(_,_)"); err == nil {
		t.Error("Call with too few slots succeeded")
	}

	// Handles move between the two APIs.
	s.Ensure(2)
	s.Variable("main", "Calc", 0)
	calc := s.Handle(0)
	defer calc.Release()
	if n, err := calc.CallNumber[int]("add(_,_)", 20, 22); n != 42 || err != nil {
		t.Errorf("CallNumber = %v, %v", n, err)
	}
	s.Ensure(2)
	s.SetHandle(0, calc)
	s.NewList(1)
	if got := s.Go(1); len(got.([]any)) != 0 {
		t.Errorf("Go(new list) = %v", got)
	}
	if err := s.SetGo(1, map[string]any{"k": []int{1}}); err != nil {
		t.Fatal(err)
	}
	if s.Type(1) != wren.SlotMap || s.MapCount(1) != 1 {
		t.Errorf("SetGo map: %v %v", s.Type(1), s.MapCount(1))
	}
	if err := s.SetNumber(1, int64(1)<<53+1); !errors.Is(err, wren.ErrNotRepresentable) {
		t.Errorf("SetNumber 2^53+1: %v", err)
	}

	// Not a foreign class.
	s.Ensure(2)
	s.Variable("main", "Plain", 1)
	if err := s.SetNewForeign(0, 1, 1); err == nil {
		t.Error("SetNewForeign with a plain class succeeded")
	}

	// Misuse panics.
	n := s.Count()
	mustPanic(t, "slot past Count", "out of range", func() { s.Float64(n) })
	mustPanic(t, "negative slot", "out of range", func() { s.SetNull(-1) })
	s.SetString(0, "text")
	mustPanic(t, "wrong type", "holds a string, not a number", func() { s.Float64(0) })
	mustPanic(t, "list op on a string", "not a list", func() { s.ListCount(0) })
}

func TestDefineRawConflicts(t *testing.T) {
	v, _ := newVM(t)
	f := func(args []any) (any, error) { return nil, nil }
	r := func(s *wren.Slots) error { return nil }
	nf := func(args []any) (any, error) { return 1, nil }
	rn := func(s *wren.Slots) (any, error) { return 1, nil }
	if err := v.Define("main", "A", wren.Class{New: nf, RawNew: rn}); err == nil {
		t.Error("New and RawNew accepted together")
	}
	if err := v.Define("main", "B", wren.Class{
		Methods:    map[string]wren.Func{"x": f},
		RawMethods: map[string]wren.RawFunc{"x": r},
	}); err == nil {
		t.Error("the same signature accepted in Methods and RawMethods")
	}
	if err := v.Define("main", "C", wren.Class{
		Methods:    map[string]wren.Func{"static x": f},
		RawMethods: map[string]wren.RawFunc{"x": r},
	}); err != nil {
		t.Errorf("static and instance x: %v", err)
	}
}

func TestSlotsAfterClose(t *testing.T) {
	v := wren.New()
	s := v.Slots()
	v.Close()
	mustPanic(t, "after Close", "after Close", func() { s.Ensure(1) })
}
