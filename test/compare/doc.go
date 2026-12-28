// Package compare is the comparative benchmark of Gonzo against SABnzbd and
// NZBGet (GONZBD-97, spec section 17).
//
// TestCompare starts a fixtures container (test/compare/cmd/fixtures: a
// synthetic Usenet provider serving the section 17 corpora) and, per scenario
// and repetition, one container per downloader with identical CPU, memory,
// storage and server settings. It submits the same NZBs through each client's
// own API, measures wall time from submit to completed-and-published, the
// client container's network, CPU and memory (cgroup counters read by a meter
// container, plus the cgroup's io.stat block-device read and write bytes and
// write operations, not fsync counts), records when each job was reported
// completed (name and seconds from the first submit, schema 2), measures the
// durable time (schema 4: after the last job is reported completed, a helper
// container that mounts the data volume runs sync -f on it; durable_seconds is
// the time from the first submit until that returns, the same for every
// client, and wall time stays the reported completion), splits the wall time at
// the last received byte (schema 5: download_seconds, postprocess_seconds and
// the cpu used after it, from a 50 ms tail meter on the client's network
// counter, plus the stage times each client reports itself), checks the
// published files byte for byte, and writes one JSON
// file per run (test/compare/results). `go run ./test/compare/cmd/report`
// turns those files into docs/benchmarks/README.md.
//
// The test skips unless GONZO_COMPARE=1. TestBenchmarkReportComplete and
// TestPerformanceClaimsLinked always run: they read the committed results and
// documents.
//
// Environment:
//
//	GONZO_COMPARE=1                   enable the harness
//	GONZO_COMPARE_SCENARIOS           comma separated scenario ids (default: all)
//	GONZO_COMPARE_CLIENTS             comma separated subset of Gonzo,sabnzbd,nzbget
//	GONZO_COMPARE_RUNS                repetitions per scenario and client (default 3)
//	GONZO_COMPARE_SCALE               corpus size factor (default 1; smaller for smoke runs)
//	GONZO_COMPARE_OUT                 results directory (default docs/benchmarks/results/<date>)
//	GONZO_COMPARE_GONZO_IMAGE        prebuilt Gonzo image (default: build the repository Dockerfile)
//	GONZO_COMPARE_FIXTURES_IMAGE      prebuilt fixtures image (default: build test/compare/Dockerfile.fixtures)
//	GONZO_COMPARE_SABNZBD_IMAGE       SABnzbd image (default: the pinned linuxserver image)
//	GONZO_COMPARE_NZBGET_IMAGE        NZBGet image (default: the pinned linuxserver image)
//	GONZO_COMPARE_SLOW_DEVICE         optional dev:bytes-per-second throttle added to the slow-storage mount
//	GONZO_COMPARE_DATA_TMPFS          optional size (e.g. 12g): data directories on a tmpfs of that size, every scenario except slow-storage
//	GONZO_COMPARE_PIPELINE_DEPTH      Gonzo only: pipeline depth of the servers it is given (default: not set, so the product default applies)
//	GONZO_COMPARE_PPROF               Gonzo only: directory for a CPU profile of the client taken while the job runs (turns profiling on in the client)
//	GONZO_COMPARE_PPROF_SECONDS       length of that profile (default 2)
//	GONZO_COMPARE_KEEP=1              leave the last run's containers running
package compare
