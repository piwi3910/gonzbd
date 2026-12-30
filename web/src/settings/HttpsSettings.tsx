import { useEffect, useRef, useState } from "react";
import { ApiError, api } from "../api/client.ts";
import {
  Badge,
  Button,
  Checkbox,
  Input,
  Modal,
  Select,
  SettingsRow,
  SettingsSection,
  Switch,
  Textarea,
} from "../ds/index.ts";
import { formatDate } from "../format.ts";
import { t } from "../i18n/index.ts";
import type { Push } from "./common.tsx";
import { errorField, errorText } from "./helpers.ts";
import { useLoad } from "./hooks.ts";
import {
  LETSENCRYPT_TERMS,
  fieldErrorText,
  isSet,
  problemText,
  type AcmeSettings,
  type AcmeState,
} from "./https.ts";
import "./instance.css";

const MASK = "********";
const PRODUCTION = "production";
const STAGING = "staging";

const lines = (s: string): string[] =>
  s
    .split(/[\n,]/)
    .map((l) => l.trim())
    .filter(Boolean);

const TONE: Record<AcmeState, "neutral" | "good" | "warn" | "bad" | "info"> = {
  off: "neutral",
  pending: "warn",
  issuing: "info",
  ready: "good",
  failed: "bad",
};

function stateText(s: AcmeState): string {
  switch (s) {
    case "pending":
      return t("https.state.pending");
    case "issuing":
      return t("https.state.issuing");
    case "ready":
      return t("https.state.ready");
    case "failed":
      return t("https.state.failed");
    default:
      return t("https.state.off");
  }
}

/** The editable fields, as text. */
interface Form {
  enabled: boolean;
  domains: string;
  email: string;
  directory: string;
  https_listen: string;
  challenge_listen: string;
  challenge: string;
  dns_provider: string;
  dns_zone: string;
  dns_server: string;
  dns_key_name: string;
  dns_key_algorithm: string;
  dns_secret: string;
}

const toForm = (d: AcmeSettings): Form => ({
  enabled: d.enabled,
  domains: d.domains.join("\n"),
  email: d.email,
  directory: d.directory,
  https_listen: d.https_listen,
  challenge_listen: d.challenge_listen,
  challenge: d.challenge,
  dns_provider: d.dns_provider,
  dns_zone: d.dns_zone,
  dns_server: d.dns_server,
  dns_key_name: d.dns_key_name,
  dns_key_algorithm: d.dns_key_algorithm || "hmac-sha256",
  dns_secret: d.dns_secret,
});

/**
 * HTTPS from a Let's Encrypt certificate, Settings -> Network (GONZBD-352). Off until switched on; a
 * reverse proxy stays the usual setup. Turning it on asks first, with the authority's terms.
 */
