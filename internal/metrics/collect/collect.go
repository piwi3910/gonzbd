// Package collect connects the components that own counters (the download
// engine, the NNTP pools behind internal/servers, the worker supervisor, the
// event bus) to a metrics.Registry. Each collector reads its component's
// snapshot when the registry is gathered; none of them runs per article.
package collect

import (
	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/events"
	"github.com/piwi3910/gonzbd/internal/metrics"
	"github.com/piwi3910/gonzbd/internal/servers"
	"github.com/piwi3910/gonzbd/internal/worker"
)

// Engine reports the download engine's counters: decoded bytes, articles,
// retries, decode time, write backlog and storage latency.
func Engine(e *engine.Engine) metrics.Collector {
	return metrics.CollectorFunc(func() []metrics.Family {
		s := e.Stats()
		fams := []metrics.Family{
			metrics.Counter(metrics.NameDecodedBytes, "Decoded bytes written to files, all jobs.", float64(s.DecodedBytes)),
			metrics.Counter(metrics.NameWrittenBytes, "Bytes the writer put into files, counted per write, all jobs.", float64(s.WrittenBytes)),
			{Name: metrics.NameArticles, Help: "Article fetch results by outcome (missing counts every 'no such article', including ones a fallback server then served; failed counts failed attempts).", Kind: metrics.KindCounter, Samples: []metrics.Sample{
				{Labels: metrics.Labels("outcome", "ok"), Value: float64(s.ArticlesOK)},
				{Labels: metrics.Labels("outcome", "missing"), Value: float64(s.ArticlesMissing)},
				{Labels: metrics.Labels("outcome", "failed"), Value: float64(s.ArticlesFailed)},
			}},
			metrics.Counter(metrics.NameRetries, "Article fetches retried after a transient error.", float64(s.Retries)),
			metrics.Counter(metrics.NameDecodeSeconds, "Time spent decoding and checksumming articles (yEnc), summed over workers; a CPU-time measure because decoding does not block.", s.DecodeSeconds),
			metrics.Gauge(metrics.NameWriteQueue, "Decoded articles waiting for a file write.", float64(s.WriteQueueDepth)),
			metrics.Gauge(metrics.NameWriteBacklog, "Decoded bytes held between decode and write.", float64(s.WriteBacklogBytes)),
			metrics.Gauge(metrics.NameWriteBacklogPeak, "Highest write backlog since start, in bytes.", float64(s.WriteBacklogPeak)),
			metrics.Gauge(metrics.NameMemoryBudget, "Download memory budget in bytes.", float64(s.MemoryBudget)),
			metrics.Gauge(metrics.NameMemoryBudgetAuto, "1 when the memory budget is sized automatically, 0 when memory_budget fixes it.", b2f(s.Budget.Source == "automatic")),
			metrics.Gauge(metrics.NameMemoryBudgetMax, "Largest budget the automatic sizing may pick (its share of the memory limit); the fixed budget when fixed.", float64(s.Budget.Max)),
			metrics.Gauge(metrics.NameMemoryBudgetWant, "Memory the requests in flight call for (connections x pipeline depth x article size); 0 when the budget is fixed.", float64(s.Budget.Wanted)),
			metrics.Gauge(metrics.NameMemoryLimit, "Memory limit the automatic budget follows (cgroup memory.max, else physical memory); 0 when unknown.", float64(s.Budget.Limit)),
			metrics.Gauge(metrics.NameMemoryInUse, "Bytes of the download memory budget held by articles in flight or buffered.", float64(s.MemoryInUse)),
			metrics.Gauge(metrics.NameActiveJobs, "Jobs downloading now.", float64(s.ActiveJobs)),
			metrics.HistogramFamily(metrics.NameStorageWrite, "Latency of one article write into its file.", s.WriteLatency),
			metrics.HistogramFamily(metrics.NameCheckpoint, "Latency of one progress checkpoint (file sync and database commit).", s.CheckpointLatency),
		}
		if h := e.ServerHealth(); len(h) > 0 {
			down := metrics.Family{Name: metrics.NameServerDown, Help: "1 while the engine routes articles around the server after consecutive connection failures (only servers that failed recently are listed).", Kind: metrics.KindGauge}
			for _, x := range h {
				v := 0.0
				if x.Down {
					v = 1
				}
				down.Samples = append(down.Samples, metrics.Sample{Labels: metrics.Labels("server_id", x.ID), Value: v})
			}
			fams = append(fams, down)
		}
		return fams
	})
}

