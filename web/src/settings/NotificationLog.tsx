import { useCallback, useEffect, useRef, useState } from "react";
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
  logQuery,
  logTime,
  methodLabel,
  RESULT_LABELS,
  RESULT_TONES,
  type LogDelivery,
  type LogEvent,
  type LogFilters,
  type NotificationLogPage,
  type Retention,
} from "./notifLog.ts";

const DAYS = [7, 14, 30, 90, 365];

const LEVEL_TONE = {
  error: "bad",
  warn: "warn",
  success: "good",
  info: "neutral",
} as const;

/** One delivery attempt: result, channel, type, attempt, what came back. */
export function DeliveryLine({
  d,
  onResend,
  busy,
}: {
  d: LogDelivery;
  onResend?: (id: number) => void;
  busy?: boolean;
}) {
  const how = [
    methodLabel(d.method),
    d.status === "skipped" ? "" : `attempt ${d.attempt}`,
    d.http_method && d.target ? `${d.http_method} ${d.target}` : "",
    d.response_code ? `HTTP ${d.response_code}` : "",
    d.status === "skipped" ? "" : `${d.duration_ms} ms`,
  ].filter(Boolean);
  return (
    <li className="gz-nlog__dl">
      <Badge tone={RESULT_TONES[d.status]}>{RESULT_LABELS[d.status]}</Badge>
      <span className="gz-nlog__name">{d.target_name || d.target_id}</span>
      <span className="gz-nlog__how">{how.join(" · ")}</span>
      {(d.error || d.reason) && (
        <span
          className={d.status === "skipped" ? "hint" : "gz-nlog__err"}
          title={d.error || d.reason}
        >
          {d.status === "skipped" ? `Skipped: ${d.reason}` : d.error}
        </span>
      )}
      {d.status === "failed" && onResend && (
        <Button
          variant="secondary"
          size="sm"
          icon="send"
          disabled={busy}
          aria-label={`Re-send to ${d.target_name ?? "the destination"}`}
          onClick={() => onResend(d.id)}
        >
          Re-send
        </Button>
      )}
    </li>
  );
}

/**
 * The notification log (GONZBD-207): every event that fired, newest first,
 * with each delivery attempt to a channel, a webhook or a device.
 */
