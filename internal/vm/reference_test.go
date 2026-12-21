package vm

import (
	"strconv"
	"strings"
	"testing"
)

// The expected output of these scripts is what the C implementation's test
// runner (bin/wren_test, built from src/) prints for them.
var referenceTests = []struct {
	name, source, stdout, stderr string
	result                       InterpretResult
}{
	{
		name:   "foriter",
		source: forIterSource,
		stdout: "1\n2\n3\n1..1 1\ndown 3\ndown 2\ndown 1\ndown excl 3\ndown excl 2\nfrac 1.5\nfrac 2.5\nfrac 3.5\nfrac excl 1.5\nfrac excl 2.5\nfrac excl 3.5\nneg -2\nneg -3\nneg -4\nneg -5\nhalf 0\nshrink 1\nshrink 2\nshrink 3\ngrow 1\ngrow 2\ngrow 3\ngrow 4\ngrow 5\n[1, 2, 3]\n1 10\n3 10\n4 10\nseq0\nseq1\nseq2\na\nh\n\u00e9\nl\nl\no\n97\n98\n2870\n2\n4\n6\n5000050000\nreassign 1\nreassign 2\nreassign 3\n2\n4\n1\n2\n3\nnull\n9\n8\n10\n9\n11\n10\n",
		stderr: "Null does not implement 'iterate(_)'.\n[./test line 79] in (script)\n",
		result: ResultRuntimeError,
	},
	{
		name:   "nul_raw_string",
		source: "\"\"\"t\u0000his string has no close quote",
		stdout: "",
		stderr: "[./test line 1] Error: Unterminated raw string.\n[./test line 1] Error at 'his': Expect end of file.\n",
		result: ResultCompileError,
	},
	{
		name:   "nul_raw_string_closed",
		source: "\"\"\"a\u0000b\"\"\"\nSystem.print(1)\n",
		stdout: "",
		stderr: "[./test line 1] Error: Unterminated raw string.\n[./test line 2] Error: Unterminated raw string.\n[./test line 1] Error at 'b': Expect end of file.\n",
		result: ResultCompileError,
	},
	{
		name:   "nul_in_string",
		source: "System.print(\"x\u0000y\")\n",
		stdout: "",
		stderr: "[./test line 1] Error: Unterminated string.\n[./test line 1] Error at end of file: Expect ')' after arguments.\n",
		result: ResultCompileError,
	},
	{
		name:   "nul_in_comment",
		source: "// c\u0000\nSystem.print(2)\n",
		stdout: "",
		stderr: "",
		result: ResultSuccess,
	},
	{
		name:   "nul_in_block_comment",
		source: "/* \u0000 */ System.print(3)\n",
		stdout: "",
		stderr: "[./test line 1] Error: Unterminated block comment.\n",
		result: ResultCompileError,
	},
	{
		name:   "nul_between_statements",
		source: "System.print(4) \u0000 System.print(5)\n",
		stdout: "4\n",
		stderr: "",
		result: ResultSuccess,
	},
	{
		name:   "getters_setters",
		source: getterSetterSource,
		stdout: "1\nnull\n5\n5\nwhy\nwhy\n5\n7\n7\n7\nwhy\nB.x 2\n3\n4\n4\n10\n10\nB.x 11\n11\nwhy\n10\nfiber\nfiber\nnull\n",
		stderr: "A does not implement 'x(_)'.\n[./test line 55] in (script)\n",
		result: ResultRuntimeError,
	},
	{
		name:   "constructors",
		source: constructorSource,
		stdout: "[1, 2]\n501\n136\nbad ctor\nmeta in ctor\n3\ntrue\ntrue\n",
		stderr: "Null does not implement 'boom'.\n[./test line 55] in init new(_)\n[./test line 57] in \n[./test line 56] in init new(_)\n[./test line 57] in \n[./test line 56] in init new(_)\n[./test line 57] in \n[./test line 56] in init new(_)\n[./test line 57] in \n[./test line 60] in new(_) block argument\n",
		result: ResultRuntimeError,
	},
}

