import { useState } from "react";
import { api, ApiError } from "../api/client.ts";
import {
  Alert,
  Badge,
  Button,
  IconButton,
  Input,
  SegmentedControl,
  Select,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { formatDate, formatNumber } from "../format.ts";
import { t } from "../i18n/index.ts";
import { PathInput } from "../ui/PathInput.tsx";
import { Box, LoadState, type Push } from "./common.tsx";
import { errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import {
  intervalLabel,
  intervalOptions,
  MASKED_HEADER,
  PASSWORD_SOURCES,
  type PasswordSource,
  type PasswordSourceInterval,
  type PasswordSourceKind,
  type PasswordSourcesRefresh,
  type PasswordSourcesView,
} from "./passwordSources.ts";
import { useReadOnly } from "./RssPane.tsx";
import "./indexers.css";

/** The last fetch of a source: when it worked, or why it did not. */
function Status({ s }: { s: PasswordSource }) {
  return (
    <>
      {s.fetched_at ? (
        <span>{formatDate(s.fetched_at)}</span>
      ) : (
        <span className="hint">{t("settings.passwordSources.never")}</span>
      )}
      {s.last_error && (
        <small>
          <Badge tone="bad" icon="triangle-alert">
            {t("settings.passwordSources.failed")}
          </Badge>{" "}
          <span className="gz-set-err" role="status">
            {s.last_error}
          </span>
        </small>
      )}
    </>
  );
}

/** The editor of one source: the add form and the edit form. */
function SourceEditor({
  source,
  configDir,
  push,
  onClose,
  onSaved,
  onDeleted,
}: {
  source: PasswordSource | null;
  configDir: string;
  push: Push;
  onClose: () => void;
  onSaved: () => void;
  onDeleted: () => void;
}) {
  const isNew = source === null;
  const [name, setName] = useState(source?.name ?? "");
  const [kind, setKind] = useState<PasswordSourceKind>(source?.kind ?? "url");
  const [url, setUrl] = useState(source?.url ?? "");
  const [path, setPath] = useState(source?.path ?? "");
  const [headerName, setHeaderName] = useState(source?.header_name ?? "");
  const [headerValue, setHeaderValue] = useState(source?.header_value ?? "");
  const [interval, setInterval] = useState<PasswordSourceInterval>(
    source?.interval ?? "daily",
  );
  const [enabled, setEnabled] = useState(source?.enabled ?? true);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [confirm, setConfirm] = useState(false);

  async function save() {
    setErrors({});
    setError("");
    setBusy(true);
    try {
      await api<PasswordSource>(
        isNew ? PASSWORD_SOURCES : `${PASSWORD_SOURCES}/${source.id}`,
        {
          method: isNew ? "POST" : "PUT",
          body: {
            name,
            kind,
            // The address as shown (with ?REDACTED) stands for the stored one.
            url: kind === "url" ? url.trim() : "",
            path: kind === "file" ? path.trim() : "",
            header_name: kind === "url" ? headerName.trim() : "",
            header_value: kind === "url" ? headerValue : "",
            interval,
            enabled,
          },
        },
      );
      push({
        tone: "good",
        title: isNew
          ? t("settings.passwordSources.added")
          : t("settings.passwordSources.saved"),
      });
      onSaved();
    } catch (e) {
      if (e instanceof ApiError && e.field)
        setErrors({ [e.field]: e.detail || e.message });
      else setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  async function remove() {
    if (!source) return;
    try {
      await api(`${PASSWORD_SOURCES}/${source.id}`, { method: "DELETE" });
      push({
        tone: "good",
        title: t("settings.passwordSources.deleted", { name: source.name }),
      });
      onDeleted();
    } catch (e) {
      setError(errorText(e));
    }
  }

  return (
    <SettingsSection
      title={
        isNew
          ? t("settings.passwordSources.addTitle")
          : t("settings.passwordSources.editTitle", { name: source.name })
      }
      form
      footer={
        <>
          {!isNew &&
            (confirm ? (
              <Button
                variant="danger"
                size="sm"
                icon="trash-2"
                onClick={() => void remove()}
              >
                {t("settings.passwordSources.deleteConfirm")}
              </Button>
            ) : (
              <Button
                variant="ghost"
                size="sm"
                icon="trash-2"
                onClick={() => setConfirm(true)}
              >
                {t("common.delete")}
              </Button>
            ))}
          <span className="gz-grow" />
          <Button variant="secondary" size="sm" onClick={onClose}>
            {t("common.cancel")}
          </Button>
          <Button
            size="sm"
            icon="check"
            disabled={busy}
            onClick={() => void save()}
          >
            {t("common.save")}
          </Button>
        </>
      }
    >
      {error && (
        <Alert tone="bad" title={t("settings.passwordSources.saveFailed")}>
          {error}
        </Alert>
      )}
      <div className="gz-hook-grid">
        <Input
          label={t("common.name")}
          value={name}
          error={errors.name}
          placeholder={t("settings.passwordSources.name.placeholder")}
          onChange={(e) => setName(e.target.value)}
        />
        <Select
          label={t("settings.passwordSources.interval")}
          options={intervalOptions()}
          value={interval}
          error={errors.interval}
          onChange={(e) =>
            setInterval(e.target.value as PasswordSourceInterval)
          }
        />
      </div>
      <SegmentedControl
        aria-label={t("settings.passwordSources.kind")}
        options={[
          { value: "url", label: t("settings.passwordSources.kind.url") },
          { value: "file", label: t("settings.passwordSources.kind.file") },
        ]}
        value={kind}
        onChange={(v) => setKind(v as PasswordSourceKind)}
      />
      {kind === "url" ? (
        <div className="gz-hook-grid">
          <Input
            label={t("settings.passwordSources.address")}
            mono
            autoComplete="off"
            spellCheck={false}
            placeholder="https://lists.example/passwords.txt"
            value={url}
            error={errors.url}
            hint={
              !isNew && url.includes("REDACTED")
                ? t("settings.passwordSources.address.hintStored")
                : t("settings.passwordSources.address.hint")
            }
            onChange={(e) => setUrl(e.target.value)}
          />
          <Input
            label={t("settings.passwordSources.headerName")}
            mono
            autoComplete="off"
            spellCheck={false}
            value={headerName}
            error={errors.header_name}
            hint={t("settings.passwordSources.headerName.hint")}
            onChange={(e) => setHeaderName(e.target.value)}
          />
          <Input
            label={t("settings.passwordSources.headerValue")}
            type="password"
            mono
            autoComplete="off"
            spellCheck={false}
            value={headerValue}
            error={errors.header_value}
            hint={
              headerValue === MASKED_HEADER
                ? t("settings.passwordSources.headerValue.hintStored")
                : t("settings.passwordSources.headerValue.hint")
            }
            onFocus={(e) => {
              if (headerValue === MASKED_HEADER) e.currentTarget.select();
            }}
            onChange={(e) => setHeaderValue(e.target.value)}
          />
        </div>
      ) : (
        <PathInput
          label={t("settings.passwordSources.file")}
          mono
          autoComplete="off"
          spellCheck={false}
          base={configDir}
          placeholder="passwords/my-list.txt"
          value={path}
          error={errors.path}
          hint={t("settings.passwordSources.file.hint", { dir: configDir })}
          onChange={(e) => setPath(e.target.value)}
        />
      )}
      <div className="gz-set-switches">
        <Switch
          label={t("common.enabled")}
          checked={enabled}
          onChange={(e) => setEnabled(e.target.checked)}
        />
      </div>
    </SettingsSection>
  );
}

/**
 * The sources of archive passwords (Settings, Post-processing): an https
 * address or a file in the config folder, each refreshed on an interval. No
 * password is ever shown here.
 */
export function PasswordSources({ push }: { push: Push }) {
  const list = useLoad<PasswordSourcesView>(PASSWORD_SOURCES);
  const viewer = useReadOnly();
  const [sel, setSel] = useState("");
  const [mode, setMode] = useState<"new" | "edit" | null>(null);
  const [busy, setBusy] = useState("");

  if (viewer)
    return (
      <Box title={t("settings.passwordSources.title")} pad>
        <p className="hint">{t("settings.passwordSources.viewer")}</p>
      </Box>
    );
  const view = list.data;
  if (!view)
    return (
      <LoadState
        loading={list.loading}
        error={list.error}
        onRetry={list.reload}
        what={t("settings.passwordSources.what")}
      />
    );
  const items = view.sources;
  const current = items.find((s) => s.id === sel);

  async function toggle(s: PasswordSource, on: boolean) {
    try {
      await api(`${PASSWORD_SOURCES}/${s.id}`, {
        method: "PUT",
        body: {
          name: s.name,
          kind: s.kind,
          url: s.url,
          path: s.path,
          header_name: s.header_name,
          header_value: s.header_value,
          interval: s.interval,
          enabled: on,
        },
      });
      list.reload();
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.passwordSources.changeFailed", { name: s.name }),
        body: errorText(e),
      });
    }
  }

  async function refresh(s: PasswordSource) {
    setBusy(s.id);
    try {
      const r = await api<PasswordSource>(
        `${PASSWORD_SOURCES}/${s.id}/refresh`,
        { method: "POST" },
      );
      if (r.last_error)
        push({
          tone: "bad",
          title: t("settings.passwordSources.refreshFailed", { name: s.name }),
          body: r.last_error,
        });
      else
        push({
          tone: "good",
          title: t("settings.passwordSources.refreshed", { name: s.name }),
          body: t("settings.passwordSources.entries", {
            count: r.count,
          }),
        });
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.passwordSources.refreshFailed", { name: s.name }),
        body: errorText(e),
      });
    } finally {
      setBusy("");
      list.reload();
    }
  }

  async function refreshAll() {
    setBusy("all");
    try {
      const r = await api<PasswordSourcesRefresh>(
        `${PASSWORD_SOURCES}/refresh`,
        { method: "POST" },
      );
      push({
        tone: r.failed > 0 ? "warn" : "good",
        title: t("settings.passwordSources.refreshedAll"),
        body: t("settings.passwordSources.refreshedAll.body", {
          refreshed: r.refreshed,
          failed: r.failed,
          added: r.added,
        }),
      });
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.passwordSources.refreshAllFailed"),
        body: errorText(e),
      });
    } finally {
      setBusy("");
      list.reload();
    }
  }

  async function setRetry(on: boolean) {
    try {
      const next = await api<PasswordSourcesView>(
        `${PASSWORD_SOURCES}/options`,
        { method: "PUT", body: { retry_encrypted: on } },
      );
      list.set(next);
    } catch (e) {
      push({
        tone: "bad",
        title: t("common.couldNotSave"),
        body: errorText(e),
      });
    }
  }

  return (
    <>
      <Box
        id="password-sources"
        title={t("settings.passwordSources.title")}
        sub={t("settings.passwordSources.sub", {
          entries: formatNumber(view.max_entries),
        })}
        actions={
          <>
            <Button
              variant="secondary"
              size="sm"
              icon="refresh-cw"
              disabled={busy !== "" || items.length === 0}
              onClick={() => void refreshAll()}
            >
              {t("settings.passwordSources.refreshAll")}
            </Button>
            <Button size="sm" icon="plus" onClick={() => setMode("new")}>
              {t("settings.passwordSources.add")}
            </Button>
          </>
        }
      >
        {items.length === 0 ? (
          <p className="hint gz-set-box__empty">
            {t("settings.passwordSources.empty")}
          </p>
        ) : (
          <div className="gz-set-box__scroll">
            <table
              className="az-table gz-t gz-set-table gz-set-fixed"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">
                {t("settings.passwordSources.title")}
              </caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: "30%" }}>
                    {t("settings.passwordSources.col.source")}
                  </th>
                  <th scope="col" style={{ width: "12%" }}>
                    {t("settings.passwordSources.col.interval")}
                  </th>
                  <th scope="col" style={{ width: "12%" }}>
                    {t("settings.passwordSources.col.passwords")}
                  </th>
                  <th scope="col" style={{ width: "26%" }}>
                    {t("settings.passwordSources.col.lastFetch")}
                  </th>
                  <th scope="col" style={{ width: "6%" }}>
                    {t("settings.passwordSources.col.on")}
                  </th>
                  <th scope="col" className="gz-right" style={{ width: "14%" }}>
                    <span className="sr-only">
                      {t("settings.passwordSources.col.actions")}
                    </span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {items.map((s) => (
                  <tr
                    key={s.id}
                    className="az-table__row--click"
                    data-selected={s.id === sel}
                    onClick={() => {
                      setSel(s.id);
                      setMode(null);
                    }}
                  >
                    <td>
                      <span className="az-table__primary">{s.name}</span>{" "}
                      <Badge tone="neutral">
                        {s.kind === "url"
                          ? t("settings.passwordSources.kind.urlShort")
                          : t("settings.passwordSources.kind.fileShort")}
                      </Badge>
                      <small>
                        <span
                          className="gz-mono gz-set-url"
                          title={s.kind === "url" ? s.url : s.path}
                        >
                          {s.kind === "url" ? s.url : s.path}
                        </span>
                      </small>
                    </td>
                    <td>{intervalLabel(s.interval)}</td>
                    <td>
                      {t("settings.passwordSources.entries", {
                        count: s.count,
                      })}
                    </td>
                    <td>
                      <Status s={s} />
                    </td>
                    <td onClick={(e) => e.stopPropagation()}>
                      <Switch
                        aria-label={t("settings.passwordSources.enable.aria", {
                          name: s.name,
                        })}
                        checked={s.enabled}
                        onChange={(e) => void toggle(s, e.target.checked)}
                      />
                    </td>
                    <td
                      className="gz-right"
                      onClick={(e) => e.stopPropagation()}
                    >
                      <span style={{ display: "inline-flex" }}>
                        <IconButton
                          icon="refresh-cw"
                          label={t("settings.passwordSources.refreshNow.aria", {
                            name: s.name,
                          })}
                          disabled={busy !== ""}
                          onClick={() => void refresh(s)}
                        />
                        <IconButton
                          icon="sliders-horizontal"
                          label={t("settings.passwordSources.edit.aria", {
                            name: s.name,
                          })}
                          onClick={() => {
                            setSel(s.id);
                            setMode("edit");
                          }}
                        />
                      </span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
        <div className="gz-set-block" style={{ padding: "14px 22px" }}>
          <Switch
            label={t("settings.passwordSources.retry")}
            checked={view.retry_encrypted}
            onChange={(e) => void setRetry(e.target.checked)}
          />
          <p className="gz-set-note">
            {t("settings.passwordSources.retry.hint")}
          </p>
        </div>
      </Box>
      {(mode === "new" || (mode === "edit" && current)) && (
        <SourceEditor
          key={mode === "new" ? "new" : current?.id}
          source={mode === "new" ? null : (current ?? null)}
          configDir={view.config_dir}
          push={push}
          onClose={() => setMode(null)}
          onSaved={() => {
            setMode(null);
            list.reload();
          }}
          onDeleted={() => {
            setMode(null);
            setSel("");
            list.reload();
          }}
        />
      )}
    </>
  );
}
