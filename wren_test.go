package wren_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"sort"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/tristanisham/wren"
)

func newVM(t *testing.T, opts ...wren.Option) (*wren.VM, *bytes.Buffer) {
	t.Helper()
	var out bytes.Buffer
	v := wren.New(append([]wren.Option{wren.WithOutput(&out)}, opts...)...)
	t.Cleanup(func() { v.Close() })
	return v, &out
}

func TestOutput(t *testing.T) {
	v, out := newVM(t)
	if err := v.Interpret("main", `System.print("a\0b")
System.write(1 + 2)`); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "a\x00b\n3"; got != want {
		t.Errorf("output %q, want %q", got, want)
	}
}

func TestCompileError(t *testing.T) {
	v, _ := newVM(t)
	err := v.Interpret("main", "var x = 1\nvar y = )\nvar z = (")
	var ce *wren.CompileError
	if !errors.As(err, &ce) {
		t.Fatalf("got %T %v, want *CompileError", err, err)
	}
	// Like the C implementation, the compiler reports every error it finds.
	if len(ce.Diagnostics) != 3 {
		t.Fatalf("diagnostics %v, want 3", ce.Diagnostics)
	}
	d := ce.Diagnostics[0]
	if d.Module != "main" || d.Line != 2 || d.Message != "Error at ')': Expected expression." {
		t.Errorf("first diagnostic %+v", d)
	}
	if !strings.HasPrefix(err.Error(), "main:2: Error at ')'") {
		t.Errorf("Error() = %q", err.Error())
	}
}

func TestRuntimeError(t *testing.T) {
	v, _ := newVM(t)
	err := v.Interpret("main", `class Foo {
  static bar() { [1, 2][5] }
}
Foo.bar()`)
	var re *wren.RuntimeError
	if !errors.As(err, &re) {
		t.Fatalf("got %T %v, want *RuntimeError", err, err)
	}
	want := []wren.Frame{{"main", 2, "bar()"}, {"main", 4, "(script)"}}
	if re.Message != "Subscript out of bounds." || !reflect.DeepEqual(re.Stack, want) {
		t.Errorf("got %q %+v", re.Message, re.Stack)
	}
	if err.Error() != "main:2: Subscript out of bounds." {
		t.Errorf("Error() = %q", err.Error())
	}
	// The VM stays usable.
	if err := v.Interpret("main", "var ok = true"); err != nil {
		t.Fatal(err)
	}
}

var errBoom = errors.New("boom")

func TestFuncs(t *testing.T) {
	v, out := newVM(t)
	err := v.Define("main", "Math2", wren.Class{Methods: map[string]wren.Func{
		"static add(_,_)": func(args []any) (any, error) {
			return args[1].(float64) + args[2].(float64), nil
		},
		"static fail()":  func(args []any) (any, error) { return nil, errBoom },
		"static echo(_)": func(args []any) (any, error) { return args[1], nil },
		"static bad()":   func(args []any) (any, error) { return struct{}{}, nil },
	}})
	if err != nil {
		t.Fatal(err)
	}
	err = v.Interpret("main", `class Math2 {
  foreign static add(a, b)
  foreign static fail()
  foreign static echo(x)
  foreign static bad()
}
System.print(Math2.add(2, 3))
System.print(Math2.echo([1, "two", {"k": [null, true]}]))
var e = Fiber.new { Math2.fail() }.try()
System.print("caught " + e)
var e2 = Fiber.new { Math2.bad() }.try()
System.print(e2)
Math2.fail()`)
	if got := out.String(); got != "5\n[1, two, {k: [null, true]}]\ncaught boom\ncannot convert struct {} to a Wren value\n" {
		t.Errorf("output %q", got)
	}
	var re *wren.RuntimeError
	if !errors.As(err, &re) || re.Message != "boom" {
		t.Fatalf("got %v", err)
	}
	if !errors.Is(err, errBoom) {
		t.Errorf("error does not wrap the Func's error: %v", err)
	}
}

type point struct{ x, y float64 }

