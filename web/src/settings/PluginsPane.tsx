import { useEffect, useState } from "react";
import { api } from "../api/client.ts";
import {
  Badge,
  Button,
  IconButton,
  Modal,
  SettingsRow,
  Switch,
} from "../ds/index.ts";
import {
  formatBytes,
  formatDate,
  formatDuration,
  formatNumber,
} from "../format.ts";
import { t } from "../i18n/index.ts";
import { DataTable, Panel } from "../v2/index.ts";
import "./v2users.css";
import { ConfirmDialog } from "../ui/ConfirmDialog.tsx";
import { LoadState, type Push } from "./common.tsx";
import { V2Box as Box } from "./V2Box.tsx";
import { errorText } from "./helpers.ts";
import { pluginsChanged } from "../plugins/store.ts";
import { useLoad } from "./hooks.ts";
import { ApprovalDialog, RequestList } from "./PluginApproval.tsx";
import { PluginInstall } from "./PluginInstall.tsx";
import { PluginKeys } from "./PluginKeys.tsx";
import {
  isEmpty,
  kindText,
  needsApproval,
  requestedOf,
  sourceName,
  sourceText,
  type Credentials,
  type Installed,
  type LogEntry,
  type PluginInfo,
  type Staged,
} from "./plugins.ts";
import { useReadOnly } from "./RssPane.tsx";
import "./plugins.css";

type Dialog =
  | { kind: "install" }
  | { kind: "keys" }
  | { kind: "staged"; staged: Staged }
  | { kind: "enable"; plugin: PluginInfo }
  | { kind: "remove"; plugin: PluginInfo }
  | { kind: "creds"; name: string; creds: Credentials };

function StateBadge({ p }: { p: PluginInfo }) {
  if (p.state === "unusable")
    return (
      <span title={p.error}>
        <Badge tone="bad" icon="triangle-alert">
          {t("settings.pluginMgr.state.unusable")}
        </Badge>
      </span>
    );
  if (p.state === "enabled")
    return <Badge tone="good">{t("settings.pluginMgr.state.enabled")}</Badge>;
  if (p.disabled_reason)
    return (
      <span title={p.disabled_reason}>
        <Badge tone="warn" icon="triangle-alert">
          {t("settings.pluginMgr.state.switchedOff")}
        </Badge>
      </span>
    );
  if (p.approval_needed && !isEmpty(p.approval_needed))
    return (
      <Badge tone="warn">{t("settings.pluginMgr.state.needsApproval")}</Badge>
    );
  return <Badge>{t("settings.pluginMgr.state.disabled")}</Badge>;
}

function SigBadge({ p }: { p: PluginInfo }) {
  const i = p.install;
  if (!i)
    return <span className="hint">{t("settings.pluginMgr.sig.manual")}</span>;
  if (i.signature === "valid")
    return (
      <Badge tone="good" icon="shield-check">
        {i.signer
          ? t("settings.pluginMgr.sig.valid", { signer: i.signer })
          : t("settings.pluginMgr.sig.validAnon")}
      </Badge>
    );
  if (i.signature === "unknown_key")
    return (
      <Badge tone="warn" icon="shield-alert">
        {t("settings.pluginMgr.sig.unknown_key")}
      </Badge>
    );
  return (
    <Badge tone="warn" icon="shield-alert">
      {t("settings.pluginMgr.sig.unsigned")}
    </Badge>
  );
}

const ms = (n: number): string =>
  n >= 1000
    ? formatDuration(n / 1000)
    : t("settings.pluginMgr.stats.ms", { n });

