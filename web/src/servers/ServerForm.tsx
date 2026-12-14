import { useEffect, useId, useRef, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import type {
  Account,
  IpVersion,
  QuotaPeriod,
  ServerEntry,
  TestResult,
} from "../api/types.ts";
import {
  Button,
  Drawer,
  Input,
  RadioGroup,
  Select,
  Switch,
} from "../ds/index.ts";
import {
  emptyValues,
  FIELD_IDS,
  NEW_ACCOUNT,
  nextPasswordInput,
  QUOTA_UNITS,
  toRequest,
  validate,
  valuesFrom,
  type FieldErrors,
  type FormValues,
  type QuotaUnit,
  type WhenDown,
} from "./form.ts";
import { TestAlert } from "./TestAlert.tsx";

const WEEKDAYS = [
  "Sunday",
  "Monday",
  "Tuesday",
  "Wednesday",
  "Thursday",
  "Friday",
  "Saturday",
];

interface Props {
  /** The server being edited; null adds a new one. */
  server: ServerEntry | null;
  accounts: Account[];
  /** Rises when the page wants the form's first field focused. */
  focusTick: number;
  onSaved: () => void;
  onCancel: () => void;
}

/** Settings whose change makes the saved server need a new connection test. */
const connectionKey = (v: FormValues) =>
  [
    v.host.trim(),
    v.port,
    v.tls,
    v.username,
    v.passwordTouched ? v.password : "",
  ].join("|");

/**
 * Adds or edits a server in the design's inline panel. A new or re-pointed
 * server is saved only after a passing test, unless the user saves anyway.
 */
export function ServerForm({
  server,
  accounts,
  focusTick,
  onSaved,
  onCancel,
}: Props) {
  const uid = useId();
  const [v, setV] = useState<FormValues>(() =>
    server ? valuesFrom(server) : emptyValues,
  );
  const [errors, setErrors] = useState<FieldErrors>({});
  const [formError, setFormError] = useState("");
  const [busy, setBusy] = useState(false);
  const [showPassword, setShowPassword] = useState(false);
  const [test, setTest] = useState<{
    pending: boolean;
    result?: TestResult;
    error?: string;
    /** The failed test came from a save attempt: offer to save anyway. */
    blocked?: boolean;
  } | null>(null);
  const root = useRef<HTMLDivElement>(null);
  const baseline = useRef(server ? connectionKey(valuesFrom(server)) : "");

  const id = (k: string) => `${uid}-${FIELD_IDS[k] ?? k}`;
  const set = <K extends keyof FormValues>(k: K, val: FormValues[K]) =>
    setV((p) => ({ ...p, [k]: val }));
  const err = (k: string) => errors[k];

  useEffect(() => {
    if (focusTick > 0)
      root.current?.querySelector<HTMLInputElement>("input")?.focus();
  }, [focusTick]);

  function showErrors(errs: FieldErrors) {
    setErrors(errs);
    // Wait for aria-invalid to render before moving focus.
    setTimeout(() => {
      for (const name of Object.keys(FIELD_IDS)) {
        if (errs[name]) {
          document.getElementById(id(name))?.focus();
          return;
        }
      }
    }, 0);
  }

  async function runTest(): Promise<TestResult | null> {
    setTest({ pending: true });
    try {
      // With an id and no password the API tests with the stored one.
      const result = await api<TestResult>("/api/v1/servers/test", {
        method: "POST",
        body: { ...toRequest(v), id: server?.id },
      });
      setTest({ pending: false, result });
      return result;
    } catch (e) {
      if (e instanceof ApiError && e.field && FIELD_IDS[e.field]) {
        setTest(null);
        showErrors({ [e.field]: e.message });
      } else {
        setTest({
          pending: false,
          error: e instanceof Error ? e.message : "The test could not run",
        });
      }
      return null;
    }
  }

  async function testOnly() {
    const errs = validate(v);
    const blocking: FieldErrors = {};
    for (const k of ["host", "port"]) if (errs[k]) blocking[k] = errs[k];
    if (Object.keys(blocking).length > 0) return showErrors(blocking);
    setErrors({});
    await runTest();
  }

  async function save(anyway: boolean) {
    const errs = validate(v);
    setFormError("");
    if (Object.keys(errs).length > 0) return showErrors(errs);
    setErrors({});
    setBusy(true);
    try {
      if (!anyway && connectionKey(v) !== baseline.current) {
        const r = await runTest();
        if (!r || !r.ok) {
          setTest((t) => (t ? { ...t, blocked: true } : t));
          return;
        }
      }
      const body = toRequest(v);
      const saved = server?.id
        ? await api<ServerEntry>(
            `/api/v1/servers/${encodeURIComponent(server.id)}`,
            { method: "PUT", body },
          )
        : await api<ServerEntry>("/api/v1/servers", { method: "POST", body });
      if (v.accountId === NEW_ACCOUNT && saved.id) {
        await api<Account>("/api/v1/accounts", {
          method: "POST",
          body: {
            name: v.newAccountName.trim(),
            max_conns: Number(v.newAccountMax),
            members: [saved.id],
          },
        });
      }
      onSaved();
    } catch (e) {
      if (e instanceof ApiError && e.field && FIELD_IDS[e.field]) {
        showErrors({ [e.field]: e.message });
      } else {
        setFormError(
          e instanceof Error ? e.message : "Could not save the server",
        );
      }
    } finally {
      setBusy(false);
    }
  }

  const passwordHint = v.passwordStored ? (
    <>
      A password is saved. It cannot be shown again. Type a new one to replace
      it; leave this unchanged to keep it.{" "}
    </>
  ) : (
    <>Stored on this server and masked in the UI; masking is not encryption. </>
  );
  const quotaSet = v.quotaAmount.trim() !== "" || v.quotaPeriod !== "none";
  const title = server ? `Edit ${server.name || server.host}` : "Add server";

  return (
    <div ref={root}>
      <Drawer
        inline
        title={title}
        description="Saved only after a passing test, unless you save anyway"
        width="100%"
        footer={
          <>
            <Button variant="ghost" size="sm" onClick={onCancel}>
              Cancel
            </Button>
            <Button
              variant="secondary"
              size="sm"
              icon="plug"
              onClick={() => void testOnly()}
              disabled={test?.pending}
            >
              Test
            </Button>
            <Button
              size="sm"
              icon="check"
              onClick={() => void save(false)}
              disabled={busy}
            >
              {server ? "Save changes" : "Save server"}
            </Button>
          </>
        }
      >
        <form
          className="gz-form"
          noValidate
          onSubmit={(e) => {
            e.preventDefault();
            void save(false);
          }}
        >
          {formError && (
            <p role="alert" className="gz-form__err">
              {formError}
            </p>
          )}
          <Input
            id={id("name")}
            label="Display name"
            value={v.name}
            error={err("name")}
            onChange={(e) => set("name", e.target.value)}
          />
          <div className="gz-form__hostport">
            <Input
              id={id("host")}
              label="Host"
              mono
              required
              autoComplete="off"
              value={v.host}
              error={err("host")}
              onChange={(e) => set("host", e.target.value)}
            />
            <Input
              id={id("port")}
              label="Port"
              mono
              inputMode="numeric"
              value={v.port}
              error={err("port")}
              onChange={(e) => set("port", e.target.value)}
            />
          </div>
          <Switch
            label="TLS with certificate validation"
            checked={v.tls}
            onChange={(e) => set("tls", e.target.checked)}
          />
          <div className="gz-form__2">
            <Input
              id={id("username")}
              label="Username"
              autoComplete="off"
              value={v.username}
              error={err("username")}
              onChange={(e) => set("username", e.target.value)}
            />
            <Input
              id={id("password")}
              label="Password"
              type={showPassword && v.passwordTouched ? "text" : "password"}
              autoComplete="new-password"
              aria-describedby={
                err("password")
                  ? `${id("password")}-hint ${uid}-pwnote`
                  : `${uid}-pwnote`
              }
              value={v.password}
              error={err("password")}
              onFocus={(e) => {
                if (!v.passwordTouched && v.passwordStored) e.target.select();
              }}
              onChange={(e) =>
                setV((prev) => ({
                  ...prev,
                  ...nextPasswordInput(prev, e.target.value),
                }))
              }
            />
          </div>
          <p id={`${uid}-pwnote`} className="gz-form__note">
            {passwordHint}
            <button
              type="button"
              className="gz-linkbtn"
              aria-pressed={showPassword && v.passwordTouched}
              disabled={!v.passwordTouched}
              onClick={() => setShowPassword((s) => !s)}
            >
              {showPassword && v.passwordTouched ? "Hide" : "Show"}
            </button>
          </p>
          <div className="gz-form__2">
            <Input
              id={id("max_conns")}
              label="Max connections"
              mono
              inputMode="numeric"
              value={v.maxConns}
              error={err("max_conns")}
              hint="A ceiling; the tuner finds the best count"
              onChange={(e) => set("maxConns", e.target.value)}
            />
            <Input
              id={id("pipeline_depth")}
              label="Pipeline depth"
              mono
              inputMode="numeric"
              value={v.pipelineDepth}
              error={err("pipeline_depth")}
              onChange={(e) => set("pipelineDepth", e.target.value)}
            />
          </div>
          <Select
            id={id("ip_version")}
            label="Address family"
            value={v.ipVersion}
            error={err("ip_version")}
            hint="Automatic takes whichever the system prefers. Choose one when the other has a broken route"
            options={[
              { value: "auto", label: "Automatic" },
              { value: "ipv4", label: "IPv4 only" },
              { value: "ipv6", label: "IPv6 only" },
            ]}
            onChange={(e) => set("ipVersion", e.target.value as IpVersion)}
          />
          <Input
            id={id("proxy")}
            label="SOCKS5 proxy"
            mono
            placeholder="Use the news server proxy"
            value={v.proxy}
            error={err("proxy")}
            hint="socks5://[user:password@]host:port. Empty uses the news server proxy from Settings, if set. TLS stays end to end"
            onChange={(e) => set("proxy", e.target.value)}
          />
          <RadioGroup
            label="Role"
            name={`${uid}-role`}
            row
            value={v.role}
            options={[
              { value: "primary", label: "Primary" },
              { value: "fallback", label: "Fallback" },
            ]}
            onChange={(r) => set("role", r as FormValues["role"])}
          />
          <Select
            id={id("account_id")}
            label="Provider account"
            value={v.accountId}
            error={err("account_id")}
            hint="Share an allowance with other entries of the same account"
            options={[
              { value: "", label: "Its own account" },
              ...accounts.map((a) => ({ value: a.id ?? "", label: a.name })),
              { value: NEW_ACCOUNT, label: "New shared account…" },
            ]}
            onChange={(e) => set("accountId", e.target.value)}
          />
          <Input
            id={id("provider_group")}
            label="Provider group"
            value={v.providerGroup}
            error={err("provider_group")}
            hint="Entries with the same group are one provider: an article one of them reports missing is not asked of the others. Entries on one shared account are grouped already."
            onChange={(e) => set("providerGroup", e.target.value)}
          />
          <Select
            id={id("when_down")}
            label="When it is unreachable"
            value={v.whenDown}
            hint="Required pauses downloads until it answers again. Optional skips it for a back-off period after repeated connection failures."
            options={[
              { value: "normal", label: "Route around it" },
              { value: "required", label: "Required: pause downloads" },
              { value: "optional", label: "Optional: skip it for a while" },
            ]}
            onChange={(e) => set("whenDown", e.target.value as WhenDown)}
          />
          {v.accountId === NEW_ACCOUNT && (
            <div className="gz-form__2">
              <Input
                id={id("account_name")}
                label="Account name"
                value={v.newAccountName}
                error={err("account_name")}
                onChange={(e) => set("newAccountName", e.target.value)}
              />
              <Input
                id={id("account_max")}
                label="Shared connections"
                mono
                inputMode="numeric"
                value={v.newAccountMax}
                error={err("account_max")}
                hint="All its entries together"
                onChange={(e) => set("newAccountMax", e.target.value)}
              />
            </div>
          )}
          <div className="gz-form__2">
            <Input
              id={id("quota_bytes")}
              label="Quota"
              mono
              inputMode="decimal"
              placeholder="No quota"
              value={v.quotaAmount}
              error={err("quota_bytes")}
              onChange={(e) =>
                setV((p) => ({
                  ...p,
                  quotaAmount: e.target.value,
                  quotaPeriod:
                    p.quotaPeriod === "none" && e.target.value.trim() !== ""
                      ? "block"
                      : p.quotaPeriod,
                }))
              }
            />
            <Input
              id={id("retention_days")}
              label="Retention (days)"
              mono
              inputMode="numeric"
              value={v.retentionDays}
              error={err("retention_days")}
              hint="Older articles are asked of this server after the others; 0 means unknown or unlimited"
              onChange={(e) => set("retentionDays", e.target.value)}
            />
          </div>
          <Switch
            label="Skip articles older than retention"
            hint="Off, retention only decides the order. On, this server is never asked for an article older than its retention, so requests that cannot succeed are not made. It needs a retention above 0."
            checked={v.skipPastRetention}
            onChange={(e) => set("skipPastRetention", e.target.checked)}
          />
          {quotaSet && (
            <div className="gz-form__2">
              <Select
                label="Quota unit"
                value={v.quotaUnit}
                options={QUOTA_UNITS.map((u) => u.unit)}
                onChange={(e) => set("quotaUnit", e.target.value as QuotaUnit)}
              />
              <Select
                id={id("quota_period")}
                label="Quota period"
                value={v.quotaPeriod}
                error={err("quota_period")}
                options={[
                  { value: "none", label: "No quota" },
                  { value: "block", label: "Block (no reset)" },
                  { value: "daily", label: "Daily" },
                  { value: "weekly", label: "Weekly" },
                  { value: "monthly", label: "Monthly" },
                ]}
                onChange={(e) => {
                  const period = e.target.value as QuotaPeriod;
                  setV((p) => ({
                    ...p,
                    quotaPeriod: period,
                    quotaResetDay: period === "monthly" ? "1" : "0",
                  }));
                }}
              />
            </div>
          )}
          {v.quotaPeriod === "weekly" && (
            <Select
              id={id("quota_reset_day")}
              label="Resets on"
              value={v.quotaResetDay}
              error={err("quota_reset_day")}
              options={WEEKDAYS.map((d, i) => ({ value: String(i), label: d }))}
              onChange={(e) => set("quotaResetDay", e.target.value)}
            />
          )}
          {v.quotaPeriod === "monthly" && (
            <Input
              id={id("quota_reset_day")}
              label="Resets on day of month"
              mono
              inputMode="numeric"
              value={v.quotaResetDay}
              error={err("quota_reset_day")}
              hint="1 to 28"
              onChange={(e) => set("quotaResetDay", e.target.value)}
            />
          )}
          <div className="gz-form__2">
            <Input
              id={id("priority")}
              label="Priority"
              mono
              inputMode="numeric"
              value={v.priority}
              error={err("priority")}
              hint="Lower numbers are tried first"
              onChange={(e) => set("priority", e.target.value)}
            />
            <Input
              id={id("cost_amount")}
              label="Cost"
              mono
              inputMode="decimal"
              placeholder="No cost"
              value={v.costAmount}
              error={err("cost")}
              onChange={(e) => set("costAmount", e.target.value)}
            />
          </div>
          {v.costAmount.trim() !== "" && (
            <div className="gz-form__2">
              <Input
                label="Currency"
                mono
                maxLength={3}
                value={v.costCurrency}
                onChange={(e) => set("costCurrency", e.target.value)}
              />
              <Select
                label="Cost is"
                value={v.costPer}
                options={[
                  { value: "block", label: "Paid once for the quota" },
                  { value: "month", label: "Paid every month" },
                ]}
                onChange={(e) =>
                  set("costPer", e.target.value as FormValues["costPer"])
                }
              />
            </div>
          )}
          {test && (
            <>
              <TestAlert
                pending={test.pending}
                result={test.result}
                error={test.error}
              />
              {test.blocked && (
                <div>
                  <Button
                    variant="secondary"
                    size="sm"
                    onClick={() => void save(true)}
                    disabled={busy}
                  >
                    Save anyway
                  </Button>
                </div>
              )}
            </>
          )}
        </form>
      </Drawer>
    </div>
  );
}
