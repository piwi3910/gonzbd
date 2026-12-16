#!/bin/sh
# Add the split ZIP fixtures to testdata/archives/.
#
# Developer-only. CI never runs it. Needs Info-ZIP zip and unzip (macOS ships
# both). Makes, from the tree of zip-stored.zip plus one 150 KB random file
# (big.bin) so that entries cross part boundaries:
#   zip-split-tree.z01 .z02 .zip   spanned, 64 KB parts, stored entries
#   zip-split-enc.z01 .z02 .zip    spanned, deflated, ZipCrypto (password secret-pass)
#   zip-bytesplit.zip.001 .002 ... the same archive cut into 64 KB pieces
# The expected content is SHA256SUMS plus big.bin, whose checksum is in
# internal/archive/zip_split_test.go and printed here.
set -eu

OUT="$(cd "$(dirname "$0")/.." && pwd)/testdata/archives"
PASS=secret-pass
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
SRC="$WORK/src"
mkdir "$SRC"
unzip -q "$OUT/zip-stored.zip" -d "$SRC"
head -c 150000 /dev/urandom >"$SRC/big.bin"

rm -f "$OUT"/zip-split-tree.* "$OUT"/zip-split-enc.* "$OUT"/zip-bytesplit.*
(cd "$SRC" && zip -q -r -0 -X -s 64k "$OUT/zip-split-tree.zip" .)
(cd "$SRC" && zip -q -r -X -s 64k -P "$PASS" "$OUT/zip-split-enc.zip" .)
# Info-ZIP's own merge (zip -s 0) of a spanned archive is not reliable, so the
# byte-split set is cut from a plain archive of the same tree.
(cd "$SRC" && zip -q -r -0 -X "$WORK/merged.zip" .)
n=1
size=$(wc -c <"$WORK/merged.zip")
off=0
while [ "$off" -lt "$size" ]; do
	dd if="$WORK/merged.zip" of="$(printf '%s/zip-bytesplit.zip.%03d' "$OUT" "$n")" bs=65536 skip=$((n - 1)) count=1 2>/dev/null
	n=$((n + 1))
	off=$((off + 65536))
done
echo "big.bin sha256: $(shasum -a 256 "$SRC/big.bin" | cut -d' ' -f1)"
ls -l "$OUT"/zip-split-tree.* "$OUT"/zip-split-enc.* "$OUT"/zip-bytesplit.*