// Servers reports per-server connections, pipeline depth, latency, article
// outcomes and bytes, plus the network total across servers. src is usually
// (*servers.Manager).Snapshots.
func Servers(src func() []servers.Snapshot) metrics.Collector {
	return metrics.CollectorFunc(func() []metrics.Family {
		snaps := src()
		fam := func(name, help string, k metrics.Kind) *metrics.Family {
			return &metrics.Family{Name: name, Help: help, Kind: k}
		}
		netBytes := fam(metrics.NameServerNetBytes, "Article body bytes received from the server (the network payload).", metrics.KindCounter)
		decoded := fam(metrics.NameServerBytes, "Decoded bytes the server delivered (persisted across restarts).", metrics.KindCounter)
		conns := fam(metrics.NameServerConns, "Open connections by state (active has requests outstanding).", metrics.KindGauge)
		ceiling := fam(metrics.NameServerCeiling, "Connection ceiling in force (configured, or a lower limit the server enforced).", metrics.KindGauge)
		depth := fam(metrics.NameServerDepth, "Effective pipeline depth per connection (1 after a pipelining fallback).", metrics.KindGauge)
		inflight := fam(metrics.NameServerInFlight, "Requests outstanding across the server's connections.", metrics.KindGauge)
		latency := fam(metrics.NameServerLatency, "Time from sending a BODY command to receiving its whole reply (includes waiting behind earlier pipelined requests).", metrics.KindHistogram)
		articles := fam(metrics.NameServerArticles, "Article results by outcome as seen by the server entry.", metrics.KindCounter)
		requests := fam(metrics.NameServerRequests, "BODY requests answered (including 'no such article').", metrics.KindCounter)
		errs := fam(metrics.NameServerErrors, "BODY requests that ended in a connection, protocol or timeout error.", metrics.KindCounter)
		reissues := fam(metrics.NameServerReissues, "Requests transparently re-issued because their idle connection had died.", metrics.KindCounter)
		dials := fam(metrics.NameServerDials, "Connection attempts.", metrics.KindCounter)
		enabled := fam(metrics.NameServerEnabled, "1 when the server entry is enabled.", metrics.KindGauge)
		epNet := fam(metrics.NameEndpointNetBytes, "Article body bytes received from the endpoint of a server with several addresses.", metrics.KindCounter)
		epConns := fam(metrics.NameEndpointConns, "Open connections of the endpoint.", metrics.KindGauge)
		epArticles := fam(metrics.NameEndpointArticles, "Article results by outcome as served by the endpoint (persisted across restarts).", metrics.KindCounter)
		epUp := fam(metrics.NameEndpointUp, "1 while the endpoint is healthy, 0 while it is down.", metrics.KindGauge)
		epUsing := fam(metrics.NameEndpointUsing, "1 while the endpoint takes new requests: the first healthy one in failover mode, every healthy one in load-balance mode.", metrics.KindGauge)
		epDowns := fam(metrics.NameEndpointDowns, "Times the endpoint was marked down.", metrics.KindCounter)
		epDepth := fam(metrics.NameEndpointDepth, "Effective pipeline depth per connection of the endpoint (1 after a pipelining fallback).", metrics.KindGauge)
		var totalNet float64
		for _, s := range snaps {
			id := metrics.Labels("server", s.Name, "server_id", s.ID)
			with := func(extra ...string) []metrics.Label {
				return append(append([]metrics.Label(nil), id...), metrics.Labels(extra...)...)
			}
			on := 0.0
			if s.Enabled {
				on = 1
			}
			enabled.Samples = append(enabled.Samples, metrics.Sample{Labels: id, Value: on})
			decoded.Samples = append(decoded.Samples, metrics.Sample{Labels: id, Value: float64(s.Bytes)})
			articles.Samples = append(articles.Samples,
				metrics.Sample{Labels: with("outcome", "ok"), Value: float64(s.ArticlesOK)},
				metrics.Sample{Labels: with("outcome", "missing"), Value: float64(s.ArticlesMiss)},
				metrics.Sample{Labels: with("outcome", "failed"), Value: float64(s.ArticlesFailed)})
			for _, e := range s.Endpoints {
				ep := with("endpoint", e.Label, "endpoint_id", e.ID)
				b2f := func(b bool) float64 {
					if b {
						return 1
					}
					return 0
				}
				epNet.Samples = append(epNet.Samples, metrics.Sample{Labels: ep, Value: float64(e.NetBytes)})
				epConns.Samples = append(epConns.Samples, metrics.Sample{Labels: ep, Value: float64(e.Conns)})
				epUp.Samples = append(epUp.Samples, metrics.Sample{Labels: ep, Value: b2f(e.Healthy)})
				epUsing.Samples = append(epUsing.Samples, metrics.Sample{Labels: ep, Value: b2f(e.Using)})
				epDowns.Samples = append(epDowns.Samples, metrics.Sample{Labels: ep, Value: float64(e.Downs)})
				epDepth.Samples = append(epDepth.Samples, metrics.Sample{Labels: ep, Value: float64(e.PipelineDepth)})
				for _, o := range []struct {
					name string
					n    int64
				}{{"ok", e.OK}, {"missing", e.Missing}, {"failed", e.Failed}} {
					epArticles.Samples = append(epArticles.Samples, metrics.Sample{Labels: append(append([]metrics.Label(nil), ep...), metrics.Labels("outcome", o.name)...), Value: float64(o.n)})
				}
			}
			if p := s.Pool; p != nil {
				totalNet += float64(p.NetBytes)
				netBytes.Samples = append(netBytes.Samples, metrics.Sample{Labels: id, Value: float64(p.NetBytes)})
				conns.Samples = append(conns.Samples,
					metrics.Sample{Labels: with("state", "active"), Value: float64(p.Active)},
					metrics.Sample{Labels: with("state", "idle"), Value: float64(p.Idle)})
				ceiling.Samples = append(ceiling.Samples, metrics.Sample{Labels: id, Value: float64(p.Ceiling)})
				depth.Samples = append(depth.Samples, metrics.Sample{Labels: id, Value: float64(p.PipelineDepth)})
				inflight.Samples = append(inflight.Samples, metrics.Sample{Labels: id, Value: float64(p.InFlight)})
				lat := p.Latency
				latency.Samples = append(latency.Samples, metrics.Sample{Labels: id, Value: float64(lat.Count), Hist: &lat})
				requests.Samples = append(requests.Samples, metrics.Sample{Labels: id, Value: float64(p.Requests)})
				errs.Samples = append(errs.Samples, metrics.Sample{Labels: id, Value: float64(p.Errors)})
				reissues.Samples = append(reissues.Samples, metrics.Sample{Labels: id, Value: float64(p.Reissues)})
				dials.Samples = append(dials.Samples, metrics.Sample{Labels: id, Value: float64(p.Dials)})
			}
		}
		out := []metrics.Family{metrics.Counter(metrics.NameNetworkBytes, "Article body bytes received from all servers (the network payload, before decoding).", totalNet)}
		for _, f := range []*metrics.Family{netBytes, decoded, conns, ceiling, depth, inflight, latency, articles, requests, errs, reissues, dials, enabled, epNet, epConns, epArticles, epUp, epUsing, epDowns, epDepth} {
			if len(f.Samples) > 0 {
				out = append(out, *f)
			}
		}
		return out
	})
}

