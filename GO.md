# Wren in pure Go: idiomatic API, speed-focused engine

This branch adds a pure Go (no cgo) implementation of Wren 0.4.0 with an API
designed for Go programs and an engine reworked for speed (see "Speed-focused
engine" below). It has two layers:

* **`github.com/tristanisham/wren`** (the repository root) is the public
  API: errors as values (`*CompileError`, `*RuntimeError`), output to any
  `io.Writer`, modules loaded from an `fs.FS`, cancellation with
  `context.Context`, Go functions as Wren methods, Go values inside foreign
  objects, and automatic conversion between Wren and Go values.
* **`internal/vm`** is the engine: it started as the function-for-function
  port of the C VM on the `claude/confident-ride-fh8dzu` branch, which passes the whole
  official test suite with output identical to the C build. It is internal,
  so it can change without breaking users of the public API.

```go
v := wren.New(wren.WithOutput(os.Stdout), wren.WithModules(os.DirFS("scripts")))
defer v.Close()

v.Define("main", "Host", wren.Class{Methods: map[string]wren.Func{
	"static env(_)": func(args []any) (any, error) {
		name, _ := args[1].(string)
		return os.Getenv(name), nil
	},
}})

ctx, cancel := context.WithTimeout(context.Background(), time.Second)
defer cancel()
err := v.InterpretContext(ctx, "main", `
foreign class Host {
  foreign static env(name)
}
System.print(Host.env("HOME"))
`)
var re *wren.RuntimeError
if errors.As(err, &re) {
	fmt.Println(re.Message, re.Stack)
}
```

See the package documentation (`go doc github.com/tristanisham/wren`) and
`example_test.go` for the rest: `Lookup` and `Handle.Call`, `Variable`,
foreign classes with `Class.New` and `Finalize`, `Instance`, `Retain`.

The Wren-language half of the core library (`src/vm/wren_core.wren`) and the
optional `meta` and `random` modules are embedded from the same files the C
build uses (`src/embed.go`).

### Design notes

* A `VM` is not safe for concurrent use, and Wren code cannot run Go code
  that calls back into the same VM: `Interpret` or `Call` from inside a
  `Func` returns `ErrReentrant`. Use separate VMs for parallelism.
* A VM can be bound to a context with `wren.NewWithContext(ctx, opts...)`:
  once `ctx` is done, running code stops and nothing more runs (the VM still
  needs `Close`). `wren.New(opts...)` is the same with
  `context.Background()`. `InterpretContext` and `CallContext` add a
  per-call context on top; whichever is done first stops the code and its
  error is returned. Funcs can read the VM's context with `v.Context()`.
* Cancellation works through an interrupt flag that the engine checks at
  every loop back-edge and every call of a Wren-defined method, so it stops
  infinite loops and unbounded recursion. It cannot interrupt a `Func`
  that is blocked in Go. Catching the interruption with `Fiber.try` does
  not help: the flag stays set until the run ends, and the error unwraps to
  `ctx.Err()`. The check costs 0–3% on the bundled benchmarks.
* Handles passed to a `Func` are released when it returns unless retained
  with `Retain`; handles from `Lookup`, `Call` and `Variable` live until
  `Release` or `Close`.
* Errors returned by a `Func` abort the running fiber with the error's
  message, so Wren code can catch them with `Fiber.try`; if nothing catches
  it, the `*RuntimeError` unwraps to the original Go error (`errors.Is`).
* Output keeps NUL bytes (the C API cuts strings at the first NUL).
* **Numbers and generics** (this branch requires Go 1.27, for generic
  methods): `Number` is any Go integer or float type. Go integers become
  Wren numbers only if a float64 holds them exactly, so an `int64` above 2^53
  that would be rounded is an error (`ErrNotRepresentable`) instead of a
  silently different number. `ToNumber`, `FromNumber` and `Arg` (functions)
  and `VM.VariableNumber`, `Handle.CallNumber`, `Slots.Number` and
  `Slots.SetNumber` (generic methods) convert with these checks in both
  directions: a Wren `1.5` or `300` is an error as an `int` or `int8`.
  Wren itself still has only float64 numbers; Wren code cannot compute with
  integers above 2^53 exactly, as in C Wren.
* **Raw slot API** (optional): `VM.Slots()` returns a `*Slots` mirroring the
  C API's slot functions (`Ensure`, `Float64`, `SetString`, `ListElement`,
  `SetMapValue`, `Handle`, `Call`, ...), and `Class.RawNew` /
  `Class.RawMethods` implement foreign classes and methods on slots. Lists
  and maps are used in place instead of copied. Unlike C, a slot index past
  `Count` or a value of the wrong type panics instead of reading garbage.

### Engine changes from the 1:1 branch

