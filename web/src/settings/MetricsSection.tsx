import { useCallback, useEffect, useState } from "react";
import { api, ApiError, apiUrl } from "../api/client.ts";
import {
  Icon,
  Input,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import type { Push } from "./common.tsx";
import { errorText } from "./helpers.ts";

/** What GET /api/v1/settings/metrics returns. */
export interface MetricsSettings {
  enabled: boolean;
  trusted_network: boolean;
  grafana_url: string;
}

/**
 * Metrics: the Prometheus endpoint on and off, who may read it, the Grafana
 * address Diagnostics opens and the ready-made dashboard (GONZBD-150).
 */
export function MetricsSection({ push }: { push: Push }) {
  const [s, setS] = useState<MetricsSettings | null>(null);
  const [unavailable, setUnavailable] = useState(false);
  const [busy, setBusy] = useState(false);
  const [grafana, setGrafana] = useState("");
  const [grafanaErr, setGrafanaErr] = useState("");

  const load = useCallback(async () => {
    try {
      const v = await api<MetricsSettings>("/api/v1/settings/metrics");
      setS(v);
      setGrafana(v.grafana_url);
    } catch (e) {
      if (e instanceof ApiError && (e.status === 404 || e.status === 501))
        setUnavailable(true);
      else
        push({
          tone: "bad",
          title: t("settings.metricsSection.loadFailed"),
          body: errorText(e),
        });
    }
  }, [push]);
  useEffect(() => {
    void load();
  }, [load]);

  async function save(patch: Partial<MetricsSettings>, done?: string) {
    setBusy(true);
    try {
      const v = await api<MetricsSettings>("/api/v1/settings/metrics", {
        method: "PUT",
        body: patch,
      });
      setS(v);
      setGrafana(v.grafana_url);
      if (done) push({ tone: "good", title: done });
      return true;
    } catch (e) {
      push({
        tone: "bad",
        title: t("settings.metricsSection.saveFailed"),
        body: errorText(e),
      });
      return false;
    } finally {
      setBusy(false);
    }
  }

  async function saveGrafana() {
    if (!s || grafana.trim() === s.grafana_url) return;
    setGrafanaErr("");
    try {
      const v = await api<MetricsSettings>("/api/v1/settings/metrics", {
        method: "PUT",
        body: { grafana_url: grafana.trim() },
      });
      setS(v);
      setGrafana(v.grafana_url);
      push({
        tone: "good",
        title: v.grafana_url
          ? t("settings.metricsSection.grafanaSaved")
          : t("settings.metricsSection.grafanaCleared"),
      });
    } catch (e) {
      setGrafanaErr(errorText(e));
    }
  }

  if (unavailable) return null;
  return (
    <SettingsSection
      title={t("settings.metricsSection.title")}
      description={t("settings.metricsSection.description")}
    >
      <SettingsRow
        label={t("settings.metricsSection.expose")}
        description={t("settings.metricsSection.expose.hint")}
      >
        <Switch
          aria-label={t("settings.metricsSection.expose")}
          checked={!!s?.enabled}
          disabled={!s || busy}
          onChange={(e) =>
            void save(
              { enabled: e.target.checked },
              e.target.checked
                ? t("settings.metricsSection.on")
                : t("settings.metricsSection.off"),
            )
          }
        />
      </SettingsRow>
      {s?.enabled && (
        <SettingsRow
          label={t("settings.metricsSection.trusted")}
          description={t("settings.metricsSection.trusted.hint")}
        >
          <Switch
            aria-label={t("settings.metricsSection.trusted.aria")}
            checked={s.trusted_network}
            disabled={busy}
            onChange={(e) => void save({ trusted_network: e.target.checked })}
          />
        </SettingsRow>
      )}
      <SettingsRow
        label={t("settings.metricsSection.grafana")}
        description={t("settings.metricsSection.grafana.hint")}
      >
        <span className="gz-chanrow__control">
          <div className="gz-set-w gz-set-w--260">
            <Input
              size="sm"
              mono
              aria-label={t("settings.metricsSection.grafana.aria")}
              placeholder="https://grafana.lan/d/gonzbd"
              value={grafana}
              error={grafanaErr || undefined}
              disabled={!s}
              onChange={(e) => setGrafana(e.target.value)}
              onBlur={() => void saveGrafana()}
              onKeyDown={(e) => {
                if (e.key === "Enter") void saveGrafana();
              }}
            />
          </div>
          <a
            className="az-btn az-btn--secondary az-btn--sm"
            href={apiUrl("/api/v1/metrics/dashboard")}
            download
          >
            <Icon name="file-down" size={13} />
            {t("settings.metricsSection.getDashboard")}
          </a>
        </span>
      </SettingsRow>
    </SettingsSection>
  );
}
