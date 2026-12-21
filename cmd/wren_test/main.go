// Command wren_test is a port of the C test runner (test/main.c and
// test/test.c). It runs one Wren script and is driven by util/test.py.
//
// It is not a general purpose VM or REPL.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	wren "github.com/tristanisham/wren/internal/vm"
)

// Exit codes used by the test runner, from sysexits.h.
const (
	exUsage    = 64 // command line usage error
	exDataErr  = 65 // data format error
	exNoInput  = 66 // cannot open input
	exSoftware = 70 // internal software error
	exIOErr    = 74 // input/output error
)

// stdout is buffered like C's stdio; everything printed by the runner and
// by Wren code goes through it so that output ordering matches.
var stdout = bufio.NewWriter(os.Stdout)

func exit(code int) {
	stdout.Flush()
	os.Exit(code)
}

func printf(format string, args ...any) { fmt.Fprintf(stdout, format, args...) }

// Path helpers --------------------------------------------------------------
//
// Paths here are module names and file paths with "/" separators. They are
// handled as Go strings: no terminator, no fixed limit on components.

type pathType int

const (
	pathTypeAbsolute pathType = iota
	pathTypeRelative
	pathTypeSimple
)

// getPathType says whether path is absolute ("/..."), explicitly relative
// ("./..." or "../...") or a simple (logical) name.
func getPathType(path string) pathType {
	switch {
	case strings.HasPrefix(path, "/"):
		return pathTypeAbsolute
	case strings.HasPrefix(path, "./"), strings.HasPrefix(path, "../"):
		return pathTypeRelative
	}
	return pathTypeSimple
}

// pathDirName returns path up to its last separator, or "" if it has none.
func pathDirName(path string) string {
	if i := strings.LastIndexByte(path, '/'); i >= 0 {
		return path[:i]
	}
	return ""
}

// pathRemoveExtension cuts the last component at its first ".", so
// "a/b.c.wren" becomes "a/b", as the C runner does.
func pathRemoveExtension(path string) string {
	last := strings.LastIndexByte(path, '/') + 1
	if i := strings.IndexByte(path[last:], '.'); i >= 0 {
		return path[:last+i]
	}
	return path
}

// pathJoin appends s to path with one separator between them.
func pathJoin(path, s string) string {
	if path != "" && !strings.HasSuffix(path, "/") {
		path += "/"
	}
	return path + s
}

// pathNormalize removes empty and "." components and resolves ".." where it
// can. It keeps the path's kind: an absolute path keeps its leading "/", a
// path starting "./" keeps it, and ".." components that can't be resolved
// stay at the front. An empty result is ".".
func pathNormalize(path string) string {
	var components []string
	leadingDoubles := 0
	for _, c := range strings.Split(path, "/") {
		switch c {
		case "", ".":
		case "..":
			if len(components) > 0 {
				components = components[:len(components)-1]
			} else {
				leadingDoubles++
			}
		default:
			components = append(components, c)
		}
	}

	var parts []string
	prefix := ""
	switch {
	case strings.HasPrefix(path, "/"):
		prefix = "/"
	case leadingDoubles > 0:
		for range leadingDoubles {
			parts = append(parts, "..")
		}
	case strings.HasPrefix(path, "./"):
		// Keep "./": it tells relative imports from logical ones.
		parts = append(parts, ".")
	}
	parts = append(parts, components...)

	if result := prefix + strings.Join(parts, "/"); result != "" {
		return result
	}
	return "."
}

// File helpers --------------------------------------------------------------

// readFile reads the contents of the file at path. Returns ok == false if
// the path could not be found. Exits if it was found but could not be read.
func readFile(path string) (string, bool) {
	f, err := os.Open(path)
	if err != nil {
		return "", false
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Could not read file \"%s\".\n", path)
		exit(exIOErr)
	}
	return string(data), true
}

// VM bindings ---------------------------------------------------------------

func vmWrite(vm *wren.VM, text string) {
	stdout.WriteString(text)
}

func reportError(vm *wren.VM, typ wren.ErrorType, module string, line int, message string) {
	switch typ {
	case wren.ErrorCompile:
		fmt.Fprintf(os.Stderr, "[%s line %d] %s\n", module, line, message)
	case wren.ErrorRuntime:
		fmt.Fprintf(os.Stderr, "%s\n", message)
	case wren.ErrorStackTrace:
		fmt.Fprintf(os.Stderr, "[%s line %d] in %s\n", module, line, message)
	}
}

func readModule(vm *wren.VM, module string) (wren.LoadModuleResult, bool) {
	// Add a ".wren" file extension.
	source, ok := readFile(module + ".wren")
	if !ok {
		return wren.LoadModuleResult{}, false
	}
	return wren.LoadModuleResult{Source: source}, true
}

// resolveModule applies the CLI's import resolution policy. The rules are:
//
//   - If module starts with "./" or "../", it is a relative import, relative
//     to importer. The resolved path is name concatenated onto the directory
//     containing importer and then normalized.
//
//     For example, importing "./a/./b/../c" from "./d/e/f" gives you
//     "./d/e/a/c".
func resolveModule(vm *wren.VM, importer, module string) (string, bool) {
	// Logical import strings are used as-is and need no resolution.
	if getPathType(module) == pathTypeSimple {
		return module, true
	}

	// Get the directory containing the importing module.
	path := pathDirName(importer)

	// Add the relative import path.
	path = pathJoin(path, module)

	return pathNormalize(path), true
}

// Main helpers --------------------------------------------------------------

func isModuleAnAPITest(module string) bool {
	return strings.HasPrefix(module, "test/api") ||
		strings.HasPrefix(module, "test/benchmark")
}

func runFile(vm *wren.VM, path string) wren.InterpretResult {
	source, ok := readFile(path)
	if !ok {
		fmt.Fprintf(os.Stderr, "Could not find file \"%s\".\n", path)
		exit(exNoInput)
	}

	// If it looks like a relative path, make it explicitly relative so that
	// we can distinguish it from logical paths.
	module := path
	if getPathType(module) == pathTypeSimple {
		module = pathJoin(".", path)
	}

	module = pathRemoveExtension(module)

	return vm.Interpret(module, source)
}

func handleArgs(args []string) int {
	if len(args) < 2 {
		printf("This is a Wren test runner.\nUsage: wren_test [file]\n")
		return exUsage
	}

	if len(args) == 2 && args[1] == "--version" {
		printf("wren_test is running on Wren version %s\n", wren.VersionString)
		return 1
	}

	return 0
}

func initVM(isAPITest bool) *wren.VM {
	var config wren.Configuration
	wren.InitConfiguration(&config)

	config.ResolveModuleFn = resolveModule
	config.LoadModuleFn = readModule
	config.WriteFn = vmWrite
	config.ErrorFn = reportError

	if isAPITest {
		config.BindForeignClassFn = apiTestBindForeignClass
		config.BindForeignMethodFn = apiTestBindForeignMethod
	}

	// Since we're running in a standalone process, be generous with memory.
	config.InitialHeapSize = 1024 * 1024 * 100
	return wren.NewVM(&config)
}

func main() {
	if handled := handleArgs(os.Args); handled != 0 {
		exit(handled)
	}

	exitCode := 0
	testName := os.Args[1]
	isAPITest := isModuleAnAPITest(testName)

	vm := initVM(isAPITest)
	result := runFile(vm, testName)

	if isAPITest {
		exitCode = apiTestRun(vm, testName)
	}

	if result == wren.ResultCompileError {
		exit(exDataErr)
	}
	if result == wren.ResultRuntimeError {
		exit(exSoftware)
	}

	vm.Free()

	exit(exitCode)
}
