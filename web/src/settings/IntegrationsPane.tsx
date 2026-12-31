import { useEffect, useRef, useState } from "react";
import {
  Alert,
  Button,
  IconButton,
  Input,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { api, type SessionState } from "../api/client.ts";
import { formatClock } from "../format.ts";
import { t } from "../i18n/index.ts";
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
import { ClientKeysBox } from "./ClientKeysBox.tsx";
import { ApiTokensSection } from "./ApiTokensBox.tsx";
import { McpSection } from "./McpSection.tsx";
import { QbitRows } from "./QbitSection.tsx";
import {
  DataTable,
  EmptyBlock,
  Panel,
  StatePill,
  type Column,
} from "../v2/index.ts";
import "./v2notify.css";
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

/** The apps that called the compatible APIs lately (G2SettingsArr "Seen apps"), one row per name and version. */
function AppsSeen({
  seen,
  cutoff,
  hours,
  error,
  loading,
}: {
  seen: SeenClient[];
  cutoff: number;
  hours: number;
  error: string;
  loading: boolean;
}) {
  const columns: Column<SeenClient>[] = [
    {
      id: "app",
      header: t("v2n.arr.col.app"),
      cell: (c) => <strong>{c.name}</strong>,
    },
    {
      id: "version",
      header: t("v2n.arr.col.version"),
      hideBelow: "sm",
      cell: (c) => c.version || "—",
    },
    {
      id: "scope",
      header: t("v2n.arr.col.scope"),
      hideBelow: "sm",
      cell: (c) =>
        c.scope === "nzb"
          ? t("v2n.arr.access.nzbOnly")
          : t("v2n.arr.access.full"),
    },
    {
      id: "state",
      header: t("v2n.arr.col.last"),
      cell: (c) => (
        <>
          <StatePill
            state={
              new Date(c.last_seen).getTime() >= cutoff ? "healthy" : "idle"
            }
          />{" "}
          {formatClock(c.last_seen)}
        </>
      ),
    },
    {
      id: "calls",
      header: t("v2n.arr.col.calls"),
      align: "end",
      hideBelow: "sm",
      cell: (c) => c.calls,
    },
  ];
  return (
    <Panel
      title={t("v2n.arr.title")}
      subtitle={t("v2n.arr.sub", { hours })}
      flush
    >
      {error && <p className="gz-set-err">{error}</p>}
      {!error && !loading && (
        <DataTable
          label={t("v2n.arr.table")}
          rows={seen}
          rowKey={(c) => `${c.name}\n${c.version}`}
          columns={columns}
          empty={<EmptyBlock icon="plug" title={t("v2n.arr.empty")} />}
        />
      )}
    </Panel>
  );
}

/** True for a viewer: the server refuses them every change, so the controls say so. */
export function useReadOnly(): boolean {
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
  return t("settings.integrationsPane.host", {
    host: hostname || "gonzo",
    port: port || (protocol === "https:" ? "443" : "80"),
  });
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
  const [folders, setFolders] = useState<string[]>([]);
  const [error, setError] = useState("");
  const [folderError, setFolderError] = useState("");
  const [busy, setBusy] = useState(false);
  const pathRef = useRef<HTMLDivElement>(null);

  const loaded = settings.data;
  useEffect(() => {
    if (!loaded) return;
    const s = splitMappings(loaded.path_mappings, completeDir);
    setReport(loaded.report_failures);
    setPrimary(s.primary);
    setExtras(s.extras);
    setFolders(loaded.local_folders ?? []);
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
    setFolderError("");
    try {
      const next = await api<IntegrationSettings>(
        "/api/v1/settings/integrations",
        {
          method: "PUT",
          body: {
            report_failures: report,
            path_mappings: joinMappings(primary, extras, completeDir),
            local_folders: folders.map((f) => f.trim()).filter(Boolean),
          },
        },
      );
      settings.set(next);
      push({ tone: "good", title: t("settings.integrationsPane.saved") });
    } catch (e) {
      if (errorField(e) === "path_mappings") setError(errorText(e));
      else if (errorField(e) === "local_folders") setFolderError(errorText(e));
      else
        push({
          tone: "bad",
          title: t("common.couldNotSave"),
          body: errorText(e),
        });
    } finally {
      setBusy(false);
    }
  }

  const setExtra = (i: number, patch: Partial<PathMapping>) =>
    setExtras((xs) => xs.map((m, j) => (j === i ? { ...m, ...patch } : m)));

  return (
    <>
      <AppsSeen
        seen={seen}
        cutoff={cutoff}
        hours={window_}
        error={clients.error}
        loading={clients.loading}
      />
      <SettingsSection
        title={t("settings.integrationsPane.title")}
        description={t("settings.integrationsPane.description", {
          where: hostText(),
        })}
        footer={
          <Button
            size="sm"
            icon="check"
            aria-label={t("settings.integrationsPane.save.aria")}
            disabled={busy || viewer || !loaded}
            onClick={() => void save()}
          >
            {t("common.save")}
          </Button>
        }
        footerNote={
          lastSeen
            ? t("settings.integrationsPane.lastSeen", { list: lastSeen })
            : t("settings.integrationsPane.noClient")
        }
      >
        {keys.error && (
          <Alert tone="bad" title={t("settings.integrationsPane.keysFailed")}>
            {keys.error}
          </Alert>
        )}
        {keys.keys?.map((k) => (
          <KeyRow key={k.scope} k={k} state={keys} />
        ))}
        <QbitRows push={push} keys={keys} />
        {settings.error && (
          <Alert
            tone="bad"
            title={t("settings.integrationsPane.settingsFailed")}
          >
            {settings.error}
          </Alert>
        )}
        <SettingsRow
          label={t("settings.integrationsPane.report")}
          description={t("settings.integrationsPane.report.hint")}
        >
          <Switch
            checked={report}
            disabled={viewer}
            aria-label={t("settings.integrationsPane.report")}
            onChange={(e) => setReport(e.target.checked)}
          />
        </SettingsRow>
        <SettingsRow
          label={t("settings.integrationsPane.pathSeen")}
          description={t("settings.integrationsPane.pathSeen.hint")}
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
                aria-label={t("settings.integrationsPane.pathSeen")}
                onChange={(e) => setPrimary(e.target.value)}
              />
            </div>
            <IconButton
              icon="plus"
              label={t("settings.integrationsPane.addMapping")}
              disabled={viewer}
              onClick={() => setExtras((xs) => [...xs, { from: "", to: "" }])}
            />
          </div>
        </SettingsRow>
        {extras.map((m, i) => (
          <SettingsRow
            key={i}
            label={t("settings.integrationsPane.anotherPath")}
            description={t("settings.integrationsPane.anotherPath.hint")}
          >
            <div className="gz-set-inline gz-set-inline--nowrap">
              <div className="gz-set-w--path">
                <PathInput
                  size="sm"
                  mono
                  value={m.from}
                  placeholder="/downloads/tv"
                  disabled={viewer}
                  aria-label={t("settings.integrationsPane.gonzoPath.n", {
                    n: i + 1,
                  })}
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
                  aria-label={t("settings.integrationsPane.pathSeen.n", {
                    n: i + 1,
                  })}
                  onChange={(e) => setExtra(i, { to: e.target.value })}
                />
              </div>
              <IconButton
                icon="x"
                label={t("settings.integrationsPane.removeMapping", {
                  n: i + 1,
                })}
                disabled={viewer}
                onClick={() => setExtras((xs) => xs.filter((_, j) => j !== i))}
              />
            </div>
          </SettingsRow>
        ))}
        <SettingsRow
          label={t("settings.integrationsPane.extraFolders")}
          description={t("settings.integrationsPane.extraFolders.hint")}
        >
          <IconButton
            icon="plus"
            label={t("settings.integrationsPane.addFolder")}
            disabled={viewer}
            onClick={() => setFolders((fs) => [...fs, ""])}
          />
        </SettingsRow>
        {folders.map((f, i) => (
          <SettingsRow
            key={i}
            label={t("settings.integrationsPane.extraFolder")}
          >
            <div className="gz-set-inline gz-set-inline--nowrap">
              <div className="gz-set-w--path">
                <PathInput
                  size="sm"
                  mono
                  value={f}
                  placeholder="/data/nzbs"
                  disabled={viewer}
                  aria-label={t("settings.integrationsPane.extraFolder.n", {
                    n: i + 1,
                  })}
                  onChange={(e) =>
                    setFolders((fs) =>
                      fs.map((x, j) => (j === i ? e.target.value : x)),
                    )
                  }
                />
              </div>
              <IconButton
                icon="x"
                label={t("settings.integrationsPane.removeFolder", {
                  n: i + 1,
                })}
                disabled={viewer}
                onClick={() => setFolders((fs) => fs.filter((_, j) => j !== i))}
              />
            </div>
          </SettingsRow>
        ))}
        {folderError && (
          <p className="gz-set-err" role="alert">
            {folderError}
          </p>
        )}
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

/** The per-app keys are admin-only: the server refuses them to a viewer. */
function ApiKeysPerApp({ push }: { push: Push }) {
  const viewer = useReadOnly();
  return viewer ? null : <ClientKeysBox push={push} />;
}

/** The API access pane of the Settings artboard. */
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
      <ApiKeysPerApp push={push} />
      <ApiTokensSection push={push} />
      <McpSection push={push} />
    </>
  );
}
