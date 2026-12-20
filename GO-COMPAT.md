# Wren 0.4 in Go

This branch ports the fork's Wren compiler, VM, core library, and optional
`meta` and `random` modules. An ahead-of-time C-to-Go translation preserves
the original bytecode compiler and VM behavior. The generated code is
checked in; normal builds need only Go and the Go module dependencies. They
do not run a C compiler, use cgo, load libwren, or embed WebAssembly.

## Run a script

```sh
CGO_ENABLED=0 go build -o wren ./cmd/wren
./wren ./example/hello.wren
```

Go 1.23+; Linux amd64 and Linux arm64. The suite runs on amd64; arm64
has been cross-compiled, not executed. This file runner is for the Wren
core and mirrors the fork's test runner's script execution and diagnostics.
The separate upstream `wren-cli` REPL and its host modules (such as `io`)
are not part of the fork's core VM or this port.

## Embed the VM

```go
package main

import (
	"fmt"

	"github.com/tristanisham/wren/compat"
)

func main() {
	vm, err := compat.NewVM(compat.Config{Write: func(text string) {
		fmt.Print(text)
	}})
	if err != nil {
		panic(err)
	}
	defer vm.Close()

	if result := vm.Interpret("main", `System.print("Hello from Go")`); result != compat.Success {
		panic(result)
	}
}
```

The `compat` package follows the operations, slots, handles, type codes,
and callbacks of [`wren.h`](src/include/wren.h) with Go types. It is a
source-level port for Go embedders, not a binary replacement for applications
linked against the C ABI. The Go loader returns source, Wren frees the
temporary copy after compilation, and Go string/byte accessors return owned
copies. Returning the empty string from a resolver rejects an import.
Keep the original C headers/build for C consumers; use this Go package
without any C build. Keep slot indices valid and release handles or close
the VM. Serialize calls into a given VM and avoid reentering it from host
callbacks. Treat this as an interpreter, not a sandbox for untrusted code.

## Verify and regenerate

```sh
CGO_ENABLED=0 go test ./...
sh util/test-go.sh              # Linux amd64, Python 3 and C compiler for oracle
sh util/gen-go.sh               # checked-in compiler/VM and optional modules
```

The differential harness checks script stdout, stderr, and exit status
against the C reference as well as the upstream directives. It exercises the
Go CLI against all 851 non-host-API fixtures and a separately generated
Go test host against the 15 upstream embedding fixtures. The Go embedding
package also has direct lifecycle, slot, import, foreign binding and
multiple-VM tests. A seeded-random regression additionally checks the Linux
C sequence when several Go VMs run in parallel.

The translator is pinned to ccgo v4.27.0. The translator uses switch dispatch
in place of the C compiler's computed-goto extension and a Go `math.Cbrt`
adapter for an unresolved compiler intrinsic. Seed expansion in the Go port
uses the Linux/glibc sequence without a process-wide mutable RNG. The upstream MIT license is
retained. The translation is not a hand-written Go VM.