func TestForeignClass(t *testing.T) {
	var finalized []float64
	v, out := newVM(t)
	err := v.Define("main", "Point", wren.Class{
		New: func(args []any) (any, error) {
			x, ok1 := args[0].(float64)
			y, ok2 := args[1].(float64)
			if !ok1 || !ok2 {
				return nil, errors.New("Point needs two numbers")
			}
			return &point{x, y}, nil
		},
		Finalize: func(value any) { finalized = append(finalized, value.(*point).x) },
		Methods: map[string]wren.Func{
			"x": func(args []any) (any, error) { return args[0].(*point).x, nil },
			"x=(_)": func(args []any) (any, error) {
				args[0].(*point).x = args[1].(float64)
				return args[1], nil
			},
			"+(_)": func(args []any) (any, error) {
				a, b := args[0].(*point), args[1].(*point)
				return wren.Instance("main", "Point", &point{a.x + b.x, a.y + b.y}), nil
			},
			"toString": func(args []any) (any, error) {
				p := args[0].(*point)
				return fmt.Sprintf("(%g, %g)", p.x, p.y), nil
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	err = v.Interpret("main", `foreign class Point {
  construct new(x, y) {}
  foreign x
  foreign x=(value)
  foreign +(other)
  foreign toString
}
var p = Point.new(1, 2)
p.x = 10
System.print(p + Point.new(5, 5))
System.print(p.x)
System.print(Fiber.new { Point.new("a", 1) }.try())
Point.new(99, 0)
`)
	if err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "(15, 7)\n10\nPoint needs two numbers\n" {
		t.Errorf("output %q", got)
	}
	// p is the Go value in a variable.
	pv, err := v.Variable("main", "p")
	if err != nil || pv.(*point).x != 10 {
		t.Errorf("Variable p = %v, %v", pv, err)
	}
	v.CollectGarbage()
	// The temporaries (5,5), (15,7) and (99,0) are unreachable; p is not.
	sort.Float64s(finalized)
	if fmt.Sprint(finalized) != "[5 15 99]" {
		t.Errorf("finalized %v", finalized)
	}
	v.Close()
	if len(finalized) != 4 || finalized[3] != 10 {
		t.Errorf("after Close, finalized %v", finalized)
	}
}

func TestCall(t *testing.T) {
	v, _ := newVM(t)
	err := v.Interpret("main", `class Counter {
  construct new(n) { _n = n }
  add(k) { _n = _n + k }
  n { _n }
  data { [_n, "x", {1: 2}] }
  static fail() { Fiber.abort("nope") }
}`)
	if err != nil {
		t.Fatal(err)
	}
	cls, err := v.Lookup("main", "Counter")
	if err != nil {
		t.Fatal(err)
	}
	defer cls.Release()
	c, err := cls.Call("new(_)", 5)
	if err != nil {
		t.Fatal(err)
	}
	counter := c.(*wren.Handle)
	defer counter.Release()
	if _, err := counter.Call("add(_)", int64(3)); err != nil {
		t.Fatal(err)
	}
	if n, err := counter.Call("n"); n != 8.0 || err != nil {
		t.Errorf("n = %v, %v", n, err)
	}
	d, err := counter.Call("data")
	if !reflect.DeepEqual(d, []any{8.0, "x", map[any]any{1.0: 2.0}}) || err != nil {
		t.Errorf("data = %#v, %v", d, err)
	}
	if _, err := counter.Call("add(_)"); err == nil {
		t.Error("wrong argument count accepted")
	}
	if _, err := counter.Call("missing"); err == nil || !strings.Contains(err.Error(), "Counter does not implement 'missing'") {
		t.Errorf("missing method: %v", err)
	}
	if _, err := cls.Call("fail()"); err == nil || err.Error() != "main:6: nope" {
		t.Errorf("fail: %v", err)
	}
	if _, err := v.Lookup("main", "Nope"); err == nil {
		t.Error("Lookup of a missing variable succeeded")
	}
}

func TestConversions(t *testing.T) {
	v, _ := newVM(t)
	if err := v.Interpret("main", `class Id {
  static of(x) { x }
}
var cyc = [1]
cyc.add(cyc)
var r = 1..3`); err != nil {
		t.Fatal(err)
	}
	id, _ := v.Lookup("main", "Id")
	for _, tc := range []struct{ in, want any }{
		{nil, nil},
		{true, true},
		{int8(-3), -3.0},
		{uint64(7), 7.0},
		{float32(0.5), 0.5},
		{"héllo", "héllo"},
		{[]byte("raw"), "raw"},
		{[]int{1, 2}, []any{1.0, 2.0}},
		{[2]string{"a", "b"}, []any{"a", "b"}},
		{map[string]int{"a": 1}, map[any]any{"a": 1.0}},
		{[]any{[]any{}, map[string]any{}}, []any{[]any{}, map[any]any{}}},
	} {
		got, err := id.Call("of(_)", tc.in)
		if err != nil || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("of(%#v) = %#v, %v; want %#v", tc.in, got, err, tc.want)
		}
	}
	if _, err := id.Call("of(_)", struct{}{}); err == nil {
		t.Error("struct accepted")
	}
	if _, err := id.Call("of(_)", map[any]int{[2]int{}: 1}); err == nil {
		t.Error("list map key accepted")
	}
	goCyc := []any{1}
	goCyc = append(goCyc, nil)
	goCyc[1] = goCyc
	if _, err := id.Call("of(_)", goCyc); err == nil || !strings.Contains(err.Error(), "deep") {
		t.Errorf("cyclic Go value: %v", err)
	}
	cyc, err := v.Variable("main", "cyc")
	if err != nil {
		t.Fatal(err)
	}
	s := cyc.([]any)
	if s[0] != 1.0 || reflect.ValueOf(s[1]).Pointer() != reflect.ValueOf(s).Pointer() {
		t.Errorf("cyclic list converted to %v", s[0])
	}
	r, err := v.Variable("main", "r")
	if _, ok := r.(*wren.Handle); !ok || err != nil {
		t.Errorf("range converted to %T, %v", r, err)
	}
	// A handle to a range is a valid map key.
	m, err := id.Call("of(_)", map[any]any{r: "range"})
	if err != nil || len(m.(map[any]any)) != 1 {
		t.Errorf("range key: %v %v", m, err)
	}
}

func TestHandleArguments(t *testing.T) {
	v, out := newVM(t)
	var kept, dropped *wren.Handle
	err := v.Define("main", "Store", wren.Class{Methods: map[string]wren.Func{
		"static keep(_)": func(args []any) (any, error) {
			kept = args[1].(*wren.Handle).Retain()
			return nil, nil
		},
		"static drop(_)": func(args []any) (any, error) {
			dropped = args[1].(*wren.Handle)
			return nil, nil
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err := v.Interpret("main", `class Store {
  foreign static keep(fn)
  foreign static drop(fn)
}
Store.keep(Fn.new { |x| System.print("called with %(x)") })
Store.drop(Fn.new { })`); err != nil {
		t.Fatal(err)
	}
	if _, err := kept.Call("call(_)", "kept"); err != nil {
		t.Fatal(err)
	}
	if out.String() != "called with kept\n" {
		t.Errorf("output %q", out.String())
	}
	if _, err := dropped.Call("call()"); err == nil {
		t.Error("call on a released argument handle succeeded")
	}
}

func TestReentrant(t *testing.T) {
	v, _ := newVM(t)
	var inner error
	v.Define("main", "R", wren.Class{Methods: map[string]wren.Func{
		"static run()": func(args []any) (any, error) {
			inner = v.Interpret("main", "1")
			return nil, nil
		},
	}})
	if err := v.Interpret("main", "class R {\n foreign static run()\n}\nR.run()"); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(inner, wren.ErrReentrant) {
		t.Errorf("inner Interpret: %v", inner)
	}
}

func TestContext(t *testing.T) {
	v, _ := newVM(t)
	for _, src := range []string{
		"while (true) {}",
		// Recursion without loops.
		"class F {\n static f(n) { f(n + 1) + f(n + 1) }\n}\nF.f(0)",
		// Code that tries to swallow the interruption.
		"while (true) {\n  Fiber.new {\n    while (true) {}\n  }.try()\n}",
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		start := time.Now()
		err := v.InterpretContext(ctx, "main", src)
		cancel()
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("%q: got %v, want deadline exceeded", src, err)
		}
		if d := time.Since(start); d > 5*time.Second {
			t.Errorf("%q: took %v", src, d)
		}
	}
	// The VM works normally afterwards.
	if err := v.Interpret("main", "var i = 0\nwhile (i < 1000) i = i + 1"); err != nil {
		t.Fatal(err)
	}
	// An already cancelled context runs nothing.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := v.InterpretContext(ctx, "main", "System.print(1)"); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled context: %v", err)
	}
}

func TestModules(t *testing.T) {
	fsys := fstest.MapFS{
		"lib/util.wren": {Data: []byte(`import "./helper" for Helper
class Util {
  static twice(x) { Helper.add(x, x) }
}`)},
		"lib/helper.wren": {Data: []byte(`class Helper {
  static add(a, b) { a + b }
}`)},
		"broken.wren": {Data: []byte("var = 1")},
	}
	v, out := newVM(t, wren.WithModules(fsys))
	if err := v.Interpret("main", `import "lib/util" for Util
import "random" for Random
System.print(Util.twice(21))`); err != nil {
		t.Fatal(err)
	}
	if out.String() != "42\n" {
		t.Errorf("output %q", out.String())
	}
	err := v.Interpret("main", `import "missing"`)
	if !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), "Could not load module 'missing'.") {
		t.Errorf("missing module: %v", err)
	}
	err = v.Interpret("main", `import "broken"`)
	var ce *wren.CompileError
	if !errors.As(err, &ce) || ce.Diagnostics[0].Module != "broken" {
		t.Errorf("broken module: %v", err)
	}
}

func TestClosed(t *testing.T) {
	v := wren.New()
	h, err := func() (*wren.Handle, error) {
		v.Interpret("main", "class A {}")
		return v.Lookup("main", "A")
	}()
	if err != nil {
		t.Fatal(err)
	}
	if err := v.Close(); err != nil {
		t.Fatal(err)
	}
	if err := v.Close(); err != nil {
		t.Errorf("second Close: %v", err)
	}
	if err := v.Interpret("main", "1"); !errors.Is(err, wren.ErrClosed) {
		t.Errorf("Interpret after Close: %v", err)
	}
	if _, err := h.Call("toString"); err == nil {
		t.Error("Call after Close succeeded")
	}
}

func TestInstanceArgument(t *testing.T) {
	v, _ := newVM(t)
	err := v.Define("main", "Box", wren.Class{
		New: func(args []any) (any, error) { return args[0], nil },
		Methods: map[string]wren.Func{
			"value": func(args []any) (any, error) { return args[0], nil },
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := v.Interpret("main", `foreign class Box {
  construct new(v) {}
  foreign value
}
class Util {
  static unbox_it(b) { b.value }
  static same(b) { b }
}`); err != nil {
		t.Fatal(err)
	}
	util, _ := v.Lookup("main", "Util")
	if got, err := util.Call("unbox_it(_)", wren.Instance("main", "Box", "hello")); got != "hello" || err != nil {
		t.Errorf("unbox_it = %v, %v", got, err)
	}
	// A foreign object comes back to Go as its value.
	if got, err := util.Call("same(_)", wren.Instance("main", "Box", 42)); got != 42 || err != nil {
		t.Errorf("same = %#v, %v", got, err)
	}
	if _, err := util.Call("same(_)", wren.Instance("main", "Nope", 1)); err == nil {
		t.Error("Instance of a missing class accepted")
	}
	if n := wren.LiveHandles(v); n != 1 { // util
		t.Errorf("%d live handles after the calls, want 1", n)
	}
}

func TestNewWithContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var out bytes.Buffer
	v := wren.NewWithContext(ctx, wren.WithOutput(&out))
	defer v.Close()
	if v.Context() != ctx {
		t.Error("Context() is not the VM's context")
	}

	// Code runs normally while the context is live.
	if err := v.Interpret("main", "class A {\n static f() { 1 }\n}\nSystem.print(\"live\")"); err != nil {
		t.Fatal(err)
	}

	// Cancelling the VM's context stops running code, with no per-call context.
	time.AfterFunc(20*time.Millisecond, cancel)
	err := v.Interpret("main", "while (true) {}")
	var re *wren.RuntimeError
	if !errors.As(err, &re) || !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want a RuntimeError wrapping context.Canceled", err)
	}

	// Afterwards nothing more runs.
	if err := v.Interpret("main", `System.print("ran")`); !errors.Is(err, context.Canceled) {
		t.Errorf("Interpret after cancel: %v", err)
	}
	a, err := v.Lookup("main", "A") // does not run code
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.Call("f()"); !errors.Is(err, context.Canceled) {
		t.Errorf("Call after cancel: %v", err)
	}
	if out.String() != "live\n" {
		t.Errorf("output %q", out.String())
	}
}

func TestNewWithContextAndCallContext(t *testing.T) {
	// The per-call context ends first.
	vmCtx, cancelVM := context.WithCancel(context.Background())
	defer cancelVM()
	v2 := wren.NewWithContext(vmCtx)
	defer v2.Close()
	callCtx, cancelCall := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancelCall()
	if err := v2.InterpretContext(callCtx, "main", "while (true) {}"); !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		t.Errorf("per-call deadline: %v", err)
	}

	// The VM's context ends first: its error is reported, not the call's.
	vmCtx3, cancel3 := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel3()
	v3 := wren.NewWithContext(vmCtx3)
	defer v3.Close()
	longCtx, cancelLong := context.WithCancel(context.Background())
	defer cancelLong()
	if err := v3.InterpretContext(longCtx, "main", "while (true) {}"); !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		t.Errorf("VM deadline: %v", err)
	}

	// A plain New VM is bound to the background context.
	if wren.New().Context() != context.Background() {
		t.Error("New VM's context is not context.Background()")
	}
}

func TestFuncUsesVMContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	v := wren.NewWithContext(ctx)
	defer v.Close()
	v.Define("main", "Host", wren.Class{Methods: map[string]wren.Func{
		"static block()": func(args []any) (any, error) {
			<-v.Context().Done() // stands in for blocking Go work
			return nil, v.Context().Err()
		},
	}})
	time.AfterFunc(20*time.Millisecond, cancel)
	err := v.Interpret("main", "class Host {\n foreign static block()\n}\nHost.block()")
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
}

func TestNewWithContextNil(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("no panic for a nil context")
		}
	}()
	//lint:ignore SA1012 testing the nil check
	wren.NewWithContext(nil) //nolint:staticcheck
}

