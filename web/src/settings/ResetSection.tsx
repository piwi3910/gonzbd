import { useState } from "react";
import { Button, Modal, SettingsRow, SettingsSection } from "../ds/index.ts";
import { api } from "../api/client.ts";
import type { HistoryDeleteResult, HistorySummary } from "../api/types.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import { useReadOnly } from "./IntegrationsPane.tsx";

/** Clear history and forget the server statistics; both are confirmed first. */
export function ResetSection({ push }: { push: Push }) {
  const [asking, setAsking] = useState(false);
  const [total, setTotal] = useState<number | null>(null);
  const [busy, setBusy] = useState(false);
  const [forget, setForget] = useState(false);
  const viewer = useReadOnly();
  const summary = useLoad<HistorySummary>("/api/v1/history/summary");
  const rows = summary.data?.total;

  async function resetStats() {
    setBusy(true);
    try {
      await api("/api/v1/stats/reset", {
        method: "POST",
        body: { confirm: true },
      });
      push({
        tone: "good",
        title: "Server statistics reset",
        body: "Rollups, server counters and tuner learning were cleared.",
      });
    } catch (e) {
      push({
        tone: "bad",
        title: "Could not reset the statistics",
        body: errorText(e),
      });
    } finally {
      setBusy(false);
      setForget(false);
    }
  }

  async function ask() {
    setAsking(true);
    setTotal(null);
    try {
      const s = await api<HistorySummary>("/api/v1/history/summary");
      setTotal(s.total);
    } catch {
      setTotal(null);
    }
  }

  async function clear() {
    setBusy(true);
    try {
      const r = await api<HistoryDeleteResult>("/api/v1/history", {
        method: "DELETE",
        body: {
          filter: { outcome: "completed,failed,cancelled" },
          delete_files: false,
        },
      });
      push({
        tone: "good",
        title: `Removed ${r.deleted} ${r.deleted === 1 ? "row" : "rows"} from history`,
        body: "Files on disk were left alone.",
      });
      summary.reload();
    } catch (e) {
      push({
        tone: "bad",
        title: "Could not clear history",
        body: errorText(e),
      });
    } finally {
      setBusy(false);
      setAsking(false);
    }
  }

  return (
    <>
      <SettingsSection
        title="Reset"
        danger
        description="These cannot be undone"
      >
        <SettingsRow
          label="Clear history"
          description={
            rows === undefined
              ? "Removes every finished job from History; downloaded files stay on disk"
              : `Removes ${rows.toLocaleString("en-US")} ${rows === 1 ? "row" : "rows"}; files stay on disk`
          }
        >
          <Button
            variant="danger"
            size="sm"
            icon="trash-2"
            onClick={() => void ask()}
          >
            Clear history
          </Button>
        </SettingsRow>
        <SettingsRow
          label="Forget server statistics"
          description="Resets counters and tuner learning"
        >
          <Button
            variant="danger"
            size="sm"
            icon="rotate-ccw"
            disabled={viewer}
            onClick={() => setForget(true)}
          >
            Reset statistics
          </Button>
        </SettingsRow>
      </SettingsSection>
      {forget && (
        <Modal
          title="Forget the server statistics?"
          onClose={() => setForget(false)}
          actions={
            <>
              <Button variant="ghost" onClick={() => setForget(false)}>
                Cancel
              </Button>
              <Button
                variant="danger"
                icon="rotate-ccw"
                disabled={busy}
                onClick={() => void resetStats()}
              >
                Reset statistics
              </Button>
            </>
          }
        >
          This empties the Statistics charts, sets every server&apos;s article
          counters to zero and makes the connection tuner learn from scratch.
          Jobs, history, quota usage and manual connection limits stay. It
          cannot be undone.
        </Modal>
      )}
      {asking && (
        <Modal
          title="Clear the whole history?"
          onClose={() => setAsking(false)}
          actions={
            <>
              <Button variant="ghost" onClick={() => setAsking(false)}>
                Cancel
              </Button>
              <Button
                variant="danger"
                icon="trash-2"
                disabled={busy}
                onClick={() => void clear()}
              >
                Clear history
              </Button>
            </>
          }
        >
          {total === null
            ? "Every finished job is removed from History."
            : `Removes ${total.toLocaleString()} rows from History.`}{" "}
          Files in the complete folder are not touched.
        </Modal>
      )}
    </>
  );
}
