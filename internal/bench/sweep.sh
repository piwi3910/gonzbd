#!/bin/sh
# Memory/concurrency sweep for GONZBD-22: one fresh `gonzbd bench` process per
# configuration, so peak RSS (a process-lifetime maximum) is exact per run.
#
#   internal/bench/sweep.sh ./bin/gonzbd > sweep.tsv
#
# Environment: SIZE (default 512MiB), BUDGETS, DEPTHS, CONNS, LATENCIES.
# Output is tab-separated with a header row. Numbers are machine-local and
# against a synthetic loopback server; see docs/spikes/memory-tuning.md.
set -eu
BIN=${1:?usage: sweep.sh <gonzbd binary>}
SIZE=${SIZE:-512MiB}
BUDGETS=${BUDGETS:-"32MiB 64MiB 128MiB 256MiB 512MiB"}
DEPTHS=${DEPTHS:-"1 2 4 8"}
CONNS=${CONNS:-"4 20 50"}
LATENCIES=${LATENCIES:-"0ms 20ms"}

printf 'latency\tconns\tdepth\tbudget\twall_s\tdecoded_MBps\tnet_MBps\tcpu_s\tpeak_rss_MiB\theap_inuse_MiB\theap_sys_MiB\tmallocs\talloc_MiB\tserver_conns\n'
for lat in $LATENCIES; do
	for c in $CONNS; do
		for d in $DEPTHS; do
			for b in $BUDGETS; do
				"$BIN" bench -size "$SIZE" -latency "$lat" -conns "$c" -depth "$d" -membudget "$b" -verify=false -json |
					jq -r --arg lat "$lat" --arg b "$b" '[
            $lat, .Cfg.Conns, .Cfg.Depth, $b,
            (.Wall / 1e9 * 100 | round / 100), (.DecodedMBps | round), (.NetMBps | round),
            ((.CPUUser + .CPUSys) / 1e9 * 100 | round / 100),
            (.PeakRSS / 1048576 | round), (.HeapInusePeak / 1048576 | round), (.HeapSysPeak / 1048576 | round),
            .Mallocs, (.AllocBytes / 1048576 | round), .ServerMaxConns
          ] | @tsv'
			done
		done
	done
done
