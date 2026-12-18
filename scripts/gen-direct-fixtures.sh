#!/bin/sh
# Add the direct unpack fixtures to testdata/direct/ (GONZBD-ADR-4, 7z and ZIP).
#
# Developer-only. CI never runs it. Needs Info-ZIP zip and the 7-Zip command
# line (7zz, 7z or 7za). Makes the same five 50 KB random files (f1.bin ...
# f5.bin, plus a small note.txt) in every layout, with parts of 64 KiB so that
# each file lies in a part or two of its own and the first files are complete
# long before the last part:
#   d7z.7z.001 ...        7z, not solid, stored (-mx=0), 64 KiB volumes
#   dzip.zip.001 ...      stored ZIP cut into 64 KiB pieces
#   dspan.z01 ... .zip    stored ZIP, spanned, 64 KiB parts
#   dzipenc.zip.001 ...   ZipCrypto (password secret-pass), deflated, cut
# The expected content is SHA256SUMS in the same directory.
set -eu

OUT="$(cd "$(dirname "$0")/.." && pwd)/testdata/direct"
PASS=secret-pass
for c in 7zz 7z 7za; do
	if command -v "$c" >/dev/null 2>&1; then
		SZ="$c"
		break
	fi
done
[ -n "${SZ:-}" ] || {
	echo "needs the 7-Zip command line (7zz, 7z or 7za)" >&2
	exit 1
}
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
SRC="$WORK/src"
mkdir "$SRC"
for n in 1 2 3 4 5; do head -c 50000 /dev/urandom >"$SRC/f$n.bin"; done
echo "direct unpack fixture" >"$SRC/note.txt"

mkdir -p "$OUT"
rm -f "$OUT"/d7z.* "$OUT"/dzip.* "$OUT"/dspan.* "$OUT"/dzipenc.* "$OUT"/SHA256SUMS

cut_into() { # file prefix: cut file into 64 KiB pieces named prefix.001, .002 ...
	n=1
	size=$(wc -c <"$1")
	off=0
	while [ "$off" -lt "$size" ]; do
		dd if="$1" of="$(printf '%s.%03d' "$2" "$n")" bs=65536 skip=$((n - 1)) count=1 2>/dev/null
		n=$((n + 1))
		off=$((off + 65536))
	done
}

(cd "$SRC" && "$SZ" a -mx=0 -ms=off -v65536b "$OUT/d7z.7z" . >/dev/null)
(cd "$SRC" && zip -q -r -0 -X "$WORK/plain.zip" .)
cut_into "$WORK/plain.zip" "$OUT/dzip.zip"
(cd "$SRC" && zip -q -r -0 -X -s 64k "$OUT/dspan.zip" .)
(cd "$SRC" && zip -q -r -X -P "$PASS" "$WORK/enc.zip" .)
cut_into "$WORK/enc.zip" "$OUT/dzipenc.zip"
(cd "$SRC" && find . -type f | sed 's|^\./||' | sort | while read -r f; do
	printf '%s  %s  %s\n' "$(shasum -a 256 "$f" | cut -d' ' -f1)" "$(wc -c <"$f" | tr -d ' ')" "$f"
done) >"$OUT/SHA256SUMS"
ls -l "$OUT"