Small additions: foreign objects can hold a Go value
(`SetSlotNewForeignValue`, with a finalizer that receives it),
`Interrupt`/`ClearInterrupt` and `GetSlotGo`/`SetSlotGo` conversions. The
one change to how Wren code behaves is that strings are Go strings, not C
strings: a NUL byte is an ordinary character everywhere (see below).

### Speed-focused engine

The engine keeps the C implementation's compiler, bytecode and core library,
so Wren code behaves the same (the official suite passes in full, with output
identical to the C build), but its internals are reworked for Go:

* **Values** are 16 bytes: an `unsafe.Pointer` and NaN-tagged bits that also
  carry the object's type, instead of an interface plus bits (24 bytes).
  Type tests are one comparison and an object's class is one load. The
  conversions to concrete object types are still checked.
* **The interpreter loop** keeps the stack and stack top in locals, pushes
  and pops call frames inline, computes `+ - * / < > <= >= == !=` on two
  numbers and string equality inline, calls the iteration, subscript and
  `add` primitives of List, Map and Range directly (these classes cannot be
  subclassed, so this is what method lookup would find), and handles the
  most common instruction pairs (load then call, compare then jump, return
  then call, ...) without going back through the dispatch switch.
* **Bytecode and stack slots are read without bounds checks** in the
  interpreter loop, as in C: the compiler emits only in-range operands and
  jumps and sizes every function's stack. Build with `-tags wren_checked`
  for ordinary bounds-checked indexing; the test suite passes both ways, and
  under the race detector's `checkptr` instrumentation.
* **For-in loops** over a List or a Range run one instruction per
  iteration (`FOR_ITER`, not in the C bytecode) instead of eight and two
  primitive calls. The compiler places it in front of the usual
  `iterate(_)`/`iteratorValue(_)` code, which still runs for any other
  sequence, so user-defined sequences and every error behave as before.
* **Trivial getters and setters** (methods whose code is `_field` or
  `_field = arg`) are run at the call site, without a call frame.
* Method table entries are 32 bytes instead of 48, instances with up to 8
  fields are one allocation, lists double their capacity like C, and map
  probing uses a mask instead of a modulo.

Garbage collection is Go's. Scripts that allocate heavily pay for it. On the
`for` benchmark, which builds a million-element list (16 MB of values the
collector must scan), a run in this container takes 0.19s with the default
settings, 0.11s with `GOMAXPROCS=1`, 0.10s with `GOGC=400` and 0.06s with
`GOGC=off` (C: 0.07s). Most of the difference is the concurrent collector
running alongside the copying of the growing list. The package leaves GC
settings to the host program (`debug.SetGCPercent`, `debug.SetMemoryLimit`,
`GOGC`, `GOMAXPROCS`).

## Engine layout (internal/vm)

| Go file | C source |
| --- | --- |
| `wren.go` | `wren.h`, public API in `wren_vm.c` |
| `vm.go` | `wren_vm.c` (interpreter loop, fibers, modules) |
| `compiler.go` | `wren_compiler.c` |
| `core.go` | `wren_core.c`, `wren_primitive.c` |
| `value.go` | `wren_value.c` |
| `utils.go` | `wren_utils.c` |
| `gc.go` | mark phase of `wren_vm.c` / `wren_value.c` |
| `debug.go` | `wren_debug.c` (stack traces) |
| `opt_meta.go`, `opt_random.go` | `src/optional/` |
| `num.go` | C library behavior (`%.14g`, `strtod`, `strtoll`, casts) |
| `libm.go`, `libm_data.go` | glibc's `exp`, `log`, `log2`, `pow` (see below) |
| `libm_trig.go` | `sin`, `cos`, `tan`, `asin`, `acos`, `atan`, `atan2` (see below) |
| `cmd/wren_test` | `test/main.c`, `test/test.c`, `test/api/*.c` |

## Testing

```sh
go test ./...                                 # runs the whole official suite
go build -o bin/wren_test_go ./cmd/wren_test
python3 util/test.py --suffix _go             # the upstream harness
```

Both report 866 tests / 3861 expectations passing, the same as the C build.
`go test` also runs `internal/vm/libm_test.go`, which checks the math
functions against 6300 results recorded from glibc
(`internal/vm/testdata/libm_glibc.txt`), and the tests and examples of the
public API.

## Math functions

