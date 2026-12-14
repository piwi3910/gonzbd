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

const STEP_LABEL: Record<string, string> = {
  connect: "Connect and sign in",
  write: "Write a test file",
  read: "Read it back",
  delete: "Delete it",
};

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
      local.host_key =
        "Test the connection first: the host key it shows is pinned.";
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
        title: isNew ? "Destination added" : "Destination saved",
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
      title={isNew ? "Add destination" : `Edit destination · ${dest.name}`}
      form
      footer={
        <>
          <span className="gz-grow" />
          <Button variant="secondary" size="sm" onClick={onClose}>
            Cancel
          </Button>
          <Button
            size="sm"
            icon="check"
            disabled={busy}
            onClick={() => void save()}
          >
            Save
          </Button>
        </>
      }
    >
      {error && (
        <Alert tone="bad" title="Could not save the destination">
          {error}
        </Alert>
      )}
      <div className="gz-hook-grid">
        <Input
          label="Name"
          value={f.name}
          error={err("name")}
          placeholder="NAS, offsite bucket"
          onChange={(e) => setF({ ...f, name: e.target.value })}
        />
        <Select
          label="Type"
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
            label="Folder"
            mono
            value={c.path ?? ""}
            error={err("path")}
            placeholder="/mnt/nas/gonzbd-backups"
            hint="For NFS, mount the export into the container (a Docker volume or a Kubernetes volume) and choose the mount here"
            onChange={(e) => setC({ path: e.target.value })}
          />
        </div>
      )}

      {(f.kind === "sftp" || f.kind === "ftp" || f.kind === "smb") && (
        <div className="gz-hook-grid">
          <Input
            label="Host"
            value={c.host ?? ""}
            error={err("host")}
            placeholder="nas.lan"
            autoComplete="off"
            onChange={(e) => setC({ host: e.target.value.trim() })}
          />
          <Input
            label="Port"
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
                label="Share"
                value={c.share ?? ""}
                error={err("share")}
                placeholder="backups"
                onChange={(e) => setC({ share: e.target.value })}
              />
              <Input
                label="Domain"
                value={c.domain ?? ""}
                hint="Optional"
                onChange={(e) => setC({ domain: e.target.value })}
              />
            </>
          )}
          <Input
            label="User name"
            value={c.username ?? ""}
            error={err("username")}
            autoComplete="off"
            hint={f.kind === "ftp" ? "Empty for an anonymous login" : undefined}
            onChange={(e) => setC({ username: e.target.value })}
          />
          <Input
            label={
              f.kind === "smb" || f.kind === "ftp"
                ? "Directory in the share"
                : "Directory"
            }
            mono
            value={c.path ?? ""}
            placeholder="/gonzbd/backups"
            hint="Created when it does not exist"
            onChange={(e) => setC({ path: e.target.value })}
          />
        </div>
      )}

      {f.kind === "sftp" && (
        <>
          <div className="gz-hook-grid">
            <div className="az-field">
              <span className="az-field__label" id="dest-auth">
                Sign in with
              </span>
              <SegmentedControl
                aria-label="Sign in with"
                value={f.auth}
                options={[
                  { value: "password", label: "Password" },
                  { value: "key", label: "Private key" },
                ]}
                onChange={(v) => setF({ ...f, auth: v as DestForm["auth"] })}
              />
            </div>
            {f.auth === "password" ? (
              <Input
                label="Password"
                type="password"
                autoComplete="off"
                value={f.secrets.password}
                error={err("password")}
                hint={
                  f.secrets.password === MASKED
                    ? "Stored; type a new one to replace it"
                    : undefined
                }
                onChange={(e) => setS({ password: e.target.value })}
              />
            ) : (
              <Input
                label="Key passphrase"
                type="password"
                autoComplete="off"
                value={f.secrets.key_passphrase}
                error={err("key_passphrase")}
                hint="Only when the key is encrypted"
                onChange={(e) => setS({ key_passphrase: e.target.value })}
              />
            )}
          </div>
          {f.auth === "key" && (
            <Textarea
              label="Private key"
              mono
              rows={5}
              spellCheck={false}
              autoComplete="off"
              value={f.secrets.private_key}
              error={err("private_key")}
              placeholder="-----BEGIN OPENSSH PRIVATE KEY-----"
              hint={
                f.secrets.private_key === MASKED
                  ? "Stored; paste a new key to replace it"
                  : "Stored as a secret and never shown again"
              }
              onChange={(e) => setS({ private_key: e.target.value })}
            />
          )}
          <div className="gz-dest-pin">
            <span className="az-field__label">Pinned host key</span>
            {c.host_key ? (
              <>
                <code className="gz-mono" aria-label="Pinned host key">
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
                  Forget
                </Button>
              </>
            ) : (
              <span className="gz-set-note">
                Not pinned yet. Test the connection: the key the server shows is
                pinned, and a different key is refused from then on.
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
            label="Security"
            value={c.tls ?? "none"}
            options={[
              { value: "none", label: "None (plain FTP)" },
              { value: "explicit", label: "Explicit TLS (AUTH TLS)" },
              { value: "implicit", label: "Implicit TLS (FTPS, port 990)" },
            ]}
            hint={
              c.tls === "none" || !c.tls
                ? "Plain FTP sends the password unencrypted"
                : "The certificate is checked against the system roots"
            }
            onChange={(e) => setC({ tls: e.target.value as DestConfig["tls"] })}
          />
          <Input
            label="Password"
            type="password"
            autoComplete="off"
            value={f.secrets.password}
            error={err("password")}
            hint={
              f.secrets.password === MASKED
                ? "Stored; type a new one to replace it"
                : undefined
            }
            onChange={(e) => setS({ password: e.target.value })}
          />
        </div>
      )}

      {f.kind === "smb" && (
        <div className="gz-hook-grid">
          <Input
            label="Password"
            type="password"
            autoComplete="off"
            value={f.secrets.password}
            error={err("password")}
            hint={
              f.secrets.password === MASKED
                ? "Stored; type a new one to replace it"
                : undefined
            }
            onChange={(e) => setS({ password: e.target.value })}
          />
        </div>
      )}

      {f.kind === "s3" && (
        <div className="gz-hook-grid">
          <Input
            label="Endpoint"
            mono
            value={c.endpoint ?? ""}
            error={err("endpoint")}
            placeholder="s3.us-west-004.backblazeb2.com"
            hint="Empty for AWS. MinIO, Backblaze B2, Wasabi and Cloudflare R2 have their own"
            onChange={(e) => setC({ endpoint: e.target.value.trim() })}
          />
          <Input
            label="Region"
            mono
            value={c.region ?? ""}
            placeholder="us-east-1"
            hint="auto for Cloudflare R2"
            onChange={(e) => setC({ region: e.target.value.trim() })}
          />
          <Input
            label="Bucket"
            mono
            value={c.bucket ?? ""}
            error={err("bucket")}
            onChange={(e) => setC({ bucket: e.target.value.trim() })}
          />
          <Input
            label="Prefix"
            mono
            value={c.path ?? ""}
            placeholder="gonzbd/"
            hint="Backups go under this key prefix"
            onChange={(e) => setC({ path: e.target.value })}
          />
          <Input
            label="Access key"
            mono
            autoComplete="off"
            value={c.access_key ?? ""}
            error={err("access_key")}
            onChange={(e) => setC({ access_key: e.target.value.trim() })}
          />
          <Input
            label="Secret key"
            type="password"
            autoComplete="off"
            value={f.secrets.secret_key}
            error={err("secret_key")}
            hint={
              f.secrets.secret_key === MASKED
                ? "Stored; type a new one to replace it"
                : undefined
            }
            onChange={(e) => setS({ secret_key: e.target.value })}
          />
          <Switch
            label="Path-style addressing"
            checked={!!c.path_style}
            onChange={(e) => setC({ path_style: e.target.checked })}
          />
        </div>
      )}

      {f.kind === "webdav" && (
        <div className="gz-hook-grid">
          <Input
            label="Address"
            mono
            value={c.url ?? ""}
            error={err("url")}
            placeholder="https://dav.example.com/backups"
            autoComplete="off"
            hint="The collection the backups are kept in; created when missing"
            onChange={(e) => setC({ url: e.target.value.trim() })}
          />
          <Input
            label="User name"
            value={c.username ?? ""}
            autoComplete="off"
            onChange={(e) => setC({ username: e.target.value })}
          />
          <Input
            label="Password"
            type="password"
            autoComplete="off"
            value={f.secrets.password}
            error={err("password")}
            hint={
              f.secrets.password === MASKED
                ? "Stored; type a new one to replace it"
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
            label="Certificate pin"
            mono
            value={c.cert_pin ?? ""}
            error={err("cert_pin")}
            placeholder="SHA-256 of the server certificate"
            hint="Optional: trust only this certificate, for a server with a self-signed one"
            onChange={(e) => setC({ cert_pin: e.target.value.trim() })}
          />
          <Switch
            label="Do not verify the certificate"
            hint="Anyone on the network can then read the traffic"
            checked={!!c.skip_verify}
            onChange={(e) => setC({ skip_verify: e.target.checked })}
          />
        </div>
      ) : null}

      <div className="gz-hook-grid">
        <Input
          label="Keep the newest"
          mono
          inputMode="numeric"
          value={f.keep_count}
          error={err("keep_count")}
          placeholder="No limit"
          hint="Backups"
          onChange={(e) => setF({ ...f, keep_count: e.target.value })}
        />
        <Input
          label="Keep for"
          mono
          inputMode="numeric"
          value={f.keep_days}
          error={err("keep_days")}
          placeholder="No limit"
          hint="Days. With both set, a backup is kept when either keeps it"
          onChange={(e) => setF({ ...f, keep_days: e.target.value })}
        />
      </div>
      <p className="gz-set-note">
        Retention deletes only gonzbd's own backup files there, never the newest
        one or the backup made before an upgrade.{" "}
        {f.kind === "s3" || f.kind === "webdav"
          ? "This destination goes through the outbound proxy."
          : f.kind === "folder"
            ? "A folder is written directly."
            : "This destination connects directly; the outbound proxy does not apply."}
      </p>
      <div className="gz-set-switches">
        <Switch
          label="Enabled"
          checked={f.enabled}
          onChange={(e) => setF({ ...f, enabled: e.target.checked })}
        />
        <Switch
          label="Also upload the backup made before an upgrade"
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
          {testing ? "Testing…" : "Test connection"}
        </Button>
      </div>
      {result && (
        <div
          className="gz-dest-test"
          role="status"
          aria-label="Connection test result"
        >
          <ul>
            {(["connect", "write", "read", "delete"] as const).map((n) => {
              const s = result.steps.find((x) => x.name === n);
              return (
                <li key={n} className={s ? (s.ok ? "ok" : "bad") : "skipped"}>
                  <Icon
                    name={s ? (s.ok ? "circle-check" : "circle-x") : "minus"}
                  />
                  <span>{STEP_LABEL[n]}</span>
                  {s?.error && <small>{s.error}</small>}
                </li>
              );
            })}
          </ul>
          {result.ok && (
            <p className="gz-set-note">
              The destination works: a test file was written, read back and
              deleted.
            </p>
          )}
          {f.kind === "sftp" && result.host_key && (
            <p className="gz-set-note">
              Host key <code className="gz-mono">{result.host_key}</code>
              {c.host_key === result.host_key ? " is pinned." : "."}
            </p>
          )}
          {hostKeyDiffers && (
            <Alert tone="bad" title="The server's host key changed">
              <p>
                It presented a different key than the one pinned. If you
                reinstalled the server, pin the new key; otherwise someone may
                be intercepting the connection.
              </p>
              <Button
                size="sm"
                variant="secondary"
                onClick={() => setC({ host_key: result.host_key })}
              >
                Pin the new key
              </Button>
            </Alert>
          )}
          {certOffer && (
            <Alert tone="warn" title="Certificate not trusted">
              <p>
                The server's certificate has the SHA-256{" "}
                <code className="gz-mono">{result.certificate}</code>. If that
                is the one you expect, pin it to trust it.
              </p>
              <Button
                size="sm"
                variant="secondary"
                onClick={() => setC({ cert_pin: result.certificate })}
              >
                Pin this certificate
              </Button>
            </Alert>
          )}
        </div>
      )}
    </SettingsSection>
  );
}
