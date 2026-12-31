import { useEffect, useRef, useState } from "react";
import { api } from "../api/client.ts";
import {
  Alert,
  Button,
  Input,
  SettingsRow,
  SettingsSection,
  Textarea,
} from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { LoadState, type Push } from "./common.tsx";
import { DnsSection } from "./DnsSection.tsx";
import { DscpSection } from "./DscpSection.tsx";
import { VerifyTlsSection } from "./VerifyTlsSection.tsx";
import { errorField, errorText } from "./helpers.ts";
import { HttpsSettings } from "./HttpsSettings.tsx";
import { useLoad } from "./hooks.ts";
import type { NetworkSettings } from "./instance.ts";
import "./instance.css";
import "./v2notify.css";
import { StatCard, StatStrip } from "../v2/index.ts";

const lines = (s: string): string[] =>
  s
    .split(/[\n,]/)
    .map((l) => l.trim())
    .filter(Boolean);

/** Trusted proxies, the public URL and the outbound HTTP proxy. */
export function NetworkPane({ push }: { push: Push }) {
  const n = useLoad<NetworkSettings>("/api/v1/settings/network");
  const [proxies, setProxies] = useState("");
  const [pub, setPub] = useState("");
  const [out, setOut] = useState("");
  const [news, setNews] = useState("");
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);

  const data = n.data;
  // Unsaved edits survive a reload of the data (an event stream reconnect
  // refetches it); the fields follow the server again after a save.
  const edited = useRef(false);
  useEffect(() => {
    if (!data || edited.current) return;
    setProxies(data.trusted_proxies.join("\n"));
    setPub(data.public_url);
    setOut(data.outbound_proxy);
    setNews(data.news_proxy ?? "");
  }, [data]);

  if (!data) {
    return (
      <LoadState
        loading={n.loading}
        error={n.error}
        onRetry={n.reload}
        what={t("settings.networkPane.what")}
      />
    );
  }
  const locked = (k: "trusted_proxies" | "public_url") =>
    data.provisioned.includes(k);

  async function save(body: Record<string, unknown>, title: string) {
    setErrors({});
    setBusy(true);
    try {
      const next = await api<NetworkSettings>("/api/v1/settings/network", {
        method: "PUT",
        body,
      });
      edited.current = false;
      n.set(next);
      push({ tone: "good", title });
    } catch (e) {
      const f = errorField(e);
      if (f) setErrors({ [f]: errorText(e) });
      else
        push({
          tone: "bad",
          title: t("common.couldNotSave"),
          body: errorText(e),
        });
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      {data.restart_required && (
        <Alert tone="warn" title={t("settings.networkPane.restartTitle")}>
          {t("settings.networkPane.restartBody")}
        </Alert>
      )}
      <div className="gz-n2-strip">
        <StatStrip label={t("v2n.strip.label")}>
          <StatCard
            label={t("v2n.strip.url")}
            value={
              data.public_url
                ? new URL(data.public_url, "http://x").host
                : t("v2n.strip.notSet")
            }
          />
          <StatCard
            label={t("v2n.strip.proxy")}
            value={
              data.outbound_proxy || data.news_proxy
                ? t("v2n.strip.set")
                : t("v2n.strip.off")
            }
          />
          <StatCard
            label={t("v2n.strip.dns")}
            value={
              (data.dns_servers ?? []).length > 0
                ? t("v2n.strip.servers", { count: data.dns_servers.length })
                : t("v2n.strip.system")
            }
          />
          <StatCard
            label={t("v2n.strip.ipv6")}
            // i18n: v2n.ipv6.*
            value={t(`v2n.ipv6.${data.ipv6 ?? "enabled"}`)}
          />
          <StatCard
            label={t("v2n.strip.tls")}
            value={
              (data.unverified_tls ?? []).length > 0
                ? t("v2n.strip.tlsOff", { count: data.unverified_tls.length })
                : t("v2n.strip.tlsAll")
            }
            tone={(data.unverified_tls ?? []).length > 0 ? "warn" : undefined}
          />
        </StatStrip>
      </div>
      <SettingsSection
        title={t("settings.networkPane.reverse.title")}
        description={t("settings.networkPane.reverse.description")}
        footer={
          <Button
            size="sm"
            icon="check"
            disabled={busy}
            onClick={() =>
              void save(
                {
                  ...(locked("trusted_proxies")
                    ? {}
                    : { trusted_proxies: lines(proxies) }),
                  ...(locked("public_url") ? {} : { public_url: pub.trim() }),
                },
                t("settings.networkPane.reverse.saved"),
              )
            }
          >
            {t("settings.networkPane.reverse.save")}
          </Button>
        }
        footerNote={t("settings.networkPane.reverse.footerNote")}
      >
        <SettingsRow
          label={t("settings.networkPane.trusted")}
          description={
            locked("trusted_proxies")
              ? t("settings.networkPane.trusted.locked")
              : t("settings.networkPane.trusted.hint")
          }
        >
          <div className="gz-set-w--path">
            <Textarea
              mono
              rows={3}
              aria-label={t("settings.networkPane.trusted")}
              placeholder="172.16.0.0/12"
              value={proxies}
              disabled={locked("trusted_proxies")}
              error={errors.trusted_proxies}
              onChange={(e) => {
                edited.current = true;
                setProxies(e.target.value);
              }}
            />
          </div>
        </SettingsRow>
        <SettingsRow
          label={t("settings.networkPane.publicUrl")}
          description={
            locked("public_url")
              ? t("settings.networkPane.publicUrl.locked")
              : t("settings.networkPane.publicUrl.hint")
          }
        >
          <div className="gz-set-w--path">
            <Input
              size="sm"
              mono
              aria-label={t("settings.networkPane.publicUrl")}
              placeholder="https://downloads.example.com"
              value={pub}
              disabled={locked("public_url")}
              error={errors.public_url}
              onChange={(e) => {
                edited.current = true;
                setPub(e.target.value);
              }}
            />
          </div>
        </SettingsRow>
        <SettingsRow
          label={t("settings.networkPane.listen")}
          description={t("settings.networkPane.listen.hint")}
        >
          <span className="gz-set-mono">{data.listen || "—"}</span>
        </SettingsRow>
      </SettingsSection>
      <SettingsSection
        title={t("settings.networkPane.web.title")}
        description={t("settings.networkPane.web.description")}
        footer={
          <Button
            size="sm"
            icon="check"
            disabled={busy}
            onClick={() =>
              void save(
                { outbound_proxy: out.trim() },
                out.trim()
                  ? t("settings.networkPane.web.saved")
                  : t("settings.networkPane.web.removed"),
              )
            }
          >
            {t("settings.networkPane.web.save")}
          </Button>
        }
        footerNote={t("settings.networkPane.web.footerNote")}
      >
        <SettingsRow
          label={t("settings.networkPane.proxyAddress")}
          description={t("settings.networkPane.web.hint")}
        >
          <div className="gz-set-w--path">
            <Input
              size="sm"
              mono
              aria-label={t("settings.networkPane.web.title")}
              placeholder="http://proxy.lan:3128"
              value={out}
              error={errors.outbound_proxy}
              onChange={(e) => {
                edited.current = true;
                setOut(e.target.value);
              }}
            />
          </div>
        </SettingsRow>
      </SettingsSection>
      <SettingsSection
        title={t("settings.networkPane.news.title")}
        description={t("settings.networkPane.news.description")}
        footer={
          <Button
            size="sm"
            icon="check"
            disabled={busy}
            onClick={() =>
              void save(
                { news_proxy: news.trim() },
                news.trim()
                  ? t("settings.networkPane.news.saved")
                  : t("settings.networkPane.news.removed"),
              )
            }
          >
            {t("settings.networkPane.news.save")}
          </Button>
        }
        footerNote={t("settings.networkPane.news.footerNote")}
      >
        <SettingsRow
          label={t("settings.networkPane.proxyAddress")}
          description={t("settings.networkPane.news.hint")}
        >
          <div className="gz-set-w--path">
            <Input
              size="sm"
              mono
              aria-label={t("settings.networkPane.news.title")}
              placeholder="socks5://proxy.lan:1080"
              value={news}
              error={errors.news_proxy}
              onChange={(e) => {
                edited.current = true;
                setNews(e.target.value);
              }}
            />
          </div>
        </SettingsRow>
      </SettingsSection>
      <DnsSection data={data} onSaved={(next) => n.set(next)} push={push} />
      <VerifyTlsSection
        data={data}
        onSaved={(next) => n.set(next)}
        push={push}
      />
      <HttpsSettings push={push} />
      <DscpSection push={push} />
    </>
  );
}
