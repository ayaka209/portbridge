#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SRC="$ROOT/third_party/libzt-src"
OUT="$ROOT/third_party/libzt"
LIBZT_REPO="${LIBZT_REPO:-https://github.com/zerotier/libzt.git}"
LIBZT_REF="${LIBZT_REF:-a707ea6ae0910efdc1125d04758c411e2e9ea4f9}"

if [ ! -d "$SRC/.git" ]; then
	git clone "$LIBZT_REPO" "$SRC"
fi
git -C "$SRC" fetch --quiet origin
git -C "$SRC" checkout --quiet "$LIBZT_REF"
git -C "$SRC" submodule update --init --recursive --quiet

cmake -DCMAKE_POLICY_VERSION_MINIMUM=3.5 \
	-DBUILD_HOST=True \
	-DBUILD_HOST_SELFTEST=FALSE \
	-DCMAKE_BUILD_TYPE=Release \
	-S "$SRC" -B "$SRC/build"
cmake --build "$SRC/build" --parallel

mkdir -p "$OUT/lib" "$OUT/include"
cp "$SRC/build/lib/libzt.a" "$OUT/lib/libzt.a"
cp "$SRC/include/ZeroTierSockets.h" "$OUT/include/ZeroTierSockets.h"
cp "$SRC/LICENSE.txt" "$OUT/LICENSE.txt"
echo "libzt built into $OUT"
