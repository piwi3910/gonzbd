#!/bin/sh
# Add the ZIP compression-method and encryption fixtures to testdata/archives/.
#
# Developer-only. CI never runs it; tests use the committed fixtures. Like
# gen-7z-tar-fixtures.sh it unpacks zip-stored.zip, so SHA256SUMS stays valid
# and only the zip-method-*, zip-aes-* and zip-zipcrypto-* files change.
#
# Needs: Info-ZIP zip and unzip, the 7-Zip command line (7zz, 7z or 7za) and
# Python 3.14 (zstd in the standard library).
set -eu

OUT="$(cd "$(dirname "$0")/.." && pwd)/testdata/archives"
PASS=secret-pass
SEVENZ=
for c in 7zz 7z 7za; do
	if command -v "$c" >/dev/null 2>&1; then
		SEVENZ=$c
		break
	fi
done
[ -n "$SEVENZ" ] || {
	echo "needs the 7-Zip command line (7zz, 7z or 7za)" >&2
	exit 1
}
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
SRC="$WORK/src"
mkdir "$SRC"
unzip -q "$OUT/zip-stored.zip" -d "$SRC"

rm -f "$OUT"/zip-method-* "$OUT"/zip-aes-* "$OUT"/zip-zipcrypto-*
# Info-ZIP: traditional encryption over stored entries (the deflated variant is
# zip-encrypted.zip, made by gen-archive-fixtures.sh).
(cd "$SRC" && zip -q -r -X -0 -P "$PASS" "$OUT/zip-zipcrypto-stored.zip" .)
# 7-Zip: LZMA (14), PPMd (98) and Deflate64 (9; read as unsupported), and WinZip AES
# at the three key sizes, deflated.
(cd "$SRC" && "$SEVENZ" a -bso0 -bsp0 -tzip -mm=LZMA -r "$OUT/zip-method-lzma.zip" .)
(cd "$SRC" && "$SEVENZ" a -bso0 -bsp0 -tzip -mm=PPMd -r "$OUT/zip-method-ppmd.zip" .)
(cd "$SRC" && "$SEVENZ" a -bso0 -bsp0 -tzip -mm=Deflate64 -r "$OUT/zip-method-deflate64.zip" .)
for bits in 128 192 256; do
	(cd "$SRC" && "$SEVENZ" a -bso0 -bsp0 -tzip -mm=Deflate -r -p"$PASS" -mem=AES$bits "$OUT/zip-aes-$bits.zip" .)
done
# bzip2 (12), zstd (93) and xz (95): Apple's zip has no bzip2 and no common zip tool writes the others, so the archive is
# assembled here with the codecs of Python 3.14.
python3 -I - "$SRC" "$OUT" <<'PY'
import bz2, compression.zstd, lzma, os, struct, sys, time, zlib
src, out = sys.argv[1:3]

def dos(ts):
    t = time.localtime(ts)
    return ((t.tm_year - 1980) << 9 | t.tm_mon << 5 | t.tm_mday) << 16 | (t.tm_hour << 11 | t.tm_min << 5 | t.tm_sec // 2)

def build(path, method, comp):
    ents, body = [], bytearray()
    for root, dirs, files in sorted(os.walk(src)):
        dirs.sort()
        for f in sorted(files):
            p = os.path.join(root, f)
            name = os.path.relpath(p, src).replace(os.sep, "/").encode()
            data = open(p, "rb").read()
            c = comp(data) if data else b""
            m = method if data else 0
            st = os.stat(p)
            dt = dos(st.st_mtime)
            crc = zlib.crc32(data)
            hdr = struct.pack("<IHHHHHIIIHH", 0x04034b50, 63 if m else 20, 0x800, m, dt & 0xffff, dt >> 16, crc, len(c), len(data), len(name), 0)
            ents.append((name, m, dt, crc, len(c), len(data), len(body), (0o100000 | (st.st_mode & 0o777)) << 16))
            body += hdr + name + c
    cd = bytearray()
    for name, m, dt, crc, cs, us, off, attr in ents:
        cd += struct.pack("<IHHHHHHIIIHHHHHII", 0x02014b50, 3 << 8 | 63, 63 if m else 20, 0x800, m, dt & 0xffff, dt >> 16, crc, cs, us, len(name), 0, 0, 0, 0, attr, off) + name
    end = struct.pack("<IHHHHIIH", 0x06054b50, 0, 0, len(ents), len(ents), len(cd), len(body), 0)
    open(path, "wb").write(bytes(body) + bytes(cd) + end)

build(out + "/zip-method-bzip2.zip", 12, bz2.compress)
build(out + "/zip-method-zstd.zip", 93, compression.zstd.compress)
build(out + "/zip-method-xz.zip", 95, lambda d: lzma.compress(d, format=lzma.FORMAT_XZ))
PY
ls -l "$OUT"/zip-method-* "$OUT"/zip-aes-* "$OUT"/zip-zipcrypto-*
