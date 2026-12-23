import { useEffect, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import { Button, Input, SettingsSection, Switch } from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import type { Push } from "./common.tsx";
import { errorField, errorText } from "./helpers.ts";

interface SeedSettings {
  seeding_enabled?: boolean;
  seed_ratio_limit?: number;
  seed_minutes_limit?: number;
}

/** Whether finished torrents seed, and when they stop (GONZBD-229). A category can set its own limits. */
export function SeedingSection({ push }: { push: Push }) {
  const [on, setOn] = useState<boolean | null>(null);
  const [ratio, setRatio] = useState("1");
  const [minutes, setMinutes] = useState("0");
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [unavailable, setUnavailable] = useState(false);

  useEffect(() => {
    api<SeedSettings>("/api/v1/settings/downloads").then(
      (s) => {
        setOn(s.seeding_enabled ?? true);
        setRatio(String(s.seed_ratio_limit ?? 1));
        setMinutes(String(s.seed_minutes_limit ?? 0));
      },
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
    const errs: Record<string, string> = {};
    const r = ratio.trim();
    if (r === "" || !(Number(r) >= 0 && Number(r) <= 1000))
      errs.seed_ratio_limit = t("settings.downloadsPane.seeding.ratioError");
    const m = minutes.trim();
    if (!/^\d+$/.test(m))
      errs.seed_minutes_limit = t(
        "settings.downloadsPane.seeding.minutesError",
      );
    setErrors(errs);
    if (Object.keys(errs).length > 0) return;
    try {
      await api("/api/v1/settings/downloads", {
        method: "PUT",
        body: {
          seeding_enabled: on ?? true,
          seed_ratio_limit: Number(r),
          seed_minutes_limit: Number(m),
        },
      });
      push({ tone: "good", title: t("settings.downloadsPane.seeding.saved") });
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

  if (unavailable) return null;
  return (
    <SettingsSection
      title={t("settings.downloadsPane.seeding.title")}
      description={t("settings.downloadsPane.seeding.description")}
      form
      footer={
        <Button
          size="sm"
          icon="check"
          disabled={on === null}
          onClick={() => void save()}
        >
          {t("settings.downloadsPane.seeding.save")}
        </Button>
      }
    >
      <div
        className="gz-set-grid"
        role="form"
        aria-label={t("settings.downloadsPane.seeding.title")}
      >
        <Switch
          label={t("settings.downloadsPane.seeding.enabled")}
          hint={t("settings.downloadsPane.seeding.enabled.hint")}
          checked={on ?? true}
          disabled={on === null}
          onChange={(e) => setOn(e.target.checked)}
        />
        <Input
          label={t("settings.downloadsPane.seeding.ratio")}
          mono
          inputMode="decimal"
          value={ratio}
          disabled={on === null}
          error={errors.seed_ratio_limit}
          hint={
            errors.seed_ratio_limit
              ? undefined
              : t("settings.downloadsPane.seeding.ratio.hint")
          }
          onChange={(e) => setRatio(e.target.value)}
        />
        <Input
          label={t("settings.downloadsPane.seeding.minutes")}
          mono
          inputMode="numeric"
          value={minutes}
          disabled={on === null}
          error={errors.seed_minutes_limit}
          hint={
            errors.seed_minutes_limit
              ? undefined
              : t("settings.downloadsPane.seeding.minutes.hint")
          }
          onChange={(e) => setMinutes(e.target.value)}
        />
      </div>
    </SettingsSection>
  );
}
