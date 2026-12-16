#!/bin/sh
# Add the 7z and tar fixtures to testdata/archives/ (GONZBD-173).
#
# Developer-only. CI never runs it; tests use the committed fixtures. The
# content is the tree already described by testdata/archives/SHA256SUMS: it is
# unpacked from zip-stored.zip, so SHA256SUMS stays valid and the RAR and ZIP
# fixtures are left alone. gen-archive-fixtures.sh calls this script at its end.
#
# Needs: the 7-Zip command line (`7zz`, `7z` or `7za`; macOS: brew install
# sevenzip), unzip, tar, gzip, xz, bzip2, zstd.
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

rm -f "$OUT"/7z-* "$OUT"/tar-* "$OUT"/single-*
# 7z: single, multi-volume (8 KiB volumes, .7z.001 ...), encrypted data, and
# encrypted data plus headers (-mhe=on).
(cd "$SRC" && "$SEVENZ" a -bso0 -bsp0 -r "$OUT/7z-single.7z" .)
(cd "$SRC" && "$SEVENZ" a -bso0 -bsp0 -r -v8k "$OUT/7z-multivolume.7z" .)
(cd "$SRC" && "$SEVENZ" a -bso0 -bsp0 -r -p"$PASS" "$OUT/7z-enc-data.7z" .)
(cd "$SRC" && "$SEVENZ" a -bso0 -bsp0 -r -p"$PASS" -mhe=on "$OUT/7z-enc-headers.7z" .)
# tar, tar.gz, tar.xz (no macOS resource-fork files).
export COPYFILE_DISABLE=1
(cd "$SRC" && tar -cf "$OUT/tar-plain.tar" .)
(cd "$SRC" && tar -czf "$OUT/tar-gzip.tar.gz" .)
(cd "$SRC" && tar -cJf "$OUT/tar-xz.tar.xz" .)
(cd "$SRC" && tar -cf - . | bzip2 -9 >"$OUT/tar-bzip2.tar.bz2")
(cd "$SRC" && tar -cf - . | zstd -q -19 -o "$OUT/tar-zstd.tar.zst")
# Single compressed files that are not tars: docs/readme.txt, four ways.
rm -f "$OUT"/single-*
gzip -9 -n -c "$SRC/docs/readme.txt" >"$OUT/single-readme.txt.gz"
xz -9 -c "$SRC/docs/readme.txt" >"$OUT/single-readme.txt.xz"
bzip2 -9 -c "$SRC/docs/readme.txt" >"$OUT/single-readme.txt.bz2"
zstd -q -19 -c "$SRC/docs/readme.txt" >"$OUT/single-readme.txt.zst"

# Hostile 7z archives. 7-Zip will not store a ".." path itself, so the names
# are made with placeholders of the same length (header compression off) and
# patched in the header, whose CRCs are then recomputed.
mkdir "$WORK/hostile"
(
	cd "$WORK/hostile"
	for n in ok0000.txt tr00000.txt ab00000.txt cd00000.txt abs0000.txt; do echo "data of $n" >"$n"; done
	mkfifo pipe0000
	ln -s ../../outside link0000
	"$SEVENZ" a -bso0 -bsp0 -mhc=off -mx0 "$OUT/7z-hostile.7z" ok0000.txt tr00000.txt ab00000.txt cd00000.txt abs0000.txt
	"$SEVENZ" a -bso0 -bsp0 -snl "$OUT/7z-symlink.7z" link0000 ok0000.txt
	"$SEVENZ" a -bso0 -bsp0 -snl "$OUT/7z-fifo.7z" pipe0000 ok0000.txt
)
python3 -I - "$OUT/7z-hostile.7z" <<'PY'
import struct, sys, zlib
path = sys.argv[1]
b = bytearray(open(path, "rb").read())
swap = {
    "tr00000.txt": "../evil.txt",      # traversal
    "ab00000.txt": "Same000.txt",        # two names that differ only in case
    "cd00000.txt": "SAME000.TXT",
    "abs0000.txt": "/abs/ev.txt",      # absolute
}
for old, new in swap.items():
    old16, new16 = old.encode("utf-16-le"), new.encode("utf-16-le")
    assert len(old16) == len(new16) and b.count(old16) == 1, old
    i = b.index(old16)
    b[i:i + len(old16)] = new16
off, size = struct.unpack_from("<QQ", b, 12)
struct.pack_into("<I", b, 28, zlib.crc32(bytes(b[32 + off:32 + off + size])))
struct.pack_into("<I", b, 8, zlib.crc32(bytes(b[12:32])))
open(path, "wb").write(b)
PY

# A 7z whose LZMA2 header asks for a 2 GiB dictionary (property byte 38), for the
# MaxDictMB check. 7-Zip shrinks the dictionary to the data size, so the
# property byte is patched in the plain header and the CRCs recomputed.
(cd "$SRC" && "$SEVENZ" a -bso0 -bsp0 -mhc=off -m0=lzma2:d=64k "$OUT/7z-bigdict.7z" run.sh)
python3 -I - "$OUT/7z-bigdict.7z" <<'PY'
import struct, sys, zlib
path = sys.argv[1]
b = bytearray(open(path, "rb").read())
off, size = struct.unpack_from("<QQ", b, 12)
hdr = 32 + off
pat = bytes([0x21, 0x21, 0x01])
i = b.index(pat, hdr)
assert b.count(pat, hdr) == 1
b[i + 3] = 38
struct.pack_into("<I", b, 28, zlib.crc32(bytes(b[hdr:hdr + size])))
struct.pack_into("<I", b, 8, zlib.crc32(bytes(b[12:32])))
open(path, "wb").write(b)
PY

echo "7z fixtures made with: $("$SEVENZ" 2>&1 | sed -n 2p)"
ls -l "$OUT"/7z-* "$OUT"/tar-* "$OUT"/single-*
