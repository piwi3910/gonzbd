import { useEffect, useRef, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import type { Retention, Status } from "../api/types.ts";
import {
  Button,
  Input,
  Select,
  SettingsRow,
  SettingsSection,
} from "../ds/index.ts";
import { useLive } from "../events/useEventStream.ts";
import type { Push } from "./common.tsx";
import { errorField, errorText } from "./helpers.ts";
import { useSpeedMode } from "../format.ts";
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
          title: "Could not load the limit",
          body: errorText(e),
        }),
    );
  }, [push]);

  async function save() {
    const bytes = joinSpeed(amount ?? "", unit);
    if (bytes === null) {
      setError("Enter a number, 0 or more. 0 means no limit.");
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
          bytes === 0 ? "Bandwidth limit removed" : "Bandwidth limit saved",
      });
    } catch (err) {
      if (errorField(err) || err instanceof ApiError) setError(errorText(err));
      else push({ tone: "bad", title: "Could not save", body: errorText(err) });
    }
  }

  return (
    <SettingsSection
      title="Bandwidth limit"
      description="The most all downloads together may use. A schedule rule or the pause button changes this for a while; the schedule takes over again at its next time."
      form
      footer={
        <Button
          size="sm"
          icon="check"
          disabled={amount === null}
          onClick={() => void save()}
        >
          Save bandwidth limit
        </Button>
      }
    >
      <div className="gz-set-grid" role="form" aria-label="Bandwidth limit">
        <Input
          label="Limit"
          mono
          inputMode="decimal"
          value={amount ?? ""}
          disabled={amount === null}
          error={error}
          hint={error ? undefined : "0 means no limit."}
          onChange={(e) => {
            setEdited(true);
            setAmount(e.target.value);
          }}
        />
        <Select
          label="Unit"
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
        else push({ tone: "bad", title: "Could not load", body: errorText(e) });
      },
    );
  }, [push]);

  async function save() {
    try {
      await api("/api/v1/settings/downloads", {
        method: "PUT",
        body: { cancel_policy: policy },
      });
      push({ tone: "good", title: "Cancel behaviour saved" });
    } catch (e) {
      push({ tone: "bad", title: "Could not save", body: errorText(e) });
    }
  }

  if (unavailable) return null;
  return (
    <SettingsSection
      title="When a download is cancelled"
      footer={
        <Button
          size="sm"
          icon="check"
          disabled={policy === null}
          onClick={() => void save()}
        >
          Save cancel behaviour
        </Button>
      }
    >
      <SettingsRow
        label="Downloaded files"
        description="Applies when the cancel request does not choose. Finished downloads are never touched."
      >
        <div className="gz-set-w gz-set-w--260">
          <Select
            size="sm"
            aria-label="Downloaded files"
            value={policy ?? "retain"}
            disabled={policy === null}
            options={[
              { value: "retain", label: "Keep the files already downloaded" },
              { value: "delete", label: "Delete the files already downloaded" },
            ]}
            onChange={(e) => setPolicy(e.target.value)}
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
        else push({ tone: "bad", title: "Could not load", body: errorText(e) });
      },
    );
  }, [push]);

  async function save() {
    const raw = (minutes ?? "").trim();
    if (!/^\d+$/.test(raw) || Number(raw) > 1440) {
      setError("Enter a whole number of minutes, 0 to 1440.");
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
            ? "Very new posts are no longer held back"
            : "Propagation delay saved",
      });
    } catch (e) {
      if (errorField(e) || e instanceof ApiError) setError(errorText(e));
      else push({ tone: "bad", title: "Could not save", body: errorText(e) });
    }
  }

  if (unavailable) return null;
  return (
    <SettingsSection
      title="Hold back very new posts"
      description="A job whose newest article was posted less than this long ago waits in the queue, so every server has it before the download starts. The queue shows when it starts. Force priority and Force start skip the wait."
      footer={
        <Button
          size="sm"
          icon="check"
          disabled={minutes === null}
          onClick={() => void save()}
        >
          Save propagation delay
        </Button>
      }
    >
      <SettingsRow
        label="Propagation delay (minutes)"
        description="0 holds nothing"
      >
        <div className="gz-set-w gz-set-w--120">
          <Input
            size="sm"
            mono
            inputMode="numeric"
            aria-label="Propagation delay (minutes)"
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
        push({ tone: "bad", title: "Could not load", body: errorText(e) }),
    );
  }, [push]);

  async function save() {
    if (!v) return;
    const whole = (s: string) => /^\d+$/.test(s.trim());
    const errs: Record<string, string> = {};
    if (!whole(v.days)) errs.days = "Enter a whole number, 0 or more.";
    if (!whole(v.count)) errs.count = "Enter a whole number, 0 or more.";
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
      push({ tone: "good", title: "History retention saved" });
    } catch (e) {
      push({ tone: "bad", title: "Could not save", body: errorText(e) });
    }
  }

  return (
    <SettingsSection
      title="History retention"
      description="Old entries are removed from History automatically. Downloaded files in your complete folder are never deleted. 0 keeps everything."
      footer={
        <Button
          size="sm"
          icon="check"
          disabled={!v}
          onClick={() => void save()}
        >
          Save history retention
        </Button>
      }
    >
      <SettingsRow
        label="Keep entries for (days)"
        description="Older entries go"
      >
        <div className="gz-set-w gz-set-w--120">
          <Input
            size="sm"
            mono
            inputMode="numeric"
            aria-label="Keep entries for (days)"
            disabled={!v}
            value={v?.days ?? ""}
            error={errors.days}
            onChange={(e) => v && setV({ ...v, days: e.target.value })}
          />
        </div>
      </SettingsRow>
      <SettingsRow
        label="Keep at most (entries)"
        description="The oldest entries go first"
      >
        <div className="gz-set-w gz-set-w--120">
          <Input
            size="sm"
            mono
            inputMode="numeric"
            aria-label="Keep at most (entries)"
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

/** Bandwidth limit, what cancelling does and history retention. */
export function DownloadsPane({ push }: { push: Push }) {
  return (
    <>
      <BandwidthSection push={push} />
      <CancelSection push={push} />
      <PropagationSection push={push} />
      <RetentionSection push={push} />
    </>
  );
}
