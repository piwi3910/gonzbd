import { useEffect, useMemo, useRef, useState } from "react";
import { api } from "../api/client.ts";
import { setInstanceName } from "../instanceName.ts";
import {
  Alert,
  Button,
  Input,
  SegmentedControl,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { usePrefs } from "../prefs/prefs.tsx";
import { LoadState, type Push } from "./common.tsx";
import { errorField, errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import { timeZones, type GeneralSettings } from "./instance.ts";
import { TimeZonePicker, ZoneClock } from "./TimeZoneField.tsx";
import { ResetSection } from "./ResetSection.tsx";
import type { SpeedMode } from "./units.ts";

const SPEED_MODES: { value: SpeedMode; label: string }[] = [
  { value: "bytes", label: "Bytes (MiB/s)" },
  { value: "bits", label: "Bits (Mbit/s)" },
];

/** The instance name, the time zone (the Scheduler's own) and the base URL. */
export function GeneralPane({ push }: { push: Push }) {
  const g = useLoad<GeneralSettings>("/api/v1/settings/general");
  const [name, setName] = useState("");
  const [zone, setZone] = useState("");
  const [useHost, setUseHost] = useState(false);
  const [base, setBase] = useState("");
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);
  const { prefs, save: savePrefs } = usePrefs();

  // The speed units are the signed-in user's own preference, not a server
  // setting: they are saved as soon as they change, whatever the role.
  async function setSpeedUnits(speed_units: SpeedMode) {
    try {
      await savePrefs({ speed_units });
      push({ tone: "good", title: "Speed units saved" });
    } catch (e) {
      push({ tone: "bad", title: "Could not save", body: errorText(e) });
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
        what="the general settings"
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
          ...(data!.base_url_provisioned ? {} : { base_url: base.trim() }),
        },
      });
      edited.current = false;
      g.set(next);
      setInstanceName(next.instance_name);
      push({
        tone: "good",
        title: "General settings saved",
        body: next.restart_required
          ? "The base URL applies after gonzbd restarts."
          : undefined,
      });
    } catch (e) {
      const f = errorField(e);
      if (f) setErrors({ [f]: errorText(e) });
      else push({ tone: "bad", title: "Could not save", body: errorText(e) });
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      {data.restart_required && (
        <Alert tone="warn" title="Restart gonzbd to apply the base URL">
          gonzbd serves under {data.base_url_running || "/"} now; the saved base
          URL is {data.base_url || "/"}.
        </Alert>
      )}
      <SettingsSection
        title="General"
        description="How this installation names itself and tells the time"
        footer={
          <Button
            size="sm"
            icon="check"
            disabled={busy}
            onClick={() => void save()}
          >
            Save general settings
          </Button>
        }
        footerNote="The base URL applies after gonzbd restarts"
      >
        <SettingsRow
          label="Instance name"
          description="Shown in the browser tab title"
        >
          <div className="gz-set-w--path">
            <Input
              size="sm"
              aria-label="Instance name"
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
          label="Time zone"
          description="The Scheduler's time zone: schedule rules, vacations and the nightly backup use it too. Applies at once"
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
              label="Current time in the time zone"
            />
          </div>
        </SettingsRow>
        <SettingsRow
          label="Use the container's host time zone"
          description={`Follow the zone of the host or container (the TZ variable, else /etc/localtime) instead of choosing one. It is ${data.host_time_zone} now`}
        >
          <Switch
            aria-label="Use the container's host time zone"
            checked={useHost}
            onChange={(e) => {
              edited.current = true;
              setUseHost(e.target.checked);
            }}
          />
        </SettingsRow>
        <SettingsRow
          label="Base URL"
          description={
            data.base_url_provisioned
              ? "Set with GONZBD_BASE_URL or the config file; change it there"
              : "The path gonzbd is served under, such as /gonzbd. Empty serves at the root. Applies after a restart"
          }
        >
          <div className="gz-set-w--path">
            <Input
              size="sm"
              mono
              aria-label="Base URL"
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
          label="Speed units"
          description="Every speed is shown and typed in bytes (KiB/s, MiB/s, GiB/s) or in bits (Kbit/s, Mbit/s, Gbit/s), whichever your line is sold in. 1 Mbit/s is 1,000,000 bits per second. Your own choice, saved as soon as you pick it"
        >
          <SegmentedControl
            aria-label="Speed units"
            options={SPEED_MODES}
            value={prefs.speed_units}
            onChange={(v) => void setSpeedUnits(v as SpeedMode)}
          />
        </SettingsRow>
      </SettingsSection>
      <ResetSection push={push} />
    </>
  );
}
