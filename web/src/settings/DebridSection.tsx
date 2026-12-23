import { useCallback, useEffect, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import type { DebridAccount } from "../api/types.ts";
import {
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

/**
 * The debrid accounts (GONZBD-227): the API token of a service, saved as a secret and shown masked,
 * with a test that asks the service who the token belongs to.
 */
export function DebridSection({ push }: { push: Push }) {
  const [accounts, setAccounts] = useState<DebridAccount[] | null>(null);
  const [services, setServices] = useState<Service[]>([]);
  const [name, setName] = useState("");
  const [service, setService] = useState("");
  const [token, setToken] = useState("");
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
    setErrors(errs);
    if (Object.keys(errs).length > 0) return;
    try {
      await api("/api/v1/settings/debrid-accounts", {
        method: "POST",
        body: { name: name.trim(), service, token: token.trim() },
      });
      setName("");
      setToken("");
      push({ tone: "good", title: t("settings.debrid.saved") });
      await load();
    } catch (e) {
      const f = errorField(e);
      if (f === "name" || f === "token") setErrors({ [f]: errorText(e) });
      else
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
      await load();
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
      title={t("settings.debrid.title")}
      description={t("settings.debrid.description")}
      form
      footer={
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
      }
    >
      {accounts !== null && accounts.length === 0 && (
        <p className="gz-set-note">{t("settings.debrid.none")}</p>
      )}
      {(accounts ?? []).map((a) => (
        <SettingsRow key={a.id} label={a.name} description={label(a.service)}>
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
      ))}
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
      </div>
    </SettingsSection>
  );
}
