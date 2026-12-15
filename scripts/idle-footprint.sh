#!/bin/sh
# Measures the idle footprint of `gonzbd serve`: the anonymous memory a cgroup charges for it
# (memory.stat "anon", the figure the benchmark reports) and the CPU it burns doing nothing.
#
# usage: scripts/idle-footprint.sh <linux gonzbd binary> [runs]
#
# The binary must be built for the architecture Docker runs, for example
#   docker run --rm -v "$PWD":/src -w /src golang:1.27-bookworm \
#     go build -trimpath -ldflags '-s -w' -o /src/bin/gonzbd-linux ./cmd/gonzbd
# Each run starts a fresh container with an empty state directory, waits 40 s (start-up work and
# the one-time memory release have finished by then), then reads the cgroup counters and the CPU
# time used over the next 30 s. It prints one line per run and the median of each column.
# macOS has no cgroup and its RSS is not comparable, hence the container.
set -eu

bin=${1:?usage: idle-footprint.sh <linux gonzbd binary> [runs]}
runs=${2:-5}
dir=$(cd "$(dirname "$bin")" && pwd)
name=$(basename "$bin")

out=$(mktemp)
trap 'rm -f "$out"' EXIT
i=0
while [ "$i" -lt "$runs" ]; do
	i=$((i + 1))
	docker run --rm --user 65532:65532 --memory 512m -v "$dir":/b:ro debian:bookworm-slim sh -c '
mkdir -p /tmp/st /tmp/dl
export HOME=/tmp GONZBD_STATE_DIR=/tmp/st GONZBD_TEMP_DIR=/tmp/dl/tmp GONZBD_INCOMPLETE_DIR=/tmp/dl/inc GONZBD_COMPLETE_DIR=/tmp/dl/c GONZBD_LISTEN=127.0.0.1:8080
/b/'"$name"' serve >/tmp/log 2>&1 &
sleep 40
cg=/sys/fs/cgroup
c0=$(awk "/usage_usec/{print \$2}" $cg/cpu.stat)
sleep 30
c1=$(awk "/usage_usec/{print \$2}" $cg/cpu.stat)
a1=$(awk "/^anon /{print \$2}" $cg/memory.stat)
echo "$((a1 / 1024)) $(((c1 - c0) / 1000))"
' | tail -1 >>"$out"
	tail -1 "$out" | awk -v n="$i" '{printf "run %d: anon %.1f MiB, idle CPU %d ms per 30 s\n", n, $1 / 1024, $2}'
done
median() { sort -n | awk '{v[NR] = $1} END {print v[int((NR + 1) / 2)]}'; }
a=$(awk '{print $1}' "$out" | median)
c=$(awk '{print $2}' "$out" | median)
awk -v a="$a" -v c="$c" 'BEGIN {printf "median: anon %.1f MiB, idle CPU %d ms per 30 s\n", a / 1024, c}'
