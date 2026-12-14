#!/bin/sh
# Regenerate the committed archive fixtures in testdata/archives/ (GONZBD-49).
#
# Developer-only: it downloads RARLAB's command-line `rar` (a trial build is
# enough) into a temporary directory and runs it. CI never runs this script;
# tests use the committed fixtures. The generated files carry random data, so
# regenerating changes every archive and testdata/archives/SHA256SUMS. Commit
# them together.
#
# Needs: curl, tar, zip, shasum. Supported hosts: macOS arm64, Linux x86_64.
set -eu

# RAR 7 can no longer create RAR 4 archives, so those come from RAR 6.24.
RARVER=723
RAR4VER=624
OUT="$(cd "$(dirname "$0")/.." && pwd)/testdata/archives"
PASS=secret-pass
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

case "$(uname -s)-$(uname -m)" in
Darwin-arm64) PKGPFX="rarmacos-arm" ;;
Linux-x86_64) PKGPFX="rarlinux-x64" ;;
*)
	echo "unsupported host $(uname -s)-$(uname -m): get rar from https://www.rarlab.com/download.htm" >&2
	exit 1
	;;
esac

fetch() { # fetch <version> -> prints the path of the rar binary
	pkg="$PKGPFX-$1"
	curl -fsSL "https://www.rarlab.com/rar/$pkg.tar.gz" -o "$WORK/$pkg.tar.gz"
	mkdir "$WORK/$pkg"
	tar -xzf "$WORK/$pkg.tar.gz" -C "$WORK/$pkg"
	echo "$WORK/$pkg/rar/rar"
}
RAR=$(fetch $RARVER)
RAR4=$(fetch $RAR4VER)

# Source tree. Small on purpose: the whole fixture set stays well under 2 MiB.
SRC="$WORK/src"
mkdir -p "$SRC/docs/deep"
head -c 12288 /dev/urandom >"$SRC/a.bin"
head -c 8192 /dev/urandom >"$SRC/docs/deep/c.bin"
i=0
: >"$SRC/docs/readme.txt"
while [ $i -lt 120 ]; do
	echo "line $i: the quick brown fox jumps over the lazy dog" >>"$SRC/docs/readme.txt"
	i=$((i + 1))
done
: >"$SRC/empty.txt"
printf 'unicode name \xc3\xa9\n' >"$SRC/$(printf 'caf\xc3\xa9-\xe2\x82\xac.txt')"
printf '#!/bin/sh\necho hi\n' >"$SRC/run.sh"
chmod 755 "$SRC/run.sh"
touch -t 202401021504.05 "$SRC"/*.* "$SRC"/docs/readme.txt "$SRC"/docs/deep/c.bin

rm -rf "$OUT"
mkdir -p "$OUT"

# Expected content: "<sha256>  <size>  <path>" for every regular file.
(
	cd "$SRC"
	find . -type f | sed 's|^\./||' | LC_ALL=C sort | while IFS= read -r f; do
		h=$(shasum -a 256 "$f" | cut -d' ' -f1)
		s=$(wc -c <"$f" | tr -d ' ')
		printf '%s  %s  %s\n' "$h" "$s" "$f"
	done
) >"$OUT/SHA256SUMS"

# mk <archive> <rar options>: add the whole source tree.
mk() {
	name=$1
	shift
	tool=$RAR
	case "$name" in rar4-*) tool=$RAR4 ;; esac
	(cd "$SRC" && "$tool" a -idq -r "$@" "$OUT/$name" -- *)
}

mk rar5-single.rar -ma5
mk rar5-stored.rar -ma5 -m0
mk rar5-solid.rar -ma5 -s
mk rar5-enc-data.rar -ma5 -p$PASS
mk rar5-enc-headers.rar -ma5 -hp$PASS
mk rar5-recovery.rar -ma5 -rr5%
mk rar5-multivolume.rar -ma5 -v8k
mk rar4-single.rar -ma4
mk rar4-solid.rar -ma4 -s
mk rar4-enc-data.rar -ma4 -p$PASS
mk rar4-enc-headers.rar -ma4 -hp$PASS
mk rar4-recovery.rar -ma4 -rr5%
mk rar4-multivolume.rar -ma4 -v8k -vn

# Symlink entry stored as a symlink (-ol), pointing outside the tree.
mkdir "$WORK/lnk"
ln -s ../../outside "$WORK/lnk/escape"
echo data >"$WORK/lnk/file.txt"
(cd "$WORK/lnk" && "$RAR" a -idq -ma5 -ol "$OUT/rar5-symlink.rar" escape file.txt)

# Hostile names: -ap prefixes a path inside the archive, which lets us store
# "../" and absolute entries. Extraction must refuse to write outside Dest.
mkdir "$WORK/hostile"
echo evil >"$WORK/hostile/x.txt"
for fmt in 5 4; do
	tool=$RAR
	[ $fmt = 4 ] && tool=$RAR4
	a="$OUT/rar$fmt-traversal.rar"
	(cd "$WORK/hostile" && "$tool" a -idq -ma$fmt -ap../../evil "$a" x.txt &&
		"$tool" a -idq -ma$fmt -ap/abs/evil "$a" x.txt &&
		"$tool" a -idq -ma$fmt -ap'ok/../../up' "$a" x.txt &&
		"$tool" a -idq -ma$fmt "$a" x.txt)
done

# 300 MB of zeros packed with a 512 MB dictionary: a few KB on disk, but needs a
# big dictionary to extract (exercises the MaxDictMB limit).
mkdir "$WORK/bigdict"
head -c 300000000 /dev/zero >"$WORK/bigdict/zeros.bin"
(cd "$WORK/bigdict" && "$RAR" a -idq -ma5 -m1 -md512m "$OUT/rar5-bigdict.rar" zeros.bin)
rm -rf "$WORK/bigdict"

# Tiny archives: fast seeds for FuzzExtractRAR.
mkdir "$WORK/tiny"
printf 'hello fuzz\n' >"$WORK/tiny/hello.txt"
(cd "$WORK/tiny" && "$RAR" a -idq -ma5 "$OUT/rar5-tiny.rar" hello.txt && "$RAR4" a -idq -ma4 "$OUT/rar4-tiny.rar" hello.txt)
(cd "$WORK/tiny" && "$RAR" a -idq -ma5 -hpseed "$OUT/rar5-tiny-enc.rar" hello.txt)

# ZIPs.
(cd "$SRC" && zip -q -r -0 -X "$OUT/zip-stored.zip" .)
(cd "$SRC" && zip -q -r -9 -X "$OUT/zip-deflate.zip" .)
(cd "$SRC" && zip -q -r -fz -X "$OUT/zip-zip64.zip" .)
(cd "$SRC" && zip -q -r -X -P "$PASS" "$OUT/zip-encrypted.zip" .)
# Split ZIP (zip's minimum part size is 64 KB): its own 150 KB file.
mkdir "$WORK/split"
head -c 150000 /dev/urandom >"$WORK/split/big.bin"
(cd "$WORK/split" && zip -q -X -s 64k "$OUT/zip-split.zip" big.bin)

echo "password for encrypted fixtures: $PASS"
echo "rar versions: $("$RAR" | sed -n 2p) / $("$RAR4" | sed -n 2p)"
du -sk "$OUT"

# 7z and tar fixtures, made from the tree above.
sh "$(dirname "$0")/gen-7z-tar-fixtures.sh"
