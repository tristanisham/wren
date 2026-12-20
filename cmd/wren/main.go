// Command wren runs Wren scripts with the pure-Go core VM.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tristanisham/wren/compat"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, out, stderr io.Writer) int {
	if len(args) == 1 && args[0] == "--version" {
		v := compat.VersionNumber()
		fmt.Fprintf(out, "Wren %d.%d.%d\n", v/1000000, v/1000%1000, v%1000)
		return 0
	}
	if len(args) != 1 {
		fmt.Fprintln(stderr, "Usage: wren [file]")
		return 64
	}
	path := args[0]
	source, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(stderr, "Could not find file %q.\n", path)
		return 66
	}
	name := explicit(strings.TrimSuffix(path, filepath.Ext(path)))
	vm, err := compat.NewVM(compat.Config{
		InitialHeapSize: 100 * 1024 * 1024,
		Write:           func(s string) { fmt.Fprint(out, s) },
		Error: func(kind compat.ErrorType, module string, line int, message string) {
			switch kind {
			case compat.ErrorCompile:
				fmt.Fprintf(stderr, "[%s line %d] %s\n", module, line, message)
			case compat.ErrorRuntime:
				fmt.Fprintln(stderr, message)
			case compat.ErrorStackTrace:
				fmt.Fprintf(stderr, "[%s line %d] in %s\n", module, line, message)
			}
		},
		ResolveModule: func(importer, name string) string {
			if filepath.IsAbs(name) {
				return filepath.Clean(name)
			}
			if strings.HasPrefix(name, "./") || strings.HasPrefix(name, "../") {
				return explicit(filepath.Join(filepath.Dir(importer), name))
			}
			return name
		},
		LoadModule: func(name string) (string, bool) {
			b, err := os.ReadFile(name + ".wren")
			return string(b), err == nil
		},
	})
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 70
	}
	defer vm.Close()
	switch vm.Interpret(name, string(source)) {
	case compat.CompileError:
		return 65
	case compat.RuntimeError:
		return 70
	default:
		return 0
	}
}

func explicit(path string) string {
	if filepath.IsAbs(path) || strings.HasPrefix(path, "./") || strings.HasPrefix(path, "../") {
		return path
	}
	return "./" + path
}
