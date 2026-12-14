import { useEffect, useState } from "react";
import { api, apiDownload } from "../api/client.ts";
import {
  Alert,
  Badge,
  Button,
  IconButton,
  Input,
  Modal,
  PropertyList,
  SettingsRow,
  SettingsSection,
  Stepper,
} from "../ds/index.ts";
import { formatDate } from "../format.ts";
import { hrefFor } from "../router.ts";
import {
  comparisonRows,
  KIND,
  madeLabel,
  MIN_PASSPHRASE,
  saveFile,
  sizeLabel,
  type BackupItem,
  type RestorePreview,
  type RestoreResult,
} from "./backup.ts";
import { Box, LoadState, type Push } from "./common.tsx";
import { errorField, errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import { BackupKeyCard } from "./BackupKeyCard.tsx";
import { DestinationsCard } from "./DestinationsCard.tsx";
import { PathInput } from "../ui/PathInput.tsx";

const STEPS = ["Check file", "Compare", "Restore", "Re-check queue"];

type Restoring =
  | { name: string; phase: "loading" }
  | { name: string; phase: "ready"; preview: RestorePreview }
  | { name: string; phase: "running"; preview: RestorePreview }
  | {
      name: string;
      phase: "done";
      preview: RestorePreview;
      result: RestoreResult;
    }
  | { name: string; phase: "error"; message: string };

interface AutoSettings {
  nightly_at: string;
  keep_days: number;
  /** Where backups are kept now. */
  folder: string;
  /** Where they go when no folder is chosen. */
  default_folder?: string;
  /** Names this instance's backup key; never the key itself. */
  key_id?: string;
}

/** Asks for a passphrase to seal the secrets of one backup with, in place of the backup key. */
function PassphraseDialog({
  onCancel,
  onConfirm,
}: {
  onCancel: () => void;
  onConfirm: (passphrase: string) => void;
}) {
  const [one, setOne] = useState("");
  const [two, setTwo] = useState("");
  const [error, setError] = useState("");
  function confirm() {
    if (one.length < MIN_PASSPHRASE)
      setError(`Use at least ${MIN_PASSPHRASE} characters.`);
    else if (one !== two) setError("The two passphrases are not the same.");
    else onConfirm(one);
  }
  return (
    <Modal
      title="Seal with a passphrase"
      onClose={onCancel}
      actions={
        <>
          <Button variant="ghost" onClick={onCancel}>
            Cancel
          </Button>
          <Button icon="archive" onClick={confirm}>
            Back up with passphrase
          </Button>
        </>
      }
    >
      <p className="gz-set-note">
        Server passwords and API keys in this backup are encrypted with a key
        made from this passphrase, in place of this instance's backup key, so
        the backup can be restored on another machine. gonzbd does not store it:
        without it those secrets cannot be recovered. Everything else in the
        backup is not encrypted.
      </p>
      <div className="gz-set-stack">
        <Input
          type="password"
          autoComplete="new-password"
          aria-label="Passphrase"
          placeholder="Passphrase"
          value={one}
          onChange={(e) => setOne(e.target.value)}
        />
        <Input
          type="password"
          autoComplete="new-password"
          aria-label="Repeat passphrase"
          placeholder="Repeat passphrase"
          value={two}
          error={error || undefined}
          onChange={(e) => setTwo(e.target.value)}
        />
      </div>
    </Modal>
  );
}

function BackupsCard({
  push,
  tick,
  onRestored,
  fetched,
}: {
  push: Push;
  tick: number;
  onRestored: () => void;
  /** A backup just downloaded from a remote destination: open its restore dialog. */
  fetched: { name: string; n: number } | null;
}) {
  const list = useLoad<{ backups: BackupItem[] }>("/api/v1/backups");
  const [busy, setBusy] = useState(false);
  const [restoring, setRestoring] = useState<Restoring | null>(null);
  const [deleting, setDeleting] = useState<BackupItem | null>(null);
  const [asking, setAsking] = useState(false);
  const [passphrase, setPassphrase] = useState("");
  const [pastedKey, setPastedKey] = useState("");
  const [passError, setPassError] = useState("");
  const reload = list.reload;
  useEffect(() => {
    if (tick > 0) reload();
  }, [tick, reload]);

  const path = (name: string) => `/api/v1/backups/${encodeURIComponent(name)}`;

  /** Back up now: the secrets are sealed with the backup key, or with a passphrase when one is given. */
  async function backUp(secretsPassphrase?: string) {
    setBusy(true);
    try {
      const b = await api<BackupItem>("/api/v1/backups", {
        method: "POST",
        ...(secretsPassphrase
          ? { body: { passphrase: secretsPassphrase } }
          : {}),
      });
      push({
        tone: "good",
        title: "Backup made",
        body: secretsPassphrase
          ? `${b.name} (secrets sealed with your passphrase)`
          : b.name,
      });
      reload();
    } catch (e) {
      push({ tone: "bad", title: "The backup failed", body: errorText(e) });
    } finally {
      setBusy(false);
    }
  }

  async function download(b: BackupItem) {
    try {
      const { blob } = await apiDownload(path(b.name), "GET");
      saveFile(blob, b.name);
    } catch (e) {
      push({ tone: "bad", title: "Could not download", body: errorText(e) });
    }
  }

  async function remove() {
    const b = deleting;
    if (!b) return;
    try {
      await api(path(b.name), { method: "DELETE" });
      push({ tone: "good", title: "Backup deleted", body: b.name });
      reload();
    } catch (e) {
      push({ tone: "bad", title: "Could not delete", body: errorText(e) });
    } finally {
      setDeleting(null);
    }
  }

  async function startRestore(b: Pick<BackupItem, "name">) {
    setPassphrase("");
    setPastedKey("");
    setPassError("");
    setRestoring({ name: b.name, phase: "loading" });
    try {
      const preview = await api<RestorePreview>(`${path(b.name)}/restore`, {
        method: "POST",
        body: { dry_run: true },
      });
      setRestoring({ name: b.name, phase: "ready", preview });
    } catch (e) {
      setRestoring({ name: b.name, phase: "error", message: errorText(e) });
    }
  }

  const fetchedN = fetched?.n ?? 0;
  const fetchedName = fetched?.name;
  useEffect(() => {
    if (fetchedN > 0 && fetchedName) void startRestore({ name: fetchedName });
  }, [fetchedN, fetchedName]);

  async function restore() {
    if (restoring?.phase !== "ready") return;
    const { name, preview } = restoring;
    setRestoring({ name, phase: "running", preview });
    try {
      const result = await api<RestoreResult>(`${path(name)}/restore`, {
        method: "POST",
        body: {
          dry_run: false,
          ...(passphrase ? { passphrase } : {}),
          ...(pastedKey.trim() ? { key: pastedKey.trim() } : {}),
        },
      });
      setPassphrase("");
      setPastedKey("");
      setRestoring({ name, phase: "done", preview, result });
      push({ tone: "good", title: "Backup restored", body: name });
      reload();
      onRestored();
    } catch (e) {
      if (errorField(e) === "passphrase" || errorField(e) === "key") {
        // Nothing was changed: let the passphrase or key be typed again.
        setPassError(errorText(e));
        setRestoring({ name, phase: "ready", preview });
        return;
      }
      setRestoring({ name, phase: "error", message: errorText(e) });
    }
  }

  const current = restoring
    ? { loading: 0, ready: 1, running: 2, done: 4, error: 1 }[restoring.phase]
    : 0;
  const preview =
    restoring && "preview" in restoring ? restoring.preview : null;
  const closable = restoring?.phase !== "running";

  return (
    <>
      <Box
        title="Backups"
        sub="Settings, servers, keys, categories, schedules and history, with the secrets encrypted by this instance's backup key. Never the downloads themselves."
        actions={
          <>
            <Button
              size="sm"
              variant="ghost"
              icon="lock"
              disabled={busy}
              onClick={() => setAsking(true)}
            >
              Seal with a passphrase instead
            </Button>
            <Button
              size="sm"
              icon="archive"
              disabled={busy}
              onClick={() => void backUp()}
            >
              Back up now
            </Button>
          </>
        }
      >
        {!list.data ? (
          <div style={{ padding: 18 }}>
            <LoadState
              loading={list.loading}
              error={list.error}
              onRetry={list.reload}
              what="the backups"
            />
          </div>
        ) : list.data.backups.length === 0 ? (
          <p className="gz-set-note" style={{ padding: "18px 22px" }}>
            No backups yet. Back up now makes the first one.
          </p>
        ) : (
          <div
            className="gz-set-box__scroll"
            tabIndex={0}
            role="region"
            aria-label="Backups, newest first"
          >
            <table
              className="az-table gz-t gz-set-table"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">Backups, newest first</caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: "38%" }}>
                    File
                  </th>
                  <th scope="col" style={{ width: "20%" }}>
                    Made
                  </th>
                  <th scope="col" className="gz-right" style={{ width: "10%" }}>
                    Size
                  </th>
                  <th scope="col" style={{ width: "16%" }}>
                    Kind
                  </th>
                  <th scope="col" className="gz-right" style={{ width: "16%" }}>
                    <span className="sr-only">Actions</span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {list.data.backups.map((b) => {
                  const k = KIND[b.kind] ?? { label: b.kind, tone: "neutral" };
                  return (
                    <tr key={b.name} className="az-table__row--click">
                      <td>
                        <span
                          className="gz-mono"
                          style={{ fontSize: 12, color: "var(--az-text)" }}
                        >
                          {b.name}
                        </span>
                      </td>
                      <td>
                        <span className="gz-mono" style={{ fontSize: 12 }}>
                          {madeLabel(b.created_at)}
                        </span>
                      </td>
                      <td className="gz-right">
                        <span className="gz-mono" style={{ fontSize: 12 }}>
                          {sizeLabel(b.size)}
                        </span>
                      </td>
                      <td>
                        <Badge tone={k.tone}>{k.label}</Badge>
                      </td>
                      <td className="gz-right">
                        <span className="gz-set-btnrow">
                          <IconButton
                            icon="file-down"
                            label={`Download ${b.name}`}
                            onClick={() => void download(b)}
                          />
                          <IconButton
                            icon="rotate-ccw"
                            label={`Restore ${b.name}`}
                            onClick={() => void startRestore(b)}
                          />
                          <IconButton
                            icon="trash-2"
                            label={`Delete ${b.name}`}
                            onClick={() => setDeleting(b)}
                          />
                        </span>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        )}
      </Box>

      {restoring && (
        <div className="gz-set-restore">
          <Modal
            inline
            width="100%"
            title={`Restore ${restoring.name}?`}
            description={
              preview
                ? `Made ${madeLabel(preview.created_at)} · gonzbd v${preview.app_version.replace(/^v/, "")}`
                : undefined
            }
            actions={
              restoring.phase === "done" ? (
                <Button variant="secondary" onClick={() => setRestoring(null)}>
                  Close
                </Button>
              ) : (
                <>
                  <Button
                    variant="ghost"
                    disabled={!closable}
                    onClick={() => setRestoring(null)}
                  >
                    Cancel
                  </Button>
                  <Button
                    variant="danger"
                    icon="rotate-ccw"
                    disabled={restoring.phase !== "ready"}
                    onClick={() => void restore()}
                  >
                    Restore
                  </Button>
                </>
              )
            }
          >
            <Stepper steps={STEPS} current={current} />
            {restoring.phase === "loading" && (
              <p className="gz-set-note" role="status">
                Checking the file…
              </p>
            )}
            {restoring.phase === "error" && (
              <Alert tone="bad" title="This backup cannot be restored">
                {restoring.message}
              </Alert>
            )}
            {preview && <PropertyList items={comparisonRows(preview)} />}
            {restoring.phase === "ready" && (
              <>
                <Alert tone="warn" title="Downloads pause during restore">
                  About {restoring.preview.pause_seconds_estimate} seconds. Jobs
                  in the queue now are kept and re-checked afterwards; files on
                  disk are not touched. A backup of the current state is made
                  first.
                </Alert>
                {restoring.preview.secrets === "plain" && (
                  <Alert tone="info" title="This backup holds secrets">
                    Server passwords and API keys are in the file as plain text,
                    not encrypted. It was made by an older gonzbd. Restoring
                    replaces the ones in use now.
                  </Alert>
                )}
                {restoring.preview.secrets === "encrypted" &&
                  restoring.preview.secrets_open && (
                    <Alert tone="info" title="The secrets come back too">
                      They are encrypted with this instance's backup key, so the
                      server passwords and API keys are restored without asking.
                    </Alert>
                  )}
                {restoring.preview.secrets === "encrypted" &&
                  !restoring.preview.secrets_open &&
                  restoring.preview.sealing === "key" && (
                    <label className="gz-set-passphrase">
                      <span className="gz-set-passphrase__label">
                        Backup key for secrets
                      </span>
                      <Input
                        type="password"
                        autoComplete="off"
                        mono
                        aria-label="Backup key for secrets"
                        placeholder="Paste the backup key, or leave empty to restore everything but the secrets"
                        value={pastedKey}
                        error={passError || undefined}
                        onChange={(e) => {
                          setPastedKey(e.target.value);
                          setPassError("");
                        }}
                      />
                    </label>
                  )}
                {restoring.preview.secrets === "encrypted" &&
                  !restoring.preview.secrets_open &&
                  restoring.preview.sealing !== "key" && (
                    <label className="gz-set-passphrase">
                      <span className="gz-set-passphrase__label">
                        Passphrase for secrets
                      </span>
                      <Input
                        type="password"
                        autoComplete="off"
                        aria-label="Passphrase for secrets"
                        placeholder="Leave empty to restore everything but the secrets"
                        value={passphrase}
                        error={passError || undefined}
                        onChange={(e) => {
                          setPassphrase(e.target.value);
                          setPassError("");
                        }}
                      />
                    </label>
                  )}
                {restoring.preview.warnings.map((w) => (
                  <Alert key={w} tone="warn">
                    {w}
                  </Alert>
                ))}
              </>
            )}
            {restoring.phase === "running" && (
              <p className="gz-set-note" role="status">
                Restoring. Downloads are paused until it finishes.
              </p>
            )}
            {restoring.phase === "done" && (
              <Alert tone="good" title="Restored">
                A backup of the previous state is{" "}
                <span className="gz-mono">
                  {restoring.result.previous_backup || "kept"}
                </span>
                . {restoring.result.requeued} queued{" "}
                {restoring.result.requeued === 1 ? "job was" : "jobs were"}{" "}
                re-checked
                {restoring.result.was_paused
                  ? "; downloads stay paused as they were."
                  : restoring.result.resumed
                    ? "; downloads resumed."
                    : "."}
                {restoring.result.secrets_restored
                  ? " The server passwords and API keys were restored from the backup."
                  : restoring.result.secrets_kept
                    ? " The server passwords and API keys in use before were kept."
                    : ""}
              </Alert>
            )}
          </Modal>
        </div>
      )}

      {asking && (
        <PassphraseDialog
          onCancel={() => setAsking(false)}
          onConfirm={(p) => {
            setAsking(false);
            void backUp(p);
          }}
        />
      )}

      {deleting && (
        <Modal
          title={`Delete ${deleting.name}?`}
          onClose={() => setDeleting(null)}
          actions={
            <>
              <Button variant="ghost" onClick={() => setDeleting(null)}>
                Cancel
              </Button>
              <Button
                variant="danger"
                icon="trash-2"
                onClick={() => void remove()}
              >
                Delete backup
              </Button>
            </>
          }
        >
          The archive is removed from this server. Downloaded files are not
          affected.
        </Modal>
      )}
    </>
  );
}

function AutomaticCard({ push }: { push: Push }) {
  const auto = useLoad<AutoSettings>("/api/v1/settings/backup");
  const [at, setAt] = useState("");
  const [days, setDays] = useState("14");
  const [folder, setFolder] = useState("");
  const [errors, setErrors] = useState<Record<string, string>>({});
  const data = auto.data;
  useEffect(() => {
    if (!data) return;
    setAt(data.nightly_at);
    setDays(String(data.keep_days));
    setFolder(data.folder);
  }, [data]);

  if (!data)
    return (
      <LoadState
        loading={auto.loading}
        error={auto.error}
        onRetry={auto.reload}
        what="the automatic backup settings"
      />
    );

  const loadedFolder = data.folder;
  async function save() {
    const errs: Record<string, string> = {};
    if (at.trim() !== "" && !/^([01]\d|2[0-3]):[0-5]\d$/.test(at.trim()))
      errs.nightly_at = "Use 24-hour HH:MM, for example 12:00.";
    if (!/^\d+$/.test(days.trim()) || Number(days) < 1)
      errs.keep_days = "Enter a whole number of days, 1 or more.";
    if (folder.trim() !== "" && !folder.trim().startsWith("/"))
      errs.folder = "Use an absolute path, one that starts with /.";
    setErrors(errs);
    if (Object.keys(errs).length > 0) return;
    try {
      const next = await api<AutoSettings>("/api/v1/settings/backup", {
        method: "PUT",
        body: {
          nightly_at: at.trim(),
          keep_days: Number(days),
          // Only a folder that was changed is sent; empty goes back to the default.
          ...(folder.trim() !== loadedFolder ? { folder: folder.trim() } : {}),
        },
      });
      auto.set(next);
      push({ tone: "good", title: "Automatic backups saved" });
    } catch (e) {
      const f = errorField(e);
      if (f) setErrors({ [f]: errorText(e) });
      else push({ tone: "bad", title: "Could not save", body: errorText(e) });
    }
  }

  return (
    <SettingsSection
      title="Automatic backups"
      footer={
        <Button
          size="sm"
          icon="check"
          aria-label="Save automatic backups"
          onClick={() => void save()}
        >
          Save
        </Button>
      }
    >
      <SettingsRow
        label="Nightly at"
        description="Leave empty for no nightly backup. Also made before every import and restore"
      >
        <div className="gz-set-w gz-set-w--120">
          <Input
            size="sm"
            mono
            value={at}
            placeholder="12:00"
            error={errors.nightly_at}
            aria-label="Backup time"
            onChange={(e) => setAt(e.target.value)}
          />
        </div>
      </SettingsRow>
      <SettingsRow
        label="Keep for"
        description="Days a nightly backup is kept; manual backups stay until you delete them"
      >
        <div className="gz-set-w gz-set-w--120">
          <Input
            size="sm"
            mono
            inputMode="numeric"
            value={days}
            error={errors.keep_days}
            aria-label="Days to keep"
            onChange={(e) => setDays(e.target.value)}
          />
        </div>
      </SettingsRow>
      <SettingsRow
        label="Folder"
        description="On the state volume unless you choose another"
      >
        <div className="gz-set-w gz-set-w--260">
          <PathInput
            size="sm"
            mono
            value={folder}
            placeholder={data.default_folder ?? data.folder}
            error={errors.folder}
            aria-label="Backup folder"
            onChange={(e) => setFolder(e.target.value)}
          />
        </div>
      </SettingsRow>
    </SettingsSection>
  );
}

interface LastImport {
  id: string;
  applied_at: string;
  rolled_back_at?: string;
  rollback_available: boolean;
  summary?: {
    servers?: { action: string }[] | null;
    categories?: { action: string }[] | null;
    api_keys?: { action: string }[] | null;
  };
}

const applied = (l?: { action: string }[] | null) =>
  (l ?? []).filter((x) => x.action !== "skipped").length;

function ImportCard() {
  const last = useLoad<{ last: LastImport | null }>("/api/v1/import/sabnzbd");
  const l = last.data?.last;
  let text = "No import yet.";
  if (l) {
    const s = l.summary;
    text = `Last import ${formatDate(l.applied_at)} · ${applied(s?.servers)} servers, ${applied(s?.api_keys)} keys, ${applied(s?.categories)} categories · ${
      l.rolled_back_at
        ? "rolled back"
        : l.rollback_available
          ? "rollback copy kept"
          : "can no longer be rolled back"
    }`;
  }
  if (last.error) text = "The last import could not be loaded.";
  return (
    <Box
      pad
      title="Import from SABnzbd"
      sub="Servers, keys, categories and paths; never the queue or history"
      actions={<a href={hrefFor("import")}>Open import</a>}
    >
      <p className="gz-set-note">{text}</p>
    </Box>
  );
}

/** Backup and import: the backups, the restore dialog, the automatic backups. */
export function BackupPane({ push, tick }: { push: Push; tick: number }) {
  const [epoch, setEpoch] = useState(0);
  const [fetched, setFetched] = useState<{ name: string; n: number } | null>(
    null,
  );
  const [listTick, setListTick] = useState(0);
  return (
    <>
      <BackupsCard
        push={push}
        tick={tick + listTick}
        fetched={fetched}
        onRestored={() => setEpoch((e) => e + 1)}
      />
      <AutomaticCard key={`a${epoch}`} push={push} />
      <DestinationsCard
        key={`d${epoch}`}
        push={push}
        tick={tick}
        onFetched={(b) => {
          setListTick((n) => n + 1);
          setFetched((f) => ({ name: b.name, n: (f?.n ?? 0) + 1 }));
        }}
      />
      <BackupKeyCard key={`k${epoch}`} push={push} />
      <ImportCard key={`i${epoch}`} />
    </>
  );
}
