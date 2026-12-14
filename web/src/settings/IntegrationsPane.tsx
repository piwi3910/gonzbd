import { useEffect, useRef, useState } from "react";
import {
  Alert,
  Badge,
  Button,
  IconButton,
  Input,
  Modal,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { api, type SessionState } from "../api/client.ts";
import type { HistoryDeleteResult, HistorySummary } from "../api/types.ts";
import { formatClock } from "../format.ts";
import type { Push } from "./common.tsx";
import { errorField, errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import {
  joinMappings,
  splitMappings,
  type IntegrationSettings,
  type PathMapping,
} from "./integrations.ts";
import type { StorageSettingsReply } from "./storageSettings.ts";
import { KeyRow, useKeys } from "./keys.tsx";
import { NotificationsSlot } from "./NotificationsSlot.tsx";
import { WatchSection } from "./WatchSection.tsx";
import { PathInput } from "../ui/PathInput.tsx";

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

/** True for a viewer: the server refuses them every change, so the controls say so. */
function useReadOnly(): boolean {
  const [viewer, setViewer] = useState(false);
  useEffect(() => {
    let off = false;
    api<SessionState>("/api/v1/auth/session").then(
      (s) => {
        if (!off) setViewer(s.role === "viewer");
      },
      () => undefined,
    );
    return () => {
      off = true;
    };
  }, []);
  return viewer;
}

const hostText = () => {
  const { hostname, port, protocol } = window.location;
  return `host ${hostname || "gonzbd"}, port ${port || (protocol === "https:" ? "443" : "80")}`;
};

export function SonarrSection({
  push,
  row = "",
}: {
  push: Push;
  row?: string;
}) {
  const clients = useLoad<Clients>("/api/v1/integrations/clients");
  const settings = useLoad<IntegrationSettings>(
    "/api/v1/settings/integrations",
  );
  const storage = useLoad<StorageSettingsReply>("/api/v1/storage/settings");
  const keys = useKeys(push);
  const viewer = useReadOnly();
  const window_ = clients.data?.window_hours ?? 24;
  const seen = mergeClients(clients.data?.clients ?? []);
  const cutoff = Date.now() - window_ * 3_600_000;
  const lastSeen = seen
    .map((c) => `${c.name} ${formatClock(c.last_seen)}`)
    .join(" · ");

  const completeDir = storage.data?.settings.complete_dir ?? "";
  const [report, setReport] = useState(true);
  const [primary, setPrimary] = useState("");
  const [extras, setExtras] = useState<PathMapping[]>([]);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const pathRef = useRef<HTMLDivElement>(null);

  const loaded = settings.data;
  useEffect(() => {
    if (!loaded) return;
    const s = splitMappings(loaded.path_mappings, completeDir);
    setReport(loaded.report_failures);
    setPrimary(s.primary);
    setExtras(s.extras);
  }, [loaded, completeDir]);

  // The palette's "Path mapping" opens this row.
  const ready = Boolean(loaded);
  useEffect(() => {
    if (row !== "path-mapping" || !ready) return;
    const input = pathRef.current?.querySelector("input");
    input?.scrollIntoView?.({ block: "center" });
    input?.focus();
  }, [row, ready]);

  async function save() {
    setBusy(true);
    setError("");
    try {
      const next = await api<IntegrationSettings>(
        "/api/v1/settings/integrations",
        {
          method: "PUT",
          body: {
            report_failures: report,
            path_mappings: joinMappings(primary, extras, completeDir),
          },
        },
      );
      settings.set(next);
      push({ tone: "good", title: "Media manager settings saved" });
    } catch (e) {
      if (errorField(e) === "path_mappings") setError(errorText(e));
      else push({ tone: "bad", title: "Could not save", body: errorText(e) });
    } finally {
      setBusy(false);
    }
  }

  const setExtra = (i: number, patch: Partial<PathMapping>) =>
    setExtras((xs) => xs.map((m, j) => (j === i ? { ...m, ...patch } : m)));

  return (
    <>
      <SettingsSection
        title="Media managers"
        description={`They connect as a SABnzbd download client. Use ${hostText()}, and the key below.`}
        footer={
          <Button
            size="sm"
            icon="check"
            aria-label="Save media manager settings"
            disabled={busy || viewer || !loaded}
            onClick={() => void save()}
          >
            Save
          </Button>
        }
        footerNote={lastSeen ? `Last seen: ${lastSeen}` : "No client seen yet"}
      >
        <SettingsRow
          label="Clients seen"
          description={`Detected from API calls in the last ${window_} h`}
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
        {settings.error && (
          <Alert tone="bad" title="Could not load these settings">
            {settings.error}
          </Alert>
        )}
        <SettingsRow
          label="Report failures"
          description="Your media manager searches for another release"
        >
          <Switch
            checked={report}
            disabled={viewer}
            aria-label="Report failures"
            onChange={(e) => setReport(e.target.checked)}
          />
        </SettingsRow>
        <SettingsRow
          label="Path seen by your media manager"
          description="When its container mounts downloads elsewhere"
        >
          <div className="gz-set-inline gz-set-inline--nowrap">
            <div className="gz-set-w--path" ref={pathRef}>
              <Input
                size="sm"
                mono
                value={primary}
                placeholder={completeDir || "/data/usenet/complete"}
                disabled={viewer || !completeDir}
                error={error && extras.length === 0 ? error : undefined}
                aria-label="Path seen by your media manager"
                onChange={(e) => setPrimary(e.target.value)}
              />
            </div>
            <IconButton
              icon="plus"
              label="Add another path mapping"
              disabled={viewer}
              onClick={() => setExtras((xs) => [...xs, { from: "", to: "" }])}
            />
          </div>
        </SettingsRow>
        {extras.map((m, i) => (
          <SettingsRow
            key={i}
            label="Another path"
            description="Longest matching gonzbd path wins"
          >
            <div className="gz-set-inline gz-set-inline--nowrap">
              <div className="gz-set-w--path">
                <PathInput
                  size="sm"
                  mono
                  value={m.from}
                  placeholder="/downloads/tv"
                  disabled={viewer}
                  aria-label={`gonzbd path ${i + 1}`}
                  onChange={(e) => setExtra(i, { from: e.target.value })}
                />
              </div>
              <div className="gz-set-w--path">
                <Input
                  size="sm"
                  mono
                  value={m.to}
                  placeholder="/tv"
                  disabled={viewer}
                  aria-label={`Path seen by your media manager ${i + 1}`}
                  onChange={(e) => setExtra(i, { to: e.target.value })}
                />
              </div>
              <IconButton
                icon="x"
                label={`Remove path mapping ${i + 1}`}
                disabled={viewer}
                onClick={() => setExtras((xs) => xs.filter((_, j) => j !== i))}
              />
            </div>
          </SettingsRow>
        ))}
        {error && extras.length > 0 && (
          <p className="gz-set-err" role="alert">
            {error}
          </p>
        )}
      </SettingsSection>
      {keys.dialog}
    </>
  );
}

function ResetSection({ push }: { push: Push }) {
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

/** The media managers pane of the Settings artboard. */
export function IntegrationsPane({
  push,
  row = "",
}: {
  push: Push;
  row?: string;
}) {
  return (
    <>
      <SonarrSection push={push} row={row} />
      <NotificationsSlot />
      <WatchSection push={push} />
      <ResetSection push={push} />
    </>
  );
}
