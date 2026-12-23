import { t } from "../i18n/index.ts";
import { useEffect, useRef, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import type { Retention, Status } from "../api/types.ts";
import {
  Button,
  Input,
  Select,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { useLive } from "../events/useEventStream.ts";
import type { Push } from "./common.tsx";
import { errorField, errorText } from "./helpers.ts";
import { useSpeedMode } from "../format.ts";
import { DebridSection } from "./DebridSection.tsx";
import { SpeedLimitsSection } from "./SpeedLimitsSection.tsx";
import { SeedingSection } from "./SeedingSection.tsx";
import { WebFilesSection } from "./WebFilesSection.tsx";
import { TorrentNetworkSection } from "./TorrentNetworkSection.tsx";
import { RemoteSourcesSection } from "./RemoteSourcesSection.tsx";
import {
  DEFAULT_UNIT,
  joinSpeed,
  speedUnitLabels,
  splitSpeed,
  type SpeedUnit,
} from "./units.ts";

function BandwidthSection({ push }: { push: Push }) {
  const [amount, setAmount] = useState<string | null>(null);
  const mode = useSpeedMode();
  const modeRef = useRef(mode);
  modeRef.current = mode;
  const [unit, setUnit] = useState<SpeedUnit>(DEFAULT_UNIT[mode]);
  const [error, setError] = useState("");
  const [edited, setEdited] = useState(false);
  // The limit as the server has it, in bytes per second, so a change of the
  // speed unit setting can show it again in the new unit.
  const [limit, setLimit] = useState<number | null>(null);

  const [seenMode, setSeenMode] = useState(mode);
  if (mode !== seenMode) {
    setSeenMode(mode);
    if (edited) {
      // Typed but unsaved: keep the number and move to the new unit's default.
      setUnit(DEFAULT_UNIT[mode]);
    } else if (limit !== null) {
      const p = splitSpeed(limit, mode);
      setAmount(p.amount);
      setUnit(p.unit);
    }
  }

  // Another client (or a schedule) changing the limit arrives on the "status"
  // topic; it must not overwrite what the user is typing.
  const pushed = useLive().stream.status;
  const [seen, setSeen] = useState(pushed);
  if (pushed !== seen) {
    setSeen(pushed);
    if (pushed) setLimit(pushed.bandwidth_limit);
    if (pushed && !edited) {
      const p = splitSpeed(pushed.bandwidth_limit, mode);
      setAmount(p.amount);
      setUnit(p.unit);
    }
  }

  useEffect(() => {
    api<Status>("/api/v1/status").then(
      (s) => {
        setLimit(s.bandwidth_limit);
        const p = splitSpeed(s.bandwidth_limit, modeRef.current);
        setAmount(p.amount);
        setUnit(p.unit);
      },
      (e: unknown) =>
        push({
          tone: "bad",
          title: t("settings.downloadsPane.couldNotLoadLimit"),
          body: errorText(e),
        }),
    );
  }, [push]);

  async function save() {
    const bytes = joinSpeed(amount ?? "", unit);
    if (bytes === null) {
      setError(t("settings.downloadsPane.limitError"));
      return;
    }
    setError("");
    try {
      await api("/api/v1/status", {
        method: "PUT",
        body: { bandwidth_limit: bytes },
      });
      setEdited(false);
      setLimit(bytes);
      push({
        tone: "good",
        title:
          bytes === 0
            ? t("settings.downloadsPane.limitRemoved")
            : t("settings.downloadsPane.limitSaved"),
      });
    } catch (err) {
      if (errorField(err) || err instanceof ApiError) setError(errorText(err));
      else
        push({
          tone: "bad",
          title: t("common.couldNotSave"),
          body: errorText(err),
        });
    }
  }

  return (
    <SettingsSection
      title={t("settings.downloadsPane.bandwidth.title")}
      description={t("settings.downloadsPane.bandwidth.description")}
      form
      footer={
        <Button
          size="sm"
          icon="check"
          disabled={amount === null}
          onClick={() => void save()}
        >
          {t("settings.downloadsPane.bandwidth.save")}
        </Button>
      }
    >
      <div
        className="gz-set-grid"
        role="form"
        aria-label={t("settings.downloadsPane.bandwidth.title")}
      >
        <Input
          label={t("settings.downloadsPane.limit")}
          mono
          inputMode="decimal"
          value={amount ?? ""}
          disabled={amount === null}
          error={error}
          hint={error ? undefined : t("settings.downloadsPane.limit.hint")}
          onChange={(e) => {
            setEdited(true);
            setAmount(e.target.value);
          }}
        />
        <Select
          label={t("settings.downloadsPane.unit")}
          options={speedUnitLabels(mode)}
          value={unit}
          onChange={(e) => {
            setEdited(true);
            setUnit(e.target.value as SpeedUnit);
          }}
        />
      </div>
    </SettingsSection>
  );
}

function CancelSection({ push }: { push: Push }) {
  const [policy, setPolicy] = useState<string | null>(null);
  const [unavailable, setUnavailable] = useState(false);

  useEffect(() => {
    api<{ cancel_policy: string }>("/api/v1/settings/downloads").then(
      (s) => setPolicy(s.cancel_policy),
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
    try {
      await api("/api/v1/settings/downloads", {
        method: "PUT",
        body: { cancel_policy: policy },
      });
      push({ tone: "good", title: t("settings.downloadsPane.cancelSaved") });
    } catch (e) {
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
      title={t("settings.downloadsPane.cancel.title")}
      footer={
        <Button
          size="sm"
          icon="check"
          disabled={policy === null}
          onClick={() => void save()}
        >
          {t("settings.downloadsPane.cancel.save")}
        </Button>
      }
    >
      <SettingsRow
        label={t("settings.downloadsPane.files")}
        description={t("settings.downloadsPane.files.hint")}
      >
        <div className="gz-set-w gz-set-w--260">
          <Select
            size="sm"
            aria-label={t("settings.downloadsPane.files")}
            value={policy ?? "retain"}
            disabled={policy === null}
            options={[
              {
                value: "retain",
                label: t("settings.downloadsPane.files.retain"),
              },
              {
                value: "delete",
                label: t("settings.downloadsPane.files.delete"),
              },
            ]}
            onChange={(e) => setPolicy(e.target.value)}
          />
        </div>
      </SettingsRow>
    </SettingsSection>
  );
}

function FailHopelessSection({ push }: { push: Push }) {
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

function ActiveJobsSection({ push }: { push: Push }) {
  const [n, setN] = useState<string | null>(null);
  const [error, setError] = useState("");
  const [unavailable, setUnavailable] = useState(false);

  useEffect(() => {
    api<{ max_active_jobs?: number }>("/api/v1/settings/downloads").then(
      (s) => setN(String(s.max_active_jobs ?? 1)),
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
    const raw = (n ?? "").trim();
    if (!/^\d+$/.test(raw) || Number(raw) < 1 || Number(raw) > 8) {
      setError(t("settings.downloadsPane.jobsError"));
      return;
    }
    setError("");
    try {
      await api("/api/v1/settings/downloads", {
        method: "PUT",
        body: { max_active_jobs: Number(raw) },
      });
      push({ tone: "good", title: t("settings.downloadsPane.jobsSaved") });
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
      title={t("settings.downloadsPane.jobs.title")}
      description={t("settings.downloadsPane.jobs.description")}
      footer={
        <Button
          size="sm"
          icon="check"
          disabled={n === null}
          onClick={() => void save()}
        >
          {t("settings.downloadsPane.jobs.save")}
        </Button>
      }
    >
      <SettingsRow
        label={t("settings.downloadsPane.jobs")}
        description={t("settings.downloadsPane.jobs.hint")}
      >
        <div className="gz-set-w gz-set-w--120">
          <Input
            size="sm"
            mono
            inputMode="numeric"
            aria-label={t("settings.downloadsPane.jobs")}
            disabled={n === null}
            value={n ?? ""}
            error={error}
            onChange={(e) => setN(e.target.value)}
          />
        </div>
      </SettingsRow>
    </SettingsSection>
  );
}

function PropagationSection({ push }: { push: Push }) {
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

function RetentionSection({ push }: { push: Push }) {
  const [v, setV] = useState<{ days: string; count: string } | null>(null);
  const [errors, setErrors] = useState<Record<string, string>>({});

  useEffect(() => {
    api<Retention>("/api/v1/history/retention").then(
      (r) =>
        setV({
          days: String(r.history_retention_days),
          count: String(r.history_retention_count),
        }),
      (e: unknown) =>
        push({
          tone: "bad",
          title: t("settings.downloadsPane.couldNotLoad"),
          body: errorText(e),
        }),
    );
  }, [push]);

  async function save() {
    if (!v) return;
    const whole = (s: string) => /^\d+$/.test(s.trim());
    const errs: Record<string, string> = {};
    if (!whole(v.days)) errs.days = t("settings.downloadsPane.wholeError");
    if (!whole(v.count)) errs.count = t("settings.downloadsPane.wholeError");
    setErrors(errs);
    if (Object.keys(errs).length > 0) return;
    try {
      await api("/api/v1/history/retention", {
        method: "PUT",
        body: {
          history_retention_days: Number(v.days),
          history_retention_count: Number(v.count),
        },
      });
      push({
        tone: "good",
        title: t("settings.downloadsPane.retentionSaved"),
      });
    } catch (e) {
      push({
        tone: "bad",
        title: t("common.couldNotSave"),
        body: errorText(e),
      });
    }
  }

  return (
    <SettingsSection
      title={t("settings.downloadsPane.retention.title")}
      description={t("settings.downloadsPane.retention.description")}
      footer={
        <Button
          size="sm"
          icon="check"
          disabled={!v}
          onClick={() => void save()}
        >
          {t("settings.downloadsPane.retention.save")}
        </Button>
      }
    >
      <SettingsRow
        label={t("settings.downloadsPane.keepDays")}
        description={t("settings.downloadsPane.keepDays.hint")}
      >
        <div className="gz-set-w gz-set-w--120">
          <Input
            size="sm"
            mono
            inputMode="numeric"
            aria-label={t("settings.downloadsPane.keepDays")}
            disabled={!v}
            value={v?.days ?? ""}
            error={errors.days}
            onChange={(e) => v && setV({ ...v, days: e.target.value })}
          />
        </div>
      </SettingsRow>
      <SettingsRow
        label={t("settings.downloadsPane.keepCount")}
        description={t("settings.downloadsPane.keepCount.hint")}
      >
        <div className="gz-set-w gz-set-w--120">
          <Input
            size="sm"
            mono
            inputMode="numeric"
            aria-label={t("settings.downloadsPane.keepCount")}
            disabled={!v}
            value={v?.count ?? ""}
            error={errors.count}
            onChange={(e) => v && setV({ ...v, count: e.target.value })}
          />
        </div>
      </SettingsRow>
    </SettingsSection>
  );
}

/** Bandwidth limit, what cancelling does, web file downloads and history retention. */
export function DownloadsPane({ push }: { push: Push }) {
  return (
    <>
      <BandwidthSection push={push} />
      <SpeedLimitsSection push={push} />
      <CancelSection push={push} />
      <ActiveJobsSection push={push} />
      <WebFilesSection push={push} />
      <DebridSection push={push} />
      <RemoteSourcesSection push={push} />
      <TorrentNetworkSection push={push} />
      <SeedingSection push={push} />
      <FailHopelessSection push={push} />
      <PropagationSection push={push} />
      <RetentionSection push={push} />
    </>
  );
}
