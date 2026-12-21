# Wren implementation notes

See [the README](README.md) for installation and usage. The root package
provides the Go embedding API. `internal/vm` contains the compiler, virtual
machine and built-in methods. `src/embed.go` embeds the Wren sources of the
core library and the `meta` and `random` modules.

| Branch | Purpose |
| --- | --- |
| `archive` | Original C implementation |
| `claude/confident-ride-fh8dzu` | Function-for-function Go port of the C VM |
| `claude/confident-ride-fh8dzu-idiomatic` | Go embedding API with the reference engine |
| `claude/confident-ride-fh8dzu-fast` | Go engine optimized for speed |
| `master` | Go library, scripts, tests and tooling |

## Embedding API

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

## Engine

The engine targets Wren 0.4.0 language behavior. Programs should avoid
depending on map iteration order, the timing of automatic finalization,
or the last printed digit of platform math functions.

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
  for ordinary bounds-checked indexing. The test suite passes both ways and
  with `-gcflags=all=-d=checkptr=2`.
* **For-in loops** over a List or a Range run one instruction per
  iteration (`FOR_ITER`, not in the C bytecode) instead of eight and two
  primitive calls. The compiler places it in front of the usual
  `iterate(_)`/`iteratorValue(_)` code, which still runs for any other
  sequence, so user-defined sequences and every error behave as before.
* **Trivial getters and setters** (methods whose code is `_field` or
  `_field = arg`) are run at the call site, without a call frame.
* The compiler keeps the first four locals inline and grows local and
  captured-variable storage as needed. Instances with up to eight fields
  share an allocation with their fields. Small fibers start with an
  embedded stack and first call frame.
* Lists built by appending numbers, booleans or null store just their
  64-bit values. Dense maps with nonnegative integer keys and scalar
  values can index a similar buffer directly. These buffers contain no
  pointers for Go to scan. Adding an object moves values into storage
  with GC-visible pointers. Sparse or mixed keys use the hash table.
* The interpreter combines adjacent string additions when the next value
  is a string literal or local. A method call or a non-string operand
  ends the chain. String hashes are computed on first use as keys.
* Calls with no cancelable context skip watcher setup. The VM leaves
  process-wide garbage collection and scheduling settings to the host.

## Engine layout (internal/vm)

| Go file | C source on `archive` |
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

Both report 866 tests / 3860 expectations passing. The fast
port omits one C-specific expectation for output truncated at a NUL byte.
`TestOutput` in `wren_test.go` checks that Go preserves the entire string.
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

Local medians of five alternating runs on a Ryzen 7 3700X, Linux/amd64,
Go 1.27.5, with CGO disabled and default GC settings. The baseline is
the original fast port (`d9611ee`). Both builds used the same benchmark
functions. Treat differences of a few percent as inconclusive.

| Workload | Baseline | Optimized | Allocated bytes before → after |
| --- | ---: | ---: | ---: |
| `Handle.Call` with two integers | 539 ns | 195 ns | 360 → 8 |
| Create and free a VM | 701 µs | 515 µs | 1.74 MB → 0.51 MB |
| `binary_trees` | 287 ms | 265 ms | 150 MB → 128 MB |
| `binary_trees_gc` | 289 ms | 266 ms | 150 MB → 128 MB |
| `delta_blue` | 127 ms | 126 ms | 13.2 MB → 11.2 MB |
| `fib` | 227 ms | 180 ms | 1.81 MB → 0.54 MB |
| `fibers` | 70.5 ms | 58.7 ms | 56.4 MB → 46.3 MB |
| `for` | 74.3 ms | 65.3 ms | 35.3 MB → 17.3 MB |
| `map_numeric` | 1,177 ms | 296 ms | 404 MB → 67.6 MB |
| `map_string` | 186 ms | 129 ms | 77.9 MB → 46.2 MB |
| `method_call` | 125 ms | 118 ms | 1.91 MB → 0.58 MB |
| `string_equals` | 201 ms | 173 ms | 1.78 MB → 0.53 MB |

Script timings include VM startup, compilation, execution and cleanup. The
call benchmark reuses a handle. Allocated bytes are cumulative per operation.
The `api_` scripts require the test runner's foreign classes and are
excluded from `BenchmarkScripts`.

```sh
go test -run '^$' -bench Scripts -benchtime=1x -benchmem -count=5 ./internal/vm
go test -run '^$' -bench 'NewVM|HandleCall' -benchtime=300ms -benchmem -count=5 . ./internal/vm
go test -tags wren_checked ./...
go test -tags wren_checked -run '^$' -fuzz FuzzCollections -fuzztime=30s ./internal/vm
```
