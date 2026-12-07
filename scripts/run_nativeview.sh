#!/usr/bin/env bash
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
NATIVEVIEW_ROOT="$(cd "$REPO_ROOT/../nativeView" && pwd)"
BUILD_DIR="$NATIVEVIEW_ROOT/build-bento-go-shared"

npm --prefix "$REPO_ROOT/web" run build

LIBRARY="$(find "$BUILD_DIR" -name 'libnativeview.dylib' -o -name 'libnativeview.so' -o -name 'nativeview.dll' 2>/dev/null | head -n 1)"
if [[ ! -f "$BUILD_DIR/CMakeCache.txt" ]]; then
  cmake -S "$NATIVEVIEW_ROOT" -B "$BUILD_DIR" \
    -DNV_BUILD_SHARED=ON \
    -DNV_BUILD_TESTS=OFF \
    -DNV_ENFORCE_FILE_LIMITS=OFF \
    -DCMAKE_BUILD_TYPE=Release
fi
if [[ -z "$LIBRARY" ]] || [[ -n "$(find "$NATIVEVIEW_ROOT/modules" -type f -newer "$LIBRARY" -print -quit 2>/dev/null)" ]]; then
  cmake --build "$BUILD_DIR" --target nativeview_shared -j"${NV_JOBS:-8}"
  LIBRARY="$(find "$BUILD_DIR" -name 'libnativeview.dylib' -o -name 'libnativeview.so' -o -name 'nativeview.dll' 2>/dev/null | head -n 1)"
fi
if [[ -z "$LIBRARY" ]]; then
  echo "Could not find the built NativeView shared library" >&2
  exit 1
fi
LIBRARY_DIR="$(cd "$(dirname "$LIBRARY")" && pwd)"

cd "$REPO_ROOT"
export CGO_LDFLAGS="-L$LIBRARY_DIR -Wl,-rpath,$LIBRARY_DIR${CGO_LDFLAGS:+ $CGO_LDFLAGS}"
mkdir -p bin
go build -tags nativeview -o bin/bento-desktop ./cmd/bento-desktop
exec "$REPO_ROOT/bin/bento-desktop" -frontend "$REPO_ROOT/web/dist"
