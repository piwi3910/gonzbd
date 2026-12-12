import { useState } from "react";
import {
  Alert,
  Badge,
  Button,
  Modal,
  SettingsRow,
  SettingsSection,
} from "../ds/index.ts";
import { api } from "../api/client.ts";
import type { HistoryDeleteResult, HistorySummary } from "../api/types.ts";
import { formatClock } from "../format.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import { KeyRow, useKeys } from "./keys.tsx";
import { NotificationsSlot } from "./NotificationsSlot.tsx";
import { WatchSection } from "./WatchSection.tsx";

export interface SeenClient {
  name: string;
  version: string;
  scope: "main" | "nzb";
  first_seen: string;
  last_seen: string;
  calls: number;
}

interface Clients {
  clients: SeenClient[];
  window_hours: number;
}

/** One entry per client name and version, with the newest time it was seen. */
export function mergeClients(list: SeenClient[]): SeenClient[] {
  const by = new Map<string, SeenClient>();
  for (const c of list) {
    const k = `${c.name}\n${c.version}`;
    const have = by.get(k);
    if (!have || have.last_seen < c.last_seen)
      by.set(k, { ...c, calls: c.calls + (have?.calls ?? 0) });
  }
  return [...by.values()].sort((a, b) =>
    b.last_seen.localeCompare(a.last_seen),
  );
}

const version = (v: string) => (v ? ` ${/^\d/.test(v) ? "v" : ""}${v}` : "");

export function SonarrSection({ push }: { push: Push }) {
  const clients = useLoad<Clients>("/api/v1/integrations/clients");
  const keys = useKeys(push);
  const window = clients.data?.window_hours ?? 24;
  const seen = mergeClients(clients.data?.clients ?? []);
  const cutoff = Date.now() - window * 3_600_000;
  const lastSeen = seen
    .map((c) => `${c.name} ${formatClock(c.last_seen)}`)
    .join(" · ");

  return (
    <>
      <SettingsSection
        title="Sonarr and Radarr"
        description="They connect as a SABnzbd download client. Use this host, its port, and the key below."
        footer={
          <Button
            variant="secondary"
            size="sm"
            icon="refresh-cw"
            onClick={() => clients.reload()}
          >
            Refresh
          </Button>
        }
        footerNote={lastSeen ? `Last seen: ${lastSeen}` : "No client seen yet"}
      >
        <SettingsRow
          label="Clients seen"
          description={`Detected from API calls in the last ${window} h`}
        >
          <span className="gz-set-badges">
            {clients.error && (
              <span className="gz-set-err">{clients.error}</span>
            )}
            {!clients.error && !clients.loading && seen.length === 0 && (
              <span className="gz-set-note">None yet</span>
            )}
            {seen.map((c) => {
              const fresh = new Date(c.last_seen).getTime() >= cutoff;
              return (
                <Badge
                  key={`${c.name}-${c.version}`}
                  tone={fresh ? "good" : "outline"}
                  dot={fresh}
                >
                  {c.name}
                  {version(c.version)}
                </Badge>
              );
            })}
          </span>
        </SettingsRow>
        {keys.error && (
          <Alert tone="bad" title="Could not load the API keys">
            {keys.error}
          </Alert>
        )}
        {keys.keys?.map((k) => (
          <KeyRow key={k.scope} k={k} state={keys} />
        ))}
      </SettingsSection>
      {keys.dialog}
    </>
  );
}

function ResetSection({ push }: { push: Push }) {
  const [asking, setAsking] = useState(false);
  const [total, setTotal] = useState<number | null>(null);
  const [busy, setBusy] = useState(false);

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
          description="Removes every finished job from History; downloaded files stay on disk"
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
      </SettingsSection>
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

/** The Sonarr and Radarr pane of the Settings artboard. */
export function IntegrationsPane({ push }: { push: Push }) {
  return (
    <>
      <SonarrSection push={push} />
      <NotificationsSlot />
      <WatchSection push={push} />
      <ResetSection push={push} />
    </>
  );
}
