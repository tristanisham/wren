#!/bin/sh
# Linux/amd64 differential suite. The C compiler is used ONLY for the oracle.
set -eu
cd "$(dirname "$0")/.."
scratch=$(mktemp -d "$PWD/.wren-conformance.XXXXXX")
trap 'rm -rf "$scratch"' EXIT HUP INT TERM

export CGO_ENABLED=0
go test ./...
go build -o "$scratch/wren" ./cmd/wren

"${CC:-cc}" -std=gnu99 -O2 -DNDEBUG -Isrc/include -Isrc/vm -Isrc/optional \
  src/vm/*.c src/optional/*.c test/main.c test/test.c test/api/*.c -lm -o "$scratch/reference"
python3 util/test.py --binary "$scratch/wren" --reference "$scratch/reference" --no-api

sh util/gen-go.sh --api-test "$scratch/wren_test_linux_amd64.go"
cat > "$scratch/math.go" <<'GO'
package main
import (
  "math"
  "modernc.org/libc"
)
func wrenCbrt(_ *libc.TLS, value float64) float64 { return math.Cbrt(value) }
GO
go build -buildvcs=false -o "$scratch/go-api" "./$(basename "$scratch")"
python3 util/test.py --binary "$scratch/go-api" --reference "$scratch/reference" api
