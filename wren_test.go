package wren

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

func openVM(t *testing.T, config Config) *VM {
	t.Helper()
	vm, err := New(config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := vm.Close(); err != nil {
			t.Error(err)
		}
	})
	return vm
}

func TestModulesAndValues(t *testing.T) {
	var out strings.Builder
	files := fstest.MapFS{"scripts/math.wren": {Data: []byte("var Answer = 42")}}
	vm := openVM(t, Config{Output: &out, LoadModule: FSLoader(files), ResolveModule: ResolveRelative})
	if err := vm.Run("scripts/main", `
import "./math" for Answer
var Text = "foo\0bar"
var Enabled = true
var Missing = null
System.print(Answer)
`); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "42\n" {
		t.Fatalf("output = %q, want 42", got)
	}
	checks := map[string]Value{"Answer": Number(42), "Text": String("foo\x00bar"), "Enabled": Bool(true), "Missing": nil}
	for name, want := range checks {
		got, err := vm.Get("scripts/main", name)
		if err != nil || got != want {
			t.Errorf("Get(%q) = %#v, %v; want %#v", name, got, err, want)
		}
	}
	if _, err := vm.Get("not-loaded", "Foo"); !errors.Is(err, ErrUndefined) {
		t.Errorf("undefined module: %v", err)
	}
	if _, err := vm.Get("scripts/main", "Foo"); !errors.Is(err, ErrUndefined) {
		t.Errorf("undefined variable: %v", err)
	}
}

func TestCallsAndReferenceLifetime(t *testing.T) {
	vm := openVM(t, Config{})
	if err := vm.Run("main", `
class Greeter {
  static join(a, b) { a + b }
  static thing { ["A", 42, true] }
}
`); err != nil {
		t.Fatal(err)
	}
	v, err := vm.Get("main", "Greeter")
	if err != nil {
		t.Fatal(err)
	}
	cls := v.(*Reference)
	got, err := vm.Invoke(cls, "join", String("a\x00"), String("b"))
	if err != nil || got != String("a\x00b") {
		t.Fatalf("call = %#v, %v", got, err)
	}
	list, err := vm.Property(cls, "thing")
	if err != nil {
		t.Fatal(err)
	}
	got, err = vm.Call(list, "[_]", Number(1))
	if err != nil || got != Number(42) {
		t.Fatalf("index = %#v, %v", got, err)
	}
	if _, err := vm.Call(cls, "join(_,_)"); err == nil {
		t.Fatal("expected an incorrect argument count error")
	}
	other := openVM(t, Config{})
	if _, err := other.Call(cls, "thing"); !errors.Is(err, ErrReference) {
		t.Fatalf("foreign reference: %v", err)
	}
	if err := cls.Close(); err != nil {
		t.Fatal(err)
	}
	if err := cls.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.Call(cls, "thing"); !errors.Is(err, ErrReference) {
		t.Fatalf("closed reference: %v", err)
	}
	if err := vm.Close(); err != nil {
		t.Fatal(err)
	}
	if err := list.(*Reference).Close(); err != nil {
		t.Fatal(err)
	}
	if err := vm.Run("main", ""); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed VM: %v", err)
	}
}

func TestForeign(t *testing.T) {
	var vm *VM
	var out strings.Builder
	var borrowed *Reference
	config := Config{Output: &out, Foreign: map[ForeignMethod]HostFunc{
		{Module: "main", Class: "Host", Static: true, Signature: "double(_)"}: func(receiver Value, args []Value) (Value, error) {
			if err := vm.Run("reentrant", ""); !errors.Is(err, ErrBusy) {
				t.Errorf("nested Run() = %v", err)
			}
			borrowed = receiver.(*Reference)
			return 2 * args[0].(Number), nil
		},
		{Module: "main", Class: "Host", Static: true, Signature: "bad"}: func(Value, []Value) (Value, error) {
			return nil, errors.New("host said no")
		},
	}}
	vm = openVM(t, config)
	if err := vm.Run("main", `
class Host {
  foreign static double(n)
  foreign static bad
}

System.print(Host.double(21))
System.print(Fiber.new { Host.bad }.try())
`); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "42\nhost said no\n" {
		t.Fatalf("output = %q", got)
	}
	if borrowed == nil {
		t.Fatal("missing borrowed reference")
	}
	if _, err := vm.Call(borrowed, "bad"); !errors.Is(err, ErrReference) {
		t.Fatalf("borrowed reference should expire: %v", err)
	}
}