// Workers reports the repair and extract worker supervisor.
func Workers(s *worker.Supervisor) metrics.Collector {
	return metrics.CollectorFunc(func() []metrics.Family {
		active := metrics.Family{Name: metrics.NameWorkerActive, Help: "Worker subprocesses running, by kind.", Kind: metrics.KindGauge}
		limit := metrics.Family{Name: metrics.NameWorkerLimit, Help: "Configured concurrency of a worker kind (0 = unlimited).", Kind: metrics.KindGauge}
		runs := metrics.Family{Name: metrics.NameWorkerRuns, Help: "Finished worker tasks by kind and result.", Kind: metrics.KindCounter}
		secs := metrics.Family{Name: metrics.NameWorkerSeconds, Help: "Wall time of finished worker tasks, by kind.", Kind: metrics.KindCounter}
		for _, k := range s.Stats() {
			kind := metrics.Labels("kind", k.Kind)
			active.Samples = append(active.Samples, metrics.Sample{Labels: kind, Value: float64(k.Active)})
			limit.Samples = append(limit.Samples, metrics.Sample{Labels: kind, Value: float64(k.Limit)})
			runs.Samples = append(runs.Samples,
				metrics.Sample{Labels: metrics.Labels("kind", k.Kind, "result", "ok"), Value: float64(k.Runs - k.Failures)},
				metrics.Sample{Labels: metrics.Labels("kind", k.Kind, "result", "failed"), Value: float64(k.Failures)})
			secs.Samples = append(secs.Samples, metrics.Sample{Labels: kind, Value: k.Seconds})
		}
		live := metrics.Family{Name: metrics.NameWorkersLive, Help: "Worker processes running now (counted as processes, so one that outlived its job shows).", Kind: metrics.KindGauge,
			Samples: []metrics.Sample{{Value: float64(s.LiveCount())}}}
		if len(active.Samples) == 0 {
			return []metrics.Family{live}
		}
		return []metrics.Family{active, limit, runs, secs, live}
	})
}

