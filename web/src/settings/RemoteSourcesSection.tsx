import { useCallback, useEffect, useRef, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import {
  Alert,
  Badge,
  Button,
  Icon,
  IconButton,
  Input,
  Modal,
  SegmentedControl,
  Select,
  SettingsSection,
  Switch,
  Textarea,
} from "../ds/index.ts";
import { useSpeedMode } from "../format.ts";
import { t } from "../i18n/index.ts";
import { Box, LoadState, type Push } from "./common.tsx";
import { MASKED, type DestConfig } from "./destinations.ts";
import { errorText } from "./helpers.ts";
import {
  emptyRemoteForm,
  REMOTE_KINDS,
  remoteBodyOf,
  remoteFormOf,
  remoteKindLabel,
  validateRemote,
  type RemoteForm,
  type RemoteKind,
  type RemoteList,
  type RemoteSource,
  type RemoteTestResult,
} from "./remoteSources.ts";
import {
  DEFAULT_UNIT,
  joinSpeed,
  speedUnitLabels,
  splitSpeed,
  type SpeedUnit,
} from "./units.ts";

// i18n: settings.remoteSources.step.*
const stepLabel = (n: "connect" | "list" | "watch"): string =>
  n === "connect"
    ? t("settings.destinationEditor.step.connect")
    : n === "list"
      ? t("settings.remoteSources.step.list")
      : t("settings.remoteSources.step.watch");

/** The editor of one remote source: the add form and the edit form, with the connection test. */
function RemoteSourceEditor({
  source,
  push,
  onClose,
  onSaved,
}: {
  source: RemoteSource | null;
  push: Push;
  onClose: () => void;
  onSaved: () => void;
}) {
  const isNew = source === null;
  const [f, setF] = useState<RemoteForm>(() =>
    source ? remoteFormOf(source) : emptyRemoteForm("sftp"),
  );
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [testing, setTesting] = useState(false);
  const [result, setResult] = useState<RemoteTestResult | null>(null);

  const c = f.config;
  const setC = (patch: Partial<DestConfig>) =>
    setF((p) => ({ ...p, config: { ...p.config, ...patch } }));
  const setS = (patch: Partial<RemoteForm["secrets"]>) =>
    setF((p) => ({ ...p, secrets: { ...p.secrets, ...patch } }));
  const setW = (patch: Partial<RemoteForm["watch"]>) =>
    setF((p) => ({ ...p, watch: { ...p.watch, ...patch } }));
  const err = (k: string) => errors[k];

  function changeKind(kind: RemoteKind) {
    setF((p) => ({ ...emptyRemoteForm(kind), name: p.name, watch: p.watch }));
    setResult(null);
    setErrors({});
  }

  function fieldError(e: unknown): boolean {
    if (e instanceof ApiError && e.field) {
      const key = e.field.startsWith("watch.")
        ? e.field.slice(6).replace("interval_seconds", "interval")
        : e.field;
      setErrors({ [key]: e.detail || e.message });
      return true;
    }
    return false;
  }

  async function test() {
    const local = validateRemote(f);
    setErrors(local);
    setError("");
    if (Object.keys(local).length > 0) return;
    setTesting(true);
    setResult(null);
    try {
      const r = await api<RemoteTestResult>("/api/v1/remote-sources/test", {
        method: "POST",
        body: remoteBodyOf(f),
      });
      setResult(r);
      // The first test pins the SSH host key the server presented.
      if (f.kind === "sftp" && r.host_key && !c.host_key)
        setC({ host_key: r.host_key });
    } catch (e) {
      if (!fieldError(e)) setError(errorText(e));
    } finally {
      setTesting(false);
    }
  }

  async function save() {
    const local = validateRemote(f);
    if (f.kind === "sftp" && !c.host_key)
      local.host_key = t("settings.destinationEditor.hostKeyFirst");
    setErrors(local);
    setError("");
    if (Object.keys(local).length > 0) return;
    setBusy(true);
    try {
      await api(
        isNew ? "/api/v1/remote-sources" : `/api/v1/remote-sources/${f.id}`,
        { method: isNew ? "POST" : "PUT", body: remoteBodyOf(f) },
      );
      push({
        tone: "good",
        title: isNew
          ? t("settings.remoteSources.added")
          : t("settings.remoteSources.saved"),
        body: f.name.trim(),
      });
      onSaved();
    } catch (e) {
      if (!fieldError(e)) setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }

  const connectFailed = result && result.steps.some((s) => !s.ok);
  const hostKeyDiffers =
    !!result?.host_key && !!c.host_key && result.host_key_matches_pin === false;
  const certOffer =
    !!result?.certificate &&
    !!connectFailed &&
    result.certificate !== (c.cert_pin ?? "").toLowerCase();
  const passwordInput = (
    <Input
      label={t("settings.destinationEditor.password")}
      type="password"
      autoComplete="off"
      value={f.secrets.password}
      error={err("password")}
      hint={
        f.secrets.password === MASKED
          ? t("settings.destinationEditor.password.stored")
          : undefined
      }
      onChange={(e) => setS({ password: e.target.value })}
    />
  );

  return (
    <SettingsSection
      title={
        isNew
          ? t("settings.remoteSources.addTitle")
          : t("settings.remoteSources.editTitle", { name: source.name })
      }
      form
      footer={
        <>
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
        <Alert tone="bad" title={t("settings.remoteSources.couldNotSave")}>
          {error}
        </Alert>
      )}
      <div className="gz-hook-grid">
        <Input
          label={t("settings.destinationEditor.name")}
          value={f.name}
          error={err("name")}
          onChange={(e) => setF({ ...f, name: e.target.value })}
        />
        <Select
          label={t("settings.destinationEditor.type")}
          value={f.kind}
          disabled={!isNew}
          options={REMOTE_KINDS.map((k) => ({
            value: k,
            label: remoteKindLabel(k),
          }))}
          onChange={(e) => changeKind(e.target.value as RemoteKind)}
        />
        <Input
          label={t("settings.remoteSources.parallel")}
          mono
          inputMode="numeric"
          value={f.max_parallel}
          error={err("max_parallel")}
          hint={
            err("max_parallel")
              ? undefined
              : t("settings.remoteSources.parallel.hint")
          }
          onChange={(e) => setF({ ...f, max_parallel: e.target.value })}
        />
      </div>

      {(f.kind === "sftp" || f.kind === "ftp") && (
        <div className="gz-hook-grid">
          <Input
            label={t("settings.destinationEditor.host")}
            value={c.host ?? ""}
            error={err("host")}
            placeholder="seedbox.example.net"
            autoComplete="off"
            onChange={(e) => setC({ host: e.target.value.trim() })}
          />
          <Input
            label={t("settings.destinationEditor.port")}
            mono
            inputMode="numeric"
            value={c.port ? String(c.port) : ""}
            error={err("port")}
            placeholder={
              f.kind === "sftp" ? "22" : c.tls === "implicit" ? "990" : "21"
            }
            onChange={(e) =>
              setC({ port: Number(e.target.value.replace(/\D/g, "")) || 0 })
            }
          />
          <Input
            label={t("settings.destinationEditor.userName")}
            value={c.username ?? ""}
            error={err("username")}
            autoComplete="off"
            hint={
              f.kind === "ftp"
                ? t("settings.destinationEditor.userName.ftpHint")
                : undefined
            }
            onChange={(e) => setC({ username: e.target.value })}
          />
          <Input
            label={t("settings.remoteSources.root")}
            mono
            value={c.path ?? ""}
            placeholder="/downloads"
            hint={t("settings.remoteSources.root.hint")}
            onChange={(e) => setC({ path: e.target.value })}
          />
        </div>
      )}

      {f.kind === "sftp" && (
        <>
          <div className="gz-hook-grid">
            <div className="az-field">
              <span className="az-field__label">
                {t("settings.destinationEditor.signInWith")}
              </span>
              <SegmentedControl
                aria-label={t("settings.destinationEditor.signInWith")}
                value={f.auth}
                options={[
                  {
                    value: "password",
                    label: t("settings.destinationEditor.auth.password"),
                  },
                  {
                    value: "key",
                    label: t("settings.destinationEditor.auth.key"),
                  },
                ]}
                onChange={(v) => setF({ ...f, auth: v as RemoteForm["auth"] })}
              />
            </div>
            {f.auth === "password" ? (
              passwordInput
            ) : (
              <Input
                label={t("settings.destinationEditor.keyPassphrase")}
                type="password"
                autoComplete="off"
                value={f.secrets.key_passphrase}
                error={err("key_passphrase")}
                hint={t("settings.destinationEditor.keyPassphrase.hint")}
                onChange={(e) => setS({ key_passphrase: e.target.value })}
              />
            )}
          </div>
          {f.auth === "key" && (
            <Textarea
              label={t("settings.destinationEditor.privateKey")}
              mono
              rows={5}
              spellCheck={false}
              autoComplete="off"
              value={f.secrets.private_key}
              error={err("private_key")}
              placeholder="-----BEGIN OPENSSH PRIVATE KEY-----"
              hint={
                f.secrets.private_key === MASKED
                  ? t("settings.destinationEditor.privateKey.stored")
                  : t("settings.destinationEditor.privateKey.hint")
              }
              onChange={(e) => setS({ private_key: e.target.value })}
            />
          )}
          <div className="gz-dest-pin">
            <span className="az-field__label">
              {t("settings.destinationEditor.pinned")}
            </span>
            {c.host_key ? (
              <>
                <code
                  className="gz-mono"
                  aria-label={t("settings.destinationEditor.pinned")}
                >
                  {c.host_key}
                </code>
                <Button
                  size="sm"
                  variant="ghost"
                  onClick={() => {
                    setC({ host_key: "" });
                    setResult(null);
                  }}
                >
                  {t("settings.destinationEditor.forget")}
                </Button>
              </>
            ) : (
              <span className="gz-set-note">
                {t("settings.destinationEditor.notPinned")}
              </span>
            )}
            {err("host_key") && (
              <span className="gz-set-err">{err("host_key")}</span>
            )}
          </div>
        </>
      )}

      {f.kind === "ftp" && (
        <div className="gz-hook-grid">
          <Select
            label={t("settings.destinationEditor.security")}
            value={c.tls ?? "none"}
            options={[
              {
                value: "none",
                label: t("settings.destinationEditor.tls.none"),
              },
              {
                value: "explicit",
                label: t("settings.destinationEditor.tls.explicit"),
              },
              {
                value: "implicit",
                label: t("settings.destinationEditor.tls.implicit"),
              },
            ]}
            hint={
              c.tls === "none" || !c.tls
                ? t("settings.destinationEditor.tls.plainHint")
                : t("settings.destinationEditor.tls.checkedHint")
            }
            onChange={(e) => setC({ tls: e.target.value as DestConfig["tls"] })}
          />
          {passwordInput}
        </div>
      )}

      {f.kind === "s3" && (
        <div className="gz-hook-grid">
          <Input
            label={t("settings.destinationEditor.endpoint")}
            mono
            value={c.endpoint ?? ""}
            error={err("endpoint")}
            placeholder="s3.us-west-004.backblazeb2.com"
            hint={t("settings.destinationEditor.endpoint.hint")}
            onChange={(e) => setC({ endpoint: e.target.value.trim() })}
          />
          <Input
            label={t("settings.destinationEditor.region")}
            mono
            value={c.region ?? ""}
            placeholder="us-east-1"
            onChange={(e) => setC({ region: e.target.value.trim() })}
          />
          <Input
            label={t("settings.destinationEditor.bucket")}
            mono
            value={c.bucket ?? ""}
            error={err("bucket")}
            onChange={(e) => setC({ bucket: e.target.value.trim() })}
          />
          <Input
            label={t("settings.destinationEditor.prefix")}
            mono
            value={c.path ?? ""}
            placeholder="incoming/"
            hint={t("settings.remoteSources.prefix.hint")}
            onChange={(e) => setC({ path: e.target.value })}
          />
          <Input
            label={t("settings.destinationEditor.accessKey")}
            mono
            autoComplete="off"
            value={c.access_key ?? ""}
            error={err("access_key")}
            onChange={(e) => setC({ access_key: e.target.value.trim() })}
          />
          <Input
            label={t("settings.destinationEditor.secretKey")}
            type="password"
            autoComplete="off"
            value={f.secrets.secret_key}
            error={err("secret_key")}
            hint={
              f.secrets.secret_key === MASKED
                ? t("settings.destinationEditor.password.stored")
                : undefined
            }
            onChange={(e) => setS({ secret_key: e.target.value })}
          />
          <Switch
            label={t("settings.destinationEditor.pathStyle")}
            checked={!!c.path_style}
            onChange={(e) => setC({ path_style: e.target.checked })}
          />
        </div>
      )}

      {f.kind === "webdav" && (
        <div className="gz-hook-grid">
          <Input
            label={t("settings.destinationEditor.address")}
            mono
            value={c.url ?? ""}
            error={err("url")}
            placeholder="https://dav.example.com/files"
            autoComplete="off"
            onChange={(e) => setC({ url: e.target.value.trim() })}
          />
          <Input
            label={t("settings.destinationEditor.userName")}
            value={c.username ?? ""}
            autoComplete="off"
            onChange={(e) => setC({ username: e.target.value })}
          />
          {passwordInput}
        </div>
      )}

      {(f.kind === "ftp" && (c.tls === "explicit" || c.tls === "implicit")) ||
      f.kind === "s3" ||
      f.kind === "webdav" ? (
        <div className="gz-hook-grid">
          <Input
            label={t("settings.destinationEditor.certPin")}
            mono
            value={c.cert_pin ?? ""}
            error={err("cert_pin")}
            placeholder={t("settings.destinationEditor.certPin.placeholder")}
            hint={t("settings.destinationEditor.certPin.hint")}
            onChange={(e) => setC({ cert_pin: e.target.value.trim() })}
          />
          <Switch
            label={t("settings.destinationEditor.skipVerify")}
            hint={t("settings.destinationEditor.skipVerify.hint")}
            checked={!!c.skip_verify}
            onChange={(e) => setC({ skip_verify: e.target.checked })}
          />
        </div>
      ) : null}

      <div className="gz-set-switches">
        <Switch
          label={t("settings.remoteSources.watch.enable")}
          hint={t("settings.remoteSources.watch.enable.hint")}
          checked={f.watch.enabled}
          onChange={(e) => setW({ enabled: e.target.checked })}
        />
      </div>
      {f.watch.enabled && (
        <>
          <div className="gz-hook-grid">
            <Input
              label={t("settings.remoteSources.watch.path")}
              mono
              value={f.watch.path}
              error={err("path")}
              placeholder="incoming"
              hint={t("settings.remoteSources.watch.path.hint")}
              onChange={(e) => setW({ path: e.target.value })}
            />
            <Input
              label={t("settings.remoteSources.watch.category")}
              value={f.watch.category}
              error={err("category")}
              onChange={(e) => setW({ category: e.target.value })}
            />
            <Input
              label={t("settings.remoteSources.watch.interval")}
              mono
              inputMode="numeric"
              value={f.watch.interval}
              error={err("interval")}
              onChange={(e) => setW({ interval: e.target.value })}
            />
          </div>
          <div className="gz-set-switches">
            <Switch
              label={t("settings.remoteSources.watch.delete")}
              hint={t("settings.remoteSources.watch.delete.hint")}
              checked={f.watch.delete_remote}
              onChange={(e) => setW({ delete_remote: e.target.checked })}
            />
          </div>
          {source?.watch.error && (
            <p className="gz-set-err">
              {t("settings.remoteSources.watch.error", {
                error: source.watch.error,
              })}
            </p>
          )}
        </>
      )}

      <div className="gz-hook-actions">
        <Button
          variant="secondary"
          size="sm"
          icon="plug-zap"
          disabled={testing}
          onClick={() => void test()}
        >
          {testing
            ? t("settings.destinationEditor.testing")
            : t("settings.destinationEditor.testConnection")}
        </Button>
      </div>
      {result && (
        <div
          className="gz-dest-test"
          role="status"
          aria-label={t("settings.destinationEditor.testResult")}
        >
          <ul>
            {(["connect", "list", "watch"] as const)
              .filter((n) => n !== "watch" || f.watch.enabled)
              .map((n) => {
                const s = result.steps.find((x) => x.name === n);
                return (
                  <li key={n} className={s ? (s.ok ? "ok" : "bad") : "skipped"}>
                    <Icon
                      name={s ? (s.ok ? "circle-check" : "circle-x") : "minus"}
                    />
                    <span>{stepLabel(n)}</span>
                    {s?.error && <small>{s.error}</small>}
                  </li>
                );
              })}
          </ul>
          {result.ok && (
            <p className="gz-set-note">{t("settings.remoteSources.works")}</p>
          )}
          {f.kind === "sftp" && result.host_key && (
            <p className="gz-set-note">
              {c.host_key === result.host_key
                ? t("settings.destinationEditor.hostKeyPinned", {
                    key: result.host_key,
                  })
                : t("settings.destinationEditor.hostKeyShown", {
                    key: result.host_key,
                  })}
            </p>
          )}
          {hostKeyDiffers && (
            <Alert
              tone="bad"
              title={t("settings.destinationEditor.hostKeyChanged")}
            >
              <p>{t("settings.destinationEditor.hostKeyChanged.body")}</p>
              <Button
                size="sm"
                variant="secondary"
                onClick={() => setC({ host_key: result.host_key })}
              >
                {t("settings.destinationEditor.pinNewKey")}
              </Button>
            </Alert>
          )}
          {certOffer && (
            <Alert
              tone="warn"
              title={t("settings.destinationEditor.certNotTrusted")}
            >
              <p>
                {t("settings.destinationEditor.certNotTrusted.body", {
                  fingerprint: result.certificate ?? "",
                })}
              </p>
              <Button
                size="sm"
                variant="secondary"
                onClick={() => setC({ cert_pin: result.certificate })}
              >
                {t("settings.destinationEditor.pinCert")}
              </Button>
            </Alert>
          )}
        </div>
      )}
    </SettingsSection>
  );
}

/** The saved remote sources: the servers remote file downloads pull from. */
function RemoteSourcesList({ push }: { push: Push }) {
  const [data, setData] = useState<RemoteList | null>(null);
  const [error, setError] = useState("");
  const [unavailable, setUnavailable] = useState(false);
  const [tick, setTick] = useState(0);
  const reload = useCallback(() => setTick((n) => n + 1), []);
  const [editing, setEditing] = useState<RemoteSource | "new" | null>(null);
  const [deleting, setDeleting] = useState<RemoteSource | null>(null);
  useEffect(() => {
    let off = false;
    api<RemoteList>("/api/v1/remote-sources").then(
      (d) => {
        if (off) return;
        setData(d);
        setError("");
      },
      (e: unknown) => {
        if (off) return;
        if (e instanceof ApiError && (e.status === 404 || e.status === 501))
          setUnavailable(true);
        else setError(errorText(e));
      },
    );
    return () => {
      off = true;
    };
  }, [tick]);

  async function remove() {
    const s = deleting;
    if (!s) return;
    try {
      await api(`/api/v1/remote-sources/${s.id}`, { method: "DELETE" });
      push({
        tone: "good",
        title: t("settings.remoteSources.removed"),
        body: s.name,
      });
      reload();
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.remoteSources.couldNotRemove"),
        body: errorText(e),
      });
    } finally {
      setDeleting(null);
    }
  }

  if (unavailable) return null;
  if (editing)
    return (
      <RemoteSourceEditor
        source={editing === "new" ? null : editing}
        push={push}
        onClose={() => setEditing(null)}
        onSaved={() => {
          setEditing(null);
          reload();
        }}
      />
    );

  return (
    <>
      <Box
        title={t("settings.remoteSources.title")}
        sub={t("settings.remoteSources.description")}
        actions={
          <Button size="sm" icon="plus" onClick={() => setEditing("new")}>
            {t("settings.remoteSources.add")}
          </Button>
        }
      >
        {!data ? (
          <div style={{ padding: 18 }}>
            <LoadState
              loading={!error}
              error={error}
              onRetry={reload}
              what={t("settings.remoteSources.what")}
            />
          </div>
        ) : data.sources.length === 0 ? (
          <p className="gz-set-note" style={{ padding: "18px 22px" }}>
            {t("settings.remoteSources.empty")}
          </p>
        ) : (
          <div
            className="gz-set-box__scroll"
            tabIndex={0}
            role="region"
            aria-label={t("settings.remoteSources.title")}
          >
            <table
              className="az-table gz-t gz-set-table gz-set-fixed"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">
                {t("settings.remoteSources.title")}
              </caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: "62%" }}>
                    {t("settings.remoteSources.col.source")}
                  </th>
                  <th scope="col" style={{ width: "20%" }}>
                    {t("settings.remoteSources.col.type")}
                  </th>
                  <th scope="col" className="gz-right" style={{ width: "18%" }}>
                    <span className="sr-only">
                      {t("settings.remoteSources.col.actions")}
                    </span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {data.sources.map((s) => (
                  <tr key={s.id}>
                    <td>
                      <div style={{ color: "var(--az-text)" }}>{s.name}</div>
                      <span className="gz-mono gz-dest-loc">{s.location}</span>
                      {s.watch.enabled && (
                        <span className="gz-dest-loc">
                          <Badge tone="info">
                            {t("settings.remoteSources.watch.enable")}
                          </Badge>{" "}
                          {s.watch.path || "/"}
                        </span>
                      )}
                      {s.watch.enabled && s.watch.error && (
                        <div className="gz-set-err">{s.watch.error}</div>
                      )}
                    </td>
                    <td>
                      <Badge tone="info">{remoteKindLabel(s.kind)}</Badge>
                    </td>
                    <td className="gz-right">
                      <span className="gz-set-btnrow">
                        <IconButton
                          icon="pencil"
                          label={t("settings.remoteSources.edit", {
                            name: s.name,
                          })}
                          onClick={() => setEditing(s)}
                        />
                        <IconButton
                          icon="trash-2"
                          label={t("settings.remoteSources.remove", {
                            name: s.name,
                          })}
                          onClick={() => setDeleting(s)}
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
      {deleting && (
        <Modal
          title={t("settings.remoteSources.removeTitle", {
            name: deleting.name,
          })}
          onClose={() => setDeleting(null)}
          actions={
            <>
              <Button variant="ghost" onClick={() => setDeleting(null)}>
                {t("common.cancel")}
              </Button>
              <Button
                variant="danger"
                icon="trash-2"
                onClick={() => void remove()}
              >
                {t("settings.remoteSources.removeButton")}
              </Button>
            </>
          }
        >
          {t("settings.remoteSources.removeBody")}
        </Modal>
      )}
    </>
  );
}

/** The speed limit of the remote file downloads (bandwidth_limit.remote). */
function RemoteLimit({ push }: { push: Push }) {
  const mode = useSpeedMode();
  const modeRef = useRef(mode);
  useEffect(() => {
    modeRef.current = mode;
  }, [mode]);
  const [amount, setAmount] = useState<string | null>(null);
  const [unit, setUnit] = useState<SpeedUnit>(DEFAULT_UNIT[mode]);
  const [error, setError] = useState("");

  const load = useCallback(
    () =>
      api<{ remote_bandwidth_limit?: number }>(
        "/api/v1/settings/downloads",
      ).then(
        (s) => {
          const p = splitSpeed(s.remote_bandwidth_limit ?? 0, modeRef.current);
          setAmount(p.amount);
          setUnit(p.unit);
        },
        () => undefined,
      ),
    [],
  );
  useEffect(() => {
    void load();
  }, [load]);

  async function save() {
    const bytes = joinSpeed(amount ?? "0", unit);
    if (bytes === null) {
      setError(t("settings.downloadsPane.limitError"));
      return;
    }
    setError("");
    try {
      await api("/api/v1/settings/downloads", {
        method: "PUT",
        body: { remote_bandwidth_limit: bytes },
      });
      push({ tone: "good", title: t("settings.remoteSources.limit.saved") });
    } catch (e) {
      push({
        tone: "bad",
        title: t("common.couldNotSave"),
        body: errorText(e),
      });
    }
  }

  if (amount === null) return null;
  return (
    <SettingsSection
      title={t("settings.remoteSources.limit.title")}
      description={t("settings.remoteSources.limit.description")}
      form
      footer={
        <Button size="sm" icon="check" onClick={() => void save()}>
          {t("settings.remoteSources.limit.save")}
        </Button>
      }
    >
      <div
        className="gz-set-grid"
        role="form"
        aria-label={t("settings.remoteSources.limit.title")}
      >
        <Input
          id="remote-limit"
          label={t("settings.downloadsPane.web.limit")}
          mono
          inputMode="decimal"
          value={amount}
          error={error || undefined}
          hint={error ? undefined : t("settings.downloadsPane.limit.hint")}
          onChange={(e) => setAmount(e.target.value)}
        />
        <Select
          id="remote-unit"
          label={t("settings.downloadsPane.unit")}
          options={speedUnitLabels(mode)}
          value={unit}
          onChange={(e) => setUnit(e.target.value as SpeedUnit)}
        />
      </div>
    </SettingsSection>
  );
}

/** Settings of the remote file downloads: the saved sources, and the speed limit. */
export function RemoteSourcesSection({ push }: { push: Push }) {
  return (
    <>
      <RemoteSourcesList push={push} />
      <RemoteLimit push={push} />
    </>
  );
}
