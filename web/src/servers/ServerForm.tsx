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
import { locale } from "../format.ts";
import { t } from "../i18n/index.ts";
import { EndpointsField } from "./EndpointsField.tsx";
import {
  emptyValues,
  endpointFieldId,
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

/** Sunday to Saturday, named by the language in force (7 January 2024 was a Sunday). */
const weekdays = (): string[] =>
  Array.from({ length: 7 }, (_, i) =>
    new Date(2024, 0, 7 + i).toLocaleDateString(locale(), { weekday: "long" }),
  );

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
    ...v.extra.map((x) => `${x.host.trim()}:${x.port}:${x.tls}`),
  ].join("|");

/** True for a field of the form, including the endpoint fields the API names by index. */
const known = (field: string) =>
  FIELD_IDS[field] !== undefined || endpointFieldId(field) !== undefined;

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

  const id = (k: string) => `${uid}-${FIELD_IDS[k] ?? endpointFieldId(k) ?? k}`;
  const set = <K extends keyof FormValues>(k: K, val: FormValues[K]) =>
    setV((p) => ({ ...p, [k]: val }));
  const patch = (p: Partial<FormValues>) => setV((prev) => ({ ...prev, ...p }));
  const err = (k: string) => errors[k];

  useEffect(() => {
    if (focusTick > 0)
      root.current?.querySelector<HTMLInputElement>("input")?.focus();
  }, [focusTick]);

  function showErrors(errs: FieldErrors) {
    setErrors(errs);
    // Wait for aria-invalid to render before moving focus.
    setTimeout(() => {
      const names = [...Object.keys(FIELD_IDS), ...Object.keys(errs)];
      for (const name of names) {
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
      if (e instanceof ApiError && e.field && known(e.field)) {
        setTest(null);
        showErrors({ [e.field]: e.message });
      } else {
        setTest({
          pending: false,
          error: e instanceof Error ? e.message : t("servers.testAlert.error"),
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
          setTest((prev) => (prev ? { ...prev, blocked: true } : prev));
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
      if (e instanceof ApiError && e.field && known(e.field)) {
        showErrors({ [e.field]: e.message });
      } else {
        setFormError(
          e instanceof Error ? e.message : t("servers.serverForm.error.save"),
        );
      }
    } finally {
      setBusy(false);
    }
  }

  const passwordHint = v.passwordStored ? (
    <>{t("servers.serverForm.password.stored")} </>
  ) : (
    <>{t("servers.serverForm.password.hint")} </>
  );
  const quotaSet = v.quotaAmount.trim() !== "" || v.quotaPeriod !== "none";
  const title = server
    ? t("servers.serverForm.edit", { name: server.name || server.host })
    : t("servers.page.add");

  return (
    <div ref={root}>
      <Drawer
        inline
        title={title}
        description={t("servers.serverForm.description")}
        width="100%"
        footer={
          <>
            <Button variant="ghost" size="sm" onClick={onCancel}>
              {t("common.cancel")}
            </Button>
            <Button
              variant="secondary"
              size="sm"
              icon="plug"
              onClick={() => void testOnly()}
              disabled={test?.pending}
            >
              {t("common.test")}
            </Button>
            <Button
              size="sm"
              icon="check"
              onClick={() => void save(false)}
              disabled={busy}
            >
              {server
                ? t("servers.serverForm.saveChanges")
                : t("servers.serverForm.saveServer")}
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
            label={t("servers.serverForm.name")}
            value={v.name}
            error={err("name")}
            onChange={(e) => set("name", e.target.value)}
          />
          <div className="gz-form__hostport">
            <Input
              id={id("host")}
              label={t("servers.serverForm.host")}
              mono
              required
              autoComplete="off"
              value={v.host}
              error={err("host")}
              onChange={(e) => set("host", e.target.value)}
            />
            <Input
              id={id("port")}
              label={t("servers.serverForm.port")}
              mono
              inputMode="numeric"
              value={v.port}
              error={err("port")}
              onChange={(e) => set("port", e.target.value)}
            />
          </div>
          <Switch
            label={t("servers.serverForm.tls")}
            checked={v.tls}
            onChange={(e) => set("tls", e.target.checked)}
          />
          <EndpointsField
            uid={uid}
            v={v}
            errors={errors}
            set={set}
            patch={patch}
          />
          <div className="gz-form__2">
            <Input
              id={id("username")}
              label={t("servers.serverForm.username")}
              autoComplete="off"
              value={v.username}
              error={err("username")}
              onChange={(e) => set("username", e.target.value)}
            />
            <Input
              id={id("password")}
              label={t("servers.serverForm.password")}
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
              {showPassword && v.passwordTouched
                ? t("servers.serverForm.password.hide")
                : t("servers.serverForm.password.show")}
            </button>
          </p>
          <div className="gz-form__2">
            <Input
              id={id("max_conns")}
              label={t("servers.serverForm.maxConns")}
              mono
              inputMode="numeric"
              value={v.maxConns}
              error={err("max_conns")}
              hint={t("servers.serverForm.maxConns.hint")}
              onChange={(e) => set("maxConns", e.target.value)}
            />
            <Input
              id={id("pipeline_depth")}
              label={t("servers.serverForm.pipelineDepth")}
              mono
              inputMode="numeric"
              value={v.pipelineDepth}
              error={err("pipeline_depth")}
              onChange={(e) => set("pipelineDepth", e.target.value)}
            />
          </div>
          <Select
            id={id("ip_version")}
            label={t("servers.serverForm.ipVersion")}
            value={v.ipVersion}
            error={err("ip_version")}
            hint={t("servers.serverForm.ipVersion.hint")}
            options={[
              { value: "auto", label: t("servers.serverForm.ipVersion.auto") },
              { value: "ipv4", label: t("servers.serverForm.ipVersion.v4") },
              { value: "ipv6", label: t("servers.serverForm.ipVersion.v6") },
            ]}
            onChange={(e) => set("ipVersion", e.target.value as IpVersion)}
          />
          <Input
            id={id("proxy")}
            label={t("servers.serverForm.proxy")}
            mono
            placeholder={t("servers.serverForm.proxy.placeholder")}
            value={v.proxy}
            error={err("proxy")}
            hint={t("servers.serverForm.proxy.hint")}
            onChange={(e) => set("proxy", e.target.value)}
          />
          <RadioGroup
            label={t("servers.serverForm.role")}
            name={`${uid}-role`}
            row
            value={v.role}
            options={[
              { value: "primary", label: t("servers.serverCard.primary") },
              { value: "fallback", label: t("servers.serverCard.fallback") },
            ]}
            onChange={(r) => set("role", r as FormValues["role"])}
          />
          <Select
            id={id("account_id")}
            label={t("servers.serverForm.account")}
            value={v.accountId}
            error={err("account_id")}
            hint={t("servers.serverForm.account.hint")}
            options={[
              { value: "", label: t("servers.serverForm.account.own") },
              ...accounts.map((a) => ({ value: a.id ?? "", label: a.name })),
              {
                value: NEW_ACCOUNT,
                label: t("servers.serverForm.account.new"),
              },
            ]}
            onChange={(e) => set("accountId", e.target.value)}
          />
          <Input
            id={id("provider_group")}
            label={t("servers.serverForm.group")}
            value={v.providerGroup}
            error={err("provider_group")}
            hint={t("servers.serverForm.group.hint")}
            onChange={(e) => set("providerGroup", e.target.value)}
          />
          <Select
            id={id("when_down")}
            label={t("servers.serverForm.whenDown")}
            value={v.whenDown}
            hint={t("servers.serverForm.whenDown.hint")}
            options={[
              {
                value: "normal",
                label: t("servers.serverForm.whenDown.normal"),
              },
              {
                value: "required",
                label: t("servers.serverForm.whenDown.required"),
              },
              {
                value: "optional",
                label: t("servers.serverForm.whenDown.optional"),
              },
            ]}
            onChange={(e) => set("whenDown", e.target.value as WhenDown)}
          />
          {v.accountId === NEW_ACCOUNT && (
            <div className="gz-form__2">
              <Input
                id={id("account_name")}
                label={t("servers.accountsCard.name")}
                value={v.newAccountName}
                error={err("account_name")}
                onChange={(e) => set("newAccountName", e.target.value)}
              />
              <Input
                id={id("account_max")}
                label={t("servers.accountsCard.shared")}
                mono
                inputMode="numeric"
                value={v.newAccountMax}
                error={err("account_max")}
                hint={t("servers.accountsCard.shared.hint")}
                onChange={(e) => set("newAccountMax", e.target.value)}
              />
            </div>
          )}
          <div className="gz-form__2">
            <Input
              id={id("quota_bytes")}
              label={t("servers.serverForm.quota")}
              mono
              inputMode="decimal"
              placeholder={t("servers.serverForm.quota.placeholder")}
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
              label={t("servers.serverForm.retention")}
              mono
              inputMode="numeric"
              value={v.retentionDays}
              error={err("retention_days")}
              hint={t("servers.serverForm.retention.hint")}
              onChange={(e) => set("retentionDays", e.target.value)}
            />
          </div>
          <Switch
            label={t("servers.serverForm.skipRetention")}
            hint={t("servers.serverForm.skipRetention.hint")}
            checked={v.skipPastRetention}
            onChange={(e) => set("skipPastRetention", e.target.checked)}
          />
          {quotaSet && (
            <div className="gz-form__2">
              <Select
                label={t("servers.serverForm.quotaUnit")}
                value={v.quotaUnit}
                options={QUOTA_UNITS.map((u) => u.unit)}
                onChange={(e) => set("quotaUnit", e.target.value as QuotaUnit)}
              />
              <Select
                id={id("quota_period")}
                label={t("servers.serverForm.quotaPeriod")}
                value={v.quotaPeriod}
                error={err("quota_period")}
                options={[
                  { value: "none", label: t("servers.serverForm.period.none") },
                  {
                    value: "block",
                    label: t("servers.serverForm.period.block"),
                  },
                  {
                    value: "daily",
                    label: t("servers.serverForm.period.daily"),
                  },
                  {
                    value: "weekly",
                    label: t("servers.serverForm.period.weekly"),
                  },
                  {
                    value: "monthly",
                    label: t("servers.serverForm.period.monthly"),
                  },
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
              label={t("servers.serverForm.resetsOn")}
              value={v.quotaResetDay}
              error={err("quota_reset_day")}
              options={weekdays().map((d, i) => ({
                value: String(i),
                label: d,
              }))}
              onChange={(e) => set("quotaResetDay", e.target.value)}
            />
          )}
          {v.quotaPeriod === "monthly" && (
            <Input
              id={id("quota_reset_day")}
              label={t("servers.serverForm.resetsDay")}
              mono
              inputMode="numeric"
              value={v.quotaResetDay}
              error={err("quota_reset_day")}
              hint={t("servers.serverForm.resetsDay.hint")}
              onChange={(e) => set("quotaResetDay", e.target.value)}
            />
          )}
          <div className="gz-form__2">
            <Input
              id={id("priority")}
              label={t("servers.serverForm.priority")}
              mono
              inputMode="numeric"
              value={v.priority}
              error={err("priority")}
              hint={t("servers.serverForm.priority.hint")}
              onChange={(e) => set("priority", e.target.value)}
            />
            <Input
              id={id("cost_amount")}
              label={t("servers.serverForm.cost")}
              mono
              inputMode="decimal"
              placeholder={t("servers.serverForm.cost.placeholder")}
              value={v.costAmount}
              error={err("cost")}
              onChange={(e) => set("costAmount", e.target.value)}
            />
          </div>
          {v.costAmount.trim() !== "" && (
            <div className="gz-form__2">
              <Input
                label={t("servers.serverForm.currency")}
                mono
                maxLength={3}
                value={v.costCurrency}
                onChange={(e) => set("costCurrency", e.target.value)}
              />
              <Select
                label={t("servers.serverForm.costPer")}
                value={v.costPer}
                options={[
                  {
                    value: "block",
                    label: t("servers.serverForm.costPer.block"),
                  },
                  {
                    value: "month",
                    label: t("servers.serverForm.costPer.month"),
                  },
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
                    {t("servers.serverForm.saveAnyway")}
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