function PluginLog({ id }: { id: string }) {
  const log = useLoad<{ entries: LogEntry[] }>(`/api/v1/plugins/${id}/log`);
  const entries = log.data?.entries ?? [];
  return (
    <div className="gz-plug-log">
      <div className="gz-plug-logbar">
        <h3 className="gz-plug-h">{t("settings.pluginMgr.detail.log")}</h3>
        <Button
          size="sm"
          variant="secondary"
          icon="refresh-cw"
          onClick={log.reload}
        >
          {t("settings.pluginMgr.log.refresh")}
        </Button>
      </div>
      {entries.length === 0 ? (
        <p className="hint">{t("settings.pluginMgr.log.empty")}</p>
      ) : (
        <ol
          className="gz-plug-loglines"
          aria-label={t("settings.pluginMgr.detail.log")}
        >
          {[...entries].reverse().map((e, i) => (
            <li key={`${e.at}-${i}`} data-level={e.level}>
              <time className="gz-mono">{formatDate(e.at)}</time>{" "}
              <Badge
                tone={
                  e.level === "error"
                    ? "bad"
                    : e.level === "warn"
                      ? "warn"
                      : "neutral"
                }
              >
                {e.level}
              </Badge>{" "}
              <span className="hint">
                {e.source === "host"
                  ? t("settings.pluginMgr.log.host")
                  : t("settings.pluginMgr.log.plugin")}
              </span>{" "}
              <span>{e.msg}</span>
            </li>
          ))}
        </ol>
      )}
    </div>
  );
}

/** The instance rule on packages that are not signed by a trusted key: refused unless this is on. */
function PluginPolicy({ push, viewer }: { push: Push; viewer: boolean }) {
  const g = useLoad<{ allow_unsigned_plugins?: boolean }>(
    "/api/v1/settings/general",
  );
  const [busy, setBusy] = useState(false);
  async function set(on: boolean) {
    setBusy(true);
    try {
      const next = await api<{ allow_unsigned_plugins?: boolean }>(
        "/api/v1/settings/general",
        { method: "PUT", body: { allow_unsigned_plugins: on } },
      );
      g.set({ ...g.data, allow_unsigned_plugins: next.allow_unsigned_plugins });
      push({
        tone: "good",
        title: on
          ? t("v2users.plugins.unsigned.on")
          : t("v2users.plugins.unsigned.off"),
      });
    } catch (e) {
      push({
        tone: "bad",
        title: t("common.couldNotSave"),
        body: errorText(e),
      });
    } finally {
      setBusy(false);
    }
  }
  return (
    <Panel
      title={t("v2users.plugins.policy.title")}
      subtitle={t("v2users.plugins.policy.sub")}
    >
      <SettingsRow
        label={t("settings.general.allowUnsignedPlugins")}
        description={t("settings.general.allowUnsignedPlugins.hint")}
      >
        <Switch
          aria-label={t("settings.general.allowUnsignedPlugins")}
          checked={g.data?.allow_unsigned_plugins ?? false}
          disabled={viewer || busy || !g.data}
          onChange={(e) => void set(e.target.checked)}
        />
      </SettingsRow>
    </Panel>
  );
}

