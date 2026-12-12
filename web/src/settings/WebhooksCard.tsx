import { useCallback, useEffect, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import { Badge, Button, IconButton, Switch } from "../ds/index.ts";
import { formatClock } from "../format.ts";
import { Box, LoadState, type Push } from "./common.tsx";
import { DeliveryLog } from "./DeliveryLog.tsx";
import { errorText } from "./helpers.ts";
import { WebhookEditor } from "./WebhookEditor.tsx";
import {
  blankWebhook,
  eventsSummary,
  type Webhook,
  type WebhookList,
} from "./webhooks.ts";

/** The result of a test call as the API answers it. */
interface TestResult {
  ok: boolean;
  status: string;
  response_code?: number;
  duration_ms: number;
  error?: string;
}

function LastBadge({ w }: { w: Webhook }) {
  const l = w.last;
  if (!l) return <span className="hint">Never</span>;
  const at = formatClock(l.at);
  const code = l.code ? String(l.code) : "error";
  if (l.status === "ok") return <Badge tone="good">{`${code} · ${at}`}</Badge>;
  if (l.status === "retrying")
    return <Badge tone="bad">{`${code} · retrying ${at}`}</Badge>;
  return <Badge tone="bad">{`${code} · failed ${at}`}</Badge>;
}

/** The webhooks: gonzbd calls a URL on events, it never runs code. */
export function WebhooksCard({ push }: { push: Push }) {
  const [list, setList] = useState<WebhookList | null>(null);
  const [error, setError] = useState("");
  const [unavailable, setUnavailable] = useState(false);
  const [editing, setEditing] = useState<Webhook | null>(null);
  const [log, setLog] = useState<Webhook | null>(null);
  const [testing, setTesting] = useState("");

  const load = useCallback(() => {
    api<WebhookList>("/api/v1/webhooks").then(
      (r) => {
        setList(r);
        setError("");
      },
      (e: unknown) => {
        if (e instanceof ApiError && (e.status === 404 || e.status === 501))
          setUnavailable(true);
        else setError(errorText(e));
      },
    );
  }, []);
  useEffect(load, [load]);

  async function toggle(w: Webhook, on: boolean) {
    try {
      await api(`/api/v1/webhooks/${w.id}`, {
        method: "PUT",
        body: { ...w, last: undefined, id: undefined, enabled: on },
      });
      load();
    } catch (e) {
      push({
        tone: "bad",
        title: `Could not change ${w.name}`,
        body: errorText(e),
      });
    }
  }

  async function test(w: Webhook) {
    if (!w.id) return;
    setTesting(w.id);
    try {
      const r = await api<TestResult>(`/api/v1/webhooks/${w.id}/test`, {
        method: "POST",
      });
      push(
        r.ok
          ? {
              tone: "good",
              title: `Test call to ${w.name} answered ${r.response_code}`,
              body: `${r.duration_ms} ms. It is in the delivery log.`,
            }
          : {
              tone: "bad",
              title: `Test call to ${w.name} failed`,
              body: r.error ?? "No answer.",
            },
      );
    } catch (e) {
      push({
        tone: "bad",
        title: `Could not test ${w.name}`,
        body: errorText(e),
      });
    } finally {
      setTesting("");
      load();
    }
  }

  if (unavailable) return null;
  if (!list)
    return (
      <LoadState
        loading={!error}
        error={error}
        onRetry={load}
        what="the webhooks"
      />
    );

  return (
    <>
      <Box
        title="Webhooks"
        sub="In place of SABnzbd's post-processing scripts: gonzbd calls a URL, it never runs code. Signed with HMAC-SHA256, retried 5 times with backoff."
        actions={
          <Button
            size="sm"
            icon="plus"
            onClick={() => setEditing(blankWebhook())}
          >
            Add webhook
          </Button>
        }
      >
        {list.webhooks.length === 0 ? (
          <p className="hint gz-set-box__empty">
            No webhooks yet. Add one to call Home Assistant, Discord or a
            Jellyfin library scan when a job finishes.
          </p>
        ) : (
          <div className="gz-set-box__scroll">
            <table
              className="az-table gz-t gz-set-table gz-set-fixed"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">Webhooks</caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: "32%" }}>
                    Name
                  </th>
                  <th scope="col" style={{ width: "30%" }}>
                    Events
                  </th>
                  <th scope="col" style={{ width: "16%" }}>
                    Last delivery
                  </th>
                  <th scope="col" style={{ width: "8%" }}>
                    On
                  </th>
                  <th scope="col" className="gz-right" style={{ width: "14%" }}>
                    <span className="sr-only">Actions</span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {list.webhooks.map((w) => (
                  <tr
                    key={w.id}
                    className="az-table__row--click"
                    onClick={() => setEditing(w)}
                  >
                    <td>
                      <span className="az-table__primary">{w.name}</span>
                      <small>
                        <span className="gz-mono gz-set-url" title={w.url}>
                          {w.url}
                        </span>
                      </small>
                    </td>
                    <td>
                      <span className="gz-set-events">{eventsSummary(w)}</span>
                    </td>
                    <td>
                      <LastBadge w={w} />
                    </td>
                    <td onClick={(e) => e.stopPropagation()}>
                      <Switch
                        aria-label={`Enable ${w.name}`}
                        checked={w.enabled}
                        onChange={(e) => void toggle(w, e.target.checked)}
                      />
                    </td>
                    <td
                      className="gz-right"
                      onClick={(e) => e.stopPropagation()}
                    >
                      <span style={{ display: "inline-flex" }}>
                        <IconButton
                          icon="send"
                          label={`Send test to ${w.name}`}
                          disabled={testing === w.id}
                          onClick={() => void test(w)}
                        />
                        <IconButton
                          icon="sliders-horizontal"
                          label={`Edit ${w.name}`}
                          onClick={() => setEditing(w)}
                        />
                      </span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Box>
      {editing && (
        <WebhookEditor
          key={editing.id ?? "new"}
          initial={editing}
          events={list.events}
          push={push}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null);
            load();
          }}
          onDeleted={() => {
            setEditing(null);
            load();
          }}
          onTest={() => void test(editing)}
          onLog={() => setLog(editing)}
        />
      )}
      {log?.id && (
        <DeliveryLog
          id={log.id}
          name={log.name}
          onClose={() => {
            setLog(null);
            load();
          }}
        />
      )}
    </>
  );
}