C Wren calls the platform libm, which on x86-64 Linux is glibc. Go's `math`
package uses other algorithms, and because Wren prints 14 significant digits,
last-bit differences do show (in a 20000-line sweep printing every math
method, 2584 lines differed with Go's `math`). So the port does not use
`math` for these:

* `exp`, `log`, `log2`, `pow` are ported from Arm optimized-routines
  (MIT licensed; glibc uses the same code and tables), with every fused
  multiply-add placed as in glibc's x86-64 FMA build, read from its
  disassembly. They match glibc bit for bit on every input tested, including
  the hard cases where glibc's result is not correctly rounded.
* `sin`, `cos`, `tan`, `asin`, `acos`, `atan`, `atan2` are computed correctly
  rounded (double-double evaluation with a rounding test, falling back to
  `math/big`). glibc's versions are correctly rounded for about 99.9% of
  random inputs, so they agree except where glibc is off by one ulp.
* `cbrt` still uses Go's `math.Cbrt`. glibc's `cbrt` is not correctly rounded
  (in about half of all cases), and its algorithm is only available under the
  LGPL, so it is not ported; `cbrt` results can differ in the last digit.
* `sqrt`, `floor`, `ceil`, `round`, `%` and the like are exact in both.

With this, the sweep above differs only in 63 `cbrt` lines. NaN bit
patterns, which Wren can observe through map keys, follow glibc too.

The functions follow glibc's FMA code path, which glibc picks on CPUs with
FMA and AVX2. A C build on an older CPU, or with another libm (macOS,
Windows, musl), prints what that libm computes instead.

## Where the engine differs from the C implementation

These apply to the engine's C-style API; the public API above hides most of
them.

* **Memory** is managed by the Go garbage collector. `ReallocateFn` is
  accepted but never called. Wren's mark phase is kept only to decide when
  foreign objects are finalized, so `System.gc()` / `CollectGarbage()`
  finalize unreachable foreign objects exactly as before. Collections that
  the C VM starts automatically happen at points decided by an approximate
  byte count, so *automatic* finalization timing can differ.
* **Strings**: Go strings replace `const char*`, and nothing is cut at a NUL
  byte: output, error messages, module and variable names and
  `SetSlotString` keep every byte. In source code a NUL byte is an ordinary
  character: inside a string literal or comment it is kept, elsewhere it is
  an `Invalid byte 0x0.` error. (C's lexer takes it for the end of the
  source.)
* **NULL results** from `resolveModuleFn` / `loadModuleFn` are an extra
  `ok bool` return value.
* **Foreign data** is a `[]byte` of the requested size instead of `void*`.
* **Platform behavior**: the port reproduces x86-64 Linux/glibc results:
  number-to-uint32 casts, shifts by 32 or more (the count is masked to 5
  bits), `%.14g` formatting, `strtod` range errors, glibc's `rand()` for
  `Random.new(seed)`, and the math functions described above, with the
  exception of `cbrt` and the rare inputs where glibc's trigonometric
  functions are not correctly rounded.
* **`System.clock`** uses `getrusage` (process CPU time, like `clock()`) on
  Linux, macOS and the BSDs. Other platforms report the time since the VM
  was created.
* **Speed**: see "Benchmarks" below. The correctly rounded trigonometric functions take about 55–100 ns
  per call, against about 8 ns for Go's `math.Sin`.

## Benchmarks

The bundled benchmarks (`test/benchmark`), best of 5 runs each, wall-clock
time of the `wren_test` runner, on a 4-core x86-64 Linux container. C is
upstream's release build (`make config=release_64bit`: GCC 13.3, `-O2`, NaN
tagging, computed goto). All Go builds use Go 1.27.5 with default settings
(`GOGC=100`). Ratios are time relative to C (lower is faster). Repeated runs
vary by up to about 10%.

| benchmark          |      C |    1:1 port | idiomatic API | this branch |
| ------------------ | -----: | ----------: | ------------: | ----------: |
| fib                | 0.182s |  2.08x |  2.05x | 1.01x |
| for                | 0.073s |  4.32x |  3.91x | 2.31x |
| method_call        | 0.098s |  1.91x |  1.96x | 1.07x |
| delta_blue         | 0.102s |  1.91x |  2.00x | 1.02x |
| binary_trees       | 0.192s |  1.77x |  1.76x | 1.30x |
| binary_trees_gc    | 0.775s |  1.48x |  1.49x | 0.32x |
| fibers             | 0.037s |  1.99x |  2.06x | 1.65x |
| map_numeric        | 1.003s |  1.89x |  1.89x | 1.25x |
| map_string         | 0.124s |  1.83x |  1.82x | 1.36x |
| string_equals      | 0.164s |  2.08x |  2.05x | 0.97x |
| api_call           | 0.049s |  1.77x |  1.78x | 1.00x |
| api_foreign_method | 0.311s |  1.66x |  1.66x | 1.19x |

`binary_trees_gc` calls `System.gc()` 3000 times. C walks and frees the heap
each time; this branch has no foreign objects to finalize there, so it
skips the walk (Go frees memory on its own schedule). It is not a
like-for-like comparison. `for` is dominated by Go's garbage collector (see
above: about 0.85x C with `GOGC=off`).