function PluginDetail({
  id,
  viewer,
  tick,
  onToggle,
  onUpdate,
  onRemove,
  onKey,
  onClose,
}: {
  id: string;
  viewer: boolean;
  tick: number;
  onToggle: (p: PluginInfo, on: boolean) => void;
  onUpdate: (p: PluginInfo) => void;
  onRemove: (p: PluginInfo) => void;
  onKey: (p: PluginInfo) => void;
  onClose: () => void;
}) {
  const one = useLoad<PluginInfo>(`/api/v1/plugins/${id}`);
  const reload = one.reload;
  useEffect(() => {
    if (tick > 0) reload();
  }, [tick, reload]);
  const p = one.data;
  if (!p)
    return (
      <LoadState
        loading={one.loading}
        error={one.error}
        onRetry={one.reload}
        what={t("settings.pluginMgr.what")}
      />
    );
  const s = p.stats;
  const updatable =
    p.install !== undefined &&
    p.install.source !== "file" &&
    !!p.install.source_url;
  return (
    <Panel
      title={t("settings.pluginMgr.detail.about", { name: p.name })}
      subtitle={p.description || t("settings.pluginMgr.detail.noDescription")}
      actions={
        <>
          <Button
            variant="ghost"
            size="sm"
            icon="trash-2"
            disabled={viewer}
            onClick={() => onRemove(p)}
          >
            {t("settings.pluginMgr.action.remove")}
          </Button>
          <span className="gz-grow" />
          <Button variant="secondary" size="sm" onClick={onClose}>
            {t("settings.pluginMgr.close")}
          </Button>
          {updatable && (
            <Button
              variant="secondary"
              size="sm"
              icon="refresh-cw"
              disabled={viewer}
              onClick={() => onUpdate(p)}
            >
              {t("settings.pluginMgr.action.update")}
            </Button>
          )}
          <Button
            size="sm"
            variant={p.enabled ? "secondary" : "primary"}
            disabled={viewer || p.state === "unusable"}
            onClick={() => onToggle(p, !p.enabled)}
          >
            {p.enabled
              ? t("settings.pluginMgr.action.disable")
              : t("settings.pluginMgr.action.enable")}
          </Button>
        </>
      }
    >
      <div className="gz-plug-detail" data-testid="plugin-detail">
        {p.disabled_reason && (
          <p className="gz-set-err" role="status">
            {t("settings.pluginMgr.detail.reason")}: {p.disabled_reason}
          </p>
        )}
        {p.error && (
          <p className="gz-set-err" role="status">
            {t("settings.pluginMgr.detail.error")}: {p.error}
          </p>
        )}
        {p.approval_needed && !isEmpty(p.approval_needed) && (
          <p className="gz-set-err" role="status">
            {t("settings.pluginMgr.detail.moreAsked", {
              what: [
                ...p.approval_needed.capabilities,
                ...p.approval_needed.hosts,
                ...p.approval_needed.hooks,
                ...p.approval_needed.ui,
              ].join(", "),
            })}
          </p>
        )}
        <dl className="gz-plug-dl">
          <dt>{t("settings.pluginMgr.detail.id")}</dt>
          <dd className="gz-mono">{p.id}</dd>
          <dt>{t("settings.pluginMgr.detail.version")}</dt>
          <dd>{p.version}</dd>
          <dt>{t("settings.pluginMgr.detail.kind")}</dt>
          <dd>{kindText(p.kind)}</dd>
          {p.kind === "remote" && p.entry && (
            <>
              <dt>{t("settings.pluginMgr.detail.entry")}</dt>
              <dd className="gz-mono">{p.entry}</dd>
            </>
          )}
          <dt>{t("settings.pluginMgr.detail.limits")}</dt>
          <dd>
            {t("settings.pluginMgr.detail.limits.value", {
              ms: formatNumber(p.limits.timeout_ms ?? 0),
              mb: formatNumber(p.limits.memory_mb ?? 0),
            })}
          </dd>
          <dt>{t("settings.pluginMgr.detail.lastCall")}</dt>
          <dd>
            {p.last_call_at
              ? formatDate(p.last_call_at)
              : t("settings.pluginMgr.detail.never")}
          </dd>
          {p.last_error && (
            <>
              <dt>{t("settings.pluginMgr.detail.lastError")}</dt>
              <dd>{p.last_error}</dd>
            </>
          )}
          {p.kind === "remote" && (
            <>
              <dt>{t("settings.pluginMgr.detail.key")}</dt>
              <dd>
                {p.key
                  ? t("settings.pluginMgr.detail.key.value", {
                      prefix: p.key.prefix,
                    })
                  : t("settings.pluginMgr.detail.noKey")}{" "}
                <Button
                  size="sm"
                  variant="secondary"
                  icon="key-round"
                  disabled={viewer || p.state === "unusable"}
                  onClick={() => onKey(p)}
                >
                  {t("settings.pluginMgr.action.newKey")}
                </Button>
              </dd>
            </>
          )}
        </dl>

        <h3 className="gz-plug-h">{t("settings.pluginMgr.detail.asks")}</h3>
        <RequestList requested={requestedOf(p)} />
        <p className="gz-set-note" data-testid="plugin-network">
          {p.hosts.length > 0
            ? t("v2users.plugins.network.granted", { count: p.hosts.length })
            : t("v2users.plugins.network.none")}
        </p>

        <h3 className="gz-plug-h">{t("settings.pluginMgr.detail.source")}</h3>
        {p.install ? (
          <dl className="gz-plug-dl">
            <dt>{t("settings.pluginMgr.col.source")}</dt>
            <dd>
              {t("settings.pluginMgr.detail.installedFrom", {
                source: sourceName(p.install.source),
                version: p.install.version,
              })}
              {p.install.source_url && (
                <small className="gz-mono">{p.install.source_url}</small>
              )}
            </dd>
            <dt>{t("settings.pluginMgr.detail.signature")}</dt>
            <dd>
              <SigBadge p={p} />
              {p.install.key_id && (
                <small className="gz-mono">{p.install.key_id}</small>
              )}
            </dd>
            {p.install.sha256 && (
              <>
                <dt>{t("settings.pluginMgr.detail.checksum")}</dt>
                <dd className="gz-mono gz-plug-hash">{p.install.sha256}</dd>
              </>
            )}
          </dl>
        ) : (
          <p className="hint">{t("settings.pluginMgr.detail.handPlaced")}</p>
        )}

        {s && (
          <>
            <h3 className="gz-plug-h">
              {t("settings.pluginMgr.detail.usage")}
            </h3>
            <dl className="gz-plug-dl" data-testid="plugin-stats">
              <dt>{t("settings.pluginMgr.stats.calls")}</dt>
              <dd>{formatNumber(s.calls)}</dd>
              <dt>{t("settings.pluginMgr.stats.failures")}</dt>
              <dd>{formatNumber(s.failures)}</dd>
              <dt>{t("settings.pluginMgr.stats.time")}</dt>
              <dd>{ms(s.total_ms)}</dd>
              <dt>{t("settings.pluginMgr.stats.longest")}</dt>
              <dd>{ms(s.max_ms)}</dd>
              <dt>{t("settings.pluginMgr.stats.memory")}</dt>
              <dd>
                {p.kind === "remote"
                  ? t("settings.pluginMgr.stats.memoryRemote")
                  : formatBytes(s.memory_high_bytes)}
              </dd>
              <dt>{t("settings.pluginMgr.stats.storage")}</dt>
              <dd>
                {t("settings.pluginMgr.stats.storage.value", {
                  total: formatBytes(s.storage_bytes),
                  kv: formatBytes(s.kv_bytes),
                  files: formatBytes(s.file_bytes),
                })}
              </dd>
            </dl>
          </>
        )}
        <PluginLog key={`${id}-${tick}`} id={id} />
      </div>
    </Panel>
  );
}

