import { useCallback, useEffect, useRef, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import {
  Button,
  Input,
  Select,
  SettingsRow,
  SettingsSection,
  Textarea,
} from "../ds/index.ts";
import { useSpeedMode } from "../format.ts";
import { t } from "../i18n/index.ts";
import type { Push } from "./common.tsx";
import { errorField, errorText } from "./helpers.ts";
import { parseHeaders } from "./headers.ts";
import {
  DEFAULT_UNIT,
  joinSpeed,
  speedUnitLabels,
  splitSpeed,
  type SpeedUnit,
} from "./units.ts";

interface WebSettings {
  http_connections_per_host?: number;
  http_bandwidth_limit?: number;
}

/** Connections per host and the speed limit of the web file downloads (GONZBD-224). */
function WebFilesSettings({ push }: { push: Push }) {
  const mode = useSpeedMode();
  const modeRef = useRef(mode);
  useEffect(() => {
    modeRef.current = mode;
  }, [mode]);
  const [conns, setConns] = useState<string | null>(null);
  const [amount, setAmount] = useState("0");
  const [unit, setUnit] = useState<SpeedUnit>(DEFAULT_UNIT[mode]);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [unavailable, setUnavailable] = useState(false);

  useEffect(() => {
    api<WebSettings>("/api/v1/settings/downloads").then(
      (s) => {
        setConns(String(s.http_connections_per_host ?? 4));
        const p = splitSpeed(s.http_bandwidth_limit ?? 0, modeRef.current);
        setAmount(p.amount);
        setUnit(p.unit);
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
    );
  }, [push]);

  async function save() {
    const errs: Record<string, string> = {};
    const n = (conns ?? "").trim();
    if (!/^\d+$/.test(n) || Number(n) < 1 || Number(n) > 16)
      errs.conns = t("settings.downloadsPane.web.connsError");
    const bytes = joinSpeed(amount, unit);
    if (bytes === null) errs.limit = t("settings.downloadsPane.limitError");
    setErrors(errs);
    if (Object.keys(errs).length > 0) return;
    try {
      await api("/api/v1/settings/downloads", {
        method: "PUT",
        body: {
          http_connections_per_host: Number(n),
          http_bandwidth_limit: bytes,
        },
      });
      push({ tone: "good", title: t("settings.downloadsPane.web.saved") });
    } catch (e) {
      if (errorField(e) || e instanceof ApiError)
        setErrors({ conns: errorText(e) });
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
      title={t("settings.downloadsPane.web.title")}
      description={t("settings.downloadsPane.web.description")}
      form
      footer={
        <Button
          size="sm"
          icon="check"
          disabled={conns === null}
          onClick={() => void save()}
        >
          {t("settings.downloadsPane.web.save")}
        </Button>
      }
    >
      <div
        className="gz-set-grid"
        role="form"
        aria-label={t("settings.downloadsPane.web.title")}
      >
        <Input
          label={t("settings.downloadsPane.web.conns")}
          mono
          inputMode="numeric"
          value={conns ?? ""}
          disabled={conns === null}
          error={errors.conns}
          hint={
            errors.conns
              ? undefined
              : t("settings.downloadsPane.web.conns.hint")
          }
          onChange={(e) => setConns(e.target.value)}
        />
        <Input
          label={t("settings.downloadsPane.web.limit")}
          mono
          inputMode="decimal"
          value={amount}
          disabled={conns === null}
          error={errors.limit}
          hint={
            errors.limit ? undefined : t("settings.downloadsPane.limit.hint")
          }
          onChange={(e) => setAmount(e.target.value)}
        />
        <Select
          label={t("settings.downloadsPane.unit")}
          options={speedUnitLabels(mode)}
          value={unit}
          onChange={(e) => setUnit(e.target.value as SpeedUnit)}
        />
      </div>
    </SettingsSection>
  );
}

interface Site {
  host: string;
  headers: Record<string, string>;
  cookie: string;
}

/** The headers and the cookie sent to one site when a web file is downloaded from it. */
function SitesSection({ push }: { push: Push }) {
  const [sites, setSites] = useState<Site[] | null>(null);
  const [host, setHost] = useState("");
  const [headers, setHeaders] = useState("");
  const [cookie, setCookie] = useState("");
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [unavailable, setUnavailable] = useState(false);

  const load = useCallback(
    () =>
      api<{ sites?: Site[] }>("/api/v1/settings/http-sites").then(
        (r) => setSites(r.sites ?? []),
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

  async function save() {
    const errs: Record<string, string> = {};
    if (!host.trim()) errs.host = t("settings.downloadsPane.sites.hostError");
    const parsed = parseHeaders(headers);
    if (parsed === null)
      errs.headers = t("settings.downloadsPane.sites.headerError");
    setErrors(errs);
    if (Object.keys(errs).length > 0) return;
    try {
      await api("/api/v1/settings/http-sites", {
        method: "PUT",
        body: { host: host.trim(), headers: parsed, cookie: cookie.trim() },
      });
      setHost("");
      setHeaders("");
      setCookie("");
      push({ tone: "good", title: t("settings.downloadsPane.sites.saved") });
      await load();
    } catch (e) {
      if (errorField(e) || e instanceof ApiError)
        setErrors({ headers: errorText(e) });
      else
        push({
          tone: "bad",
          title: t("common.couldNotSave"),
          body: errorText(e),
        });
    }
  }

  async function remove(h: string) {
    try {
      await api(`/api/v1/settings/http-sites/${encodeURIComponent(h)}`, {
        method: "DELETE",
      });
      push({ tone: "good", title: t("settings.downloadsPane.sites.removed") });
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
      title={t("settings.downloadsPane.sites.title")}
      description={t("settings.downloadsPane.sites.description")}
      form
      footer={
        <Button size="sm" icon="check" onClick={() => void save()}>
          {t("settings.downloadsPane.sites.save")}
        </Button>
      }
    >
      {sites !== null && sites.length === 0 && (
        <p className="gz-set-note">{t("settings.downloadsPane.sites.none")}</p>
      )}
      {(sites ?? []).map((s) => (
        <SettingsRow
          key={s.host}
          label={s.host}
          description={t("settings.downloadsPane.sites.summary", {
            headers: Object.keys(s.headers ?? {}).length,
            cookie: s.cookie ? "yes" : "no",
          })}
        >
          <Button
            size="sm"
            variant="secondary"
            aria-label={t("settings.downloadsPane.sites.removeAria", {
              host: s.host,
            })}
            onClick={() => void remove(s.host)}
          >
            {t("settings.downloadsPane.sites.remove")}
          </Button>
        </SettingsRow>
      ))}
      <div
        className="gz-set-grid"
        role="form"
        aria-label={t("settings.downloadsPane.sites.title")}
      >
        <Input
          label={t("settings.downloadsPane.sites.host")}
          mono
          value={host}
          error={errors.host}
          hint={
            errors.host
              ? undefined
              : t("settings.downloadsPane.sites.host.hint")
          }
          onChange={(e) => setHost(e.target.value)}
        />
        <Textarea
          label={t("settings.downloadsPane.sites.headers")}
          mono
          rows={3}
          value={headers}
          error={errors.headers}
          hint={
            errors.headers
              ? undefined
              : t("settings.downloadsPane.sites.headers.hint")
          }
          onChange={(e) => setHeaders(e.target.value)}
        />
        <Input
          label={t("settings.downloadsPane.sites.cookie")}
          mono
          value={cookie}
          hint={t("settings.downloadsPane.sites.cookie.hint")}
          onChange={(e) => setCookie(e.target.value)}
        />
      </div>
    </SettingsSection>
  );
}

/** Settings of the web file downloads: limits, and the logins of the sites. */
export function WebFilesSection({ push }: { push: Push }) {
  return (
    <>
      <WebFilesSettings push={push} />
      <SitesSection push={push} />
    </>
  );
}
