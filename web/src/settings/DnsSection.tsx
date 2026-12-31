import { useState } from "react";
import { api } from "../api/client.ts";
import {
  Button,
  Select,
  SettingsRow,
  SettingsSection,
  Textarea,
} from "../ds/index.ts";
import { formatClock } from "../format.ts";
import { t } from "../i18n/index.ts";
import type { Push } from "./common.tsx";
import { errorField, errorText } from "./helpers.ts";
import type { NetworkSettings } from "./instance.ts";
import { StatePill } from "../v2/index.ts";

const IPV6 = ["enabled", "prefer_ipv4", "disabled"] as const;
const CODES = ["dns_timeout", "dns_unreachable", "dns_servfail"] as const;

const lines = (s: string): string[] =>
  s
    .split(/[\n,]/)
    .map((l) => l.trim())
    .filter(Boolean);

/** Custom DNS servers and the IPv6 switch (GONZBD-344), Settings -> Network and proxy. */
export function DnsSection({
  data,
  onSaved,
  push,
}: {
  data: NetworkSettings;
  onSaved: (n: NetworkSettings) => void;
  push: Push;
}) {
  const saved = (data.dns_servers ?? []).join("\n");
  const [servers, setServers] = useState<string | null>(null);
  const [ipv6, setIpv6] = useState<string | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const shownServers = servers ?? saved;
  const shownIpv6 = ipv6 ?? data.ipv6 ?? "enabled";
  const changed =
    shownServers !== saved || shownIpv6 !== (data.ipv6 ?? "enabled");

  async function save() {
    setBusy(true);
    setError("");
    try {
      const next = await api<NetworkSettings>("/api/v1/settings/network", {
        method: "PUT",
        body: { dns_servers: lines(shownServers), ipv6: shownIpv6 },
      });
      setServers(null);
      setIpv6(null);
      onSaved(next);
      push({ tone: "good", title: t("v2n.dns.saved") });
    } catch (e) {
      if (errorField(e)) setError(errorText(e));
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
    <SettingsSection
      title={t("v2n.dns.title")}
      description={t("v2n.dns.description")}
      footer={
        <Button
          size="sm"
          icon="check"
          disabled={busy || !changed}
          onClick={() => void save()}
        >
          {t("v2n.dns.save")}
        </Button>
      }
    >
      <SettingsRow
        label={t("v2n.dns.servers")}
        description={t("v2n.dns.servers.hint")}
      >
        <div className="gz-set-w--path">
          <Textarea
            mono
            rows={3}
            aria-label={t("v2n.dns.servers")}
            placeholder="1.1.1.1"
            value={shownServers}
            error={error}
            onChange={(e) => setServers(e.target.value)}
          />
        </div>
      </SettingsRow>
      {(data.dns_status ?? []).length > 0 && (
        <SettingsRow label={t("v2n.dns.status")}>
          <ul className="gz-n2-list">
            {data.dns_status.map((s) => (
              <li key={s.server}>
                <span className="gz-set-mono">{s.server}</span>{" "}
                <StatePill state={s.code ? "down" : "healthy"} />{" "}
                {/* i18n: v2n.dns.code.* */}
                {s.code && (CODES as readonly string[]).includes(s.code)
                  ? t(`v2n.dns.code.${s.code as (typeof CODES)[number]}`)
                  : t("v2n.dns.ok")}{" "}
                <span className="gz-n2-muted">{formatClock(s.at)}</span>
              </li>
            ))}
          </ul>
        </SettingsRow>
      )}
      <SettingsRow
        label={t("v2n.dns.ipv6")}
        description={t("v2n.dns.ipv6.hint")}
      >
        <Select
          aria-label={t("v2n.dns.ipv6")}
          value={shownIpv6}
          options={IPV6.map((v) => ({ value: v, label: t(`v2n.ipv6.${v}`) }))}
          onChange={(e) => setIpv6(e.target.value)}
        />
      </SettingsRow>
    </SettingsSection>
  );
}
