#!/bin/sh
# Run from any directory with a current Go compiler on PATH. Regeneration
# uses C sources; building the checked-in output never invokes a C compiler.
set -eu
cd "$(dirname "$0")/.."
os=linux
archs="amd64 arm64"
if [ "${1:-}" = --api-test ]; then
  shift
  out=${1:?pass a path to the generated Go API test file}
  set -- -o "$out" --package-name main -Itest test/main.c test/test.c test/api/*.c
  archs=amd64
else
  out=
fi
for arch in $archs; do
  dest=${out:-compat/internal/engine/wren_${os}_${arch}.go}
  if [ -n "$out" ]; then
    TARGET_GOOS="$os" TARGET_GOARCH="$arch" go run modernc.org/ccgo/v4@v4.27.0 "$@" \
      -DWREN_COMPUTED_GOTO=0 -Dinline= -Isrc/include -Isrc/vm -Isrc/optional src/vm/*.c src/optional/*.c
  else
    TARGET_GOOS="$os" TARGET_GOARCH="$arch" go run modernc.org/ccgo/v4@v4.27.0 \
      -o "$dest" --package-name engine --prefix-external X \
      -DWREN_COMPUTED_GOTO=0 -Dinline= -Isrc/include -Isrc/vm -Isrc/optional src/vm/*.c src/optional/*.c
  fi
  # GCC's cbrt intrinsic isn't linked by ccgo v4.27. Supply Go's math.Cbrt.
  sed -e 's/iqlibc[.]X__builtin_cbrt/wrenCbrt/g' -e 's/iqlibc[.]__builtin_cbrt/wrenCbrt/g' "$dest" > "$dest.tmp"
  mv "$dest.tmp" "$dest"
done
