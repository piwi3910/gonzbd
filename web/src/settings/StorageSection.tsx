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
  if (!c || c === "pending")
    return { tone: "neutral", icon: "loader", label: "Checking" };
  if (!c.exists) return { tone: "bad", icon: "circle-x", label: "Missing" };
  if (!c.is_dir)
    return { tone: "bad", icon: "circle-x", label: "Not a folder" };
  if (!c.writable)
    return { tone: "bad", icon: "circle-x", label: "Not writable" };
  return { tone: "good", icon: "check", label: "Writable" };
}

/** "Writable · 3.1 TB free · same disk as complete" under a folder field. */
export function checkHint(
  c: StorageCheck,
  other: "incomplete" | "complete" | null,
): string {
  if (c.error) return c.error;
  const parts = [checkBadge(c).label];
  if (c.free_bytes !== undefined)
    parts.push(`${formatBytes(c.free_bytes)} free`);
  const same =
    other === "complete"
      ? c.same_filesystem_as_complete
      : other === "incomplete"
        ? c.same_filesystem_as_incomplete
        : null;
  if (same !== null && other)
    parts.push(`${same ? "same" : "different"} disk as ${other}`);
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
  const dirs = useLoad<{ dirs: StorageDir[] }>("/api/v1/storage");
  const [v, setV] = useState<StorageSettings | null>(null);
  const [threshold, setThreshold] = useState("");
  const [factor, setFactor] = useState("");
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
    void check("incomplete", data.incomplete_dir);
    void check("complete", data.complete_dir);
  }, [data, check]);

  if (!v || !reply.data) {
    return (
      <LoadState
        loading={reply.loading}
        error={reply.error}
        onRetry={reply.reload}
        what="the storage settings"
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
    const t = parseThreshold(threshold);
    const f = parseFactor(factor);
    const errs: Record<string, string> = {};
    if (!t)
      errs.min_free_bytes =
        "Enter a share such as 8% or a size such as 20 GB, or Off.";
    if (f === null || f < 1 || f > 10)
      errs.reserve_factor = "Enter a factor from 1 to 10, for example 1.1.";
    setErrors(errs);
    if (!t || f === null || Object.keys(errs).length > 0) return;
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
            : { min_free_bytes: t.bytes, min_free_percent: t.percent }),
          reserve_factor: f,
          orphan_scan: v.orphan_scan,
          orphan_cleanup: v.orphan_scan && v.orphan_cleanup,
          file_owner: v.file_owner.trim(),
          file_mode: v.file_mode.trim(),
        },
      });
      reply.set(next);
      dirs.reload();
      push({ tone: "good", title: "Storage settings saved" });
      for (const w of next.warnings ?? [])
        push({ tone: "warn", title: "Saved, with a note", body: w });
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
      } else push({ tone: "bad", title: "Could not save", body: errorText(e) });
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
          ? "Same disk: finished jobs are moved into place"
          : "Different disk: finished jobs are copied, checked, then published";
    const running =
      role === "incomplete" && info.previous_incomplete.length > 0
        ? `Running jobs keep ${info.previous_incomplete.join(", ")} until they finish`
        : "";
    return (
      <SettingsRow
        label={label}
        description={
          <>
            {desc}
            {role === "incomplete" && low && (
              <span className="gz-set-err" style={{ display: "block" }}>
                Below the minimum: running downloads wait for space.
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
        ? ` Last scan found ${orphans.found} ${orphans.found === 1 ? "item" : "items"}, ${formatBytes(orphans.bytes)}.`
        : " Last scan found nothing."
      : "";
  const factorNum = parseFactor(factor) ?? info.settings.reserve_factor;

  return (
    <SettingsSection
      title="Storage"
      description="Each folder is checked for permissions and free space when you save"
      footer={
        <Button
          size="sm"
          icon="check"
          aria-label="Save storage"
          disabled={busy}
          onClick={() => void save()}
        >
          Save
        </Button>
      }
    >
      {folder(
        "incomplete",
        "Incomplete folder",
        "Partial downloads and par2 work",
      )}
      {folder("complete", "Complete folder", "Finished downloads")}
      <SettingsRow
        label="Pause intake below"
        description="On the incomplete folder; jobs wait instead of failing"
      >
        <div className="gz-set-w gz-set-w--120">
          <Input
            size="sm"
            mono
            value={threshold}
            error={errors.min_free_bytes}
            aria-label="Pause threshold"
            onChange={(e) => setThreshold(e.target.value)}
          />
        </div>
      </SettingsRow>
      <SettingsRow
        label="Reserve for extraction"
        description={`Estimated from archive sizes; unknown sizes count as ${Math.round(factorNum * 100) / 100}×`}
      >
        <div className="gz-set-w gz-set-w--120">
          <Input
            size="sm"
            mono
            value={factor}
            error={errors.reserve_factor}
            aria-label="Extraction reserve"
            onChange={(e) => setFactor(e.target.value)}
          />
        </div>
      </SettingsRow>
      <SettingsRow
        label="Clean up orphaned files"
        description={
          <>
            Files no job owns, checked weekly; shown before removal
            {lastScan}
            {v.orphan_scan && (
              <span style={{ display: "block", marginTop: 6 }}>
                <Checkbox
                  label="Remove what the scan finds without asking"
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
          aria-label="Clean up orphaned files"
          checked={v.orphan_scan}
          onChange={(e) => setV({ ...v, orphan_scan: e.target.checked })}
        />
      </SettingsRow>
      <SettingsRow
        label="File ownership"
        description={
          <>
            Owner and mode for published files
            {v.file_owner.trim() !== "" && !info.ownership.can_change_owner && (
              <span className="gz-set-err" style={{ display: "block" }}>
                {info.ownership.note ??
                  "The owner cannot be changed by this process; only the mode is applied."}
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
              aria-label="File owner"
              onChange={(e) => setV({ ...v, file_owner: e.target.value })}
            />
          </div>
          <div className="gz-set-w gz-set-w--100">
            <Input
              size="sm"
              mono
              value={v.file_mode}
              placeholder="0664"
              aria-label="File mode"
              onChange={(e) => setV({ ...v, file_mode: e.target.value })}
            />
          </div>
        </span>
      </SettingsRow>
    </SettingsSection>
  );
}
