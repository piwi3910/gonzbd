import { useEffect, useState } from "react";
import { api } from "../api/client.ts";
import { Alert, Badge, Button, Modal, Skeleton } from "../ds/index.ts";
import { formatClock } from "../format.ts";
import { errorText } from "./helpers.ts";
import { EVENT_LABELS, type WebhookDelivery } from "./webhooks.ts";

const TONE = { ok: "good", retrying: "warn", failed: "bad" } as const;

/** The delivery log of a webhook: one row per attempt, newest first. */
export function DeliveryLog({
  id,
  name,
  onClose,
}: {
  id: string;
  name: string;
  onClose: () => void;
}) {
  const [rows, setRows] = useState<WebhookDelivery[] | null>(null);
  const [error, setError] = useState("");
  const [tick, setTick] = useState(0);

  useEffect(() => {
    let off = false;
    api<{ deliveries: WebhookDelivery[] }>(
      `/api/v1/webhooks/${id}/deliveries`,
    ).then(
      (r) => {
        if (!off) setRows(r.deliveries);
      },
      (e: unknown) => {
        if (!off) setError(errorText(e));
      },
    );
    return () => {
      off = true;
    };
  }, [id, tick]);

  return (
    <Modal
      title={`Delivery log · ${name}`}
      description="The last 100 attempts, newest first. Response bodies are cut short and have secrets removed."
      onClose={onClose}
      width={880}
      actions={
        <>
          <Button
            variant="ghost"
            size="sm"
            icon="refresh-cw"
            onClick={() => setTick((t) => t + 1)}
          >
            Refresh
          </Button>
          <span className="gz-grow" />
          <Button variant="secondary" size="sm" onClick={onClose}>
            Close
          </Button>
        </>
      }
    >
      {error && (
        <Alert tone="bad" title="Could not load the delivery log">
          {error}
        </Alert>
      )}
      {!rows && !error && <Skeleton height={80} />}
      {rows?.length === 0 && (
        <p className="hint">Nothing has been sent to this webhook yet.</p>
      )}
      {rows && rows.length > 0 && (
        <div className="gz-set-box__scroll">
          <table className="az-table gz-t gz-set-table">
            <caption className="sr-only">Delivery attempts</caption>
            <thead>
              <tr>
                <th scope="col">Time</th>
                <th scope="col">Event</th>
                <th scope="col">Attempt</th>
                <th scope="col">Status</th>
                <th scope="col">Code</th>
                <th scope="col" className="gz-right">
                  Took
                </th>
                <th scope="col">Response</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((d) => (
                <tr key={d.id}>
                  <td>
                    <span className="gz-mono">{formatClock(d.at)}</span>
                  </td>
                  <td>{EVENT_LABELS[d.event] ?? d.event}</td>
                  <td>{d.attempt}</td>
                  <td>
                    <Badge tone={TONE[d.status]}>{d.status}</Badge>
                  </td>
                  <td>
                    <span className="gz-mono">{d.response_code || "–"}</span>
                  </td>
                  <td className="gz-right">
                    <span className="gz-mono">{d.duration_ms} ms</span>
                  </td>
                  <td>
                    <span className="gz-mono gz-hook-resp">
                      {d.error || d.response_body || ""}
                    </span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </Modal>
  );
}