func TestPackedCollections(t *testing.T) {
	v, out := newVM(t)
	err := v.Interpret("main", `
var items = [0, 1, 2, 3]
items.swap(0, 3)
System.print(items[-1..0])
var table = {}
for (i in 0...100) table[i] = i * 2
table.remove(45)
var sum = 0
for (entry in table) sum = sum + entry.key + entry.value
System.print(sum)
`)
	if err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "[0, 2, 1, 3]\n14715\n" {
		t.Fatal(got)
	}
	s := v.Slots()
	s.Ensure(3)
	if err := s.Variable("main", "items", 0); err != nil {
		t.Fatal(err)
	}
	if err := s.Variable("main", "table", 1); err != nil {
		t.Fatal(err)
	}
	if m := s.Go(1).(map[any]any); len(m) != 99 || m[float64(99)] != float64(198) {
		t.Fatal(m)
	}
	s.SetString(2, "expanded")
	s.SetListElement(0, -1, 2)
	s.SetFloat64(2, 45)
	s.SetMapValue(1, 2, 0)
	if got := s.Go(1).(map[any]any)[float64(45)]; !reflect.DeepEqual(got, []any{3.0, 1.0, 2.0, "expanded"}) {
		t.Fatal(got)
	}
}

func TestStringAddChain(t *testing.T) {
	v, out := newVM(t)
	err := v.Interpret("main", `
class Names {
  static join(a, b) { a + ":" + b + "!" + a + b + a + b + a + b }
}
System.print(Names.join("a", "b"))
System.print("a" + "b" + "cd".count.toString)
System.print(Fiber.new { Names.join("a", 1) }.try())
`)
	if err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "a:b!ababab\nab2\nRight operand must be a string.\n" {
		t.Fatal(got)
	}
}
