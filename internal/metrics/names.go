package metrics

// Metric names. They are the public contract of /metrics and of the JSON
// snapshot; docs/metrics.md lists them with their meaning.
const (
	// Throughput.
	NameDecodedBytes = "gonzbd_decoded_bytes_total"
	NameNetworkBytes = "gonzbd_network_bytes_total"
	NameWrittenBytes = "gonzbd_written_bytes_total" // bytes the writer put into files
	// NameProtocolBytes is what a downloader other than Usenet received (GONZBD-224); label protocol.
	NameProtocolBytes = "gonzbd_protocol_bytes_total"
	// NameProtocolUploadBytes is what a downloader uploaded to its peers (GONZBD-229); label protocol. Only the
	// torrent downloader uploads.
	NameProtocolUploadBytes = "gonzbd_protocol_upload_bytes_total"

	// Articles and retries (engine view, all servers).
	NameArticles = "gonzbd_articles_total" // label outcome: ok, missing, failed
	NameRetries  = "gonzbd_article_retries_total"

	// Local pipeline.
	NameDecodeSeconds    = "gonzbd_decode_seconds_total"
	NameWriteQueue       = "gonzbd_write_queue_depth"
	NameWriteBacklog     = "gonzbd_write_backlog_bytes"
	NameWriteBacklogPeak = "gonzbd_write_backlog_peak_bytes"
	NameMemoryBudget     = "gonzbd_memory_budget_bytes"
	NameMemoryInUse      = "gonzbd_memory_in_use_bytes"
	// The automatic budget (GONZBD-259): 1 when it is computed, 0 when fixed.
	NameMemoryBudgetAuto = "gonzbd_memory_budget_automatic"
	NameMemoryBudgetMax  = "gonzbd_memory_budget_max_bytes"
	NameMemoryBudgetWant = "gonzbd_memory_budget_wanted_bytes"
	NameMemoryLimit      = "gonzbd_memory_limit_bytes"
	NameActiveJobs       = "gonzbd_active_downloads"
	NameStorageWrite     = "gonzbd_storage_write_seconds"
	NameCheckpoint       = "gonzbd_checkpoint_commit_seconds"

	// Per server; labels server (name) and server_id.
	NameServerNetBytes = "gonzbd_server_network_bytes_total"
	NameServerBytes    = "gonzbd_server_decoded_bytes_total"
	NameServerConns    = "gonzbd_server_connections" // label state: active, idle
	NameServerCeiling  = "gonzbd_server_connection_ceiling"
	NameServerDepth    = "gonzbd_server_pipeline_depth"
	NameServerInFlight = "gonzbd_server_pipeline_in_flight"
	NameServerLatency  = "gonzbd_server_request_latency_seconds"
	NameServerArticles = "gonzbd_server_articles_total" // label outcome: ok, missing, failed
	NameServerRequests = "gonzbd_server_requests_total"
	NameServerErrors   = "gonzbd_server_request_errors_total"
	NameServerReissues = "gonzbd_server_request_reissues_total"
	NameServerDials    = "gonzbd_server_dials_total"
	NameServerEnabled  = "gonzbd_server_enabled"
	NameServerDown     = "gonzbd_server_down" // label server_id; engine view

	// Per endpoint of a server with several addresses (GONZBD-247); the
	// series above stay per server.
	NameEndpointNetBytes = "gonzbd_server_endpoint_network_bytes_total"
	NameEndpointConns    = "gonzbd_server_endpoint_connections"
	NameEndpointArticles = "gonzbd_server_endpoint_articles_total" // label outcome: ok, missing, failed
	NameEndpointUp       = "gonzbd_server_endpoint_up"
	NameEndpointUsing    = "gonzbd_server_endpoint_using"
	NameEndpointDowns    = "gonzbd_server_endpoint_down_events_total"
	NameEndpointDepth    = "gonzbd_server_endpoint_pipeline_depth"

	// Post-processing.
	NameStageDuration = "gonzbd_stage_duration_seconds" // label stage
	NameStageRuns     = "gonzbd_stage_runs_total"       // labels stage, result
	NameJobTotal      = "gonzbd_job_total_seconds"      // creation to completion
	NameWorkerActive  = "gonzbd_worker_active"          // label kind
	NameWorkersLive   = "gonzbd_workers_live"           // worker processes running now
	NameWorkerLimit   = "gonzbd_worker_limit"
	NameWorkerRuns    = "gonzbd_worker_runs_total" // labels kind, result
	NameWorkerSeconds = "gonzbd_worker_seconds_total"

	// API and live updates.
	NameHTTPDuration = "gonzbd_http_request_duration_seconds" // label class
	NameEventBatches = "gonzbd_event_batches_total"
	NameEventClients = "gonzbd_event_clients"
	NameEventDelay   = "gonzbd_event_flush_delay_seconds"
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
