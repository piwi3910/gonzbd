#!/bin/sh
# Telemetry overhead (GONZBD-81.2): the healthy-download scenario with
# collection off (-no-metrics), on at the production cadence (2s sampler) and
# on at a stress cadence (sampler plus a text scrape every 100ms), alternated
# so drift hits all three alike. One fresh `gonzbd bench` process per run (the
# server runs in a child process, so the CPU is gonzbd's alone).
#
#   internal/bench/overhead.sh ./bin/gonzbd [runs]   > overhead.tsv
#
# Environment: SIZE (default 2GiB), CONNS (20), DEPTH (1).
# Output is tab-separated, one row per run; docs/spikes/metrics-overhead.md
# summarises it (median CPU seconds and the overhead against "off").
set -eu
BIN=${1:?usage: overhead.sh <gonzbd binary> [runs]}
RUNS=${2:-9}
SIZE=${SIZE:-2GiB}
CONNS=${CONNS:-20}
DEPTH=${DEPTH:-1}

printf 'mode\trun\twall_s\tdecoded_MBps\tcpu_s\tcpu_user_s\tcpu_sys_s\tpeak_rss_MiB\n'
i=1
while [ "$i" -le "$RUNS" ]; do
	for mode in off on stress; do
		case $mode in
		off) extra="-no-metrics" ;;
		on) extra="" ;;
		stress) extra="-metrics-interval 100ms" ;;
		esac
		# shellcheck disable=SC2086
		"$BIN" bench -size "$SIZE" -conns "$CONNS" -depth "$DEPTH" -verify=false -json $extra |
			jq -r --arg m "$mode" --arg i "$i" '[
        $m, $i,
        (.Wall / 1e9 * 1000 | round / 1000), (.DecodedMBps | round),
        ((.CPUUser + .CPUSys) / 1e9 * 1000 | round / 1000),
        (.CPUUser / 1e9 * 1000 | round / 1000), (.CPUSys / 1e9 * 1000 | round / 1000),
        (.PeakRSS / 1048576 | round)
      ] | @tsv'
	done
	i=$((i + 1))
done
