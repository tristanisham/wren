package vm

import (
	"os"
	"path/filepath"
	"testing"
)

// BenchmarkScripts runs the bundled benchmarks (test/benchmark) in-process,
// one sub-benchmark per script:
//
//	go test -run '^$' -bench Scripts ./internal/vm
//
// Scripts that need the test runner's foreign classes (api_*) are skipped.
func BenchmarkScripts(b *testing.B) {
	paths, _ := filepath.Glob("../../test/benchmark/*.wren")
	for _, path := range paths {
		name := filepath.Base(path)
		name = name[:len(name)-len(".wren")]
		if len(name) > 4 && name[:4] == "api_" {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			b.Fatal(err)
		}
		b.Run(name, func(b *testing.B) {
			var cfg Configuration
			InitConfiguration(&cfg)
			cfg.WriteFn = func(*VM, string) {}
			for b.Loop() {
				vm := NewVM(&cfg)
				if r := vm.Interpret("main", string(src)); r != ResultSuccess {
					b.Fatal(r)
				}
				vm.Free()
			}
		})
	}
}

func BenchmarkNewVM(b *testing.B) {
	for b.Loop() {
		NewVM(nil).Free()
	}
}
