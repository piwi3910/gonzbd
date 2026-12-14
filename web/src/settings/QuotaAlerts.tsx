import { useEffect, useState } from "react";
import { api, ApiError } from "../api/client.ts";
import {
  Alert,
  Button,
  Input,
  SettingsRow,
  SettingsSection,
  Switch,
} from "../ds/index.ts";
import { t } from "../i18n/index.ts";
import { errorText } from "./helpers.ts";

interface QuotaAlertSettings {
  enabled: boolean;
  thresholds: number[];
}

/** "75, 90, 100" to [75, 90, 100]; null when a part is not a whole percent. */
export function parseThresholds(text: string): number[] | null {
  const parts = text
    .split(/[\s,;]+/)
    .map((p) => p.replace(/%$/, ""))
    .filter((p) => p !== "");
  if (parts.length === 0 || parts.length > 6) return null;
  const out: number[] = [];
  for (const p of parts) {
    if (!/^\d{1,3}$/.test(p)) return null;
    const n = Number(p);
    if (n < 1 || n > 100) return null;
    out.push(n);
  }
  return [...new Set(out)].sort((a, b) => a - b);
}

/**
 * When a server's quota raises an alert (GONZBD-184): once per quota period at
 * each percentage, as the event "Server quota" the channels can subscribe to.
 */
export function QuotaAlerts() {
  const [saved, setSaved] = useState<QuotaAlertSettings | null>(null);
  const [text, setText] = useState("");
  const [error, setError] = useState("");
  const [note, setNote] = useState("");
  const [unavailable, setUnavailable] = useState(false);

  useEffect(() => {
    api<QuotaAlertSettings>("/api/v1/notifications/quota-alerts").then(
      (r) => {
        setSaved(r);
        setText(r.thresholds.join(", "));
      },
      (e: unknown) => {
        if (e instanceof ApiError && (e.status === 404 || e.status === 501))
          setUnavailable(true);
        else setError(errorText(e));
      },
    );
  }, []);

  async function put(next: QuotaAlertSettings, message: string) {
    setNote("");
    try {
      const r = await api<QuotaAlertSettings>(
        "/api/v1/notifications/quota-alerts",
        { method: "PUT", body: next },
      );
      setSaved(r);
      setText(r.thresholds.join(", "));
      setError("");
      setNote(message);
    } catch (e) {
      setError(errorText(e));
    }
  }

  const parsed = parseThresholds(text);
  const dirty =
    saved !== null &&
    parsed !== null &&
    parsed.join(",") !== saved.thresholds.join(",");

  if (unavailable) return null;
  return (
    <div id="quota-alerts" className="gz-notifications">
      <SettingsSection
        title={t("settings.quotaAlerts.title")}
        description={t("settings.quotaAlerts.description")}
        footerNote={t("settings.quotaAlerts.footerNote")}
      >
        {error && (
          <Alert tone="bad" title={t("settings.quotaAlerts.title")}>
            {error}
          </Alert>
        )}
        {note && <Alert tone="good" title={note} />}
        {saved === null && !error && (
          <p className="hint">{t("common.loading")}</p>
        )}
        {saved && (
          <>
            <SettingsRow
              label={t("settings.quotaAlerts.enabled")}
              description={t("settings.quotaAlerts.enabled.hint")}
            >
              <Switch
                aria-label={t("settings.quotaAlerts.enabled.aria")}
                checked={saved.enabled}
                onChange={(e) =>
                  void put(
                    { ...saved, enabled: e.target.checked },
                    e.target.checked
                      ? t("settings.quotaAlerts.on")
                      : t("settings.quotaAlerts.off"),
                  )
                }
              />
            </SettingsRow>
            <SettingsRow
              label={t("settings.quotaAlerts.alertAt")}
              description={t("settings.quotaAlerts.alertAt.hint")}
            >
              <div className="gz-chanrow__control">
                <Input
                  aria-label={t("settings.quotaAlerts.percentages.aria")}
                  mono
                  value={text}
                  disabled={!saved.enabled}
                  error={
                    parsed === null
                      ? t("settings.quotaAlerts.percentages.error")
                      : undefined
                  }
                  onChange={(e) => setText(e.target.value)}
                />
                <Button
                  variant="secondary"
                  size="sm"
                  disabled={!saved.enabled || !dirty}
                  onClick={() =>
                    parsed &&
                    void put(
                      { ...saved, thresholds: parsed },
                      t("settings.quotaAlerts.saved"),
                    )
                  }
                >
                  {t("common.save")}
                </Button>
              </div>
            </SettingsRow>
          </>
        )}
      </SettingsSection>
    </div>
  );
}
