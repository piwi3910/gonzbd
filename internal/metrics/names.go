package metrics

// Metric names. They are the public contract of /metrics and of the JSON
// snapshot; docs/metrics.md lists them with their meaning.
const (
	// Throughput.
	NameDecodedBytes = "gonzo_decoded_bytes_total"
	NameNetworkBytes = "gonzo_network_bytes_total"
	NameWrittenBytes = "gonzo_written_bytes_total" // bytes the writer put into files
	// NameProtocolBytes is what a downloader other than Usenet received (GONZBD-224); label protocol.
	NameProtocolBytes = "gonzo_protocol_bytes_total"
	// NameProtocolUploadBytes is what a downloader uploaded to its peers (GONZBD-229); label protocol. Only the
	// torrent downloader uploads.
	NameProtocolUploadBytes = "gonzo_protocol_upload_bytes_total"

	// Articles and retries (engine view, all servers).
	NameArticles = "gonzo_articles_total" // label outcome: ok, missing, failed
	NameRetries  = "gonzo_article_retries_total"

	// Local pipeline.
	NameDecodeSeconds    = "gonzo_decode_seconds_total"
	NameWriteQueue       = "gonzo_write_queue_depth"
	NameWriteBacklog     = "gonzo_write_backlog_bytes"
	NameWriteBacklogPeak = "gonzo_write_backlog_peak_bytes"
	NameMemoryBudget     = "gonzo_memory_budget_bytes"
	NameMemoryInUse      = "gonzo_memory_in_use_bytes"
	// The automatic budget (GONZBD-259): 1 when it is computed, 0 when fixed.
	NameMemoryBudgetAuto = "gonzo_memory_budget_automatic"
	NameMemoryBudgetMax  = "gonzo_memory_budget_max_bytes"
	NameMemoryBudgetWant = "gonzo_memory_budget_wanted_bytes"
	NameMemoryLimit      = "gonzo_memory_limit_bytes"
	NameActiveJobs       = "gonzo_active_downloads"
	NameStorageWrite     = "gonzo_storage_write_seconds"
	NameCheckpoint       = "gonzo_checkpoint_commit_seconds"

	// Per server; labels server (name) and server_id.
	NameServerNetBytes = "gonzo_server_network_bytes_total"
	NameServerBytes    = "gonzo_server_decoded_bytes_total"
	NameServerConns    = "gonzo_server_connections" // label state: active, idle
	NameServerCeiling  = "gonzo_server_connection_ceiling"
	NameServerDepth    = "gonzo_server_pipeline_depth"
	NameServerInFlight = "gonzo_server_pipeline_in_flight"
	NameServerLatency  = "gonzo_server_request_latency_seconds"
	NameServerArticles = "gonzo_server_articles_total" // label outcome: ok, missing, failed
	NameServerRequests = "gonzo_server_requests_total"
	NameServerErrors   = "gonzo_server_request_errors_total"
	NameServerReissues = "gonzo_server_request_reissues_total"
	NameServerDials    = "gonzo_server_dials_total"
	NameServerEnabled  = "gonzo_server_enabled"
	NameServerDown     = "gonzo_server_down" // label server_id; engine view

	// Per endpoint of a server with several addresses (GONZBD-247); the
	// series above stay per server.
	NameEndpointNetBytes = "gonzo_server_endpoint_network_bytes_total"
	NameEndpointConns    = "gonzo_server_endpoint_connections"
	NameEndpointArticles = "gonzo_server_endpoint_articles_total" // label outcome: ok, missing, failed
	NameEndpointUp       = "gonzo_server_endpoint_up"
	NameEndpointUsing    = "gonzo_server_endpoint_using"
	NameEndpointDowns    = "gonzo_server_endpoint_down_events_total"
	NameEndpointDepth    = "gonzo_server_endpoint_pipeline_depth"

	// Post-processing.
	NameStageDuration = "gonzo_stage_duration_seconds" // label stage
	NameStageRuns     = "gonzo_stage_runs_total"       // labels stage, result
	NameJobTotal      = "gonzo_job_total_seconds"      // creation to completion
	NameWorkerActive  = "gonzo_worker_active"          // label kind
	NameWorkersLive   = "gonzo_workers_live"           // worker processes running now
	NameWorkerLimit   = "gonzo_worker_limit"
	NameWorkerRuns    = "gonzo_worker_runs_total" // labels kind, result
	NameWorkerSeconds = "gonzo_worker_seconds_total"

	// API and live updates.
	NameHTTPDuration = "gonzo_http_request_duration_seconds" // label class
	NameEventBatches = "gonzo_event_batches_total"
	NameEventClients = "gonzo_event_clients"
	NameEventDelay   = "gonzo_event_flush_delay_seconds"
)

// Requirement is one line of the spec section 17 measurement list: the
// metrics that must exist for it and, of those, the ones that must move
// during a real download. TestMetricsCoverage enforces it.
type Requirement struct {
	Item   string
	Names  []string // must be present in the snapshot
	Moving []string // must have changed (counters) or been non-zero (gauges) after a download
}

// Spec17 lists the measurements of spec section 17, mapped to metric names.
// Process and container figures that exist only where cgroup v2 is mounted
// are not in Names; the cgroup families are covered by their own test.
var Spec17 = []Requirement{
	{Item: "decoded download throughput", Names: []string{NameDecodedBytes}, Moving: []string{NameDecodedBytes}},
	{Item: "network bytes", Names: []string{NameNetworkBytes, NameServerNetBytes}, Moving: []string{NameNetworkBytes, NameServerNetBytes}},
	{Item: "per-server throughput", Names: []string{NameServerNetBytes, NameServerBytes}, Moving: []string{NameServerNetBytes, NameServerBytes}},
	{Item: "per-server connections", Names: []string{NameServerConns, NameServerCeiling, NameServerDials}, Moving: []string{NameServerDials}},
	{Item: "per-server pipeline depth", Names: []string{NameServerDepth, NameServerInFlight}},
	{Item: "per-server latency", Names: []string{NameServerLatency}, Moving: []string{NameServerLatency}},
	{Item: "missing articles", Names: []string{NameArticles, NameServerArticles}, Moving: []string{NameArticles + `{outcome="missing"}`, NameServerArticles + `{outcome="missing"}`}},
	{Item: "retries", Names: []string{NameRetries, NameServerReissues}, Moving: []string{NameRetries}},
	{Item: "decode and checksum CPU time", Names: []string{NameDecodeSeconds}, Moving: []string{NameDecodeSeconds}},
	{Item: "write backlog", Names: []string{NameWriteQueue, NameWriteBacklog, NameWriteBacklogPeak}, Moving: []string{NameWriteBacklogPeak}},
	{Item: "storage latency", Names: []string{NameStorageWrite, NameCheckpoint}, Moving: []string{NameStorageWrite, NameCheckpoint}},
	{Item: "process CPU and memory", Names: []string{NameProcessCPU, NameProcessRSS, NameGoMemory, NameChildrenCPU, NameCgroupPresent}, Moving: []string{NameProcessCPU}},
	{Item: "verification, repair and extraction time", Names: []string{NameStageDuration, NameStageRuns}, Moving: []string{NameStageDuration + `{stage="verify"}`, NameStageDuration + `{stage="repair"}`}},
	{Item: "total completion time", Names: []string{NameJobTotal}, Moving: []string{NameJobTotal}},
	{Item: "API response times", Names: []string{NameHTTPDuration}, Moving: []string{NameHTTPDuration}},
	{Item: "event-update freshness", Names: []string{NameEventDelay, NameEventBatches}, Moving: []string{NameEventDelay}},
}
