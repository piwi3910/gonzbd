import { useEffect, useMemo, useRef, useState } from "react";
import { api } from "../api/client.ts";
import { setInstanceName } from "../instanceName.ts";
import {
  Alert,
  Button,
  Input,
  SegmentedControl,
  Select,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { AUTO, LANGUAGES, t } from "../i18n/index.ts";
import { usePrefs } from "../prefs/prefs.tsx";
import { LoadState, type Push } from "./common.tsx";
import { errorField, errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import { timeZones, type GeneralSettings } from "./instance.ts";
import { TimeZonePicker, ZoneClock } from "./TimeZoneField.tsx";
import { ResetSection } from "./ResetSection.tsx";
import type { SpeedMode } from "./units.ts";

const speedModes = (): { value: SpeedMode; label: string }[] => [
  { value: "bytes", label: t("settings.general.speedUnits.bytes") },
  { value: "bits", label: t("settings.general.speedUnits.bits") },
];

/** The instance name, the time zone (the Scheduler's own) and the base URL. */
export function GeneralPane({ push }: { push: Push }) {
  const g = useLoad<GeneralSettings>("/api/v1/settings/general");
  const [name, setName] = useState("");
  const [zone, setZone] = useState("");
  const [useHost, setUseHost] = useState(false);
  const [base, setBase] = useState("");
  const [startPaused, setStartPaused] = useState(false);
  const [allowUnsigned, setAllowUnsigned] = useState(false);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);
  const { prefs, save: savePrefs } = usePrefs();

  // The speed units are the signed-in user's own preference, not a server
  // setting: they are saved as soon as they change, whatever the role.
  async function setSpeedUnits(speed_units: SpeedMode) {
    try {
      await savePrefs({ speed_units });
      push({ tone: "good", title: t("settings.general.speedUnits.saved") });
    } catch (e) {
      push({
        tone: "bad",
        title: t("common.couldNotSave"),
        body: errorText(e),
      });
    }
  }

  // The language is the user's own preference too, saved as soon as it is picked.
  async function setLanguage(language: string) {
    try {
      await savePrefs({ language });
      push({ tone: "good", title: t("settings.general.language.saved") });
    } catch (e) {
      push({
        tone: "bad",
        title: t("common.couldNotSave"),
        body: errorText(e),
      });
    }
  }

  const data = g.data;
  // Unsaved edits survive a reload of the data (an event stream reconnect
  // refetches it); the fields follow the server again after a save.
  const edited = useRef(false);
  useEffect(() => {
    if (!data || edited.current) return;
    setName(data.instance_name);
    setZone(data.chosen_time_zone ?? data.time_zone);
    setUseHost(data.use_host ?? false);
    setBase(data.base_url);
    setStartPaused(data.start_paused_default ?? false);
    setAllowUnsigned(data.allow_unsigned_plugins ?? false);
  }, [data]);
  const zones = useMemo(
    () => timeZones(data?.chosen_time_zone ?? data?.time_zone ?? ""),
    [data],
  );

  if (!data) {
    return (
      <LoadState
        loading={g.loading}
        error={g.error}
        onRetry={g.reload}
        what={t("settings.general.what")}
      />
    );
  }

  async function save() {
    setErrors({});
    setBusy(true);
    try {
      const next = await api<GeneralSettings>("/api/v1/settings/general", {
        method: "PUT",
        body: {
          instance_name: name,
          time_zone: zone,
          use_host: useHost,
          start_paused_default: startPaused,
          allow_unsigned_plugins: allowUnsigned,
          ...(data!.base_url_provisioned ? {} : { base_url: base.trim() }),
        },
      });
      edited.current = false;
      g.set(next);
      setInstanceName(next.instance_name);
      push({
        tone: "good",
        title: t("settings.general.saved"),
        body: next.restart_required
          ? t("settings.general.baseUrlRestart")
          : undefined,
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
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      {data.restart_required && (
        <Alert tone="warn" title={t("settings.general.restartTitle")}>
          {t("settings.general.restartBody", {
            running: data.base_url_running || "/",
            saved: data.base_url || "/",
          })}
        </Alert>
      )}
      <SettingsSection
        title={t("settings.general.title")}
        description={t("settings.general.description")}
        footer={
          <Button
            size="sm"
            icon="check"
            disabled={busy}
            onClick={() => void save()}
          >
            {t("settings.general.save")}
          </Button>
        }
        footerNote={t("settings.general.baseUrlRestart")}
      >
        <SettingsRow
          label={t("settings.general.instanceName")}
          description={t("settings.general.instanceName.hint")}
        >
          <div className="gz-set-w--path">
            <Input
              size="sm"
              aria-label={t("settings.general.instanceName")}
              value={name}
              maxLength={60}
              error={errors.instance_name}
              onChange={(e) => {
                edited.current = true;
                setName(e.target.value);
              }}
            />
          </div>
        </SettingsRow>
        <SettingsRow
          label={t("settings.general.timeZone")}
          description={t("settings.general.timeZone.hint")}
        >
          <div className="gz-tz-row">
            <TimeZonePicker
              value={useHost ? data.host_time_zone : zone}
              zones={zones}
              disabled={useHost}
              error={errors.time_zone}
              onChange={(z) => {
                edited.current = true;
                setZone(z);
              }}
            />
            <ZoneClock
              zone={useHost ? data.host_time_zone : zone}
              label={t("settings.general.timeZone.now")}
            />
          </div>
        </SettingsRow>
        <SettingsRow
          label={t("settings.general.useHost")}
          description={t("settings.general.useHost.hint", {
            zone: data.host_time_zone,
          })}
        >
          <Switch
            aria-label={t("settings.general.useHost")}
            checked={useHost}
            onChange={(e) => {
              edited.current = true;
              setUseHost(e.target.checked);
            }}
          />
        </SettingsRow>
        <SettingsRow
          label={t("settings.general.startPaused")}
          description={t("settings.general.startPaused.hint")}
        >
          <Switch
            aria-label={t("settings.general.startPaused")}
            checked={startPaused}
            onChange={(e) => {
              edited.current = true;
              setStartPaused(e.target.checked);
            }}
          />
        </SettingsRow>
        <SettingsRow
          label={t("settings.general.allowUnsignedPlugins")}
          description={t("settings.general.allowUnsignedPlugins.hint")}
        >
          <Switch
            aria-label={t("settings.general.allowUnsignedPlugins")}
            checked={allowUnsigned}
            onChange={(e) => {
              edited.current = true;
              setAllowUnsigned(e.target.checked);
            }}
          />
        </SettingsRow>
        <SettingsRow
          label={t("settings.general.baseUrl")}
          description={
            data.base_url_provisioned
              ? t("settings.general.baseUrl.provisioned")
              : t("settings.general.baseUrl.hint")
          }
        >
          <div className="gz-set-w--path">
            <Input
              size="sm"
              mono
              aria-label={t("settings.general.baseUrl")}
              value={base}
              placeholder="/"
              disabled={data.base_url_provisioned}
              error={errors.base_url}
              onChange={(e) => {
                edited.current = true;
                setBase(e.target.value);
              }}
            />
          </div>
        </SettingsRow>
        <SettingsRow
          label={t("settings.general.speedUnits")}
          description={t("settings.general.speedUnits.hint")}
        >
          <SegmentedControl
            aria-label={t("settings.general.speedUnits")}
            options={speedModes()}
            value={prefs.speed_units}
            onChange={(v) => void setSpeedUnits(v as SpeedMode)}
          />
        </SettingsRow>
        <SettingsRow
          label={t("settings.general.language")}
          description={t("settings.general.language.hint")}
        >
          <Select
            size="sm"
            aria-label={t("settings.general.language")}
            value={prefs.language}
            options={[
              { value: AUTO, label: t("settings.general.language.auto") },
              ...LANGUAGES.map((l) => ({ value: l.code, label: l.name })),
            ]}
            onChange={(e) => void setLanguage(e.target.value)}
          />
        </SettingsRow>
      </SettingsSection>
      <ResetSection push={push} />
    </>
  );
}
