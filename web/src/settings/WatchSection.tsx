import { useEffect, useState } from "react";
import { api } from "../api/client.ts";
import {
  Button,
  Input,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { formatClock } from "../format.ts";
import { type Push, LoadState } from "./common.tsx";
import { errorField, errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import { PathInput } from "../ui/PathInput.tsx";

export interface WatchSettings {
  path: string;
  source: "config" | "settings" | "";
  interval_seconds: number;
  category_from_subfolder: boolean;
  enabled: boolean;
  last_scan: { at: string; added: number; failed: number } | null;
}

const files = (n: number) => `${n} ${n === 1 ? "file" : "files"}`;

function lastScanText(s: WatchSettings["last_scan"]): string {
  if (!s) return "Not scanned yet";
  const failed = s.failed > 0 ? `, ${files(s.failed)} rejected` : "";
  return `${files(s.added)} added at ${formatClock(s.at)}${failed}`;
}

/** The watched folder: where NZB files are dropped, how often it is scanned. */
export function WatchSection({ push }: { push: Push }) {
  const w = useLoad<WatchSettings>("/api/v1/settings/watch");
  const [path, setPath] = useState("");
  const [interval, setIntervalText] = useState("10");
  const [sub, setSub] = useState(true);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);

  const data = w.data;
  useEffect(() => {
    if (!data) return;
    setPath(data.path);
    setIntervalText(String(data.interval_seconds));
    setSub(data.category_from_subfolder);
  }, [data]);

  if (!data) {
    return (
      <LoadState
        loading={w.loading}
        error={w.error}
        onRetry={w.reload}
        what="the watched folder"
      />
    );
  }

  async function save() {
    const n = Number(interval);
    if (!/^\d+$/.test(interval.trim()) || n < 1 || n > 3600) {
      setErrors({ interval: "Enter whole seconds from 1 to 3600." });
      return;
    }
    setErrors({});
    setBusy(true);
    try {
      const next = await api<WatchSettings>("/api/v1/settings/watch", {
        method: "PUT",
        body: {
          path: path.trim(),
          interval_seconds: n,
          category_from_subfolder: sub,
        },
      });
      w.set(next);
      push({
        tone: "good",
        title: next.path ? "Watched folder saved" : "Watched folder turned off",
      });
    } catch (e) {
      const f = errorField(e);
      if (f) setErrors({ [f]: errorText(e) });
      else push({ tone: "bad", title: "Could not save", body: errorText(e) });
    } finally {
      setBusy(false);
    }
  }

  async function scan() {
    setBusy(true);
    try {
      const r = await api<{ at: string; added: number; failed: number }>(
        "/api/v1/watch/scan",
        { method: "POST" },
      );
      w.set({ ...data!, last_scan: r });
      push({
        tone: r.failed > 0 ? "warn" : "good",
        title: `${files(r.added)} added`,
        body: r.failed > 0 ? `${files(r.failed)} could not be added.` : "",
      });
    } catch (e) {
      push({ tone: "bad", title: "The scan failed", body: errorText(e) });
    } finally {
      setBusy(false);
    }
  }

  return (
    <SettingsSection
      title="Watched folder"
      description="NZB files dropped here are added and then moved to processed/"
      footer={
        <Button
          size="sm"
          icon="check"
          aria-label="Save watched folder"
          disabled={busy}
          onClick={() => void save()}
        >
          Save
        </Button>
      }
      footerNote={
        data.source === "config"
          ? "The folder comes from the container configuration until you save one here"
          : undefined
      }
    >
      <SettingsRow
        label="Folder"
        description={`Scanned every ${data.interval_seconds} s. Leave empty to turn watching off`}
      >
        <div className="gz-set-w--path">
          <PathInput
            size="sm"
            mono
            value={path}
            placeholder="/watch"
            error={errors.path}
            aria-label="Watched folder"
            onChange={(e) => setPath(e.target.value)}
          />
        </div>
      </SettingsRow>
      <SettingsRow
        label="Scan interval"
        description="Seconds between scans, 1 to 3600"
      >
        <div className="gz-set-w gz-set-w--120">
          <Input
            size="sm"
            mono
            inputMode="numeric"
            value={interval}
            error={errors.interval}
            aria-label="Scan interval in seconds"
            onChange={(e) => setIntervalText(e.target.value)}
          />
        </div>
      </SettingsRow>
      <SettingsRow
        label="Category from subfolder"
        description="/watch/tv/x.nzb goes to the tv category"
      >
        <Switch
          checked={sub}
          aria-label="Category from subfolder"
          onChange={(e) => setSub(e.target.checked)}
        />
      </SettingsRow>
      <SettingsRow label="Last scan" description={lastScanText(data.last_scan)}>
        <Button
          variant="secondary"
          size="sm"
          icon="refresh-cw"
          disabled={busy || !data.enabled}
          onClick={() => void scan()}
        >
          Scan now
        </Button>
      </SettingsRow>
    </SettingsSection>
  );
}
