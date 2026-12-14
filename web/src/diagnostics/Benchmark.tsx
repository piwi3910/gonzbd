import { useState } from "react";
import { Badge, Button, Select } from "../ds/index.ts";
import { formatSpeed, localizeRates, useSpeedMode } from "../format.ts";
import type { BenchmarkControl } from "./hooks.ts";
import { ago, secs } from "./model.ts";
import type { BenchMode, BenchmarkStatus, Evidence } from "./types.ts";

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
  if (e.unit === "bytes/s" && typeof e.value === "number")
    return formatSpeed(e.value);
  return e.unit ? localizeRates(`${v} ${e.unit}`) : v;
}

/**
 * The modes, with what each costs a running download. The full run measures
 * three parts one after the other; the others measure one part and name no
 * bottleneck. The 1 GB repair is a mode of its own because it writes about
 * 2.5 GB and keeps half of the cores busy for as long as it takes.
 */
const MODES: { value: BenchMode; label: string; cost: string }[] = [
  {
    value: "full",
    label: "Full: provider, decode, disk",
    cost: "Uses your connections, every core briefly and writes up to 64 MB. Names the limit.",
  },
  {
    value: "provider",
    label: "Provider only",
    cost: "The network part of the full run: the same bandwidth and connections, no extra CPU or disk.",
  },
  {
    value: "disk",
    label: "Disk only",
    cost: "Writes and syncs up to 64 MB in the incomplete folder. No network.",
  },
  {
    value: "repair",
    label: "par2 repair, 1 GB",
    cost: "No network. Writes about 2.5 GB in the incomplete folder and uses half of the cores until it is done.",
  },
];

/** Seconds as "9.4 s" below a minute, otherwise as minutes. */
function took(n: number): string {
  return n < 60 ? `${n.toFixed(1)} s` : secs(n);
}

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
  useSpeedMode();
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
      {m.repair && (
        <Kv
          label={`par2 repair, ${Math.round((m.repair.data_bytes / 2 ** 30) * 10) / 10} GB`}
          value={took(m.repair.verify_sec + m.repair.repair_sec)}
        />
      )}
    </div>
  );
}

/** The benchmark card: last measurements, the verdict with its uncertainty and evidence, and the run button. */
export function Benchmark({ bench }: { bench: BenchmarkControl }) {
  useSpeedMode();
  const { status, available, running, starting, error } = bench;
  const [mode, setMode] = useState<BenchMode>("full");
  const picked = MODES.find((m) => m.value === mode) ?? MODES[0]!;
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
                      {e.note && <small>{localizeRates(e.note)}</small>}
                    </span>
                    <span className="gz-mono">{evidenceValue(e)}</span>
                  </div>
                ))}
              </div>
            </details>
          )}
          <Select
            label="Next run"
            options={MODES.map((m) => ({ value: m.value, label: m.label }))}
            value={mode}
            disabled={running}
            hint={picked.cost}
            onChange={(e) => setMode(e.target.value as BenchMode)}
          />
          <Button
            variant="secondary"
            size="sm"
            icon="gauge"
            disabled={starting || running}
            onClick={() => void bench.start(mode)}
          >
            {running ? "Benchmark running…" : "Run benchmark"}
          </Button>
        </>
      )}
    </section>
  );
}
