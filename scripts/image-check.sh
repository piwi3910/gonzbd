#!/usr/bin/env bash
# Verify the hardening properties of a gonzbd image.
# Usage: scripts/image-check.sh <image>
# Checks: non-root user, `version` runs on a read-only root filesystem, and no
# node, postgres, psql or nats-server binary and no external archive or PAR2
# tool (unrar, rar, 7z, 7za, 7zz, par2, par2cmdline, unzip) is in the image.
set -uo pipefail

image="${1:-}"
if [ -z "$image" ]; then
	echo "usage: $0 <image>" >&2
	exit 2
fi

fail=0
ok() { echo "ok:   $*"; }
bad() {
	echo "FAIL: $*" >&2
	fail=1
}

user="$(docker image inspect --format '{{.Config.User}}' "$image")" || {
	echo "cannot inspect $image" >&2
	exit 1
}
case "$user" in
"" | root | 0 | 0:* | root:*) bad "image user is '${user}', want a non-root user" ;;
*) ok "image user is $user" ;;
esac

if out="$(docker run --rm --read-only --tmpfs /tmp "$image" version 2>&1)"; then
	ok "version runs with --read-only: $out"
else
	bad "version failed with --read-only: $out"
fi

cid="$(docker create "$image")" || {
	echo "docker create failed" >&2
	exit 1
}
trap 'docker rm -f "$cid" >/dev/null 2>&1' EXIT
listing="$(docker export "$cid" | tar -t)" || {
	echo "docker export failed" >&2
	exit 1
}
for bin in node nodejs postgres psql nats-server unrar rar 7z 7za 7zz par2 par2cmdline unzip; do
	if grep -Eq "(^|/)${bin}\$" <<<"$listing"; then
		bad "found forbidden binary: $bin"
	else
		ok "no $bin in image"
	fi
done

exit "$fail"