export function NotificationLog() {
  const live = useLive();
  const [filters, setFilters] = useState<LogFilters>({
    event: "",
    target: "",
    result: "",
  });
  const [page, setPage] = useState<NotificationLogPage | null>(null);
  const [events, setEvents] = useState<LogEvent[]>([]);
  const [next, setNext] = useState(0);
  const [error, setError] = useState("");
  const [note, setNote] = useState("");
  const [unavailable, setUnavailable] = useState(false);
  const [busy, setBusy] = useState(0);
  const [more, setMore] = useState(false);
  const seq = useRef(0);

  const load = useCallback(
    async (before?: number) => {
      const mine = ++seq.current;
      try {
        const p = await api<NotificationLogPage>(
          `/api/v1/notifications/log${logQuery(filters, before)}`,
        );
        if (mine !== seq.current) return;
        setPage(p);
        setEvents((old) => (before ? [...old, ...p.events] : p.events));
        setNext(p.next ?? 0);
        setError("");
      } catch (e) {
        if (mine !== seq.current) return;
        if (e instanceof ApiError && (e.status === 404 || e.status === 501))
          setUnavailable(true);
        else setError(errorText(e));
      } finally {
        if (mine === seq.current) setMore(false);
      }
    },
    [filters],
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
      setError("");
      window.setTimeout(() => void load(), 600);
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(0);
    }
  }

  async function keep(days: number) {
    if (!page) return;
    try {
      const r = await api<Retention>("/api/v1/notifications/log/retention", {
        method: "PUT",
        body: { days, max_events: page.retention.max_events },
      });
      setPage({ ...page, retention: r });
      void load();
    } catch (e) {
      setError(errorText(e));
    }
  }

  if (unavailable) return null;
  const targets = page?.targets ?? [];
  const keys = page?.event_keys ?? Object.keys(LOG_EVENT_LABELS);
  const filtered = filters.event || filters.target || filters.result;
  return (
    <div id="notification-log" className="gz-notifications">
      <SettingsSection
        title="Notification log"
        description="Every event that fired, and each attempt to deliver it, newest first"
        footerNote="Secrets and the tokens in webhook addresses are never kept. Old entries are removed after the retention period."
      >
        <div className="gz-nlog__filters">
          <Select
            label="Event"
            value={filters.event}
            options={[
              { value: "", label: "All events" },
              ...keys.map((k) => ({
                value: k,
                label: LOG_EVENT_LABELS[k] ?? k,
              })),
            ]}
            onChange={(e) => setFilters({ ...filters, event: e.target.value })}
          />
          <Select
            label="Channel"
            value={filters.target}
            options={[
              { value: "", label: "All channels" },
              ...targets.map((t) => ({
                value: `${t.kind}:${t.id}`,
                label: `${t.name} (${methodLabel(t.method)})`,
              })),
            ]}
            onChange={(e) => setFilters({ ...filters, target: e.target.value })}
          />
          <Select
            label="Result"
            value={filters.result}
            options={[
              { value: "", label: "All results" },
              ...(["ok", "failed", "retrying", "skipped"] as const).map(
                (r) => ({ value: r, label: RESULT_LABELS[r] }),
              ),
            ]}
            onChange={(e) => setFilters({ ...filters, result: e.target.value })}
          />
          {page && (
            <Select
              label="Keep for"
              value={String(page.retention.days)}
              options={[...new Set([...DAYS, page.retention.days])]
                .sort((a, b) => a - b)
                .map((d) => ({ value: String(d), label: `${d} days` }))}
              onChange={(e) => void keep(Number(e.target.value))}
            />
          )}
        </div>
        {error && (
          <Alert tone="bad" title="Notification log">
            {error}
          </Alert>
        )}
        {note && <Alert tone="good" title={note} />}
        {!page && !error && <Skeleton height={80} />}
        {page && events.length === 0 && (
          <p className="hint">
            {filtered
              ? "No event matches these filters."
              : "Nothing has fired yet. Events show up here as they happen."}
          </p>
        )}
        {events.length > 0 && (
          <ul className="gz-nlog" aria-label="Notification log">
            {events.map((e) => (
              <li key={e.id} className="gz-nlog__event">
                <div className="gz-nlog__head">
                  <span className="gz-mono gz-nlog__time">{logTime(e.at)}</span>
                  <Badge
                    tone={
                      LEVEL_TONE[e.level as keyof typeof LEVEL_TONE] ??
                      "neutral"
                    }
                  >
                    {LOG_EVENT_LABELS[e.type] ?? e.type}
                  </Badge>
                  <strong className="gz-nlog__subject">{e.subject}</strong>
                  {e.message && e.message !== e.subject && (
                    <span className="hint gz-nlog__msg">{e.message}</span>
                  )}
                </div>
                {e.deliveries.length === 0 ? (
                  <p className="hint gz-nlog__none">
                    No channel was subscribed to this event.
                  </p>
                ) : (
                  <ul className="gz-nlog__dls">
                    {e.deliveries.map((d) => (
                      <DeliveryLine
                        key={d.id}
                        d={d}
                        busy={busy === d.id}
                        onResend={(id) => void resend(id)}
                      />
                    ))}
                  </ul>
                )}
              </li>
            ))}
          </ul>
        )}
        {next > 0 && (
          <Button
            variant="secondary"
            size="sm"
            disabled={more}
            onClick={() => {
              setMore(true);
              void load(next);
            }}
          >
            Load more
          </Button>
        )}
      </SettingsSection>
    </div>
  );
}