func TestReferenceOutput(t *testing.T) {
	for _, tt := range referenceTests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr strings.Builder
			var config Configuration
			InitConfiguration(&config)
			config.WriteFn = func(_ *VM, text string) { stdout.WriteString(text) }
			config.ErrorFn = func(_ *VM, typ ErrorType, module string, line int, message string) {
				switch typ {
				case ErrorCompile:
					stderr.WriteString("[" + module + " line " + strconv.Itoa(line) + "] " + message + "\n")
				case ErrorRuntime:
					stderr.WriteString(message + "\n")
				case ErrorStackTrace:
					stderr.WriteString("[" + module + " line " + strconv.Itoa(line) + "] in " + message + "\n")
				}
			}
			vm := NewVM(&config)
			defer vm.Free()
			result := vm.Interpret("./test", tt.source)
			if result != tt.result {
				t.Errorf("result = %v, want %v", result, tt.result)
			}
			if got := stdout.String(); got != tt.stdout {
				t.Errorf("stdout:\n%s\nwant:\n%s", got, tt.stdout)
			}
			if got := stderr.String(); got != tt.stderr {
				t.Errorf("stderr:\n%s\nwant:\n%s", got, tt.stderr)
			}
		})
	}
}

// forIterSource exercises FOR_ITER (see forStatement in the compiler) and
// the generic iteration protocol it falls back to.
const forIterSource = `for (i in []) System.print("never")
for (i in [1, 2, 3]) System.print(i)
for (i in 1..1) System.print("1..1 %(i)")
for (i in 1...1) System.print("never")
for (i in 3..1) System.print("down %(i)")
for (i in 3...1) System.print("down excl %(i)")
for (i in 1.5..4) System.print("frac %(i)")
for (i in 1.5...4) System.print("frac excl %(i)")
for (i in -2..-5) System.print("neg %(i)")
for (i in 0..0.5) System.print("half %(i)")
var l = [1, 2, 3, 4, 5]
for (i in l) {
  System.print("shrink %(i)")
  if (l.count > 2) l.removeAt(-1)
}
var g = [1]
for (i in g) {
  if (g.count < 5) g.add(i + 1)
  System.print("grow %(i)")
}
var fns = []
for (i in 1..3) fns.add(Fn.new { i })
System.print(fns.map {|f| f.call() }.toList)
for (i in 1..10) {
  if (i == 2) continue
  if (i == 5) break
  for (j in [10, 20]) {
    if (j == 20) break
    System.print("%(i) %(j)")
  }
}
class Seq {
  construct new() {}
  iterate(i) { i == null ? 0 : (i < 2 ? i + 1 : false) }
  iteratorValue(i) { "seq%(i)" }
}
for (i in Seq.new()) System.print(i)
for (k in {"a": 1}.keys) System.print(k)
for (c in "héllo") System.print(c)
for (b in "ab".bytes) System.print(b)
var m = {}
for (i in 1..20) m[i] = i * i
var s = 0
for (e in m) s = s + e.value
System.print(s)
for (i in (1..3).map {|x| x * 2 }) System.print(i)
var big = (1..100000).toList
var t = 0
for (x in big) t = t + x
System.print(t)
var r = 1..3
for (i in r) {
  r = 10..12
  System.print("reassign %(i)")
}
for (i in [1, 2]) {
  var x = i * 2
  System.print(x)
}
Fiber.new {
  for (i in 1..3) { Fiber.yield(i) }
}.call()
var f = Fiber.new {
  for (i in 1..3) Fiber.yield(i)
}
while (!f.isDone) System.print(f.call())
for (i in 1..3) {
  var a = i
  var b = a + 1
  var c = b + 1
  var d = c + 1
  var e = d + 1
  var f2 = e + 1
  var g2 = f2 + 1
  var h = g2 + 1
  var k = h + 1
  for (z in [k, h]) System.print(z)
}
for (i in null) System.print("x")
`

