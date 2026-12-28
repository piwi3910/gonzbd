// Messages of the diagnostics screen. Keys: diagnostics.<component>.<name>, camelCase (docs/translations.md).
export const diagnostics = {
  "diagnostics.page.eyebrow": "System",
  "diagnostics.page.title": "Diagnostics",
  "diagnostics.page.sub":
    "Live evidence for where time goes. Values are measured; unknown values show as —",
  "diagnostics.page.window.aria": "Window",
  "diagnostics.page.grafana": "Open in Grafana",
  "diagnostics.page.grafana.none":
    "No Grafana address is set. Add one under Settings, Metrics.",
  "diagnostics.page.bundle": "Download support bundle",
  "diagnostics.page.run": "Run benchmark",
  "diagnostics.page.loadError": "Could not load the measurements",
  "diagnostics.page.loading": "Loading measurements…",
  "diagnostics.hooks.loadError": "Could not load",
  "diagnostics.useMetrics.loadError": "Could not load metrics",

  "diagnostics.verdict.error": "The likely limit could not be worked out",
  "diagnostics.verdict.working": "Working out the likely limit…",
  "diagnostics.verdict.show": "Show evidence",
  "diagnostics.verdict.hide": "Hide evidence",
  "diagnostics.verdict.evidence": "Evidence",
  "diagnostics.verdict.evidence.aria": "Evidence behind the verdict",
  "diagnostics.verdict.samples":
    "{samples} samples in the window · confidence {label} ({percent}%)",
  "diagnostics.score.provider": "Provider",
  "diagnostics.score.decode": "Decode",
  "diagnostics.score.disk": "Disk",
  "diagnostics.score.memory": "Memory",

  "diagnostics.pipeline.title": "Pipeline",
  "diagnostics.pipeline.sub":
    "Each stage's throughput and how busy it is; the busiest stage sets the pace",
  "diagnostics.pipeline.network": "Network",
  "diagnostics.pipeline.network.sub":
    "{conns} conns · {depth} deep · {inFlight} in flight",
  "diagnostics.pipeline.network.meter": "Provider capacity used",
  "diagnostics.pipeline.decode": "yEnc decode",
  "diagnostics.pipeline.decode.sub": "{perSec} articles/s · {cores} cores",
  "diagnostics.pipeline.decode.meter": "Decode CPU",
  "diagnostics.pipeline.buffers": "Buffers",
  "diagnostics.pipeline.buffers.sub":
    "of {budget} budget · backlog peak {peak}",
  "diagnostics.pipeline.buffers.meter": "Memory budget",
  "diagnostics.pipeline.budget.fixed":
    "Fixed budget of {budget}, set with memory_budget. It does not change by itself.",
  "diagnostics.pipeline.budget.floor":
    "Automatic budget of {budget}, its minimum: the requests in flight call for {wanted}. {limit}",
  "diagnostics.pipeline.budget.fit":
    "Automatic budget of {budget}, sized for the requests in flight ({wanted}: connections × pipeline depth × article size), at most {max}. {limit}",
  "diagnostics.pipeline.budget.ceiling":
    "Automatic budget at its ceiling of {max}: the requests in flight call for {wanted}. Raise the container memory or set memory_budget. {limit}",
  "diagnostics.pipeline.budget.limit":
    "Memory limit {limit}; the ceiling is a quarter of it.",
  "diagnostics.pipeline.budget.limitUnknown":
    "The memory limit is unknown, so the ceiling is 1 GiB.",
  "diagnostics.pipeline.write": "Write",
  "diagnostics.pipeline.write.sub":
    "queue {queue} · write {latency} · backlog {backlog}",
  "diagnostics.pipeline.write.meter": "Write backlog",

  "diagnostics.process.title": "Process",
  "diagnostics.process.cpu": "CPU · Gonzo",
  "diagnostics.process.workers": "CPU · repair and extraction workers",
  "diagnostics.process.cores": "{used} of {limit} cores",
  "diagnostics.process.memoryContainer": "Memory · container",
  "diagnostics.process.memoryProcess": "Memory · process",
  "diagnostics.process.noLimit": "(no container limit)",
  "diagnostics.process.noCgroup": "(no cgroup v2)",
  "diagnostics.process.throttled": "CPU throttled",
  "diagnostics.process.throttled.na": "not available (no cgroup v2)",
  "diagnostics.process.inWindow": "{time} in window",
  "diagnostics.process.heap": "Go heap",
  "diagnostics.process.goroutines": "Goroutines",
  "diagnostics.process.checkpoint": "Checkpoint latency",
  "diagnostics.process.uptime": "Uptime",

  "diagnostics.resources.title": "Resources over time",
  "diagnostics.resources.sub": "% of limit, last {window}",
  "diagnostics.resources.chart":
    "Resource use as a percent of its limit, last {window}",
  "diagnostics.resources.hours": "{n} h",
  "diagnostics.resources.minutes": "{n} min",
  "diagnostics.resources.noMemory":
    "Memory is not drawn: the container has no memory limit.",
  "diagnostics.resources.empty": "No samples yet.",
  "diagnostics.resources.loading": "Loading the chart…",

  "diagnostics.connections.title": "Connections by server",
  "diagnostics.connections.sub": "active / idle / ceiling",
  "diagnostics.connections.none": "No servers are configured yet.",
  "diagnostics.connections.aria": "Per-server connection measurements",
  "diagnostics.connections.disabled": "disabled",
  "diagnostics.connections.col.server": "Server",
  "diagnostics.connections.col.conns": "Conns",
  "diagnostics.connections.col.depth": "Depth",
  "diagnostics.connections.col.inFlight": "In flight",
  "diagnostics.connections.col.latency": "Latency",
  "diagnostics.connections.col.p95": "p95",
  "diagnostics.connections.col.reqs": "Req/s",
  "diagnostics.connections.col.errors": "Errors",
  "diagnostics.connections.col.missing": "Missing",

  "diagnostics.api.title": "API under load",
  "diagnostics.api.aria": "API response times",
  "diagnostics.api.col.class": "Class",
  "diagnostics.api.col.requests": "Requests",
  "diagnostics.api.col.mean": "Mean",
  "diagnostics.api.events": "Event stream",
  "diagnostics.api.events.live": "live",
  "diagnostics.api.events.idle": "idle",
  "diagnostics.api.freshness": "freshness {delay}",
  "diagnostics.api.freshness.under": "< 1 s",

  "diagnostics.stages.title": "Post-processing stages",
  "diagnostics.stages.last":
    "{days, plural, one {Last day} other {Last # days}}",
  "diagnostics.stages.since": "Since Gonzo started",
  "diagnostics.stages.none":
    "No post-processing has run in the last {days, plural, one {day} other {# days}}.",
  "diagnostics.stages.noneSince":
    "No post-processing has run since Gonzo started.",
  "diagnostics.stages.runs":
    "{name} · {runs, plural, one {# run} other {# runs}}",
  "diagnostics.stages.runsFailed":
    "{name} · {runs, plural, one {# run} other {# runs}}, {failed} failed",
  "diagnostics.stages.copies": "{name} · cross-device copies {count}",
  "diagnostics.stages.mean": "mean {time}",

  "diagnostics.benchmark.title": "Benchmark",
  "diagnostics.benchmark.sub":
    "Separates provider, decode and disk limits with a synthetic load",
  "diagnostics.benchmark.running": "Running",
  "diagnostics.benchmark.lastRun": "Last run {when}",
  "diagnostics.benchmark.neverRun": "Never run",
  "diagnostics.benchmark.unavailable":
    "The diagnostic benchmark is not available in this build.",
  "diagnostics.benchmark.intro":
    "Measures whether the network, the decoder or the disk limits your downloads. It can briefly use bandwidth and CPU.",
  "diagnostics.benchmark.runningNote":
    "Running the benchmark. This takes a short while.",
  "diagnostics.benchmark.failed": "The benchmark failed.",
  "diagnostics.benchmark.failedWith": "The benchmark failed: {error}",
  "diagnostics.benchmark.mostLikely": "Most likely limit:",
  "diagnostics.benchmark.confidence": "(confidence {value})",
  "diagnostics.benchmark.uncertainty": "Uncertainty:",
  "diagnostics.benchmark.evidence": "Benchmark evidence ({count})",
  "diagnostics.benchmark.evidence.aria": "Benchmark evidence",
  "diagnostics.benchmark.nextRun": "Next run",
  "diagnostics.benchmark.run": "Run benchmark",
  "diagnostics.benchmark.runningButton": "Benchmark running…",
  "diagnostics.benchmark.took": "{n} s",
  "diagnostics.benchmark.provider.one": "Provider ({name}, {conns} conns)",
  "diagnostics.benchmark.provider.many":
    "Provider ({count} servers, {conns} conns)",
  "diagnostics.benchmark.decode": "Decode, {cores} cores",
  "diagnostics.benchmark.diskWrite": "Disk write",
  "diagnostics.benchmark.diskWriteIn": "Disk write, {dir}",
  "diagnostics.benchmark.repair": "par2 repair, {gb} GB",
  "diagnostics.benchmark.mode.full": "Full: provider, decode, disk",
  "diagnostics.benchmark.mode.full.cost":
    "Uses your connections, every core briefly and writes up to 64 MB. Names the limit.",
  "diagnostics.benchmark.mode.provider": "Provider only",
  "diagnostics.benchmark.mode.provider.cost":
    "The network part of the full run: the same bandwidth and connections, no extra CPU or disk.",
  "diagnostics.benchmark.mode.disk": "Disk only",
  "diagnostics.benchmark.mode.disk.cost":
    "Writes and syncs up to 64 MB in the incomplete folder. No network.",
  "diagnostics.benchmark.mode.repair": "par2 repair, 1 GB",
  "diagnostics.benchmark.mode.repair.cost":
    "No network. Writes about 2.5 GB in the incomplete folder and uses half of the cores until it is done.",

  "diagnostics.model.secs.s": "{s} s",
  "diagnostics.model.secs.hm": "{h} h {m} m",
  "diagnostics.model.secs.ms": "{m} m {s} s",
  "diagnostics.model.uptime.dh": "{d} d {h} h",
  "diagnostics.model.uptime.hm": "{h} h {m} m",
  "diagnostics.model.uptime.m": "{m} m",
  "diagnostics.model.api.native": "Native API",
  "diagnostics.model.api.sabnzbd": "SABnzbd API",
  "diagnostics.model.api.ui": "Web UI",
  "diagnostics.model.api.health": "Health checks",
  "diagnostics.model.api.metrics": "Metrics scrape",
  "diagnostics.model.stage.download": "Download",
  "diagnostics.model.stage.verify": "Verify",
  "diagnostics.model.stage.repair": "Repair",
  "diagnostics.model.stage.extract": "Extract",
  "diagnostics.model.stage.finalize": "Finalize",
  "diagnostics.model.line.cpu": "Gonzo CPU",
  "diagnostics.model.line.workers": "Workers CPU",
  "diagnostics.model.line.memory": "Memory",
  "diagnostics.model.cause.provider": "Provider throughput",
  "diagnostics.model.cause.decode": "Decode CPU",
  "diagnostics.model.cause.disk": "Disk writes",
  "diagnostics.model.cause.memory": "Memory",
  "diagnostics.model.cause.idle": "None, idle",
  "diagnostics.model.cause.none": "No single limit",
  "diagnostics.model.ago.now": "just now",
  "diagnostics.model.ago.minutes":
    "{n, plural, one {# minute ago} other {# minutes ago}}",
  "diagnostics.model.ago.hours":
    "{n, plural, one {# hour ago} other {# hours ago}}",
  "diagnostics.model.ago.days":
    "{n, plural, one {# day ago} other {# days ago}}",
} as const;
