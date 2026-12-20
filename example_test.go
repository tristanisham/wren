package wren_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing/fstest"
	"time"

	"github.com/tristanisham/wren"
)

func Example() {
	v := wren.New(wren.WithOutput(os.Stdout))
	defer v.Close()

	err := v.Interpret("main", `
class Greeter {
  static greet(name) { "Hello, %(name)!" }
}
System.print(Greeter.greet("world"))
`)
	if err != nil {
		fmt.Println(err)
		return
	}

	greeter, _ := v.Lookup("main", "Greeter")
	defer greeter.Release()
	s, _ := greeter.Call("greet(_)", "Go")
	fmt.Println(s)
	// Output:
	// Hello, world!
	// Hello, Go!
}

func ExampleVM_Define() {
	type counter struct{ n int }

	v := wren.New(wren.WithOutput(os.Stdout))
	defer v.Close()

	v.Define("main", "Counter", wren.Class{
		New: func(args []any) (any, error) { return &counter{}, nil },
		Methods: map[string]wren.Func{
			"increment()": func(args []any) (any, error) {
				c := args[0].(*counter)
				c.n++
				return c.n, nil
			},
			"static add(_,_)": func(args []any) (any, error) {
				a, ok1 := args[1].(float64)
				b, ok2 := args[2].(float64)
				if !ok1 || !ok2 {
					return nil, errors.New("add needs numbers")
				}
				return a + b, nil
			},
		},
	})

	err := v.Interpret("main", `
foreign class Counter {
  construct new() {}
  foreign increment()
  foreign static add(a, b)
}
var c = Counter.new()
c.increment()
System.print(c.increment())
System.print(Counter.add(1, 2))
Counter.add("one", 2)
`)
	fmt.Println(err)
	// Output:
	// 2
	// 3
	// main:11: add needs numbers
}

func ExampleRuntimeError() {
	v := wren.New()
	defer v.Close()

	err := v.Interpret("main", `
class Parser {
  static parse(s) { Fiber.abort("bad input: " + s) }
}
Parser.parse("x")
`)
	var re *wren.RuntimeError
	if errors.As(err, &re) {
		fmt.Println(re.Message)
		for _, f := range re.Stack {
			fmt.Printf("  %s:%d in %s\n", f.Module, f.Line, f.Function)
		}
	}
	// Output:
	// bad input: x
	//   main:3 in parse(_)
	//   main:5 in (script)
}

func ExampleCompileError() {
	v := wren.New()
	defer v.Close()

	err := v.Interpret("main", "var x = \nvar y = 2")
	var ce *wren.CompileError
	if errors.As(err, &ce) {
		for _, d := range ce.Diagnostics {
			fmt.Println(d)
		}
	}
	// Output:
	// main:2: Error at 'var': Expected expression.
	// main:2: Error at 'y': Expect end of file.
}

func ExampleVM_InterpretContext() {
	v := wren.New()
	defer v.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	err := v.InterpretContext(ctx, "main", "while (true) {}")
	fmt.Println(errors.Is(err, context.DeadlineExceeded))
	// Output:
	// true
}

func ExampleWithModules() {
	modules := fstest.MapFS{
		"shapes/circle.wren": {Data: []byte(`
import "./util" for Util
class Circle {
  static area(r) { Util.round(Num.pi * r * r) }
}`)},
		"shapes/util.wren": {Data: []byte(`
class Util {
  static round(x) { (x * 100).round / 100 }
}`)},
	}
	var out strings.Builder
	v := wren.New(wren.WithOutput(&out), wren.WithModules(modules))
	defer v.Close()

	err := v.Interpret("main", `
import "shapes/circle" for Circle
System.print(Circle.area(2))
`)
	fmt.Print(out.String(), err)
	// Output:
	// 12.57
	// <nil>
}

func ExampleVM_Variable() {
	v := wren.New()
	defer v.Close()

	v.Interpret("main", `var config = {"name": "demo", "sizes": [1, 2, 3]}`)
	config, _ := v.Variable("main", "config")
	m := config.(map[any]any)
	fmt.Println(m["name"], m["sizes"])
	// Output:
	// demo [1 2 3]
}
