import { t } from "../i18n/index.ts";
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

function lastScanText(s: WatchSettings["last_scan"]): string {
  if (!s) return t("settings.watchSection.lastScan.never");
  const time = formatClock(s.at);
  return s.failed > 0
    ? t("settings.watchSection.lastScan.addedRejected", {
        added: s.added,
        time,
        failed: s.failed,
      })
    : t("settings.watchSection.lastScan.added", { added: s.added, time });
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
        what={t("settings.watchSection.what")}
      />
    );
  }

  async function save() {
    const n = Number(interval);
    if (!/^\d+$/.test(interval.trim()) || n < 1 || n > 3600) {
      setErrors({ interval: t("settings.watchSection.intervalRule") });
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
        title: next.path
          ? t("settings.watchSection.saved")
          : t("settings.watchSection.turnedOff"),
      });
    } catch (e) {
      const f = errorField(e);
      if (f) setErrors({ [f]: errorText(e) });
      else {
        push({
          tone: "bad",
          title: t("common.couldNotSave"),
          body: errorText(e),
        });
      }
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
        title: t("settings.watchSection.scan.added", { count: r.added }),
        body:
          r.failed > 0
            ? t("settings.watchSection.scan.failed", { count: r.failed })
            : "",
      });
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.watchSection.scan.error"),
        body: errorText(e),
      });
    } finally {
      setBusy(false);
    }
  }

  return (
    <SettingsSection
      title={t("settings.watchSection.title")}
      description={t("settings.watchSection.description")}
      footer={
        <Button
          size="sm"
          icon="check"
          aria-label={t("settings.watchSection.save.aria")}
          disabled={busy}
          onClick={() => void save()}
        >
          {t("common.save")}
        </Button>
      }
      footerNote={
        data.source === "config"
          ? t("settings.watchSection.fromConfig")
          : undefined
      }
    >
      <SettingsRow
        label={t("settings.watchSection.folder")}
        description={t("settings.watchSection.folder.hint", {
          seconds: data.interval_seconds,
        })}
      >
        <div className="gz-set-w--path">
          <PathInput
            size="sm"
            mono
            value={path}
            placeholder="/watch"
            error={errors.path}
            aria-label={t("settings.watchSection.folder.aria")}
            onChange={(e) => setPath(e.target.value)}
          />
        </div>
      </SettingsRow>
      <SettingsRow
        label={t("settings.watchSection.interval")}
        description={t("settings.watchSection.interval.hint")}
      >
        <div className="gz-set-w gz-set-w--120">
          <Input
            size="sm"
            mono
            inputMode="numeric"
            value={interval}
            error={errors.interval}
            aria-label={t("settings.watchSection.interval.aria")}
            onChange={(e) => setIntervalText(e.target.value)}
          />
        </div>
      </SettingsRow>
      <SettingsRow
        label={t("settings.watchSection.sub")}
        description={t("settings.watchSection.sub.hint")}
      >
        <Switch
          checked={sub}
          aria-label={t("settings.watchSection.sub")}
          onChange={(e) => setSub(e.target.checked)}
        />
      </SettingsRow>
      <SettingsRow
        label={t("settings.watchSection.lastScan")}
        description={lastScanText(data.last_scan)}
      >
        <Button
          variant="secondary"
          size="sm"
          icon="refresh-cw"
          disabled={busy || !data.enabled}
          onClick={() => void scan()}
        >
          {t("settings.watchSection.scanNow")}
        </Button>
      </SettingsRow>
    </SettingsSection>
  );
}
