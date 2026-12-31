import { useCallback, useEffect, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import type { DebridAccount, DebridHealth } from "../api/types.ts";
import {
  Badge,
  Button,
  Input,
  Select,
  SettingsRow,
  SettingsSection,
} from "../ds/index.ts";
import { formatDate } from "../format.ts";
import { t } from "../i18n/index.ts";
import type { Push } from "./common.tsx";
import { errorField, errorText } from "./helpers.ts";

/** Slots are a whole number from 0 (no limit of Gonzo's) to 1000. */
const validSlots = (v: string): boolean =>
  /^\d{1,4}$/.test(v.trim()) && Number(v) <= 1000;

interface Service {
  id: string;
  label: string;
}

interface TestResult {
  ok: boolean;
  username?: string;
  premium?: boolean;
  expires_at?: string;
  error?: string;
}

const STATE_TONE: Record<DebridHealth["state"], string> = {
  ok: "good",
  unknown: "neutral",
  refused: "bad",
  expired: "bad",
  down: "warn",
  rate_limited: "warn",
  full: "info",
};

/** The text of an account's health state, in the page's language. */
function stateLabel(state: DebridHealth["state"]): string {
  switch (state) {
    case "ok":
      return t("settings.debrid.state.ok");
    case "refused":
      return t("settings.debrid.state.refused");
    case "expired":
      return t("settings.debrid.state.expired");
    case "down":
      return t("settings.debrid.state.down");
    case "rate_limited":
      return t("settings.debrid.state.rateLimited");
    case "full":
      return t("settings.debrid.state.full");
    default:
      return t("settings.debrid.state.unknown");
  }
}

/**
 * What is known of an account (GONZBD-295): the state, the premium and its days left, the slots in
 * use, when a rate-limited or failing service is tried again and the recent errors.
 */
function HealthDetails({ a }: { a: DebridAccount }) {
  const h = a.health;
  if (!h) return null;
  const lines: string[] = [];
  if (h.premium_expires_at) {
    const days = h.premium_days_left ?? 0;
    lines.push(
      days < 0
        ? t("settings.debrid.premiumEnded", {
            date: formatDate(h.premium_expires_at),
          })
        : t("settings.debrid.premiumUntil", {
            date: formatDate(h.premium_expires_at),
            days,
          }),
    );
  } else if (h.premium === false) {
    lines.push(t("settings.debrid.premiumNone"));
  } else if (h.premium === true) {
    lines.push(t("settings.debrid.premiumUnknown"));
  }
  if (h.slots > 0)
    lines.push(
      t("settings.debrid.slotsUsed", { used: h.slots_in_use, slots: h.slots }),
    );
  else if (h.slots_in_use > 0)
    lines.push(t("settings.debrid.slotsRunning", { used: h.slots_in_use }));
  if (h.backoff_until)
    lines.push(
      t("settings.debrid.backoff", { time: formatDate(h.backoff_until) }),
    );
  return (
    <div className="gz-set-note" data-testid={`debrid-health-${a.id}`}>
      {lines.map((l) => (
        <div key={l}>{l}</div>
      ))}
      {h.recent_errors.length > 0 && (
        <div>
          {t("settings.debrid.errors")}
          <ul>
            {h.recent_errors.slice(-3).map((e) => (
              <li key={e.at + e.message}>
                {formatDate(e.at)}: {e.message}
              </li>
            ))}
          </ul>
        </div>
      )}
    </div>
  );
}

/**
 * The debrid accounts (GONZBD-227): the API token of a service, saved as a secret and shown masked,
 * with a test that asks the service who the token belongs to. Each account shows its health
 * (GONZBD-295) and how many jobs may run at it at once.
 */
export function DebridSection({
  push,
  focus,
  adding,
  onChanged,
}: {
  push: Push;
  /** Shows only the account with this id (the Sources page's selected source). */
  focus?: string;
  /** Shows only the form that adds an account. */
  adding?: boolean;
  /** Called after an account was added, changed or removed. */
  onChanged?: () => void;
}) {
  const [accounts, setAccounts] = useState<DebridAccount[] | null>(null);
  const [services, setServices] = useState<Service[]>([]);
  const [name, setName] = useState("");
  const [service, setService] = useState("");
  const [token, setToken] = useState("");
  const [slots, setSlots] = useState("0");
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [unavailable, setUnavailable] = useState(false);

  const load = useCallback(
    () =>
      api<{ accounts?: DebridAccount[]; services?: Service[] }>(
        "/api/v1/settings/debrid-accounts",
      ).then(
        (r) => {
          setAccounts(r.accounts ?? []);
          setServices(r.services ?? []);
          setService((s) => s || r.services?.[0]?.id || "");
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
      ),
    [push],
  );
  useEffect(() => {
    void load();
  }, [load]);
  const reload = async () => {
    await load();
    onChanged?.();
  };

  const label = (id: string) => services.find((s) => s.id === id)?.label ?? id;

  function show(r: TestResult, svc: string) {
    if (!r.ok) {
      push({
        tone: "bad",
        title: t("settings.debrid.testBad"),
        body: r.error ?? "",
      });
      return;
    }
    const plan = r.premium
      ? r.expires_at
        ? t("settings.debrid.testPremium", {
            date: formatDate(r.expires_at),
          })
        : t("settings.debrid.testPremiumOpen")
      : t("settings.debrid.testFree");
    push({
      tone: "good",
      title: t("settings.debrid.testOk", { service: label(svc) }),
      body: t("settings.debrid.testBody", { user: r.username ?? "", plan }),
    });
  }

  async function test(body: { id?: string; service?: string; token?: string }) {
    try {
      const r = await api<TestResult>("/api/v1/settings/debrid-accounts/test", {
        method: "POST",
        body,
      });
      show(
        r,
        body.service ?? accounts?.find((a) => a.id === body.id)?.service ?? "",
      );
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.debrid.testBad"),
        body: errorText(e),
      });
    }
  }

  async function save() {
    const errs: Record<string, string> = {};
    if (!name.trim()) errs.name = t("settings.debrid.nameError");
    if (!token.trim()) errs.token = t("settings.debrid.tokenError");
    if (!validSlots(slots)) errs.slots = t("settings.debrid.slotsError");
    setErrors(errs);
    if (Object.keys(errs).length > 0) return;
    try {
      await api("/api/v1/settings/debrid-accounts", {
        method: "POST",
        body: {
          name: name.trim(),
          service,
          token: token.trim(),
          slots: Number(slots),
        },
      });
      setName("");
      setToken("");
      setSlots("0");
      push({ tone: "good", title: t("settings.debrid.saved") });
      await reload();
    } catch (e) {
      const f = errorField(e);
      if (f === "name" || f === "token" || f === "slots")
        setErrors({ [f]: errorText(e) });
      else
        push({
          tone: "bad",
          title: t("common.couldNotSave"),
          body: errorText(e),
        });
    }
  }

  async function changeSlots(a: DebridAccount, value: string) {
    if (!validSlots(value) || Number(value) === (a.slots ?? 0)) return;
    try {
      await api(
        `/api/v1/settings/debrid-accounts/${encodeURIComponent(a.id)}`,
        {
          method: "PUT",
          body: {
            name: a.name,
            service: a.service,
            token: a.token,
            slots: Number(value),
          },
        },
      );
      await reload();
    } catch (e) {
      push({
        tone: "bad",
        title: t("common.couldNotSave"),
        body: errorText(e),
      });
    }
  }

  async function remove(a: DebridAccount) {
    try {
      await api(
        `/api/v1/settings/debrid-accounts/${encodeURIComponent(a.id)}`,
        {
          method: "DELETE",
        },
      );
      push({ tone: "good", title: t("settings.debrid.removed") });
      await reload();
    } catch (e) {
      push({
        tone: "bad",
        title: t("common.couldNotSave"),
        body: errorText(e),
      });
    }
  }

  if (unavailable) return null;
  const rows = adding
    ? []
    : (accounts ?? []).filter((a) => !focus || a.id === focus);
  return (
    <SettingsSection
      title={t("settings.debrid.title")}
      description={focus ? undefined : t("settings.debrid.description")}
      form
      footer={
        focus ? undefined : (
          <>
            <Button
              size="sm"
              variant="secondary"
              disabled={!token.trim()}
              onClick={() => void test({ service, token: token.trim() })}
            >
              {t("settings.debrid.testToken")}
            </Button>
            <Button size="sm" icon="check" onClick={() => void save()}>
              {t("settings.debrid.save")}
            </Button>
          </>
        )
      }
    >
      {accounts !== null && accounts.length === 0 && !focus && !adding && (
        <p className="gz-set-note">{t("settings.debrid.none")}</p>
      )}
      {rows.map((a) => (
        <div key={a.id}>
          <SettingsRow label={a.name} description={label(a.service)}>
            {a.health && (
              <Badge tone={STATE_TONE[a.health.state]} dot>
                {stateLabel(a.health.state)}
              </Badge>
            )}
            {a.health?.premium_expiring && a.health.state !== "expired" && (
              <Badge tone="warn" icon="triangle-alert">
                {t("settings.debrid.premiumSoon")}
              </Badge>
            )}
            <input
              className="az-input"
              type="number"
              min={0}
              max={1000}
              style={{ width: 80 }}
              aria-label={t("settings.debrid.slotsAria", { name: a.name })}
              defaultValue={a.slots ?? 0}
              key={`${a.id}-${a.slots ?? 0}`}
              onBlur={(e) => void changeSlots(a, e.target.value)}
            />
            <Button
              size="sm"
              variant="secondary"
              aria-label={t("settings.debrid.testAria", { name: a.name })}
              onClick={() => void test({ id: a.id })}
            >
              {t("settings.debrid.test")}
            </Button>
            <Button
              size="sm"
              variant="secondary"
              aria-label={t("settings.debrid.removeAria", { name: a.name })}
              onClick={() => void remove(a)}
            >
              {t("settings.debrid.remove")}
            </Button>
          </SettingsRow>
          <HealthDetails a={a} />
        </div>
      ))}
      {!focus && (
        <div
          className="gz-set-grid"
          role="form"
          aria-label={t("settings.debrid.title")}
        >
          <Input
            label={t("settings.debrid.name")}
            value={name}
            error={errors.name}
            onChange={(e) => setName(e.target.value)}
          />
          <Select
            label={t("settings.debrid.service")}
            options={services.map((s) => ({ value: s.id, label: s.label }))}
            value={service}
            onChange={(e) => setService(e.target.value)}
          />
          <Input
            label={t("settings.debrid.token")}
            mono
            type="password"
            autoComplete="off"
            value={token}
            error={errors.token}
            hint={errors.token ? undefined : t("settings.debrid.token.hint")}
            onChange={(e) => setToken(e.target.value)}
          />
          <Input
            label={t("settings.debrid.slots")}
            mono
            inputMode="numeric"
            value={slots}
            error={errors.slots}
            hint={errors.slots ? undefined : t("settings.debrid.slots.hint")}
            onChange={(e) => setSlots(e.target.value)}
          />
        </div>
      )}
    </SettingsSection>
  );
}
