import { useEffect, useMemo, useRef, useState } from "react";
import { api } from "../api/client.ts";
import { setInstanceName } from "../instanceName.ts";
import {
  Alert,
  Button,
  Input,
  Select,
  SettingsRow,
  SettingsSection,
} from "../ds/index.ts";
import { LoadState, type Push } from "./common.tsx";
import { errorField, errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import { timeZones, type GeneralSettings } from "./instance.ts";

/** The instance name, the time zone (the Scheduler's own) and the base URL. */
export function GeneralPane({ push }: { push: Push }) {
  const g = useLoad<GeneralSettings>("/api/v1/settings/general");
  const [name, setName] = useState("");
  const [zone, setZone] = useState("");
  const [base, setBase] = useState("");
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);

  const data = g.data;
  // Unsaved edits survive a reload of the data (an event stream reconnect
  // refetches it); the fields follow the server again after a save.
  const edited = useRef(false);
  useEffect(() => {
    if (!data || edited.current) return;
    setName(data.instance_name);
    setZone(data.time_zone);
    setBase(data.base_url);
  }, [data]);
  const zones = useMemo(() => timeZones(data?.time_zone ?? ""), [data]);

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
          description="The Scheduler's time zone: schedule rules and vacations use it too"
        >
          <div className="gz-set-w--path">
            <Select
              size="sm"
              aria-label="Time zone"
              value={zone}
              options={zones}
              error={errors.time_zone}
              onChange={(e) => {
                edited.current = true;
                setZone(e.target.value);
              }}
            />
          </div>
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
      </SettingsSection>
    </>
  );
}
