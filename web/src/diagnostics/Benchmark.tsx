import { useCallback, useEffect, useRef, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import { formatDate } from "../format.ts";
import type { BenchmarkStatus, Evidence } from "./types.ts";

const PATH = "/api/v1/diagnostics/benchmark";
export const BENCH_POLL_MS = 1500;

const message = (e: unknown) =>
  e instanceof Error ? e.message : "Something went wrong";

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

/**
 * Starts the diagnostic benchmark (internal/diagnose) and shows its report
 * with the evidence it rests on. The routes may be absent in a build without
 * the benchmark: a 404 is shown as "not available", not as an error.
 */
export function Benchmark() {
  const [status, setStatus] = useState<BenchmarkStatus | null>(null);
  const [available, setAvailable] = useState(true);
  const [error, setError] = useState("");
  const [starting, setStarting] = useState(false);
  const stopped = useRef(false);

  const load = useCallback(async () => {
    try {
      const s = await api<BenchmarkStatus>(PATH);
      if (!stopped.current) {
        setStatus(s);
        setError("");
        setAvailable(true);
      }
    } catch (e) {
      if (stopped.current) return;
      if (e instanceof ApiError && e.status === 404) setAvailable(false);
      else setError(message(e));
    }
  }, []);

  useEffect(() => {
    stopped.current = false;
    // The state is set after the request resolves, not synchronously.
    // oxlint-disable-next-line react/set-state-in-effect
    void load();
    return () => {
      stopped.current = true;
    };
  }, [load]);

  const running = status?.state === "running";
  useEffect(() => {
    if (!running) return;
    const t = setInterval(() => void load(), BENCH_POLL_MS);
    return () => clearInterval(t);
  }, [running, load]);

  async function start() {
    setStarting(true);
    setError("");
    try {
      await api(PATH, { method: "POST" });
      await load();
    } catch (e) {
      if (e instanceof ApiError && e.status === 404) setAvailable(false);
      else setError(message(e));
    } finally {
      setStarting(false);
    }
  }

  if (!available) {
    return (
      <section aria-labelledby="bench-h" className="panel">
        <h2 id="bench-h">Diagnostic benchmark</h2>
        <p className="muted">
          The diagnostic benchmark is not available in this build.
        </p>
      </section>
    );
  }

  const done = status && status.state !== "idle" && status.state !== "running";
  return (
    <section aria-labelledby="bench-h" className="panel">
      <h2 id="bench-h">Diagnostic benchmark</h2>
      <p className="muted">
        Measures whether the network, the decoder or the disk limits your
        downloads. It reports the evidence and how sure it is, and it can
        briefly use bandwidth and CPU.
      </p>
      <div className="form-actions">
        <button
          type="button"
          className="primary"
          disabled={starting || running}
          onClick={() => void start()}
        >
          {running ? "Benchmark running..." : "Start benchmark"}
        </button>
      </div>
      {error && (
        <p role="alert" className="error-banner">
          {error}
        </p>
      )}
      <div role="status" aria-live="polite">
        {running && <p>Running the benchmark. This takes a short while.</p>}
        {status?.state === "failed" && (
          <p className="bad-text">
            The benchmark failed{status.error ? `: ${status.error}` : "."}
          </p>
        )}
      </div>

      {done && status.verdict && (
        <div className="verdict">
          <h3>Result</h3>
          <p>
            Most likely limit: <strong>{words(status.verdict.cause)}</strong>
            <span className="muted">
              {" "}
              (confidence {confidence(status.verdict.confidence)})
            </span>
          </p>
          <p>
            <strong>Uncertainty:</strong> {status.verdict.uncertainty}
          </p>
          {status.finished_at && (
            <p className="muted">Finished {formatDate(status.finished_at)}</p>
          )}
        </div>
      )}

      {done && status.evidence && status.evidence.length > 0 && (
        <div className="verdict">
          <h3>Evidence</h3>
          <div
            className="table-scroll"
            role="region"
            aria-label="Benchmark evidence"
            tabIndex={0}
          >
            <table>
              <thead>
                <tr>
                  <th scope="col">Measurement</th>
                  <th scope="col">Value</th>
                  <th scope="col">What it means</th>
                </tr>
              </thead>
              <tbody>
                {status.evidence.map((e) => (
                  <tr key={e.name}>
                    <th scope="row">{words(e.name)}</th>
                    <td className="num">{evidenceValue(e)}</td>
                    <td>{e.note ?? ""}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </section>
  );
}
