# Embedding Wren in Go

This branch exposes a Go-style API at `github.com/tristanisham/wren`.
It uses the same pure-Go Wren compiler and VM as the compatibility branch;
the Go API is hand-written and the engine is translated from upstream Wren C.
Ordinary Go builds do not use C, cgo, or WebAssembly. The Wren language itself
is not a Go-flavored dialect.

```go
package main

import (
	"log"
	"os"

	"github.com/tristanisham/wren"
)

func main() {
	vm, err := wren.New(wren.Config{Output: os.Stdout})
	if err != nil {
		log.Fatal(err)
	}
	defer vm.Close()

	if err := vm.Run("main", `System.print("Hello from Wren")`); err != nil {
		log.Fatal(err)
	}
}
```

- `Run` executes a named module; `Get` loads a module variable as a Go value,
  `Invoke` calls a named method, and `Property` reads a getter. Use `Call`
  for operators, subscripts, or an exact Wren signature.
- `Bool`, `Number`, `String`, and nil represent the scalar types and null.
  A `*Reference` can hold a list, map, class, or other VM object. Pass it back
  to the same VM (for example, call `"[_]"` with a Number to index a list).
  Close references when you are done with them; closing the VM releases any
  remaining references.
- `errors.Is(err, wren.ErrCompile)` distinguishes compile failures from
  `wren.ErrRuntime`. Use `errors.As(err, &scriptErr)` where `scriptErr` is a
  `*wren.ScriptError` to see messages, source locations, and stack frames.
- `Config.LoadModule` admits exactly the set of modules your program chooses
  to expose. To load an embedded standard library or project tree, use
  `wren.FSLoader(files)` with an `embed.FS` and set `ResolveModule` to
  `wren.ResolveRelative` if scripts use `./` or `../` imports. An `fs.FS`
  does not automatically protect against symlink traversal on disk.
- `Config.Foreign` maps named Wren declarations to Go functions. Return a Go
  error to abort the current fiber; Wren code can catch it using `Fiber.try()`.
  Callback references are borrowed and expire when the callback returns.

Foreign binding example:

```go
config := wren.Config{
	Output: os.Stdout,
	Foreign: map[wren.ForeignMethod]wren.HostFunc{
		{Module: "main", Class: "Host", Static: true, Signature: "double(_)"}:
			func(_ wren.Value, args []wren.Value) (wren.Value, error) {
				n, ok := args[0].(wren.Number)
				if !ok {
					return nil, fmt.Errorf("double expects a number")
				}
				return 2 * n, nil
			},
	},
}
// Run this Wren source in module "main":
// class Host { foreign static double(n) }
// System.print(Host.double(21))
```

A VM is not safe for concurrent calls. Give each concurrent script its own
VM or serialize access on the Go side. Host callbacks must not reenter their
VM. This package does not provide execution timeouts, resource quotas, or an
isolation boundary for untrusted code.

Run this branch’s verification with `CGO_ENABLED=0 go test ./...`.
Use the `compat` package when porting existing slot-based Wren embedding code.
See the compatibility documentation for supported targets and regeneration.
