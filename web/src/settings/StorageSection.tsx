import { t } from "../i18n/index.ts";
import { useCallback, useEffect, useState } from "react";
import { api } from "../api/client.ts";
import {
  Badge,
  Button,
  Checkbox,
  Input,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { formatBytes } from "../format.ts";
import { LoadState, type Push } from "./common.tsx";
import { errorField, errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import {
  formatFactor,
  formatThreshold,
  parseFactor,
  parseThreshold,
  type StorageSettings,
  type StorageSettingsReply,
} from "./storageSettings.ts";
import { PathInput } from "../ui/PathInput.tsx";

export interface StorageDir {
  role: "state" | "temp" | "incomplete" | "complete";
  path: string;
  min_free_bytes: number;
  free_bytes?: number;
  error?: string;
}

/** POST /api/v1/storage/check. */
export interface StorageCheck {
  path: string;
  resolved?: string;
  exists: boolean;
  is_dir: boolean;
  writable: boolean;
  owner?: string;
  free_bytes?: number;
  total_bytes?: number;
  same_filesystem_as_incomplete: boolean | null;
  same_filesystem_as_complete: boolean | null;
  error?: string;
}

export const checkPath = (path: string) =>
  api<StorageCheck>("/api/v1/storage/check", {
    method: "POST",
    body: { path },
  });

/** The words of a check as a badge: tone, icon and label. */
export function checkBadge(c: StorageCheck | "pending" | undefined) {
  if (!c || c === "pending") {
    return {
      tone: "neutral",
      icon: "loader",
      label: t("settings.storageSection.check.checking"),
    };
  }
  if (!c.exists) {
    return {
      tone: "bad",
      icon: "circle-x",
      label: t("settings.storageSection.check.missing"),
    };
  }
  if (!c.is_dir) {
    return {
      tone: "bad",
      icon: "circle-x",
      label: t("settings.storageSection.check.notFolder"),
    };
  }
  if (!c.writable) {
    return {
      tone: "bad",
      icon: "circle-x",
      label: t("settings.storageSection.check.notWritable"),
    };
  }
  return {
    tone: "good",
    icon: "check",
    label: t("settings.storageSection.check.writable"),
  };
}

/** "Writable · 3.1 TB free · same disk as complete" under a folder field. */
export function checkHint(
  c: StorageCheck,
  other: "incomplete" | "complete" | null,
): string {
  if (c.error) return c.error;
  const parts = [checkBadge(c).label];
  if (c.free_bytes !== undefined)
    parts.push(
      t("settings.storageSection.hint.free", {
        size: formatBytes(c.free_bytes),
      }),
    );
  const same =
    other === "complete"
      ? c.same_filesystem_as_complete
      : other === "incomplete"
        ? c.same_filesystem_as_incomplete
        : null;
  if (same !== null && other)
    parts.push(
      other === "complete"
        ? same
          ? t("settings.storageSection.hint.sameAsComplete")
          : t("settings.storageSection.hint.differentFromComplete")
        : same
          ? t("settings.storageSection.hint.sameAsIncomplete")
          : t("settings.storageSection.hint.differentFromIncomplete"),
    );
  return parts.join(" · ");
}

type Role = "incomplete" | "complete";
type Checks = Partial<Record<Role, StorageCheck | "pending">>;

const failedCheck = (path: string, e: unknown): StorageCheck => ({
  path,
  exists: false,
  is_dir: false,
  writable: false,
  same_filesystem_as_incomplete: null,
  same_filesystem_as_complete: null,
  error: errorText(e),
});

/**
 * The storage folders and what happens around them: where jobs download and
 * publish, when intake pauses, what extraction reserves, the weekly orphan
 * scan and who owns published files. Changes apply when saved; the server
 * checks each changed folder for existence and permissions.
 */
export function StorageSection({ push }: { push: Push }) {
  const reply = useLoad<StorageSettingsReply>("/api/v1/storage/settings");
  const dirs = useLoad<{
    dirs: StorageDir[];
    unimported?: { jobs: number; bytes: number };
  }>("/api/v1/storage");
  const [v, setV] = useState<StorageSettings | null>(null);
  const [threshold, setThreshold] = useState("");
  const [factor, setFactor] = useState("");
  const [unimportedAfter, setUnimportedAfter] = useState("");
  const [checks, setChecks] = useState<Checks>({});
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);

  const check = useCallback(async (role: Role, path: string) => {
    setChecks((s) => ({ ...s, [role]: "pending" }));
    try {
      const c = await checkPath(path);
      setChecks((s) => ({ ...s, [role]: c }));
    } catch (e) {
      setChecks((s) => ({ ...s, [role]: failedCheck(path, e) }));
    }
  }, []);

  const data = reply.data?.settings;
  useEffect(() => {
    if (!data) return;
    setV(data);
    setThreshold(
      formatThreshold({
        bytes: data.min_free_bytes,
        percent: data.min_free_percent,
      }),
    );
    setFactor(formatFactor(data.reserve_factor));
    setUnimportedAfter(String(data.unimported_after_minutes));
    void check("incomplete", data.incomplete_dir);
    void check("complete", data.complete_dir);
  }, [data, check]);

  if (!v || !reply.data) {
    return (
      <LoadState
        loading={reply.loading}
        error={reply.error}
        onRetry={reply.reload}
        what={t("settings.storageSection.what")}
      />
    );
  }
  const info = reply.data;
  const incompleteDir = dirs.data?.dirs.find((d) => d.role === "incomplete");
  const low =
    incompleteDir?.free_bytes !== undefined &&
    incompleteDir.min_free_bytes > 0 &&
    incompleteDir.free_bytes < incompleteDir.min_free_bytes;

  async function save() {
    if (!v) return;
    const th = parseThreshold(threshold);
    const f = parseFactor(factor);
    const errs: Record<string, string> = {};
    if (!th) errs.min_free_bytes = t("settings.storageSection.thresholdRule");
    if (f === null || f < 1 || f > 10) {
      errs.reserve_factor = t("settings.storageSection.factorRule");
    }
    const mins = /^\s*\d+\s*$/.test(unimportedAfter)
      ? Number(unimportedAfter)
      : -1;
    if (mins < 0 || mins > 43200) {
      errs.unimported_after_minutes = t(
        "settings.storageSection.unimported.rule",
      );
    }
    setErrors(errs);
    if (!th || f === null || Object.keys(errs).length > 0) return;
    // Only a threshold that was edited is sent: the scheduler's low-disk
    // override is the same setting and may hold a size the field shows rounded.
    const old = info.settings;
    const untouched =
      threshold ===
      formatThreshold({
        bytes: old.min_free_bytes,
        percent: old.min_free_percent,
      });
    setBusy(true);
    try {
      const next = await api<StorageSettingsReply>("/api/v1/storage/settings", {
        method: "PUT",
        body: {
          incomplete_dir: v.incomplete_dir.trim(),
          complete_dir: v.complete_dir.trim(),
          ...(untouched
            ? {}
            : { min_free_bytes: th.bytes, min_free_percent: th.percent }),
          reserve_factor: f,
          orphan_scan: v.orphan_scan,
          orphan_cleanup: v.orphan_scan && v.orphan_cleanup,
          file_owner: v.file_owner.trim(),
          file_mode: v.file_mode.trim(),
          unimported_after_minutes: mins,
        },
      });
      reply.set(next);
      dirs.reload();
      push({ tone: "good", title: t("settings.storageSection.saved") });
      for (const w of next.warnings ?? [])
        push({
          tone: "warn",
          title: t("settings.storageSection.savedWithNote"),
          body: w,
        });
    } catch (e) {
      const field = errorField(e);
      if (field) {
        setErrors({ [field]: errorText(e) });
        if (field === "incomplete_dir" || field === "complete_dir") {
          void check(
            field === "complete_dir" ? "complete" : "incomplete",
            v[field],
          );
        }
      } else
        push({
          tone: "bad",
          title: t("common.couldNotSave"),
          body: errorText(e),
        });
    } finally {
      setBusy(false);
    }
  }

  const folder = (role: Role, label: string, what: string) => {
    const key = role === "complete" ? "complete_dir" : "incomplete_dir";
    const c = checks[role];
    const b = checkBadge(c);
    const same =
      role === "complete" && c && c !== "pending"
        ? c.same_filesystem_as_incomplete
        : null;
    const desc =
      same === null
        ? what
        : same
          ? t("settings.storageSection.sameDisk")
          : t("settings.storageSection.differentDisk");
    const running =
      role === "incomplete" && info.previous_incomplete.length > 0
        ? t("settings.storageSection.runningKeep", {
            dirs: info.previous_incomplete.join(", "),
          })
        : "";
    return (
      <SettingsRow
        label={label}
        description={
          <>
            {desc}
            {role === "incomplete" && low && (
              <span className="gz-set-err" style={{ display: "block" }}>
                {t("settings.storageSection.belowMinimum")}
              </span>
            )}
            {running && <span style={{ display: "block" }}>{running}</span>}
            {c && c !== "pending" && c.error && (
              <span className="gz-set-err" style={{ display: "block" }}>
                {c.error}
              </span>
            )}
            {errors[key] && (
              <span className="gz-set-err" style={{ display: "block" }}>
                {errors[key]}
              </span>
            )}
          </>
        }
      >
        <span className="gz-set-inline" style={{ flexWrap: "nowrap" }}>
          <Badge tone={b.tone} icon={b.icon}>
            {b.label}
          </Badge>
          <div className="gz-set-w gz-set-w--260">
            <PathInput
              size="sm"
              mono
              value={v?.[key] ?? ""}
              aria-label={label}
              onChange={(e) => v && setV({ ...v, [key]: e.target.value })}
              onBlur={(e) => {
                const p = e.target.value.trim();
                if (p) void check(role, p);
              }}
            />
          </div>
        </span>
      </SettingsRow>
    );
  };

  const orphans = info.orphans;
  const lastScan =
    orphans.last_scan_at && v.orphan_scan
      ? orphans.found > 0
        ? t("settings.storageSection.lastScanFound", {
            count: orphans.found,
            size: formatBytes(orphans.bytes),
          })
        : t("settings.storageSection.lastScanNothing")
      : "";
  const factorNum = parseFactor(factor) ?? info.settings.reserve_factor;
  const unimported = dirs.data?.unimported;

  return (
    <SettingsSection
      title={t("settings.storageSection.title")}
      description={t("settings.storageSection.description")}
      footer={
        <Button
          size="sm"
          icon="check"
          aria-label={t("settings.storageSection.save.aria")}
          disabled={busy}
          onClick={() => void save()}
        >
          {t("common.save")}
        </Button>
      }
    >
      {folder(
        "incomplete",
        t("settings.storageSection.incomplete"),
        t("settings.storageSection.incomplete.hint"),
      )}
      {folder(
        "complete",
        t("settings.storageSection.complete"),
        t("settings.storageSection.complete.hint"),
      )}
      <SettingsRow
        label={t("settings.storageSection.pause")}
        description={t("settings.storageSection.pause.hint")}
      >
        <div className="gz-set-w gz-set-w--120">
          <Input
            size="sm"
            mono
            value={threshold}
            error={errors.min_free_bytes}
            aria-label={t("settings.storageSection.pause.aria")}
            onChange={(e) => setThreshold(e.target.value)}
          />
        </div>
      </SettingsRow>
      <SettingsRow
        label={t("settings.storageSection.reserve")}
        description={t("settings.storageSection.reserve.hint", {
          factor: Math.round(factorNum * 100) / 100,
        })}
      >
        <div className="gz-set-w gz-set-w--120">
          <Input
            size="sm"
            mono
            value={factor}
            error={errors.reserve_factor}
            aria-label={t("settings.storageSection.reserve.aria")}
            onChange={(e) => setFactor(e.target.value)}
          />
        </div>
      </SettingsRow>
      <SettingsRow
        label={t("settings.storageSection.orphans")}
        description={
          <>
            {t("settings.storageSection.orphans.hint")}
            {lastScan}
            {v.orphan_scan && (
              <span style={{ display: "block", marginTop: 6 }}>
                <Checkbox
                  label={t("settings.storageSection.orphans.auto")}
                  checked={v.orphan_cleanup}
                  onChange={(e) =>
                    setV({ ...v, orphan_cleanup: e.target.checked })
                  }
                />
              </span>
            )}
          </>
        }
      >
        <Switch
          aria-label={t("settings.storageSection.orphans")}
          checked={v.orphan_scan}
          onChange={(e) => setV({ ...v, orphan_scan: e.target.checked })}
        />
      </SettingsRow>
      <SettingsRow
        label={t("settings.storageSection.unimported")}
        description={
          <>
            {t("settings.storageSection.unimported.hint")}
            {errors.unimported_after_minutes && (
              <span className="gz-set-err" style={{ display: "block" }}>
                {errors.unimported_after_minutes}
              </span>
            )}
            {unimported && unimported.jobs > 0 && (
              <span style={{ display: "block" }} data-testid="unimported-total">
                {t("settings.storageSection.unimported.total", {
                  count: unimported.jobs,
                  size: formatBytes(unimported.bytes),
                })}{" "}
                <a href="#/history?not_imported=1">
                  {t("settings.storageSection.unimported.show")}
                </a>
              </span>
            )}
          </>
        }
      >
        <div className="gz-set-w gz-set-w--120">
          <Input
            size="sm"
            mono
            inputMode="numeric"
            value={unimportedAfter}
            aria-label={t("settings.storageSection.unimported.aria")}
            onChange={(e) => setUnimportedAfter(e.target.value)}
          />
        </div>
      </SettingsRow>
      <SettingsRow
        label={t("settings.storageSection.owner")}
        description={
          <>
            {t("settings.storageSection.owner.hint")}
            {v.file_owner.trim() !== "" && !info.ownership.can_change_owner && (
              <span className="gz-set-err" style={{ display: "block" }}>
                {info.ownership.note ??
                  t("settings.storageSection.owner.cannotChange")}
              </span>
            )}
            {(errors.file_owner || errors.file_mode) && (
              <span className="gz-set-err" style={{ display: "block" }}>
                {errors.file_owner ?? errors.file_mode}
              </span>
            )}
          </>
        }
      >
        <span className="gz-set-inline" style={{ flexWrap: "nowrap" }}>
          <div className="gz-set-w gz-set-w--120">
            <Input
              size="sm"
              mono
              value={v.file_owner}
              placeholder="uid:gid"
              aria-label={t("settings.storageSection.owner.aria")}
              onChange={(e) => setV({ ...v, file_owner: e.target.value })}
            />
          </div>
          <div className="gz-set-w gz-set-w--100">
            <Input
              size="sm"
              mono
              value={v.file_mode}
              placeholder="0664"
              aria-label={t("settings.storageSection.mode.aria")}
              onChange={(e) => setV({ ...v, file_mode: e.target.value })}
            />
          </div>
        </span>
      </SettingsRow>
    </SettingsSection>
  );
}
