import { useEffect, useId, useRef, useState, type ReactNode, type SyntheticEvent } from "react";
import { api, ApiError } from "../api/client.ts";
import type { QuotaPeriod, ServerEntry, TestResult } from "../api/types.ts";
import {
  emptyValues,
  FIELD_IDS,
  nextPasswordInput,
  QUOTA_UNITS,
  toRequest,
  validate,
  valuesFrom,
  type FieldErrors,
  type FormValues,
  type QuotaUnit,
} from "./form.ts";

const WEEKDAYS = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];

const STAGE_LABEL: Record<string, string> = {
  dns: "Finding the server",
  tcp: "Connecting",
  tls: "Secure connection (TLS)",
  auth: "Signing in",
  ok: "Connected",
};

interface Props {
  /** The server being edited; null adds a new one. */
  server: ServerEntry | null;
  onSaved: () => void;
  onCancel: () => void;
}

interface FieldProps {
  id: string;
  label: string;
  error?: string;
  hint?: string;
  render: (p: { id: string; "aria-invalid": boolean; "aria-describedby": string | undefined }) => ReactNode;
}

function Field({ id, label, error, hint, render }: FieldProps) {
  const errId = `${id}-err`;
  const hintId = `${id}-hint`;
  const describedBy = [error ? errId : "", hint ? hintId : ""].filter(Boolean).join(" ") || undefined;
  return (
    <div className="field">
      <label htmlFor={id}>{label}</label>
      {render({ id, "aria-invalid": !!error, "aria-describedby": describedBy })}
      {hint && (
        <p id={hintId} className="hint">
          {hint}
        </p>
      )}
      {error && (
        <p id={errId} className="field-error">
          {error}
        </p>
      )}
    </div>
  );
}

