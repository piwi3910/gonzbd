import { t } from "../i18n/index.ts";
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

const steps = () => [
  t("settings.backupPane.step.check"),
  t("settings.backupPane.step.compare"),
  t("settings.backupPane.step.restore"),
  t("settings.backupPane.step.recheck"),
];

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
      setError(
        t("settings.backupPane.passphrase.tooShort", { min: MIN_PASSPHRASE }),
      );
    else if (one !== two)
      setError(t("settings.backupPane.passphrase.mismatch"));
    else onConfirm(one);
  }
  return (
    <Modal
      title={t("settings.backupPane.passphrase.title")}
      onClose={onCancel}
      actions={
        <>
          <Button variant="ghost" onClick={onCancel}>
            {t("common.cancel")}
          </Button>
          <Button icon="archive" onClick={confirm}>
            {t("settings.backupPane.passphrase.confirm")}
          </Button>
        </>
      }
    >
      <p className="gz-set-note">{t("settings.backupPane.passphrase.note")}</p>
      <div className="gz-set-stack">
        <Input
          type="password"
          autoComplete="new-password"
          aria-label={t("settings.backupPane.passphrase")}
          placeholder={t("settings.backupPane.passphrase")}
          value={one}
          onChange={(e) => setOne(e.target.value)}
        />
        <Input
          type="password"
          autoComplete="new-password"
          aria-label={t("settings.backupPane.passphrase.repeat")}
          placeholder={t("settings.backupPane.passphrase.repeat")}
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
        title: t("settings.backupPane.made"),
        body: secretsPassphrase
          ? t("settings.backupPane.madeSealed", { name: b.name })
          : b.name,
      });
      reload();
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.backupPane.failed"),
        body: errorText(e),
      });
    } finally {
      setBusy(false);
    }
  }

  async function download(b: BackupItem) {
    try {
      const { blob } = await apiDownload(path(b.name), "GET");
      saveFile(blob, b.name);
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.backupPane.couldNotDownload"),
        body: errorText(e),
      });
    }
  }

  async function remove() {
    const b = deleting;
    if (!b) return;
    try {
      await api(path(b.name), { method: "DELETE" });
      push({
        tone: "good",
        title: t("settings.backupPane.deleted"),
        body: b.name,
      });
      reload();
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.backupPane.couldNotDelete"),
        body: errorText(e),
      });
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
      push({
        tone: "good",
        title: t("settings.backupPane.restored"),
        body: name,
      });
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
        title={t("settings.backupPane.title")}
        sub={t("settings.backupPane.sub")}
        actions={
          <>
            <Button
              size="sm"
              variant="ghost"
              icon="lock"
              disabled={busy}
              onClick={() => setAsking(true)}
            >
              {t("settings.backupPane.sealInstead")}
            </Button>
            <Button
              size="sm"
              icon="archive"
              disabled={busy}
              onClick={() => void backUp()}
            >
              {t("settings.backupPane.backUpNow")}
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
              what={t("settings.backupPane.what")}
            />
          </div>
        ) : list.data.backups.length === 0 ? (
          <p className="gz-set-note" style={{ padding: "18px 22px" }}>
            {t("settings.backupPane.empty")}
          </p>
        ) : (
          <div
            className="gz-set-box__scroll"
            tabIndex={0}
            role="region"
            aria-label={t("settings.backupPane.newestFirst")}
          >
            <table
              className="az-table gz-t gz-set-table"
              style={{ width: "100%" }}
            >
              <caption className="sr-only">
                {t("settings.backupPane.newestFirst")}
              </caption>
              <thead>
                <tr>
                  <th scope="col" style={{ width: "38%" }}>
                    {t("settings.backupPane.col.file")}
                  </th>
                  <th scope="col" style={{ width: "20%" }}>
                    {t("settings.backupPane.col.made")}
                  </th>
                  <th scope="col" className="gz-right" style={{ width: "10%" }}>
                    {t("settings.backupPane.col.size")}
                  </th>
                  <th scope="col" style={{ width: "16%" }}>
                    {t("settings.backupPane.col.kind")}
                  </th>
                  <th scope="col" className="gz-right" style={{ width: "16%" }}>
                    <span className="sr-only">
                      {t("settings.backupPane.col.actions")}
                    </span>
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
                            label={t("settings.backupPane.downloadFile", {
                              name: b.name,
                            })}
                            onClick={() => void download(b)}
                          />
                          <IconButton
                            icon="rotate-ccw"
                            label={t("settings.backupPane.restoreFile", {
                              name: b.name,
                            })}
                            onClick={() => void startRestore(b)}
                          />
                          <IconButton
                            icon="trash-2"
                            label={t("settings.backupPane.deleteFile", {
                              name: b.name,
                            })}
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
            title={t("settings.backupPane.restoreTitle", {
              name: restoring.name,
            })}
            description={
              preview
                ? t("settings.backupPane.restoreMeta", {
                    when: madeLabel(preview.created_at),
                    version: preview.app_version.replace(/^v/, ""),
                  })
                : undefined
            }
            actions={
              restoring.phase === "done" ? (
                <Button variant="secondary" onClick={() => setRestoring(null)}>
                  {t("common.close")}
                </Button>
              ) : (
                <>
                  <Button
                    variant="ghost"
                    disabled={!closable}
                    onClick={() => setRestoring(null)}
                  >
                    {t("common.cancel")}
                  </Button>
                  <Button
                    variant="danger"
                    icon="rotate-ccw"
                    disabled={restoring.phase !== "ready"}
                    onClick={() => void restore()}
                  >
                    {t("settings.backupPane.restoreButton")}
                  </Button>
                </>
              )
            }
          >
            <Stepper steps={steps()} current={current} />
            {restoring.phase === "loading" && (
              <p className="gz-set-note" role="status">
                {t("settings.backupPane.checking")}
              </p>
            )}
            {restoring.phase === "error" && (
              <Alert tone="bad" title={t("settings.backupPane.cannotRestore")}>
                {restoring.message}
              </Alert>
            )}
            {preview && <PropertyList items={comparisonRows(preview)} />}
            {restoring.phase === "ready" && (
              <>
                <Alert tone="warn" title={t("settings.backupPane.pauseTitle")}>
                  {t("settings.backupPane.pauseBody", {
                    seconds: String(restoring.preview.pause_seconds_estimate),
                  })}
                </Alert>
                {restoring.preview.secrets === "plain" && (
                  <Alert
                    tone="info"
                    title={t("settings.backupPane.plainTitle")}
                  >
                    {t("settings.backupPane.plainBody")}
                  </Alert>
                )}
                {restoring.preview.secrets === "encrypted" &&
                  restoring.preview.secrets_open && (
                    <Alert
                      tone="info"
                      title={t("settings.backupPane.secretsBackTitle")}
                    >
                      {t("settings.backupPane.secretsBackBody")}
                    </Alert>
                  )}
                {restoring.preview.secrets === "encrypted" &&
                  !restoring.preview.secrets_open &&
                  restoring.preview.sealing === "key" && (
                    <label className="gz-set-passphrase">
                      <span className="gz-set-passphrase__label">
                        {t("settings.backupPane.keyForSecrets")}
                      </span>
                      <Input
                        type="password"
                        autoComplete="off"
                        mono
                        aria-label={t("settings.backupPane.keyForSecrets")}
                        placeholder={t(
                          "settings.backupPane.keyForSecrets.placeholder",
                        )}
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
                        {t("settings.backupPane.passForSecrets")}
                      </span>
                      <Input
                        type="password"
                        autoComplete="off"
                        aria-label={t("settings.backupPane.passForSecrets")}
                        placeholder={t(
                          "settings.backupPane.passForSecrets.placeholder",
                        )}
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
                {t("settings.backupPane.restoring")}
              </p>
            )}
            {restoring.phase === "done" && (
              <Alert tone="good" title={t("settings.backupPane.doneTitle")}>
                {t("settings.backupPane.doneBody", {
                  previous:
                    restoring.result.previous_backup ||
                    t("settings.backupPane.keptWord"),
                  count: restoring.result.requeued,
                  pause: restoring.result.was_paused
                    ? "paused"
                    : restoring.result.resumed
                      ? "resumed"
                      : "none",
                  secrets: restoring.result.secrets_restored
                    ? "restored"
                    : restoring.result.secrets_kept
                      ? "kept"
                      : "none",
                })}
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
          title={t("settings.backupPane.deleteTitle", {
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
                {t("settings.backupPane.deleteButton")}
              </Button>
            </>
          }
        >
          {t("settings.backupPane.deleteBody")}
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
        what={t("settings.backupPane.auto.what")}
      />
    );

  const loadedFolder = data.folder;
  async function save() {
    const errs: Record<string, string> = {};
    if (at.trim() !== "" && !/^([01]\d|2[0-3]):[0-5]\d$/.test(at.trim()))
      errs.nightly_at = t("settings.backupPane.auto.timeError");
    if (!/^\d+$/.test(days.trim()) || Number(days) < 1)
      errs.keep_days = t("settings.backupPane.auto.daysError");
    if (folder.trim() !== "" && !folder.trim().startsWith("/"))
      errs.folder = t("settings.backupPane.auto.folderError");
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
      push({
        tone: "good",
        title: t("settings.backupPane.auto.saved"),
      });
    } catch (e) {
      const f = errorField(e);
      if (f) setErrors({ [f]: errorText(e) });
      else
        push({
          tone: "bad",
          title: t("common.couldNotSave"),
          body: errorText(e),
        });
    }
  }

  return (
    <SettingsSection
      title={t("settings.backupPane.auto.title")}
      footer={
        <Button
          size="sm"
          icon="check"
          aria-label={t("settings.backupPane.auto.saveAria")}
          onClick={() => void save()}
        >
          {t("common.save")}
        </Button>
      }
    >
      <SettingsRow
        label={t("settings.backupPane.auto.nightly")}
        description={t("settings.backupPane.auto.nightly.hint")}
      >
        <div className="gz-set-w gz-set-w--120">
          <Input
            size="sm"
            mono
            value={at}
            placeholder="12:00"
            error={errors.nightly_at}
            aria-label={t("settings.backupPane.auto.timeAria")}
            onChange={(e) => setAt(e.target.value)}
          />
        </div>
      </SettingsRow>
      <SettingsRow
        label={t("settings.backupPane.auto.keep")}
        description={t("settings.backupPane.auto.keep.hint")}
      >
        <div className="gz-set-w gz-set-w--120">
          <Input
            size="sm"
            mono
            inputMode="numeric"
            value={days}
            error={errors.keep_days}
            aria-label={t("settings.backupPane.auto.daysAria")}
            onChange={(e) => setDays(e.target.value)}
          />
        </div>
      </SettingsRow>
      <SettingsRow
        label={t("settings.backupPane.auto.folder")}
        description={t("settings.backupPane.auto.folder.hint")}
      >
        <div className="gz-set-w gz-set-w--260">
          <PathInput
            size="sm"
            mono
            value={folder}
            placeholder={data.default_folder ?? data.folder}
            error={errors.folder}
            aria-label={t("settings.backupPane.auto.folderAria")}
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
  let text = t("settings.backupPane.import.none");
  if (l) {
    const s = l.summary;
    text = t("settings.backupPane.import.last", {
      when: formatDate(l.applied_at),
      servers: String(applied(s?.servers)),
      keys: String(applied(s?.api_keys)),
      categories: String(applied(s?.categories)),
      state: l.rolled_back_at
        ? t("settings.backupPane.import.rolledBack")
        : l.rollback_available
          ? t("settings.backupPane.import.rollbackKept")
          : t("settings.backupPane.import.noRollback"),
    });
  }
  if (last.error) text = t("settings.backupPane.import.loadFailed");
  return (
    <Box
      pad
      title={t("settings.backupPane.import.title")}
      sub={t("settings.backupPane.import.sub")}
      actions={
        <a href={hrefFor("import")}>{t("settings.backupPane.import.open")}</a>
      }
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
