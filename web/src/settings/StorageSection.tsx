import { useCallback, useEffect, useState } from "react";
import { api } from "../api/client.ts";
import {
  Badge,
  Button,
  Input,
  SettingsRow,
  SettingsSection,
} from "../ds/index.ts";
import { formatBytes } from "../format.ts";
import { LoadState } from "./common.tsx";
import { errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";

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

const ROLE: Record<string, { label: string; what: string }> = {
  state: {
    label: "State folder",
    what: "Settings, queue and history database",
  },
  temp: { label: "Temporary folder", what: "Scratch space for workers" },
  incomplete: {
    label: "Incomplete folder",
    what: "Partial downloads and par2 work",
  },
  complete: {
    label: "Complete folder",
    what: "Finished downloads",
  },
};

/** The managed folders, checked for permissions and free space. */
export function StorageSection() {
  const dirs = useLoad<{ dirs: StorageDir[] }>("/api/v1/storage");
  const [checks, setChecks] = useState<
    Record<string, StorageCheck | "pending">
  >({});
  const list = dirs.data?.dirs;

  const run = useCallback(async (all: StorageDir[]) => {
    setChecks(Object.fromEntries(all.map((d) => [d.role, "pending" as const])));
    await Promise.all(
      all.map(async (d) => {
        try {
          const c = await checkPath(d.path);
          setChecks((s) => ({ ...s, [d.role]: c }));
        } catch (e) {
          setChecks((s) => ({
            ...s,
            [d.role]: {
              path: d.path,
              exists: false,
              is_dir: false,
              writable: false,
              same_filesystem_as_incomplete: null,
              same_filesystem_as_complete: null,
              error: errorText(e),
            },
          }));
        }
      }),
    );
  }, []);

  useEffect(() => {
    if (list) void run(list);
  }, [list, run]);

  if (!list)
    return (
      <LoadState
        loading={dirs.loading}
        error={dirs.error}
        onRetry={dirs.reload}
        what="the storage folders"
      />
    );

  const incomplete = list.find((d) => d.role === "incomplete");
  return (
    <SettingsSection
      title="Storage"
      description="Each folder is checked for permissions and free space when you open this page"
      footer={
        <Button
          variant="secondary"
          size="sm"
          icon="refresh-cw"
          onClick={() => {
            dirs.reload();
          }}
        >
          Check again
        </Button>
      }
      footerNote="Folders are set in the container configuration; map them to storage Sonarr and Radarr can also read"
    >
      {list.map((d) => {
        const c = checks[d.role];
        const b = checkBadge(c);
        const info = ROLE[d.role];
        const low =
          d.free_bytes !== undefined &&
          d.min_free_bytes > 0 &&
          d.free_bytes < d.min_free_bytes;
        const same =
          d.role === "complete" && c && c !== "pending"
            ? c.same_filesystem_as_incomplete
            : null;
        const desc = [
          info?.what,
          same === null
            ? ""
            : same
              ? "same disk as incomplete: finished jobs are moved into place"
              : "different disk: finished jobs are copied, checked, then published",
          d.free_bytes !== undefined ? `${formatBytes(d.free_bytes)} free` : "",
        ]
          .filter(Boolean)
          .join(" · ");
        return (
          <SettingsRow
            key={d.role}
            label={info?.label ?? d.role}
            description={
              <>
                {desc}
                {low && (
                  <span className="gz-set-err" style={{ display: "block" }}>
                    Below the minimum: running downloads wait for space.
                  </span>
                )}
                {d.error && (
                  <span className="gz-set-err" style={{ display: "block" }}>
                    {d.error}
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
                <Input
                  size="sm"
                  mono
                  readOnly
                  value={d.path}
                  aria-label={info?.label ?? d.role}
                />
              </div>
            </span>
          </SettingsRow>
        );
      })}
      {incomplete && (
        <SettingsRow
          label="Pause intake below"
          description="Free space on the incomplete folder; jobs wait instead of failing"
        >
          <div className="gz-set-w gz-set-w--120">
            <Input
              size="sm"
              mono
              readOnly
              value={
                incomplete.min_free_bytes > 0
                  ? formatBytes(incomplete.min_free_bytes)
                  : "Not set"
              }
              aria-label="Pause threshold"
            />
          </div>
        </SettingsRow>
      )}
    </SettingsSection>
  );
}
