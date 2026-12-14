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
  LOG_EVENT_LABELS,
  logTime,
  RESULT_LABELS,
  RESULT_TONES,
  type LogDelivery,
  type WebhookHistoryPage,
} from "./notifLog.ts";

/**
 * The history of every webhook fire (GONZBD-207): what, when and how, one row
 * per attempt, from the same store as the notification log.
 */
export function WebhookHistory() {
  const live = useLive();
  const [f, setF] = useState({ webhook: "", event: "", result: "" });
  const [page, setPage] = useState<WebhookHistoryPage | null>(null);
  const [rows, setRows] = useState<LogDelivery[]>([]);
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
      if (f.webhook) q.set("webhook", f.webhook);
      if (f.event) q.set("event", f.event);
      if (f.result) q.set("result", f.result);
      if (before) q.set("before", String(before));
      try {
        const p = await api<WebhookHistoryPage>(
          `/api/v1/webhooks/history${q.size ? `?${q}` : ""}`,
        );
        if (mine !== seq.current) return;
        setPage(p);
        setRows((old) => (before ? [...old, ...p.deliveries] : p.deliveries));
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
  }, [load, live.refetchTick, live.stream.notifyTick]);

  async function resend(id: number) {
    setBusy(id);
    setNote("");
    try {
      await api(`/api/v1/notifications/log/deliveries/${id}/resend`, {
        method: "POST",
      });
      setNote("Queued to send again.");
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

  if (unavailable) return null;
  const keys = page?.event_keys ?? Object.keys(LOG_EVENT_LABELS);
  return (
    <div id="webhook-history" className="gz-notifications">
      <SettingsSection
        title="History"
        description="Every webhook fire, one row per attempt, newest first"
        footerNote="Addresses show the host and path only; tokens, query parameters and secrets are never kept."
      >
        <div className="gz-nlog__filters">
          <Select
            label="Webhook"
            value={f.webhook}
            options={[
              { value: "", label: "All webhooks" },
              ...(page?.webhooks ?? []).map((w) => ({
                value: w.id,
                label: w.name,
              })),
            ]}
            onChange={(e) => setF({ ...f, webhook: e.target.value })}
          />
          <Select
            label="Event"
            value={f.event}
            options={[
              { value: "", label: "All events" },
              ...keys.map((k) => ({
                value: k,
                label: LOG_EVENT_LABELS[k] ?? k,
              })),
            ]}
            onChange={(e) => setF({ ...f, event: e.target.value })}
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
          <Alert tone="bad" title="Webhook history">
            {error}
          </Alert>
        )}
        {note && <Alert tone="good" title={note} />}
        {!page && !error && <Skeleton height={80} />}
        {page && rows.length === 0 && (
          <p className="hint">
            {f.webhook || f.event || f.result
              ? "No webhook fire matches these filters."
              : "No webhook has fired yet."}
          </p>
        )}
        {rows.length > 0 && (
          <div className="gz-set-box__scroll">
            <table className="az-table gz-t gz-set-table">
              <caption className="sr-only">Webhook fires</caption>
              <thead>
                <tr>
                  <th scope="col">When</th>
                  <th scope="col">Webhook</th>
                  <th scope="col">Event</th>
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
                      <td>{d.target_name || d.target_id}</td>
                      <td>{LOG_EVENT_LABELS[d.event] ?? d.event}</td>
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
                          aria-label={`Details of the ${logTime(d.at)} fire`}
                          onClick={() => toggle(d.id)}
                        >
                          Details
                        </Button>
                        {d.status === "failed" && (
                          <Button
                            variant="secondary"
                            size="sm"
                            icon="send"
                            disabled={busy === d.id}
                            aria-label={`Re-send to ${d.target_name ?? "the webhook"}`}
                            onClick={() => void resend(d.id)}
                          >
                            Re-send
                          </Button>
                        )}
                      </td>
                    </tr>
                    {open.has(d.id) && (
                      <tr>
                        <td colSpan={8}>
                          <dl className="gz-nlog__detail">
                            <dt>Request body</dt>
                            <dd>
                              <pre>{d.request || "(none)"}</pre>
                            </dd>
                            <dt>Response</dt>
                            <dd>
                              <pre>
                                {[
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
