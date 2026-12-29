#!/usr/bin/env sh

set -e

wasi_loc="$1"
if [ -z "$wasi_loc" ]; then
    echo "please provide <wasi loc>" >&2
    exit 1
fi

# TagLib counts on long having 64 bits; in wasm32 it has 32.
patch -d taglib -p1 <patches/large-files.patch
trap 'patch -R -d taglib -p1 <patches/large-files.patch' EXIT

cmake -DWASI_SDK_PREFIX="$wasi_loc" -DCMAKE_TOOLCHAIN_FILE="$wasi_loc/share/cmake/wasi-sdk.cmake" -B build .
cmake --build build --target taglib
mv build/taglib.wasm .

wasm-opt --strip -c -O3 taglib.wasm -o taglib.wasm