export function ServerForm({ server, onSaved, onCancel }: Props) {
  const uid = useId();
  const [v, setV] = useState<FormValues>(() => (server ? valuesFrom(server) : emptyValues));
  const [errors, setErrors] = useState<FieldErrors>({});
  const [formError, setFormError] = useState("");
  const [busy, setBusy] = useState(false);
  const [showPassword, setShowPassword] = useState(false);
  const [test, setTest] = useState<{ pending: boolean; result?: TestResult; error?: string } | null>(null);
  const heading = useRef<HTMLHeadingElement>(null);
  const formRef = useRef<HTMLFormElement>(null);

  useEffect(() => heading.current?.focus(), []);

  const id = (k: string) => `${uid}-${FIELD_IDS[k] ?? k}`;
  const set = <K extends keyof FormValues>(k: K, val: FormValues[K]) => setV((p) => ({ ...p, [k]: val }));

  function focusFirstError(errs: FieldErrors) {
    for (const name of Object.keys(FIELD_IDS)) {
      if (errs[name]) {
        document.getElementById(id(name))?.focus();
        return;
      }
    }
  }

  function showErrors(errs: FieldErrors) {
    setErrors(errs);
    // Wait for aria-invalid to render before moving focus.
    setTimeout(() => focusFirstError(errs), 0);
  }

  async function submit(e: SyntheticEvent) {
    e.preventDefault();
    const errs = validate(v);
    setFormError("");
    if (Object.keys(errs).length > 0) return showErrors(errs);
    setErrors({});
    setBusy(true);
    try {
      const body = toRequest(v);
      if (server?.id) await api(`/api/v1/servers/${encodeURIComponent(server.id)}`, { method: "PUT", body });
      else await api("/api/v1/servers", { method: "POST", body });
      onSaved();
    } catch (err) {
      if (err instanceof ApiError && err.field && FIELD_IDS[err.field]) {
        showErrors({ [err.field]: err.message });
      } else {
        setFormError(err instanceof Error ? err.message : "Could not save the server");
      }
    } finally {
      setBusy(false);
    }
  }

  async function runTest() {
    const errs = validate(v);
    const blocking: FieldErrors = {};
    for (const k of ["host", "port"]) if (errs[k]) blocking[k] = errs[k];
    if (Object.keys(blocking).length > 0) return showErrors(blocking);
    setErrors({});
    setTest({ pending: true });
    try {
      // With an id and no password the API tests with the stored one.
      const body = { ...toRequest(v), id: server?.id };
      const result = await api<TestResult>("/api/v1/servers/test", { method: "POST", body });
      setTest({ pending: false, result });
    } catch (err) {
      if (err instanceof ApiError && err.field && FIELD_IDS[err.field]) {
        setTest(null);
        showErrors({ [err.field]: err.message });
      } else {
        setTest({ pending: false, error: err instanceof Error ? err.message : "The test could not run" });
      }
    }
  }

  const passwordHint = v.passwordStored
    ? "A password is saved. It cannot be shown again. Type a new one to replace it; leave this unchanged to keep it."
    : "Stored on this server and masked in the UI; masking is not encryption.";

  return (
    <section aria-labelledby={`${uid}-title`} className="panel">
      <h2 id={`${uid}-title`} tabIndex={-1} ref={heading}>
        {server ? `Edit ${server.name || server.host}` : "Add server"}
      </h2>
      <form ref={formRef} onSubmit={(e) => void submit(e)} noValidate className="server-form">
        {formError && (
          <p role="alert" className="error-banner">
            {formError}
          </p>
        )}

        <fieldset>
          <legend>Connection</legend>
          <Field
            id={id("name")}
            label="Name"
            error={errors.name}
            hint="Optional. Defaults to the host name."
            render={(p) => <input {...p} value={v.name} onChange={(e) => set("name", e.target.value)} />}
          />
          <Field
            id={id("host")}
            label="Host"
            error={errors.host}
            render={(p) => (
              <input
                {...p}
                required
                autoComplete="off"
                value={v.host}
                onChange={(e) => set("host", e.target.value)}
              />
            )}
          />
          <Field
            id={id("port")}
            label="Port"
            error={errors.port}
            render={(p) => (
              <input {...p} inputMode="numeric" value={v.port} onChange={(e) => set("port", e.target.value)} />
            )}
          />
          <div className="field">
            <label className="check">
              <input type="checkbox" checked={v.tls} onChange={(e) => set("tls", e.target.checked)} />
              Use TLS
            </label>
          </div>
          <Field
            id={id("username")}
            label="Username"
            error={errors.username}
            render={(p) => (
              <input
                {...p}
                autoComplete="off"
                value={v.username}
                onChange={(e) => set("username", e.target.value)}
              />
            )}
          />
          <Field
            id={id("password")}
            label="Password"
            error={errors.password}
            hint={passwordHint}
            render={(p) => (
              <span className="with-button">
                <input
                  {...p}
                  type={showPassword && v.passwordTouched ? "text" : "password"}
                  autoComplete="new-password"
                  value={v.password}
                  onFocus={(e) => {
                    if (!v.passwordTouched && v.passwordStored) e.target.select();
                  }}
                  onChange={(e) => setV((prev) => ({ ...prev, ...nextPasswordInput(prev, e.target.value) }))}
                />
                <button
                  type="button"
                  aria-pressed={showPassword && v.passwordTouched}
                  disabled={!v.passwordTouched}
                  onClick={() => setShowPassword((s) => !s)}
                >
                  {showPassword && v.passwordTouched ? "Hide" : "Show"}
                </button>
              </span>
            )}
          />
        </fieldset>

        <fieldset>
          <legend>Usage</legend>
          <Field
            id={id("role")}
            label="Role"
            error={errors.role}
            hint="Fallback servers are only asked for articles the primary ones are missing."
            render={(p) => (
              <select {...p} value={v.role} onChange={(e) => set("role", e.target.value as FormValues["role"])}>
                <option value="primary">Primary</option>
                <option value="fallback">Fallback</option>
              </select>
            )}
          />
          <Field
            id={id("priority")}
            label="Priority"
            error={errors.priority}
            hint="Lower numbers are tried first."
            render={(p) => (
              <input {...p} inputMode="numeric" value={v.priority} onChange={(e) => set("priority", e.target.value)} />
            )}
          />
          <Field
            id={id("max_conns")}
            label="Max connections"
            error={errors.max_conns}
            hint="A ceiling. gonzbd decides how many to actually use."
            render={(p) => (
              <input {...p} inputMode="numeric" value={v.maxConns} onChange={(e) => set("maxConns", e.target.value)} />
            )}
          />
          <Field
            id={id("pipeline_depth")}
            label="Pipeline depth"
            error={errors.pipeline_depth}
            render={(p) => (
              <input
                {...p}
                inputMode="numeric"
                value={v.pipelineDepth}
                onChange={(e) => set("pipelineDepth", e.target.value)}
              />
            )}
          />
          <Field
            id={id("retention_days")}
            label="Retention (days)"
            error={errors.retention_days}
            hint="0 means unknown or unlimited."
            render={(p) => (
              <input
                {...p}
                inputMode="numeric"
                value={v.retentionDays}
                onChange={(e) => set("retentionDays", e.target.value)}
              />
            )}
          />
          <div className="field">
            <label className="check">
              <input type="checkbox" checked={v.enabled} onChange={(e) => set("enabled", e.target.checked)} />
              Enabled
            </label>
          </div>
        </fieldset>

        <fieldset>
          <legend>Shared account</legend>
          <Field
            id={id("account")}
            label="Account name"
            error={errors.account}
            hint="Servers with the same account name share one connection limit."
            render={(p) => <input {...p} value={v.account} onChange={(e) => set("account", e.target.value)} />}
          />
          <Field
            id={id("account_max_conns")}
            label="Account max connections"
            error={errors.account_max_conns}
            render={(p) => (
              <input
                {...p}
                inputMode="numeric"
                value={v.accountMaxConns}
                onChange={(e) => set("accountMaxConns", e.target.value)}
              />
            )}
          />
        </fieldset>

        <fieldset>
          <legend>Quota</legend>
          <Field
            id={id("quota_period")}
            label="Quota period"
            error={errors.quota_period}
            render={(p) => (
              <select
                {...p}
                value={v.quotaPeriod}
                onChange={(e) => {
                  const period = e.target.value as QuotaPeriod;
                  setV((prev) => ({
                    ...prev,
                    quotaPeriod: period,
                    quotaResetDay: period === "monthly" ? "1" : "0",
                  }));
                }}
              >
                <option value="none">No quota</option>
                <option value="daily">Daily</option>
                <option value="weekly">Weekly</option>
                <option value="monthly">Monthly</option>
              </select>
            )}
          />
          <Field
            id={id("quota_bytes")}
            label="Quota amount"
            error={errors.quota_bytes}
            hint="The server stops using this entry once the quota is used up."
            render={(p) => (
              <span className="with-button">
                <input
                  {...p}
                  inputMode="decimal"
                  value={v.quotaAmount}
                  onChange={(e) => set("quotaAmount", e.target.value)}
                />
                <select
                  aria-label="Quota unit"
                  value={v.quotaUnit}
                  onChange={(e) => set("quotaUnit", e.target.value as QuotaUnit)}
                >
                  {QUOTA_UNITS.map((u) => (
                    <option key={u.unit}>{u.unit}</option>
                  ))}
                </select>
              </span>
            )}
          />
          {v.quotaPeriod === "weekly" && (
            <Field
              id={id("quota_reset_day")}
              label="Resets on"
              error={errors.quota_reset_day}
              render={(p) => (
                <select {...p} value={v.quotaResetDay} onChange={(e) => set("quotaResetDay", e.target.value)}>
                  {WEEKDAYS.map((d, i) => (
                    <option key={d} value={i}>
                      {d}
                    </option>
                  ))}
                </select>
              )}
            />
          )}
          {v.quotaPeriod === "monthly" && (
            <Field
              id={id("quota_reset_day")}
              label="Resets on day of month"
              error={errors.quota_reset_day}
              hint="1 to 28."
              render={(p) => (
                <input
                  {...p}
                  inputMode="numeric"
                  value={v.quotaResetDay}
                  onChange={(e) => set("quotaResetDay", e.target.value)}
                />
              )}
            />
          )}
        </fieldset>

        <div className="form-actions">
          <button type="submit" className="primary" disabled={busy}>
            {server ? "Save changes" : "Save server"}
          </button>
          <button type="button" onClick={() => void runTest()} disabled={test?.pending}>
            Test connection
          </button>
          <button type="button" onClick={onCancel}>
            Cancel
          </button>
        </div>
        <div role="status" className="test-result">
          {test?.pending && <p>Testing...</p>}
          {test?.error && <p className="bad-text">{test.error}</p>}
          {test?.result && <TestOutcome r={test.result} />}
        </div>
      </form>
    </section>
  );
}

export function TestOutcome({ r }: { r: TestResult }) {
  return (
    <p className={r.ok ? "ok-text" : "bad-text"}>
      <strong>{r.ok ? "Success" : "Failed"}</strong> &middot; {STAGE_LABEL[r.stage] ?? r.stage}: {r.message}
    </p>
  );
}
