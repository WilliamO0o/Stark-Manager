#!/bin/sh
set -eu
out=$(realpath -m "${1:?Indique o diretório de saída}")
sysroot=$(realpath "${K36_SYSROOT:?Indique o sysroot ARM64 do K36}")
cd "$(dirname "$0")/../.."
[ -z "$(git status --porcelain)" ] || { echo 'Use um checkout limpo.' >&2; exit 1; }
version=0.5.5
source_date_epoch=$(git log -1 --format=%ct)
export SOURCE_DATE_EPOCH="$source_date_epoch"
mkdir -p "$out"
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
pkg="$work/deb"
meta="packaging/v$version"
install -d "$pkg/DEBIAN" "$pkg/usr/bin" "$pkg/usr/share/applications"
install -m 0644 "$meta/control" "$pkg/DEBIAN/control"
install -m 0644 "$meta/stark-manager.desktop" "$pkg/usr/share/applications/stark-manager.desktop"
CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -trimpath -tags sdl2 -o "$pkg/usr/bin/stark" ./cmd/stark
CC="aarch64-linux-gnu-gcc --sysroot=$sysroot" \
CGO_CPPFLAGS="-I$sysroot/usr/include/aarch64-linux-gnu" \
PKG_CONFIG_SYSROOT_DIR="$sysroot" \
PKG_CONFIG_LIBDIR="$sysroot/usr/lib/aarch64-linux-gnu/pkgconfig:$sysroot/usr/share/pkgconfig" \
PKG_CONFIG_PATH= CGO_ENABLED=1 GOOS=linux GOARCH=arm64 \
    go build -trimpath -tags sdl2 -o "$work/stark" ./cmd/stark
# Declare the highest glibc symbol version required by the actual Ubuntu build.
glibc=$(readelf --version-info "$pkg/usr/bin/stark" | sed -n 's/.*Name: GLIBC_\([0-9.]*\).*/\1/p' | sort -V | tail -n1)
test -n "$glibc"
sed -i "s/libc6 (>= [0-9.]*)/libc6 (>= $glibc)/" "$pkg/DEBIAN/control"
deb="stark-manager_${version}_amd64.deb"
zip="stark-manager-v$version-k36-arm64.zip"
dpkg-deb --root-owner-group --build "$pkg" "$out/$deb"
python3 "$meta/build-k36-zip.py" "$work/stark" "$out/$zip"
(cd "$out" && sha256sum "$zip" "$deb" > SHA256SUMS && sha256sum -c SHA256SUMS)