type shortWriter struct{}

func (shortWriter) Write([]byte) (int, error) { return 0, nil }

func TestDiagnosticsAndHostErrors(t *testing.T) {
	vm := openVM(t, Config{})
	var compile *ScriptError
	if err := vm.Run("broken", "var a = );"); !errors.Is(err, ErrCompile) || !errors.As(err, &compile) {
		t.Fatalf("compile error: %v", err)
	}
	if len(compile.Diagnostics) == 0 || compile.Diagnostics[0].Module != "broken" || compile.Diagnostics[0].Line != 1 {
		t.Fatalf("compile diagnostics: %+v", compile.Diagnostics)
	}
	err := vm.Run("runtime", `Fiber.abort("oh no")`)
	if !errors.Is(err, ErrRuntime) || !strings.Contains(err.Error(), "oh no") {
		t.Fatalf("runtime diagnostic: %v", err)
	}
	if compile.Diagnostics[0].Module != "broken" {
		t.Fatal("later run modified prior diagnostics")
	}
	vm = openVM(t, Config{Output: shortWriter{}})
	if err := vm.Run("main", "System.print(42)"); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("short write: %v", err)
	}
	sentinel := errors.New("reader failed")
	vm = openVM(t, Config{LoadModule: func(string) (string, error) { return "", sentinel }})
	if err := vm.Run("main", `import "broken"`); !errors.Is(err, ErrRuntime) || !errors.Is(err, sentinel) {
		t.Fatalf("loader failed: %v", err)
	}
	vm = openVM(t, Config{
		ResolveModule: ResolveRelative,
		LoadModule: func(name string) (string, error) {
			t.Errorf("rejected module reached the loader: %q", name)
			return "System.print(1)", nil
		},
	})
	if err := vm.Run("main", `import "../outside"`); !errors.Is(err, ErrRuntime) || !errors.Is(err, fs.ErrInvalid) {
		t.Fatalf("invalid relative import: %v", err)
	}
}

func TestModulePaths(t *testing.T) {
	for _, name := range []string{".", "../outside", "/absolute", "dir/../outside", "dir\\file", "x\x00y"} {
		loader := FSLoader(fstest.MapFS{})
		if _, err := loader(name); !errors.Is(err, fs.ErrInvalid) {
			t.Errorf("FSLoader(%q): %v", name, err)
		}
	}
	got, err := ResolveRelative("scripts/deep/main.wren", "../math")
	if err != nil || got != "scripts/math" {
		t.Fatalf("resolved %q, %v", got, err)
	}
}

func TestSignatureArity(t *testing.T) {
	for s, n := range map[string]int{"name": 0, "go()": 0, "sum(_,_)": 2, "name=(_)": 1, "[_,_]": 2, "[_]=(_)": 2, "-": 0, "-(_)": 1} {
		if got, ok := signatureArity(s); !ok || got != n {
			t.Errorf("%q = %d, %v; want %d, true", s, got, ok, n)
		}
	}
	for _, s := range []string{"", "foo(", "foo(_,_", "foo(,)", "[_]=(_,_)", "foo(_)()", "bar(hello)", "[_][]"} {
		if _, ok := signatureArity(s); ok {
			t.Errorf("accepted %q", s)
		}
	}
}

func Example() {
	vm, err := New(Config{Output: io.Discard})
	if err != nil {
		panic(err)
	}
	defer vm.Close()
	if err := vm.Run("main", "var Answer = 6 * 7"); err != nil {
		panic(err)
	}
	answer, err := vm.Get("main", "Answer")
	if err != nil {
		panic(err)
	}
	fmt.Println(answer)
	// Output: 42
}