// Events reports the live-update bus: batches flushed, connected clients and
// how long updates wait for the flush.
func Events(b *events.Bus) metrics.Collector {
	return metrics.CollectorFunc(func() []metrics.Family {
		s := b.Stats()
		return []metrics.Family{
			metrics.Counter(metrics.NameEventBatches, "Event batches flushed to SSE clients.", float64(s.Batches)),
			metrics.Gauge(metrics.NameEventClients, "Connected event-stream clients.", float64(s.Clients)),
			metrics.HistogramFamily(metrics.NameEventDelay, "How long the oldest update of an event batch waited before the flush (freshness of live updates).", s.FlushDelay),
		}
	})
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// ProtocolUpload reports the bytes a downloader of a protocol has uploaded to its peers (GONZBD-229): the
// seeding of finished torrents and what a downloading torrent sends back. bytes is a cumulative counter.
func ProtocolUpload(protocol string, bytes func() int64) metrics.Collector {
	return metrics.CollectorFunc(func() []metrics.Family {
		return []metrics.Family{metrics.Counter(metrics.NameProtocolUploadBytes, "Bytes uploaded to peers by the downloader of a protocol.", float64(bytes()), metrics.Labels("protocol", protocol)...)}
	})
}

// Protocol reports the bytes a downloader of a protocol other than Usenet has received (GONZBD-224),
// for the traffic split by protocol. bytes is a cumulative counter.
func Protocol(protocol string, bytes func() int64) metrics.Collector {
	return metrics.CollectorFunc(func() []metrics.Family {
		return []metrics.Family{metrics.Counter(metrics.NameProtocolBytes, "Bytes received by the downloader of a protocol other than Usenet.", float64(bytes()), metrics.Labels("protocol", protocol)...)}
	})
}
