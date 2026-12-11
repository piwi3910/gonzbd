import { useEffect, useState, type SyntheticEvent } from "react";
import { api, ApiError } from "../api/client.ts";
import { useLive } from "../events/useEventStream.ts";
import type { Retention, Status } from "../api/types.ts";
import { errorField, errorText, type Outcome } from "./helpers.ts";
import { Field, OutcomeLine, Section } from "./shared.tsx";
import { joinSpeed, SPEED_UNITS, splitSpeed, type SpeedUnit } from "./units.ts";

/** Bandwidth limit, what cancelling does to downloaded data, and how long history is kept. */
export function DownloadsSection() {
  return (
    <Section id="downloads" title="Downloads">
      <BandwidthForm />
      <CancelPolicyForm />
      <RetentionForm />
    </Section>
  );
}

function BandwidthForm() {
  const [amount, setAmount] = useState<string | null>(null);
  const [unit, setUnit] = useState<SpeedUnit>("MiB/s");
  const [error, setError] = useState("");
  const [outcome, setOutcome] = useState<Outcome>(null);
  const [edited, setEdited] = useState(false);

  // Another client (or a schedule) changing the limit arrives on the "status"
  // topic; it must not overwrite what the user is typing.
  const pushed = useLive().stream.status;
  const [seen, setSeen] = useState(pushed);
  if (pushed !== seen) {
    setSeen(pushed);
    if (pushed && !edited) {
      const p = splitSpeed(pushed.bandwidth_limit);
      setAmount(p.amount);
      setUnit(p.unit);
    }
  }

  useEffect(() => {
    api<Status>("/api/v1/status").then(
      (s) => {
        const p = splitSpeed(s.bandwidth_limit);
        setAmount(p.amount);
        setUnit(p.unit);
      },
      (e: unknown) => setOutcome({ kind: "error", text: errorText(e) }),
    );
  }, []);

  async function save(e: SyntheticEvent) {
    e.preventDefault();
    setOutcome(null);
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
      setOutcome({
        kind: "ok",
        text:
          bytes === 0 ? "Bandwidth limit removed." : "Bandwidth limit saved.",
      });
    } catch (err) {
      if (errorField(err) || err instanceof ApiError) setError(errorText(err));
      else setOutcome({ kind: "error", text: errorText(err) });
    }
  }

  return (
    <form
      className="settings-form"
      onSubmit={(e) => void save(e)}
      aria-label="Bandwidth limit"
      noValidate
    >
      <h3>Bandwidth limit</h3>
      <p className="hint">
        The most all downloads together may use. A schedule rule or the pause
        button changes this for a while; the schedule takes over again at its
        next time.
      </p>
      <div className="form-grid">
        <Field label="Limit" error={error} hint="0 means no limit.">
          {(p) => (
            <input
              {...p}
              type="text"
              inputMode="decimal"
              value={amount ?? ""}
              disabled={amount === null}
              onChange={(e) => {
                setEdited(true);
                setAmount(e.target.value);
              }}
            />
          )}
        </Field>
        <Field label="Unit">
          {(p) => (
            <select
              {...p}
              value={unit}
              onChange={(e) => {
                setEdited(true);
                setUnit(e.target.value as SpeedUnit);
              }}
            >
              {SPEED_UNITS.map((u) => (
                <option key={u.label}>{u.label}</option>
              ))}
            </select>
          )}
        </Field>
      </div>
      <div className="form-actions">
        <button type="submit" className="primary" disabled={amount === null}>
          Save bandwidth limit
        </button>
      </div>
      <OutcomeLine outcome={outcome} />
    </form>
  );
}

function CancelPolicyForm() {
  const [policy, setPolicy] = useState<string | null>(null);
  const [error, setError] = useState("");
  const [outcome, setOutcome] = useState<Outcome>(null);
  const [unavailable, setUnavailable] = useState(false);

  useEffect(() => {
    api<{ cancel_policy: string }>("/api/v1/settings/downloads").then(
      (s) => setPolicy(s.cancel_policy),
      (e: unknown) => {
        if (e instanceof ApiError && (e.status === 404 || e.status === 501))
          setUnavailable(true);
        else setOutcome({ kind: "error", text: errorText(e) });
      },
    );
  }, []);

  async function save(e: SyntheticEvent) {
    e.preventDefault();
    setOutcome(null);
    setError("");
    try {
      await api("/api/v1/settings/downloads", {
        method: "PUT",
        body: { cancel_policy: policy },
      });
      setOutcome({ kind: "ok", text: "Cancel behaviour saved." });
    } catch (err) {
      if (errorField(err)) setError(errorText(err));
      else setOutcome({ kind: "error", text: errorText(err) });
    }
  }

  if (unavailable) return null;
  return (
    <form
      className="settings-form"
      onSubmit={(e) => void save(e)}
      aria-label="Cancel behaviour"
      noValidate
    >
      <h3>When a download is cancelled</h3>
      <div className="form-grid">
        <Field
          label="Downloaded files"
          error={error}
          hint="Applies when the cancel request does not choose. Finished downloads are never touched."
        >
          {(p) => (
            <select
              {...p}
              value={policy ?? "retain"}
              disabled={policy === null}
              onChange={(e) => setPolicy(e.target.value)}
            >
              <option value="retain">Keep the files already downloaded</option>
              <option value="delete">
                Delete the files already downloaded
              </option>
            </select>
          )}
        </Field>
      </div>
      <div className="form-actions">
        <button type="submit" className="primary" disabled={policy === null}>
          Save cancel behaviour
        </button>
      </div>
      <OutcomeLine outcome={outcome} />
    </form>
  );
}

function RetentionForm() {
  const [v, setV] = useState<{ days: string; count: string } | null>(null);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [outcome, setOutcome] = useState<Outcome>(null);

  useEffect(() => {
    api<Retention>("/api/v1/history/retention").then(
      (r) =>
        setV({
          days: String(r.history_retention_days),
          count: String(r.history_retention_count),
        }),
      (e: unknown) => setOutcome({ kind: "error", text: errorText(e) }),
    );
  }, []);

  async function save(e: SyntheticEvent) {
    e.preventDefault();
    if (!v) return;
    setOutcome(null);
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
      setOutcome({ kind: "ok", text: "History retention saved." });
    } catch (err) {
      setOutcome({ kind: "error", text: errorText(err) });
    }
  }

  return (
    <form
      className="settings-form"
      onSubmit={(e) => void save(e)}
      aria-label="History retention"
      noValidate
    >
      <h3>History retention</h3>
      <p className="hint">
        Old entries are removed from History automatically. Downloaded files in
        your complete folder are never deleted. 0 keeps everything.
      </p>
      <div className="form-grid">
        <Field label="Keep entries for (days)" error={errors.days}>
          {(p) => (
            <input
              {...p}
              type="text"
              inputMode="numeric"
              disabled={!v}
              value={v?.days ?? ""}
              onChange={(e) => v && setV({ ...v, days: e.target.value })}
            />
          )}
        </Field>
        <Field label="Keep at most (entries)" error={errors.count}>
          {(p) => (
            <input
              {...p}
              type="text"
              inputMode="numeric"
              disabled={!v}
              value={v?.count ?? ""}
              onChange={(e) => v && setV({ ...v, count: e.target.value })}
            />
          )}
        </Field>
      </div>
      <div className="form-actions">
        <button type="submit" className="primary" disabled={!v}>
          Save history retention
        </button>
      </div>
      <OutcomeLine outcome={outcome} />
    </form>
  );
}