// getterSetterSource exercises methods the interpreter runs as getters and
// setters without a call frame (methodGetter and methodSetter), with
// inherited fields and super calls.
const getterSetterSource = `class A {
  construct new(x) { _x = x }
  x { _x }
  x=(v) { _x = v }
  y { _y }
  y=(v) { _y = v }
  long {
    return _x
  }
  setAndMore(a, b) { _x = a }
  getWithArg(a) { _x }
  getWithParens() { _y }
}
class B is A {
  construct new(x, z) {
    super(x)
    _z = z
  }
  z { _z }
  z=(v) { _z = v }
  x { "B.x " + super.x.toString }
}
var a = A.new(1)
System.print(a.x)
System.print(a.y)
System.print(a.x = 5)
System.print(a.x)
System.print(a.y = "why")
System.print(a.y)
System.print(a.long)
System.print(a.setAndMore(7, 8))
System.print(a.x)
System.print(a.getWithArg(9))
System.print(a.getWithParens())
var b = B.new(2, 3)
System.print(b.x)
System.print(b.z)
System.print(b.z = 4)
System.print(b.z)
System.print(b.y = 10)
System.print(b.y)
b.x = 11
System.print(b.x)
System.print(b.long)
var list = [a, b]
for (o in list) System.print(o.y)
var f = Fiber.new { a.x = "fiber" }
System.print(f.call())
System.print(a.x)
class C {
  construct new() {}
  v { _v }
}
System.print(C.new().v)
System.print(a.x(1))
`

// constructorSource exercises constructors, which the interpreter runs
// without a call frame for the constructor stub (methodConstructor), and the
// stack traces that must still show that stub.
const constructorSource = `import "meta" for Meta
class A {
  construct new(x) { _x = x }
  x { _x }
}
class B is A {
  construct new(x, y) {
    super(x)
    _y = y
  }
  y { _y }
}
var b = B.new(1, 2)
System.print([b.x, b.y])
class Deep {
  construct new(n) {
    _n = n
    if (n > 0) _child = Deep.new(n - 1)
    if (n == 0) _child = null
  }
  count { _child == null ? 1 : 1 + _child.count }
}
System.print(Deep.new(500).count)
class Many {
  construct new(a, b, c, d, e, f, g, h, i, j, k, l, m, n, o, p) {
    _s = a + b + c + d + e + f + g + h + i + j + k + l + m + n + o + p
  }
  s { _s }
}
System.print(Many.new(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16).s)
class Bad {
  construct new() { Fiber.abort("bad ctor") }
}
var f = Fiber.new { Bad.new() }
System.print(f.try())
class M {
  construct new() {
    Meta.eval("System.print(\"meta in ctor\")")
    _v = Meta.compileExpression("1 + 2").call()
  }
  v { _v }
}
System.print(M.new().v)
class E {
  construct new() { this }
  construct other(x) {
    return
  }
  static make() { new() }
}
System.print(E.new() is E)
System.print(E.other(1) is E)
class Thrower {
  construct new(n) {
    if (n == 0) null.boom
    Thrower.new(n - 1)
  }
}
// A new fiber has room for 4 call frames: these calls grow it.
Fiber.new { Thrower.new(3) }.call()
`

// An unterminated raw string at the very end of the source. The C lexer then
// reads past the end of its buffer, so what it prints after the first error
// depends on whatever memory follows; this only checks that the error is
// reported (the Go lexer used to panic on the first two).
func TestUnterminatedRawStringAtEnd(t *testing.T) {
	for _, source := range []string{"\"\"\"\n", "x\n\"\"\"\n", "\"\"\"", "\"\"\"  \n  \n"} {
		var stderr strings.Builder
		var config Configuration
		InitConfiguration(&config)
		config.ErrorFn = func(_ *VM, _ ErrorType, _ string, _ int, message string) {
			stderr.WriteString(message + "\n")
		}
		vm := NewVM(&config)
		result := vm.Interpret("main", source)
		vm.Free()
		if result != ResultCompileError {
			t.Errorf("%q: result = %v, want ResultCompileError", source, result)
		}
		if !strings.HasPrefix(stderr.String(), "Error: Unterminated raw string.\n") {
			t.Errorf("%q: errors = %q", source, stderr.String())
		}
	}
}
