import { t } from "../i18n/index.ts";
import { useState } from "react";
import { api, ApiError } from "../api/client.ts";
import {
  Alert,
  Button,
  Icon,
  Input,
  SegmentedControl,
  Select,
  SettingsSection,
  Switch,
  Textarea,
} from "../ds/index.ts";
import { PathInput } from "../ui/PathInput.tsx";
import type { Push } from "./common.tsx";
import {
  bodyOf,
  DEST_KINDS,
  emptyForm,
  formOf,
  MASKED,
  validate,
  type DestConfig,
  type DestForm,
  type DestKind,
  type Destination,
  type TestResult,
} from "./destinations.ts";
import { errorText } from "./helpers.ts";

// i18n: settings.destinationEditor.step.*
const stepLabel = (n: "connect" | "write" | "read" | "delete"): string =>
  t(`settings.destinationEditor.step.${n}`);

/** The editor of one destination: the add form and the edit form. */
export function DestinationEditor({
  dest,
  push,
  onClose,
  onSaved,
}: {
  dest: Destination | null;
  push: Push;
  onClose: () => void;
  onSaved: () => void;
}) {
  const isNew = dest === null;
  const [f, setF] = useState<DestForm>(() =>
    dest ? formOf(dest) : emptyForm("sftp"),
  );
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [testing, setTesting] = useState(false);
  const [result, setResult] = useState<TestResult | null>(null);

  const c = f.config;
  const setC = (patch: Partial<DestConfig>) =>
    setF((p) => ({ ...p, config: { ...p.config, ...patch } }));
  const setS = (patch: Partial<DestForm["secrets"]>) =>
    setF((p) => ({ ...p, secrets: { ...p.secrets, ...patch } }));
  const err = (k: string) => errors[k];

  function changeKind(kind: DestKind) {
    setF((p) => ({ ...emptyForm(kind), name: p.name, enabled: p.enabled }));
    setResult(null);
    setErrors({});
  }

  function fieldError(e: unknown): boolean {
    if (e instanceof ApiError && e.field) {
      setErrors({ [e.field]: e.detail || e.message });
      return true;
    }
    return false;
  }

  async function test() {
    const local = validate(f);
    delete local.host_key;
    setErrors(local);
    setError("");
    if (Object.keys(local).length > 0) return;
    setTesting(true);
    setResult(null);
    try {
      const r = await api<TestResult>("/api/v1/backup-destinations/test", {
        method: "POST",
        body: bodyOf(f),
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
    const local = validate(f);
    if (f.kind === "sftp" && !c.host_key)
      local.host_key = t("settings.destinationEditor.hostKeyFirst");
    setErrors(local);
    setError("");
    if (Object.keys(local).length > 0) return;
    setBusy(true);
    try {
      await api(
        isNew
          ? "/api/v1/backup-destinations"
          : `/api/v1/backup-destinations/${f.id}`,
        { method: isNew ? "POST" : "PUT", body: bodyOf(f) },
      );
      push({
        tone: "good",
        title: isNew
          ? t("settings.destinationEditor.added")
          : t("settings.destinationEditor.savedToast"),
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

  return (
    <SettingsSection
      title={
        isNew
          ? t("settings.destinationEditor.addTitle")
          : t("settings.destinationEditor.editTitle", { name: dest.name })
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
        <Alert tone="bad" title={t("settings.destinationEditor.couldNotSave")}>
          {error}
        </Alert>
      )}
      <div className="gz-hook-grid">
        <Input
          label={t("settings.destinationEditor.name")}
          value={f.name}
          error={err("name")}
          placeholder={t("settings.destinationEditor.name.placeholder")}
          onChange={(e) => setF({ ...f, name: e.target.value })}
        />
        <Select
          label={t("settings.destinationEditor.type")}
          value={f.kind}
          disabled={!isNew}
          options={DEST_KINDS.map((d) => ({ value: d.kind, label: d.label }))}
          hint={DEST_KINDS.find((d) => d.kind === f.kind)?.hint}
          onChange={(e) => changeKind(e.target.value as DestKind)}
        />
      </div>

      {f.kind === "folder" && (
        <div className="gz-hook-grid">
          <PathInput
            label={t("settings.destinationEditor.folder")}
            mono
            value={c.path ?? ""}
            error={err("path")}
            placeholder="/mnt/nas/gonzbd-backups"
            hint={t("settings.destinationEditor.folder.hint")}
            onChange={(e) => setC({ path: e.target.value })}
          />
        </div>
      )}

      {(f.kind === "sftp" || f.kind === "ftp" || f.kind === "smb") && (
        <div className="gz-hook-grid">
          <Input
            label={t("settings.destinationEditor.host")}
            value={c.host ?? ""}
            error={err("host")}
            placeholder="nas.lan"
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
              f.kind === "sftp"
                ? "22"
                : f.kind === "smb"
                  ? "445"
                  : c.tls === "implicit"
                    ? "990"
                    : "21"
            }
            onChange={(e) =>
              setC({ port: Number(e.target.value.replace(/\D/g, "")) || 0 })
            }
          />
          {f.kind === "smb" && (
            <>
              <Input
                label={t("settings.destinationEditor.share")}
                value={c.share ?? ""}
                error={err("share")}
                placeholder="backups"
                onChange={(e) => setC({ share: e.target.value })}
              />
              <Input
                label={t("settings.destinationEditor.domain")}
                value={c.domain ?? ""}
                hint={t("settings.destinationEditor.optional")}
                onChange={(e) => setC({ domain: e.target.value })}
              />
            </>
          )}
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
            label={
              f.kind === "smb" || f.kind === "ftp"
                ? t("settings.destinationEditor.dirInShare")
                : t("settings.destinationEditor.dir")
            }
            mono
            value={c.path ?? ""}
            placeholder="/gonzbd/backups"
            hint={t("settings.destinationEditor.dir.hint")}
            onChange={(e) => setC({ path: e.target.value })}
          />
        </div>
      )}

      {f.kind === "sftp" && (
        <>
          <div className="gz-hook-grid">
            <div className="az-field">
              <span className="az-field__label" id="dest-auth">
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
                onChange={(v) => setF({ ...f, auth: v as DestForm["auth"] })}
              />
            </div>
            {f.auth === "password" ? (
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
        </div>
      )}

      {f.kind === "smb" && (
        <div className="gz-hook-grid">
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
            hint={t("settings.destinationEditor.region.hint")}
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
            placeholder="gonzbd/"
            hint={t("settings.destinationEditor.prefix.hint")}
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
            placeholder="https://dav.example.com/backups"
            autoComplete="off"
            hint={t("settings.destinationEditor.address.hint")}
            onChange={(e) => setC({ url: e.target.value.trim() })}
          />
          <Input
            label={t("settings.destinationEditor.userName")}
            value={c.username ?? ""}
            autoComplete="off"
            onChange={(e) => setC({ username: e.target.value })}
          />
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

      <div className="gz-hook-grid">
        <Input
          label={t("settings.destinationEditor.keepNewest")}
          mono
          inputMode="numeric"
          value={f.keep_count}
          error={err("keep_count")}
          placeholder={t("settings.destinationEditor.noLimit")}
          hint={t("settings.destinationEditor.keepNewest.hint")}
          onChange={(e) => setF({ ...f, keep_count: e.target.value })}
        />
        <Input
          label={t("settings.destinationEditor.keepFor")}
          mono
          inputMode="numeric"
          value={f.keep_days}
          error={err("keep_days")}
          placeholder={t("settings.destinationEditor.noLimit")}
          hint={t("settings.destinationEditor.keepFor.hint")}
          onChange={(e) => setF({ ...f, keep_days: e.target.value })}
        />
      </div>
      <p className="gz-set-note">
        {f.kind === "s3" || f.kind === "webdav"
          ? t("settings.destinationEditor.retention.proxy")
          : f.kind === "folder"
            ? t("settings.destinationEditor.retention.folder")
            : t("settings.destinationEditor.retention.direct")}
      </p>
      <div className="gz-set-switches">
        <Switch
          label={t("settings.destinationEditor.enabled")}
          checked={f.enabled}
          onChange={(e) => setF({ ...f, enabled: e.target.checked })}
        />
        <Switch
          label={t("settings.destinationEditor.beforeUpgrade")}
          checked={f.before_upgrade}
          onChange={(e) => setF({ ...f, before_upgrade: e.target.checked })}
        />
      </div>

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
            {(["connect", "write", "read", "delete"] as const).map((n) => {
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
            <p className="gz-set-note">
              {t("settings.destinationEditor.works")}
            </p>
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
