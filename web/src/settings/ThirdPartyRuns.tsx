import { Fragment, useCallback, useEffect, useRef, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import {
  Alert,
  Badge,
  Button,
  Select,
  SettingsSection,
  Skeleton,
} from "../ds/index.ts";
import { useLive } from "../events/useEventStream.ts";
import { errorText } from "./helpers.ts";
import {
  TRIGGER_LABELS,
  triggerLabel,
  type IntegrationApp,
  type IntegrationRun,
  type IntegrationRunsPage,
} from "./thirdparty.ts";
import { logTime, RESULT_LABELS, RESULT_TONES } from "./notifLog.ts";

/**
 * The delivery history of the integrations: one row per attempt of an action,
 * what ran, for which job, when and how it answered. A failed run can be run
 * again.
 */
export function ThirdPartyRuns({ apps }: { apps: IntegrationApp[] }) {
  const live = useLive();
  const [f, setF] = useState({ integration: "", trigger: "", result: "" });
  const [page, setPage] = useState<IntegrationRunsPage | null>(null);
  const [rows, setRows] = useState<IntegrationRun[]>([]);
  const [next, setNext] = useState(0);
  const [open, setOpen] = useState<Set<number>>(new Set());
  const [error, setError] = useState("");
  const [note, setNote] = useState("");
  const [unavailable, setUnavailable] = useState(false);
  const [busy, setBusy] = useState(0);
  const seq = useRef(0);

  const load = useCallback(
    async (before?: number) => {
      const mine = ++seq.current;
      const q = new URLSearchParams();
      if (f.integration) q.set("integration", f.integration);
      if (f.trigger) q.set("trigger", f.trigger);
      if (f.result) q.set("result", f.result);
      if (before) q.set("before", String(before));
      try {
        const p = await api<IntegrationRunsPage>(
          `/api/v1/integrations/runs${q.size ? `?${q}` : ""}`,
        );
        if (mine !== seq.current) return;
        setPage(p);
        setRows((old) => (before ? [...old, ...p.runs] : p.runs));
        setNext(p.next ?? 0);
        setError("");
      } catch (e) {
        if (mine !== seq.current) return;
        if (e instanceof ApiError && (e.status === 404 || e.status === 501))
          setUnavailable(true);
        else setError(errorText(e));
      }
    },
    [f],
  );
  useEffect(() => {
    void load();
  }, [load, live.refetchTick, live.stream.integrationsTick]);

  async function rerun(id: number) {
    setBusy(id);
    setNote("");
    try {
      await api(`/api/v1/integrations/runs/${id}/rerun`, { method: "POST" });
      setNote("Queued to run again.");
      window.setTimeout(() => void load(), 600);
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(0);
    }
  }

  const toggle = (id: number) =>
    setOpen((o) => {
      const n = new Set(o);
      if (n.has(id)) n.delete(id);
      else n.add(id);
      return n;
    });
  const appName = (kind: string) =>
    apps.find((a) => a.kind === kind)?.label ?? kind;
  const actionName = (r: IntegrationRun) =>
    apps.find((a) => a.kind === r.kind)?.actions.find((a) => a.key === r.action)
      ?.label ?? (r.action === "status" ? "Connection test" : r.action);

  if (unavailable) return null;
  return (
    <div id="integration-runs" className="gz-notifications">
      <SettingsSection
        title="Delivery history"
        description="Every run of an action, one row per attempt, newest first"
        footerNote="Addresses show the host and path only; tokens, query parameters and secrets are never kept."
      >
        <div className="gz-nlog__filters">
          <Select
            label="Integration"
            value={f.integration}
            options={[
              { value: "", label: "All integrations" },
              ...(page?.integrations ?? []).map((w) => ({
                value: w.id,
                label: w.name,
              })),
            ]}
            onChange={(e) => setF({ ...f, integration: e.target.value })}
          />
          <Select
            label="Trigger"
            value={f.trigger}
            options={[
              { value: "", label: "All triggers" },
              ...Object.entries(TRIGGER_LABELS).map(([value, label]) => ({
                value,
                label,
              })),
            ]}
            onChange={(e) => setF({ ...f, trigger: e.target.value })}
          />
          <Select
            label="Result"
            value={f.result}
            options={[
              { value: "", label: "All results" },
              ...(["ok", "failed", "retrying", "skipped"] as const).map(
                (r) => ({ value: r, label: RESULT_LABELS[r] }),
              ),
            ]}
            onChange={(e) => setF({ ...f, result: e.target.value })}
          />
        </div>
        {error && (
          <Alert tone="bad" title="Delivery history">
            {error}
          </Alert>
        )}
        {note && <Alert tone="good" title={note} />}
        {!page && !error && <Skeleton height={80} />}
        {page && rows.length === 0 && (
          <p className="hint">
            {f.integration || f.trigger || f.result
              ? "No run matches these filters."
              : "No integration has run yet."}
          </p>
        )}
        {rows.length > 0 && (
          <div className="gz-set-box__scroll">
            <table className="az-table gz-t gz-set-table">
              <caption className="sr-only">Integration runs</caption>
              <thead>
                <tr>
                  <th scope="col">When</th>
                  <th scope="col">App</th>
                  <th scope="col">Trigger</th>
                  <th scope="col">Action</th>
                  <th scope="col">Request</th>
                  <th scope="col">Result</th>
                  <th scope="col" className="gz-right">
                    Took
                  </th>
                  <th scope="col">Attempt</th>
                  <th scope="col">
                    <span className="sr-only">Actions</span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {rows.map((d) => (
                  <Fragment key={d.id}>
                    <tr>
                      <td>
                        <span className="gz-mono">{logTime(d.at)}</span>
                      </td>
                      <td>
                        {d.integration_name}
                        <small>{appName(d.kind)}</small>
                      </td>
                      <td>{triggerLabel(d.trigger)}</td>
                      <td>
                        {actionName(d)}
                        {d.job_name && <small>{d.job_name}</small>}
                      </td>
                      <td>
                        <span className="gz-mono gz-hook-resp">
                          {d.http_method} {d.target}
                        </span>
                        {d.signed && <Badge tone="neutral">signed</Badge>}
                      </td>
                      <td>
                        <Badge tone={RESULT_TONES[d.status]}>
                          {RESULT_LABELS[d.status]}
                        </Badge>{" "}
                        <span className="gz-mono">{d.response_code || ""}</span>
                      </td>
                      <td className="gz-right">
                        <span className="gz-mono">{d.duration_ms} ms</span>
                      </td>
                      <td>{d.attempt}</td>
                      <td className="gz-right">
                        <Button
                          variant="ghost"
                          size="sm"
                          aria-expanded={open.has(d.id)}
                          aria-label={`Details of the ${logTime(d.at)} run`}
                          onClick={() => toggle(d.id)}
                        >
                          Details
                        </Button>
                        {(d.status === "failed" || d.status === "skipped") &&
                          d.trigger !== "test" && (
                            <Button
                              variant="secondary"
                              size="sm"
                              icon="rotate-cw"
                              disabled={busy === d.id}
                              aria-label={`Run again for ${d.integration_name}`}
                              onClick={() => void rerun(d.id)}
                            >
                              Run again
                            </Button>
                          )}
                      </td>
                    </tr>
                    {open.has(d.id) && (
                      <tr>
                        <td colSpan={9}>
                          <dl className="gz-nlog__detail">
                            <dt>Request body</dt>
                            <dd>
                              <pre>{d.request || "(none)"}</pre>
                            </dd>
                            <dt>Response</dt>
                            <dd>
                              <pre>
                                {[
                                  d.reason,
                                  d.response_code
                                    ? `HTTP ${d.response_code}`
                                    : "",
                                  d.error,
                                  d.response_body,
                                ]
                                  .filter(Boolean)
                                  .join("\n") || "(none)"}
                              </pre>
                            </dd>
                          </dl>
                        </td>
                      </tr>
                    )}
                  </Fragment>
                ))}
              </tbody>
            </table>
          </div>
        )}
        {next > 0 && (
          <Button variant="secondary" size="sm" onClick={() => void load(next)}>
            Load more
          </Button>
        )}
      </SettingsSection>
    </div>
  );
}
