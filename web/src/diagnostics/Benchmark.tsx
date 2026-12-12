import { Badge, Button, Select } from "../ds/index.ts";
import { formatSpeed } from "../format.ts";
import type { BenchmarkControl } from "./hooks.ts";
import { ago } from "./model.ts";
import type { BenchmarkStatus, Evidence } from "./types.ts";

/** "network_limited" becomes "network limited". */
const words = (s: string) => s.replace(/[_-]+/g, " ");

function confidence(c: number | string): string {
  return typeof c === "number"
    ? `${Math.round(c <= 1 ? c * 100 : c)}%`
    : words(c);
}

function evidenceValue(e: Evidence): string {
  const v =
    typeof e.value === "number"
      ? Number.isInteger(e.value)
        ? String(e.value)
        : e.value.toFixed(2)
      : e.value;
  return e.unit ? `${v} ${e.unit}` : v;
}

const MODES = ["Full: provider, decode, disk", "Provider only", "Disk only"];

function Kv({ label, value }: { label: string; value: string }) {
  return (
    <div className="gz-kv">
      <span>{label}</span>
      <span className="gz-mono">{value}</span>
    </div>
  );
}

/** The measured capacities of the last run, as rows. */
function Measured({ status }: { status: BenchmarkStatus }) {
  const m = status.measurements;
  if (!m) return null;
  const servers = m.network?.servers ?? [];
  const conns = servers.reduce((a, s) => a + s.connections, 0);
  const provider =
    servers.length === 1
      ? `Provider (${servers[0]!.name}, ${conns} conns)`
      : `Provider (${servers.length} servers, ${conns} conns)`;
  return (
    <div>
      {m.network?.raw && (
        <Kv label={provider} value={formatSpeed(m.network.raw.bytes_per_sec)} />
      )}
      {m.decode?.multi_core && (
        <Kv
          label={`Decode, ${m.decode.cores ?? 1} cores`}
          value={formatSpeed(m.decode.multi_core.bytes_per_sec)}
        />
      )}
      {m.storage?.write_sync && (
        <Kv
          label={`Disk write${m.storage.dir ? `, ${m.storage.dir}` : ""}`}
          value={formatSpeed(m.storage.write_sync.bytes_per_sec)}
        />
      )}
    </div>
  );
}

/** The benchmark card: last measurements, the verdict with its uncertainty and evidence, and the run button. */
export function Benchmark({ bench }: { bench: BenchmarkControl }) {
  const { status, available, running, starting, error } = bench;
  const done =
    !!status && status.state !== "idle" && status.state !== "running";
  const when = status?.finished_at ?? status?.started_at;
  return (
    <section className="az-card gz-dg-panel" aria-labelledby="dg-bench">
      <div className="gz-dg-head">
        <div>
          <h2 id="dg-bench" className="gz-dg-title">
            Benchmark
          </h2>
          <p className="gz-dg-sub">
            Separates provider, decode and disk limits with a synthetic load
          </p>
        </div>
        <div className="gz-dg-actions">
          {running ? (
            <Badge tone="info" icon="loader">
              Running
            </Badge>
          ) : when ? (
            <Badge tone="outline" icon="clock">
              Last run {ago(when)}
            </Badge>
          ) : (
            <Badge tone="outline" icon="clock">
              Never run
            </Badge>
          )}
        </div>
      </div>

      {!available ? (
        <p className="gz-dg-note">
          The diagnostic benchmark is not available in this build.
        </p>
      ) : (
        <>
          {done && status && <Measured status={status} />}
          {!done && !running && (
            <p className="gz-dg-note">
              Measures whether the network, the decoder or the disk limits your
              downloads. It can briefly use bandwidth and CPU.
            </p>
          )}
          <div role="status" aria-live="polite">
            {running && (
              <p className="gz-dg-note">
                Running the benchmark. This takes a short while.
              </p>
            )}
            {status?.state === "failed" && (
              <p className="gz-dg-bad">
                The benchmark failed{status.error ? `: ${status.error}` : "."}
              </p>
            )}
          </div>
          {error && (
            <p role="alert" className="gz-dg-bad">
              {error}
            </p>
          )}
          {done && status?.verdict && (
            <div className="gz-dg-verdict">
              <p>
                Most likely limit:{" "}
                <strong>{words(status.verdict.cause)}</strong>
                <span className="gz-dg-muted">
                  {" "}
                  (confidence {confidence(status.verdict.confidence)})
                </span>
              </p>
              <p className="gz-dg-muted">
                <strong>Uncertainty:</strong> {status.verdict.uncertainty}
              </p>
            </div>
          )}
          {done && status?.evidence && status.evidence.length > 0 && (
            <details className="gz-dg-details">
              <summary>Benchmark evidence ({status.evidence.length})</summary>
              <div role="region" aria-label="Benchmark evidence" tabIndex={0}>
                {status.evidence.map((e) => (
                  <div key={e.name} className="gz-kv gz-dg-ev">
                    <span>
                      {words(e.name)}
                      {e.note && <small>{e.note}</small>}
                    </span>
                    <span className="gz-mono">{evidenceValue(e)}</span>
                  </div>
                ))}
              </div>
            </details>
          )}
          <Select
            label="Next run"
            options={MODES}
            value={MODES[0]}
            disabled
            hint="Only the full run is available; it measures all three."
            onChange={() => undefined}
          />
          <Button
            variant="secondary"
            size="sm"
            icon="gauge"
            disabled={starting || running}
            onClick={() => void bench.start()}
          >
            {running ? "Benchmark running…" : "Run benchmark"}
          </Button>
        </>
      )}
    </section>
  );
}
