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

type pathType int

const (
	pathTypeAbsolute pathType = iota
	pathTypeRelative
	pathTypeSimple
)

const maxComponents = 256

func isSeparator(c byte) bool { return c == '/' }

// at returns path[i], or 0 past the end, like reading a C string.
func at(path string, i int) byte {
	if i < len(path) {
		return path[i]
	}
	return 0
}

// absolutePrefixLength gets the length of the prefix of path that defines
// its absolute root. Returns 1 for the leading "/". If the path is not
// absolute, returns 0.
func absolutePrefixLength(path string) int {
	if isSeparator(at(path, 0)) {
		return 1
	}
	return 0
}

func getPathType(path string) pathType {
	if absolutePrefixLength(path) > 0 {
		return pathTypeAbsolute
	}

	// See if it must be relative.
	if (at(path, 0) == '.' && isSeparator(at(path, 1))) ||
		(at(path, 0) == '.' && at(path, 1) == '.' && isSeparator(at(path, 2))) {
		return pathTypeRelative
	}

	// Otherwise, we don't know.
	return pathTypeSimple
}

func pathDirName(path string) string {
	// Find the last path separator.
	for i := len(path) - 1; i >= 0; i-- {
		if isSeparator(path[i]) {
			return path[:i]
		}
	}

	// If we got here, there was no separator so it must be a single
	// component.
	return ""
}

func pathRemoveExtension(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		// If we hit a path separator before finding the extension, then the
		// last component doesn't have one.
		if isSeparator(path[i]) {
			return path
		}

		if path[i] == '.' {
			path = path[:i]
		}
	}
	return path
}

func pathJoin(path, s string) string {
	if len(path) > 0 && !isSeparator(path[len(path)-1]) {
		path += "/"
	}
	return path + s
}

func pathNormalize(path string) string {
	// Split the path into components.
	var components []string

	// Split into parts and handle "." and "..".
	leadingDoubles := 0
	start, end := 0, 0
	for {
		if at(path, end) == 0 || isSeparator(at(path, end)) {
			// Add the current component.
			if start != end {
				component := path[start:end]
				if component == "." {
					// Skip "." components.
				} else if component == ".." {
					// Walk out of directories on "..".
					if len(components) > 0 {
						// Discard the previous component.
						components = components[:len(components)-1]
					} else {
						// Can't back out any further, so preserve the "..".
						leadingDoubles++
					}
				} else {
					if len(components) >= maxComponents {
						fmt.Fprintf(os.Stderr, "Path cannot have more than %d path components.\n", maxComponents)
						exit(1)
					}
					components = append(components, component)
				}
			}

			// Skip over separators.
			for at(path, end) != 0 && isSeparator(at(path, end)) {
				end++
			}

			start = end
			if at(path, end) == 0 {
				break
			}
		}

		end++
	}

	// Preserve the path type. We don't want to turn, say, "./foo" into "foo"
	// because that changes the semantics of how that path is handled when
	// used as an import string.
	needsSeparator := false

	var result strings.Builder
	prefixLength := absolutePrefixLength(path)
	if prefixLength > 0 {
		// It's an absolute path, so preserve the absolute prefix.
		result.WriteString(path[:prefixLength])
	} else if leadingDoubles > 0 {
		// Add any leading "..".
		for i := 0; i < leadingDoubles; i++ {
			if needsSeparator {
				result.WriteByte('/')
			}
			result.WriteString("..")
			needsSeparator = true
		}
	} else if at(path, 0) == '.' && isSeparator(at(path, 1)) {
		// Preserve a leading "./", since we use that to distinguish relative
		// from logical imports.
		result.WriteByte('.')
		needsSeparator = true
	}

	for _, component := range components {
		if needsSeparator {
			result.WriteByte('/')
		}
		result.WriteString(component)
		needsSeparator = true
	}

	if result.Len() == 0 {
		result.WriteByte('.')
	}

	return result.String()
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
