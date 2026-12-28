import { useEffect, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import {
  Button,
  Input,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import type { Push } from "./common.tsx";
import { errorField, errorText } from "./helpers.ts";

/** The settings of the Usenet page that are not about a server: what happens to a job whose articles are gone, and how long a new post is waited for. */
export function FailHopelessSection({ push }: { push: Push }) {
  const [on, setOn] = useState<boolean | null>(null);
  const [busy, setBusy] = useState(false);
  const [unavailable, setUnavailable] = useState(false);

  useEffect(() => {
    api<{ fail_hopeless_jobs?: boolean }>("/api/v1/settings/downloads").then(
      (s) => setOn(s.fail_hopeless_jobs ?? true),
      (e: unknown) => {
        if (e instanceof ApiError && (e.status === 404 || e.status === 501))
          setUnavailable(true);
        else
          push({
            tone: "bad",
            title: t("settings.downloadsPane.couldNotLoad"),
            body: errorText(e),
          });
      },
    );
  }, [push]);

  async function toggle(next: boolean) {
    setBusy(true);
    try {
      await api("/api/v1/settings/downloads", {
        method: "PUT",
        body: { fail_hopeless_jobs: next },
      });
      setOn(next);
      push({ tone: "good", title: t("settings.downloadsPane.hopelessSaved") });
    } catch (e) {
      push({
        tone: "bad",
        title: t("common.couldNotSave"),
        body: errorText(e),
      });
    } finally {
      setBusy(false);
    }
  }

  if (unavailable) return null;
  return (
    <SettingsSection
      title={t("settings.downloadsPane.hopeless.title")}
      description={t("settings.downloadsPane.hopeless.description")}
    >
      <SettingsRow
        label={t("settings.downloadsPane.hopeless")}
        description={t("settings.downloadsPane.hopeless.hint")}
      >
        <Switch
          aria-label={t("settings.downloadsPane.hopeless")}
          checked={on ?? true}
          disabled={on === null || busy}
          onChange={(e) => void toggle(e.target.checked)}
        />
      </SettingsRow>
    </SettingsSection>
  );
}

export function PropagationSection({ push }: { push: Push }) {
  const [minutes, setMinutes] = useState<string | null>(null);
  const [error, setError] = useState("");
  const [unavailable, setUnavailable] = useState(false);

  useEffect(() => {
    api<{ propagation_delay_minutes?: number }>(
      "/api/v1/settings/downloads",
    ).then(
      (s) => setMinutes(String(s.propagation_delay_minutes ?? 0)),
      (e: unknown) => {
        if (e instanceof ApiError && (e.status === 404 || e.status === 501))
          setUnavailable(true);
        else
          push({
            tone: "bad",
            title: t("settings.downloadsPane.couldNotLoad"),
            body: errorText(e),
          });
      },
    );
  }, [push]);

  async function save() {
    const raw = (minutes ?? "").trim();
    if (!/^\d+$/.test(raw) || Number(raw) > 1440) {
      setError(t("settings.downloadsPane.delayError"));
      return;
    }
    setError("");
    try {
      await api("/api/v1/settings/downloads", {
        method: "PUT",
        body: { propagation_delay_minutes: Number(raw) },
      });
      push({
        tone: "good",
        title:
          Number(raw) === 0
            ? t("settings.downloadsPane.delayOff")
            : t("settings.downloadsPane.delaySaved"),
      });
    } catch (e) {
      if (errorField(e) || e instanceof ApiError) setError(errorText(e));
      else
        push({
          tone: "bad",
          title: t("common.couldNotSave"),
          body: errorText(e),
        });
    }
  }

  if (unavailable) return null;
  return (
    <SettingsSection
      title={t("settings.downloadsPane.delay.title")}
      description={t("settings.downloadsPane.delay.description")}
      footer={
        <Button
          size="sm"
          icon="check"
          disabled={minutes === null}
          onClick={() => void save()}
        >
          {t("settings.downloadsPane.delay.save")}
        </Button>
      }
    >
      <SettingsRow
        label={t("settings.downloadsPane.delay")}
        description={t("settings.downloadsPane.delay.hint")}
      >
        <div className="gz-set-w gz-set-w--120">
          <Input
            size="sm"
            mono
            inputMode="numeric"
            aria-label={t("settings.downloadsPane.delay")}
            disabled={minutes === null}
            value={minutes ?? ""}
            error={error}
            onChange={(e) => setMinutes(e.target.value)}
          />
        </div>
      </SettingsRow>
    </SettingsSection>
  );
}