function CredentialsDialog({
  name,
  creds,
  onClose,
}: {
  name: string;
  creds: Credentials;
  onClose: () => void;
}) {
  return (
    <Modal
      className="gz-plug-modal"
      title={t("settings.pluginMgr.creds.title", { name })}
      description={t("settings.pluginMgr.creds.body")}
      onClose={onClose}
      width={560}
      actions={
        <Button size="sm" onClick={onClose}>
          {t("settings.pluginMgr.close")}
        </Button>
      }
    >
      <dl className="gz-plug-dl">
        <dt>{t("settings.pluginMgr.creds.key")}</dt>
        <dd className="gz-mono gz-plug-hash" data-testid="cred-key">
          {creds.api_key}
        </dd>
        <dt>{t("settings.pluginMgr.creds.secret")}</dt>
        <dd className="gz-mono gz-plug-hash" data-testid="cred-secret">
          {creds.signing_secret}
        </dd>
      </dl>
    </Modal>
  );
}

/** Plugins: install, verify, enable, update and remove plugins; their logs and resource use (GONZBD-199). */
export function PluginsPane({ push }: { push: Push }) {
  const list = useLoad<{ plugins: PluginInfo[] }>("/api/v1/plugins");
  const viewer = useReadOnly();
  const [sel, setSel] = useState("");
  const [dialog, setDialog] = useState<Dialog | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [tick, setTick] = useState(0);

  const reload = list.reload;
  useEffect(() => {
    const timer = setInterval(reload, 20_000);
    return () => clearInterval(timer);
  }, [reload]);

  const items = list.data?.plugins;
  if (!items)
    return (
      <LoadState
        loading={list.loading}
        error={list.error}
        onRetry={list.reload}
        what={t("settings.pluginMgr.what")}
      />
    );

  // Reloads this pane and tells the rest of the interface (the menu, the pages and panels of plugins).
  const changed = () => {
    list.reload();
    setTick((n) => n + 1);
    pluginsChanged();
  };

  function failed(p: { name: string }, e: unknown) {
    push({
      tone: "bad",
      title: t("settings.pluginMgr.failed", { name: p.name }),
      body: errorText(e),
    });
  }

  async function enable(p: PluginInfo, approve?: PluginInfo) {
    setBusy(true);
    setError("");
    try {
      const r = await api<PluginInfo & { credentials?: Credentials }>(
        `/api/v1/plugins/${p.id}/enable`,
        {
          method: "POST",
          body: approve ? { approve: requestedOf(approve) } : undefined,
        },
      );
      push({
        tone: "good",
        title: t("settings.pluginMgr.enabled", { name: p.name }),
      });
      setDialog(
        r.credentials
          ? { kind: "creds", name: p.name, creds: r.credentials }
          : null,
      );
      changed();
    } catch (e) {
      if (approve) setError(errorText(e));
      else failed(p, e);
    } finally {
      setBusy(false);
    }
  }

  async function toggle(p: PluginInfo, on: boolean) {
    if (on) {
      if (needsApproval(p)) {
        setError("");
        setDialog({ kind: "enable", plugin: p });
        return;
      }
      await enable(p);
      return;
    }
    try {
      await api(`/api/v1/plugins/${p.id}/disable`, { method: "POST" });
      push({
        tone: "good",
        title: t("settings.pluginMgr.disabled", { name: p.name }),
      });
      changed();
    } catch (e) {
      failed(p, e);
    }
  }

  async function update(p: PluginInfo) {
    try {
      const staged = await api<Staged>(`/api/v1/plugins/${p.id}/update`, {
        method: "POST",
      });
      if (staged.version === p.version && isEmpty(staged.newly_requested)) {
        // Nothing newer: drop the staged copy.
        await api(`/api/v1/plugin-installs/${staged.token}`, {
          method: "DELETE",
        }).catch(() => undefined);
        push({
          tone: "good",
          title: t("settings.pluginMgr.upToDate", { name: p.name }),
        });
        return;
      }
      setError("");
      setDialog({ kind: "staged", staged });
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.pluginMgr.updateFailed", { name: p.name }),
        body: errorText(e),
      });
    }
  }

  async function rotate(p: PluginInfo) {
    try {
      const creds = await api<Credentials>(`/api/v1/plugins/${p.id}/key`, {
        method: "POST",
      });
      setDialog({ kind: "creds", name: p.name, creds });
      changed();
    } catch (e) {
      failed(p, e);
    }
  }

  async function confirmStaged(
    s: Staged,
    o: { acceptUnsigned: boolean; enable: boolean },
  ) {
    setBusy(true);
    setError("");
    try {
      const r = await api<Installed>(
        `/api/v1/plugin-installs/${s.token}/confirm`,
        {
          method: "POST",
          body: {
            accept_unsigned: o.acceptUnsigned,
            approve: s.requested,
            enable: o.enable,
          },
        },
      );
      push({
        tone: "good",
        title: t("settings.pluginMgr.installed", {
          name: s.name,
          version: s.version,
        }),
      });
      if (r.enable_error)
        push({
          tone: "bad",
          title: t("settings.pluginMgr.installedNotEnabled", {
            name: s.name,
            why: r.enable_error,
          }),
        });
      setSel(s.id);
      setDialog(
        r.credentials
          ? { kind: "creds", name: s.name, creds: r.credentials }
          : null,
      );
      changed();
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function cancelStaged(s: Staged) {
    setDialog(null);
    await api(`/api/v1/plugin-installs/${s.token}`, {
      method: "DELETE",
    }).catch(() => undefined);
  }

  async function remove(p: PluginInfo) {
    setBusy(true);
    try {
      await api(`/api/v1/plugins/${p.id}?confirm=true`, { method: "DELETE" });
      push({
        tone: "good",
        title: t("settings.pluginMgr.removed", { name: p.name }),
      });
      setDialog(null);
      setSel("");
      changed();
    } catch (e) {
      setDialog(null);
      failed(p, e);
    } finally {
      setBusy(false);
    }
  }

  async function rescan() {
    try {
      await api("/api/v1/plugins/rescan", { method: "POST" });
      changed();
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.pluginMgr.failed", { name: "" }),
        body: errorText(e),
      });
    }
  }

  const staged = dialog?.kind === "staged" ? dialog.staged : null;

  return (
    <>
      <PluginPolicy push={push} viewer={viewer} />
      <Box
        title={t("settings.pluginMgr.title")}
        sub={t("settings.pluginMgr.sub")}
        actions={
          <>
            <Button
              variant="secondary"
              size="sm"
              icon="key-round"
              onClick={() => setDialog({ kind: "keys" })}
            >
              {t("settings.pluginMgr.keys")}
            </Button>
            <Button
              variant="secondary"
              size="sm"
              icon="refresh-cw"
              disabled={viewer}
              onClick={() => void rescan()}
            >
              {t("settings.pluginMgr.rescan")}
            </Button>
            <Button
              size="sm"
              icon="plus"
              disabled={viewer}
              onClick={() => setDialog({ kind: "install" })}
            >
              {t("settings.pluginMgr.install")}
            </Button>
          </>
        }
      >
        {items.length === 0 ? (
          <p className="hint gz-set-box__empty">
            {t("settings.pluginMgr.empty")}
          </p>
        ) : (
          <DataTable
            label={t("settings.pluginMgr.title")}
            rows={items}
            rowKey={(p) => p.id}
            activeKey={sel}
            onActivate={(p) => setSel(p.id)}
            columns={[
              {
                id: "plugin",
                width: "30%",
                header: t("settings.pluginMgr.col.plugin"),
                cell: (p) => (
                  <>
                    <span className="az-table__primary">{p.name}</span>{" "}
                    <span className="hint">{p.version}</span>
                    <small>
                      <span className="gz-mono">{p.id}</span>
                    </small>
                  </>
                ),
              },
              {
                id: "kind",
                width: "12%",
                hideBelow: "sm",
                header: t("settings.pluginMgr.col.kind"),
                cell: (p) => kindText(p.kind),
              },
              {
                id: "state",
                width: "16%",
                header: t("settings.pluginMgr.col.state"),
                cell: (p) => <StateBadge p={p} />,
              },
              {
                id: "source",
                width: "24%",
                hideBelow: "md",
                header: t("settings.pluginMgr.col.source"),
                cell: (p) => (
                  <>
                    <SigBadge p={p} />
                    <small>{sourceText(p)}</small>
                  </>
                ),
              },
              {
                id: "on",
                width: "6%",
                header: t("settings.pluginMgr.col.on"),
                cell: (p) => (
                  <span onClick={(e) => e.stopPropagation()}>
                    <Switch
                      aria-label={t("settings.pluginMgr.enable.aria", {
                        name: p.name,
                      })}
                      checked={p.enabled}
                      disabled={viewer || p.state === "unusable"}
                      onChange={(e) => void toggle(p, e.target.checked)}
                    />
                  </span>
                ),
              },
              {
                id: "actions",
                width: "12%",
                align: "end",
                header: (
                  <span className="sr-only">
                    {t("settings.pluginMgr.col.actions")}
                  </span>
                ),
                cell: (p) => (
                  <span onClick={(e) => e.stopPropagation()}>
                    <IconButton
                      icon="sliders-horizontal"
                      label={t("settings.pluginMgr.details.aria", {
                        name: p.name,
                      })}
                      onClick={() => setSel(p.id)}
                    />
                  </span>
                ),
              },
            ]}
          />
        )}
      </Box>

      {sel && items.some((p) => p.id === sel) && (
        <PluginDetail
          key={sel}
          id={sel}
          viewer={viewer}
          tick={tick}
          onToggle={(p, on) => void toggle(p, on)}
          onUpdate={(p) => void update(p)}
          onRemove={(p) => setDialog({ kind: "remove", plugin: p })}
          onKey={(p) => void rotate(p)}
          onClose={() => setSel("")}
        />
      )}

      {dialog?.kind === "install" && (
        <PluginInstall
          onClose={() => setDialog(null)}
          onStaged={(s) => {
            setError("");
            setDialog({ kind: "staged", staged: s });
          }}
        />
      )}
      {dialog?.kind === "keys" && (
        <PluginKeys
          push={push}
          viewer={viewer}
          onClose={() => {
            setDialog(null);
            list.reload();
          }}
        />
      )}
      {staged && (
        <ApprovalDialog
          title={
            staged.update
              ? t("settings.pluginMgr.approve.title.update", {
                  name: staged.name,
                  from: staged.previous_version ?? "",
                  version: staged.version,
                })
              : t("settings.pluginMgr.approve.title.install", {
                  name: staged.name,
                  version: staged.version,
                })
          }
          requested={staged.requested}
          newly={staged.update ? staged.newly_requested : undefined}
          signature={staged.signature}
          entry={staged.entry}
          remote={staged.kind === "remote"}
          wasRunning={staged.update && staged.was_enabled}
          offerEnable={!staged.was_enabled}
          confirmLabel={
            staged.update
              ? t("settings.pluginMgr.approve.confirmUpdate")
              : t("settings.pluginMgr.approve.confirmInstall")
          }
          busy={busy}
          error={error}
          onConfirm={(o) => void confirmStaged(staged, o)}
          onCancel={() => void cancelStaged(staged)}
        />
      )}
      {dialog?.kind === "enable" && (
        <ApprovalDialog
          title={t("settings.pluginMgr.approve.title.enable", {
            name: dialog.plugin.name,
          })}
          requested={requestedOf(dialog.plugin)}
          newly={dialog.plugin.approval_needed}
          entry={
            dialog.plugin.kind === "remote" ? dialog.plugin.entry : undefined
          }
          confirmLabel={t("settings.pluginMgr.approve.confirmEnable")}
          busy={busy}
          error={error}
          onConfirm={() => void enable(dialog.plugin, dialog.plugin)}
          onCancel={() => setDialog(null)}
        />
      )}
      {dialog?.kind === "remove" && (
        <ConfirmDialog
          title={t("settings.pluginMgr.remove.title", {
            name: dialog.plugin.name,
          })}
          confirmLabel={t("settings.pluginMgr.remove.confirm")}
          busy={busy}
          onConfirm={() => void remove(dialog.plugin)}
          onCancel={() => setDialog(null)}
        >
          {t("settings.pluginMgr.remove.body")}
        </ConfirmDialog>
      )}
      {dialog?.kind === "creds" && (
        <CredentialsDialog
          name={dialog.name}
          creds={dialog.creds}
          onClose={() => setDialog(null)}
        />
      )}
    </>
  );
}