export function HttpsSettings({ push }: { push: Push }) {
  const d = useLoad<AcmeSettings>("/api/v1/settings/network/acme");
  const [form, setForm] = useState<Form | null>(null);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);
  const [asking, setAsking] = useState(false);
  const [accepted, setAccepted] = useState(false);
  const edited = useRef(false);

  const data = d.data;
  useEffect(() => {
    if (!data || edited.current) return;
    setForm(toForm(data));
  }, [data]);

  // While a certificate is being got, look again now and then.
  const state = data?.status.state;
  const reload = d.reload;
  useEffect(() => {
    if (state !== "pending" && state !== "issuing") return;
    const id = setInterval(reload, 5000);
    return () => clearInterval(id);
  }, [state, reload]);

  if (!data || !form) {
    return (
      <SettingsSection
        title={t("https.title")}
        description={t("https.description")}
      >
        <SettingsRow label={t("https.enable")}>
          <span className="gz-set-mono">
            {d.loading ? "…" : (d.error || t("https.loadFailed")).slice(0, 120)}
          </span>
        </SettingsRow>
      </SettingsSection>
    );
  }

  const set = (k: keyof Form, v: string | boolean) => {
    edited.current = true;
    setForm((cur) => (cur ? { ...cur, [k]: v } : cur));
    setErrors((cur) =>
      Object.fromEntries(Object.entries(cur).filter(([f]) => f !== k)),
    );
  };

  const known = form.directory === PRODUCTION || form.directory === STAGING;
  const dns = form.challenge === "dns-01";
  const rfc = dns && form.dns_provider === "rfc2136";

  async function save(over: Partial<Form> = {}, acceptTerms = false) {
    const f = { ...form!, ...over };
    setErrors({});
    setBusy(true);
    try {
      const next = await api<AcmeSettings>("/api/v1/settings/network/acme", {
        method: "PUT",
        body: {
          enabled: f.enabled,
          domains: lines(f.domains),
          email: f.email.trim(),
          directory: f.directory,
          ...(acceptTerms ? { accept_terms: true } : {}),
          https_listen: f.https_listen.trim(),
          challenge_listen: f.challenge_listen.trim(),
          challenge: f.challenge,
          dns_provider: f.dns_provider,
          dns_zone: f.dns_zone.trim(),
          dns_server: f.dns_server.trim(),
          dns_key_name: f.dns_key_name.trim(),
          dns_key_algorithm: rfc ? f.dns_key_algorithm : "",
          dns_secret: f.dns_secret.trim(),
        },
      });
      edited.current = false;
      d.set(next);
      setForm(toForm(next));
      setAsking(false);
      push({ tone: "good", title: t("https.saved") });
    } catch (e) {
      setAsking(false);
      const text =
        (e instanceof ApiError && fieldErrorText(e.reason)) || errorText(e);
      const field = errorField(e);
      if (field) setErrors({ [field]: text });
      else push({ tone: "bad", title: t("common.couldNotSave"), body: text });
    } finally {
      setBusy(false);
    }
  }

  // Turning it on is asked about first, unless it was on already.
  const onSave = () => {
    if (form.enabled && !data.enabled) {
      setAccepted(data.accept_terms);
      setAsking(true);
    } else void save();
  };

  const cert = isSet(data.status.not_after);
  const lastError = data.status.last_error;
  const letsEncrypt =
    form.directory === PRODUCTION || form.directory === STAGING;

  return (
    <>
      <SettingsSection
        title={t("https.title")}
        description={t("https.description")}
        footer={
          <Button size="sm" icon="check" disabled={busy} onClick={onSave}>
            {t("https.save")}
          </Button>
        }
        footerNote={t("https.footerNote")}
      >
        <SettingsRow
          label={t("https.enable")}
          description={t("https.enable.hint")}
        >
          <Switch
            aria-label={t("https.enable")}
            checked={form.enabled}
            onChange={(e) => set("enabled", e.target.checked)}
          />
        </SettingsRow>
        <SettingsRow label={t("https.status")}>
          <div className="gz-set-update">
            <Badge tone={TONE[data.status.state]} dot>
              {stateText(data.status.state)}
            </Badge>
            {lastError && (
              <span data-testid="https-problem">{problemText(lastError)}</span>
            )}
            {isSet(data.status.next_attempt) && data.status.failures > 0 && (
              <small>
                {t("https.nextAttempt", {
                  when: formatDate(data.status.next_attempt),
                })}
              </small>
            )}
          </div>
        </SettingsRow>
        {cert && (
          <>
            <SettingsRow label={t("https.cert.names")}>
              <span className="gz-set-mono" data-testid="https-names">
                {data.status.domains.join(", ")}
              </span>
            </SettingsRow>
            <SettingsRow label={t("https.cert.issuer")}>
              <span className="gz-set-mono">{data.status.issuer || "—"}</span>
            </SettingsRow>
            <SettingsRow label={t("https.cert.expires")}>
              <span className="gz-set-mono">
                {formatDate(data.status.not_after)}
              </span>
            </SettingsRow>
          </>
        )}
        <SettingsRow
          label={t("https.domains")}
          description={t("https.domains.hint")}
        >
          <div className="gz-set-w--path">
            <Textarea
              mono
              rows={2}
              aria-label={t("https.domains")}
              placeholder="gonzo.example.com"
              value={form.domains}
              error={errors.domains}
              onChange={(e) => set("domains", e.target.value)}
            />
          </div>
        </SettingsRow>
        <SettingsRow
          label={t("https.email")}
          description={t("https.email.hint")}
        >
          <div className="gz-set-w--path">
            <Input
              size="sm"
              mono
              aria-label={t("https.email")}
              value={form.email}
              error={errors.email}
              onChange={(e) => set("email", e.target.value)}
            />
          </div>
        </SettingsRow>
        <SettingsRow
          label={t("https.directory")}
          description={t("https.directory.hint")}
        >
          <div className="gz-set-w--path">
            <Select
              size="sm"
              aria-label={t("https.directory")}
              value={form.directory}
              error={errors.directory}
              options={[
                { value: PRODUCTION, label: t("https.directory.production") },
                { value: STAGING, label: t("https.directory.staging") },
                ...(known
                  ? []
                  : [
                      {
                        value: form.directory,
                        label: t("https.directory.custom", {
                          url: form.directory,
                        }),
                      },
                    ]),
              ]}
              onChange={(e) => set("directory", e.target.value)}
            />
          </div>
        </SettingsRow>
        <SettingsRow
          label={t("https.listen")}
          description={t("https.listen.hint")}
        >
          <div className="gz-set-w--path">
            <Input
              size="sm"
              mono
              aria-label={t("https.listen")}
              placeholder=":8443"
              value={form.https_listen}
              error={errors.https_listen}
              onChange={(e) => set("https_listen", e.target.value)}
            />
          </div>
        </SettingsRow>
        <SettingsRow
          label={t("https.challenge")}
          description={t("https.challenge.hint")}
        >
          <div className="gz-set-w--path">
            <Select
              size="sm"
              aria-label={t("https.challenge")}
              value={form.challenge}
              error={errors.challenge}
              options={[
                { value: "http-01", label: t("https.challenge.http") },
                { value: "dns-01", label: t("https.challenge.dns") },
              ]}
              onChange={(e) => set("challenge", e.target.value)}
            />
          </div>
        </SettingsRow>
        {!dns && (
          <SettingsRow
            label={t("https.challengeListen")}
            description={t("https.challengeListen.hint")}
          >
            <div className="gz-set-w--path">
              <Input
                size="sm"
                mono
                aria-label={t("https.challengeListen")}
                placeholder=":80"
                value={form.challenge_listen}
                error={errors.challenge_listen}
                onChange={(e) => set("challenge_listen", e.target.value)}
              />
            </div>
          </SettingsRow>
        )}
        {dns && (
          <>
            <SettingsRow label={t("https.dnsProvider")}>
              <div className="gz-set-w--path">
                <Select
                  size="sm"
                  aria-label={t("https.dnsProvider")}
                  value={form.dns_provider}
                  error={errors.dns_provider}
                  options={[
                    { value: "", label: t("https.provider.none") },
                    {
                      value: "cloudflare",
                      label: t("https.provider.cloudflare"),
                    },
                    { value: "rfc2136", label: t("https.provider.rfc2136") },
                  ]}
                  onChange={(e) => set("dns_provider", e.target.value)}
                />
              </div>
            </SettingsRow>
            <SettingsRow
              label={t("https.dnsZone")}
              description={t("https.dnsZone.hint")}
            >
              <div className="gz-set-w--path">
                <Input
                  size="sm"
                  mono
                  aria-label={t("https.dnsZone")}
                  placeholder="example.com"
                  value={form.dns_zone}
                  error={errors.dns_zone}
                  onChange={(e) => set("dns_zone", e.target.value)}
                />
              </div>
            </SettingsRow>
            {rfc && (
              <>
                <SettingsRow
                  label={t("https.dnsServer")}
                  description={t("https.dnsServer.hint")}
                >
                  <div className="gz-set-w--path">
                    <Input
                      size="sm"
                      mono
                      aria-label={t("https.dnsServer")}
                      placeholder="ns1.example.com:53"
                      value={form.dns_server}
                      error={errors.dns_server}
                      onChange={(e) => set("dns_server", e.target.value)}
                    />
                  </div>
                </SettingsRow>
                <SettingsRow label={t("https.dnsKeyName")}>
                  <div className="gz-set-w--path">
                    <Input
                      size="sm"
                      mono
                      aria-label={t("https.dnsKeyName")}
                      value={form.dns_key_name}
                      error={errors.dns_key_name}
                      onChange={(e) => set("dns_key_name", e.target.value)}
                    />
                  </div>
                </SettingsRow>
                <SettingsRow label={t("https.dnsKeyAlgorithm")}>
                  <div className="gz-set-w--path">
                    <Select
                      size="sm"
                      aria-label={t("https.dnsKeyAlgorithm")}
                      value={form.dns_key_algorithm}
                      error={errors.dns_key_algorithm}
                      options={["hmac-sha256", "hmac-sha384", "hmac-sha512"]}
                      onChange={(e) => set("dns_key_algorithm", e.target.value)}
                    />
                  </div>
                </SettingsRow>
              </>
            )}
            <SettingsRow
              label={
                rfc
                  ? t("https.dnsSecret.rfc2136")
                  : t("https.dnsSecret.cloudflare")
              }
              description={t("https.dnsSecret.hint")}
            >
              <div className="gz-set-w--path">
                <Input
                  size="sm"
                  mono
                  type="password"
                  autoComplete="off"
                  aria-label={
                    rfc
                      ? t("https.dnsSecret.rfc2136")
                      : t("https.dnsSecret.cloudflare")
                  }
                  value={form.dns_secret}
                  error={errors.dns_secret}
                  onFocus={() => {
                    if (form.dns_secret === MASK) set("dns_secret", "");
                  }}
                  onBlur={() => {
                    if (form.dns_secret === "" && data.dns_secret === MASK)
                      set("dns_secret", MASK);
                  }}
                  onChange={(e) => set("dns_secret", e.target.value)}
                />
              </div>
            </SettingsRow>
          </>
        )}
        {errors.accept_terms && (
          <SettingsRow label={t("https.confirm.terms")}>
            <span role="alert">{errors.accept_terms}</span>
          </SettingsRow>
        )}
      </SettingsSection>
      {asking && (
        <Modal
          title={t("https.confirm.title")}
          onClose={() => setAsking(false)}
          actions={
            <>
              <Button variant="ghost" onClick={() => setAsking(false)}>
                {t("common.cancel")}
              </Button>
              {form.directory === PRODUCTION && (
                <Button
                  variant="secondary"
                  disabled={busy || !accepted}
                  onClick={() => void save({ directory: STAGING }, true)}
                >
                  {t("https.confirm.useStaging")}
                </Button>
              )}
              <Button
                icon="check"
                disabled={busy || !accepted}
                onClick={() => void save({}, true)}
              >
                {t("https.confirm.turnOn")}
              </Button>
            </>
          }
        >
          <p>{t("https.confirm.body")}</p>
          <p>
            {letsEncrypt ? (
              <a
                href={LETSENCRYPT_TERMS}
                target="_blank"
                rel="noopener noreferrer"
              >
                {t("https.confirm.termsLink")}
              </a>
            ) : (
              t("https.confirm.customTerms", { url: data.directory_url })
            )}
          </p>
          <Checkbox
            label={t("https.confirm.terms")}
            checked={accepted}
            onChange={(e) => setAccepted(e.target.checked)}
          />
          {form.directory === PRODUCTION && <p>{t("https.confirm.staging")}</p>}
        </Modal>
      )}
    </>
  );
}
